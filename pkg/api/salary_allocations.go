package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
)

type SalaryAllocationItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	ShortName   string   `json:"short_name"`
	Pct         float64  `json:"pct"`
	RuleType    string   `json:"rule_type"` // "max" | "min"
	CategoryIDs []string `json:"category_ids"`
	SortOrder   int      `json:"sort_order"`
}

func defaultSalaryAllocations() []SalaryAllocationItem {
	return []SalaryAllocationItem{
		{
			ID:          "alloc_pokok",
			Name:        "Kebutuhan Pokok",
			ShortName:   "Pokok",
			Pct:         50,
			RuleType:    "max",
			CategoryIDs: []string{"cat_makan", "cat_belanja", "cat_tagihan", "cat_kendaraan", "cat_kesehatan"},
			SortOrder:   1,
		},
		{
			ID:          "alloc_darurat",
			Name:        "Dana Darurat & Investasi",
			ShortName:   "Darurat",
			Pct:         20,
			RuleType:    "min",
			CategoryIDs: []string{},
			SortOrder:   2,
		},
		{
			ID:          "alloc_gaya",
			Name:        "Gaya Hidup & Hiburan",
			ShortName:   "Gaya Hidup",
			Pct:         20,
			RuleType:    "max",
			CategoryIDs: []string{"cat_hiburan"},
			SortOrder:   3,
		},
		{
			ID:          "alloc_keluarga",
			Name:        "Keluarga, Sosial & Tahunan",
			ShortName:   "Keluarga",
			Pct:         10,
			RuleType:    "max",
			CategoryIDs: []string{"cat_pendidikan"},
			SortOrder:   4,
		},
	}
}

func validateAllocationsTotal(items []SalaryAllocationItem) (float64, bool) {
	if len(items) == 0 {
		return 0, false
	}
	total := 0.0
	for _, it := range items {
		if it.Pct < 0 || it.Pct > 100 {
			return total, false
		}
		total += it.Pct
	}
	total = math.Round(total*100) / 100
	return total, math.Abs(total-100.0) < 0.01
}

