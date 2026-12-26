package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/faisalfa123/DompetMungil/pkg/db"
)

func TestSalaryAllocationsSnapshotIsolationAndValidation(t *testing.T) {
	tmpDir := t.TempDir()
	database, err := db.InitDB(filepath.Join(tmpDir, "test.db"), []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer database.Close()

	h := NewAPIHandler(database)

	// 1. Default GET returns 50/20/20/10
	reqGet := httptest.NewRequest(http.MethodGet, "/api/v1/salary-allocations?month=2026-11", nil)
	wGet := httptest.NewRecorder()
	h.handleSalaryAllocations(wGet, reqGet)
	if wGet.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", wGet.Code, wGet.Body.String())
	}
	var initial struct {
		HasSnapshot bool                   `json:"has_snapshot"`
		Allocations []SalaryAllocationItem `json:"allocations"`
	}
	if err := json.Unmarshal(wGet.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if initial.HasSnapshot || len(initial.Allocations) != 4 {
		t.Fatalf("expected 4 defaults without snapshot, got %+v", initial)
	}

	// 2. Reject PUT when total != 100%
	badBody, _ := json.Marshal(map[string]interface{}{
		"month":       "2026-11",
		"base_salary": 6000000,
		"allocations": []SalaryAllocationItem{
			{ID: "alloc_pokok", Name: "Pokok", ShortName: "Pokok", Pct: 50, RuleType: "max"},
			{ID: "alloc_darurat", Name: "Darurat", ShortName: "Darurat", Pct: 30, RuleType: "min"},
		},
	})
	wBad := httptest.NewRecorder()
	h.handleSalaryAllocations(wBad, httptest.NewRequest(http.MethodPut, "/api/v1/salary-allocations", bytes.NewReader(badBody)))
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when total != 100%%, got %d", wBad.Code)
	}

	// 3. Save Nov 2026 snapshot (6jt, 50/20/20/10)
	novItems := defaultSalaryAllocations()
	novBody, _ := json.Marshal(map[string]interface{}{
		"month":       "2026-11",
		"base_salary": 6000000,
		"base_source": "manual",
		"allocations": novItems,
	})
	wNov := httptest.NewRecorder()
	h.handleSalaryAllocations(wNov, httptest.NewRequest(http.MethodPut, "/api/v1/salary-allocations", bytes.NewReader(novBody)))
	if wNov.Code != http.StatusOK {
		t.Fatalf("expected 200 saving Nov snapshot, got %d: %s", wNov.Code, wNov.Body.String())
	}

	// 4. Save Dec 2026 snapshot with different percentages (45/25/20/10) & salary (8jt)
	decItems := defaultSalaryAllocations()
	decItems[0].Pct = 45
	decItems[1].Pct = 25
	decBody, _ := json.Marshal(map[string]interface{}{
		"month":       "2026-12",
		"base_salary": 8000000,
		"base_source": "manual",
		"allocations": decItems,
	})
	wDec := httptest.NewRecorder()
	h.handleSalaryAllocations(wDec, httptest.NewRequest(http.MethodPut, "/api/v1/salary-allocations", bytes.NewReader(decBody)))
	if wDec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving Dec snapshot, got %d: %s", wDec.Code, wDec.Body.String())
	}

	// 5. Verify Nov 2026 snapshot remained untouched!
	wNovVerify := httptest.NewRecorder()
	h.handleSalaryAllocations(wNovVerify, httptest.NewRequest(http.MethodGet, "/api/v1/salary-allocations?month=2026-11", nil))
	var novCheck struct {
		BaseSalary  float64                `json:"base_salary"`
		HasSnapshot bool                   `json:"has_snapshot"`
		Allocations []SalaryAllocationItem `json:"allocations"`
	}
	_ = json.Unmarshal(wNovVerify.Body.Bytes(), &novCheck)
	if !novCheck.HasSnapshot || novCheck.BaseSalary != 6000000 || novCheck.Allocations[0].Pct != 50 {
		t.Fatalf("Nov snapshot was mutated! got %+v", novCheck)
	}
}