func (h *APIHandler) loadDefaultAllocations() []SalaryAllocationItem {
	rows, err := h.db.GetConn().Query(`
		SELECT id, name, short_name, default_pct, rule_type, category_ids_json, sort_order
		FROM salary_allocations
		ORDER BY sort_order ASC, id ASC
	`)
	if err != nil {
		return defaultSalaryAllocations()
	}
	defer rows.Close()

	out := make([]SalaryAllocationItem, 0, 4)
	for rows.Next() {
		var item SalaryAllocationItem
		var catsJSON string
		if err := rows.Scan(&item.ID, &item.Name, &item.ShortName, &item.Pct, &item.RuleType, &catsJSON, &item.SortOrder); err == nil {
			item.CategoryIDs = make([]string, 0)
			_ = json.Unmarshal([]byte(catsJSON), &item.CategoryIDs)
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return defaultSalaryAllocations()
	}
	return out
}

func (h *APIHandler) sumGoalDepositsForMonth(month string) float64 {
	var total float64
	_ = h.db.GetConn().QueryRow("SELECT COALESCE(SUM(amount), 0) FROM savings_goal_deposits WHERE month = ?", month).Scan(&total)
	return math.Round(total)
}

func (h *APIHandler) sumAutoSalaryForMonth(month string) float64 {
	var total float64
	_ = h.db.GetConn().QueryRow(`
		SELECT COALESCE(SUM(t.amount), 0)
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		WHERE t.type = 'income'
		  AND t.date LIKE ?
		  AND (t.category_id = 'cat_gaji' OR LOWER(COALESCE(c.name, '')) LIKE '%gaji%')
	`, month+"%").Scan(&total)
	return math.Round(total)
}

// GET / PUT /api/v1/salary-allocations
func (h *APIHandler) handleSalaryAllocations(w http.ResponseWriter, r *http.Request) {
	conn := h.db.GetConn()
	switch r.Method {
	case http.MethodGet:
		month := strings.TrimSpace(r.URL.Query().Get("month"))
		if len(month) != 7 {
			month = time.Now().Format("2006-01")
		}

		autoGaji := h.sumAutoSalaryForMonth(month)
		goalDeposits := h.sumGoalDepositsForMonth(month)

		var baseSalary float64
		var baseSource string
		var allocsJSON string
		hasSnapshot := false

		err := conn.QueryRow(`
			SELECT base_salary, base_source, allocations_json
			FROM salary_allocation_snapshots
			WHERE month = ?
		`, month).Scan(&baseSalary, &baseSource, &allocsJSON)

		var items []SalaryAllocationItem
		if err == nil {
			hasSnapshot = true
			if jsonErr := json.Unmarshal([]byte(allocsJSON), &items); jsonErr != nil || len(items) == 0 {
				items = h.loadDefaultAllocations()
			}
		} else if err == sql.ErrNoRows {
			items = h.loadDefaultAllocations()
			baseSalary = autoGaji
			baseSource = "auto_gaji"
		} else {
			respondError(w, http.StatusInternalServerError, "ERR_SALARY_ALLOC_500", "Gagal membaca konfigurasi porsi gaji")
			return
		}

		respondJSON(w, http.StatusOK, map[string]interface{}{
			"month":               month,
			"has_snapshot":        hasSnapshot,
			"base_salary":         math.Round(baseSalary),
			"base_source":         baseSource,
			"auto_gaji_total":     autoGaji,
			"goal_deposits_total": goalDeposits,
			"allocations":         items,
		})

	case http.MethodPut:
		var req struct {
			Month       string                 `json:"month"`
			BaseSalary  float64                `json:"base_salary"`
			BaseSource  string                 `json:"base_source"`
			Allocations []SalaryAllocationItem `json:"allocations"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "ERR_SALARY_ALLOC_400", "Format data porsi gaji tidak valid")
			return
		}
		month := strings.TrimSpace(req.Month)
		if len(month) != 7 {
			month = time.Now().Format("2006-01")
		}
		if req.BaseSalary < 0 {
			respondError(w, http.StatusBadRequest, "ERR_SALARY_ALLOC_400", "Dasar gaji tidak boleh bernilai negatif")
			return
		}
		totalPct, ok := validateAllocationsTotal(req.Allocations)
		if !ok {
			respondError(w, http.StatusBadRequest, "ERR_SALARY_ALLOC_TOTAL_400", fmt.Sprintf("Total persentase harus tepat 100%% (saat ini %.2f%%)", totalPct))
			return
		}
		if req.BaseSource != "auto_gaji" {
			req.BaseSource = "manual"
		}

		// Normalize order & category arrays
		for i := range req.Allocations {
			if req.Allocations[i].RuleType != "min" {
				req.Allocations[i].RuleType = "max"
			}
			if req.Allocations[i].CategoryIDs == nil {
				req.Allocations[i].CategoryIDs = []string{}
			}
			req.Allocations[i].SortOrder = i + 1
		}

		encoded, err := json.Marshal(req.Allocations)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "ERR_SALARY_ALLOC_500", "Gagal menyerialisasi porsi gaji")
			return
		}

		tx, err := conn.Begin()
		if err != nil {
			respondError(w, http.StatusInternalServerError, "ERR_SALARY_ALLOC_500", "Gagal membuka transaksi database")
			return
		}
		defer tx.Rollback()

		// Save immutable-per-month snapshot (does NOT alter other months)
		if _, err := tx.Exec(`
			INSERT INTO salary_allocation_snapshots (month, base_salary, base_source, allocations_json, updated_at)
			VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(month) DO UPDATE SET
				base_salary = excluded.base_salary,
				base_source = excluded.base_source,
				allocations_json = excluded.allocations_json,
				updated_at = CURRENT_TIMESTAMP
		`, month, math.Round(req.BaseSalary), req.BaseSource, string(encoded)); err != nil {
			respondError(w, http.StatusInternalServerError, "ERR_SALARY_ALLOC_500", "Gagal menyimpan snapshot bulan")
			return
		}

		// Also update defaults used ONLY for future months without a snapshot yet
		for _, it := range req.Allocations {
			catsBytes, _ := json.Marshal(it.CategoryIDs)
			_, _ = tx.Exec(`
				INSERT INTO salary_allocations (id, name, short_name, default_pct, rule_type, category_ids_json, sort_order, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
				ON CONFLICT(id) DO UPDATE SET
					name = excluded.name,
					short_name = excluded.short_name,
					default_pct = excluded.default_pct,
					rule_type = excluded.rule_type,
					category_ids_json = excluded.category_ids_json,
					sort_order = excluded.sort_order,
					updated_at = CURRENT_TIMESTAMP
			`, it.ID, it.Name, it.ShortName, it.Pct, it.RuleType, string(catsBytes), it.SortOrder)
		}

		if err := tx.Commit(); err != nil {
			respondError(w, http.StatusInternalServerError, "ERR_SALARY_ALLOC_500", "Gagal menyimpan konfigurasi porsi gaji")
			return
		}

		respondJSON(w, http.StatusOK, map[string]interface{}{
			"status":      "ok",
			"month":       month,
			"base_salary": math.Round(req.BaseSalary),
			"base_source": req.BaseSource,
			"allocations": req.Allocations,
		})

	default:
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_405", "Metode tidak diizinkan")
	}
}

// POST /api/v1/budgets/batch
func (h *APIHandler) handleBudgetsBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_405", "Metode tidak diizinkan")
		return
	}
	var req struct {
		Items []struct {
			CategoryID string  `json:"category_id"`
			Amount     float64 `json:"amount"`
		} `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "ERR_INVALID_BUDGET_400", "Format daftar anggaran tidak valid")
		return
	}

	tx, err := h.db.GetConn().Begin()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "ERR_BUDGET_SAVE_500", "Gagal memulai penyimpanan batch anggaran")
		return
	}
	defer tx.Rollback()

	saved := 0
	for _, it := range req.Items {
		if it.CategoryID == "" || it.Amount < 0 {
			continue
		}
		budgetID := fmt.Sprintf("bdg_%s", it.CategoryID)
		if _, err := tx.Exec(`
			INSERT INTO budgets (id, category_id, amount, period) VALUES (?, ?, ?, 'monthly')
			ON CONFLICT(id) DO UPDATE SET amount = excluded.amount
		`, budgetID, it.CategoryID, math.Round(it.Amount)); err != nil {
			respondError(w, http.StatusInternalServerError, "ERR_BUDGET_SAVE_500", "Gagal menyimpan anggaran: "+err.Error())
			return
		}
		saved++
	}

	if err := tx.Commit(); err != nil {
		respondError(w, http.StatusInternalServerError, "ERR_BUDGET_SAVE_500", "Gagal menyelesaikan penyimpanan anggaran")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"saved":  saved,
	})
}
