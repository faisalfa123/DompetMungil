package api

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/faisalfa123/DompetMungil/pkg/db"
	"golang.org/x/crypto/argon2"
)

type AppAdminInfo struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	CreatedAt   int64  `json:"created_at"`
}

type AppAdminGrantInfo struct {
	UserID           string `json:"user_id"`
	Username         string `json:"username"`
	DisplayName      string `json:"display_name"`
	GrantedByAdminID string `json:"granted_by_admin_id"`
	GrantedAt        int64  `json:"granted_at"`
}

type AppAdminSessionInfo struct {
	Token       string `json:"-"`
	AdminID     string `json:"admin_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	ExpiresAt   int64  `json:"expires_at"`
}

// HashPasswordArgon2 hashes a password using DompetMungil's standard Argon2id format (<salt_hex>$<hash_hex>).
func HashPasswordArgon2(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 1, 32*1024, 2, 32)
	return fmt.Sprintf("%x$%x", salt, hash), nil
}

// VerifyPasswordArgon2 validates a plaintext password against a stored <salt_hex>$<hash_hex> hash in constant time.
func VerifyPasswordArgon2(password, storedHash string) bool {
	parts := strings.SplitN(strings.TrimSpace(storedHash), "$", 2)
	if len(parts) != 2 {
		return false
	}
	salt, err := hex.DecodeString(parts[0])
	if err != nil || len(salt) == 0 {
		return false
	}
	expectedHash, err := hex.DecodeString(parts[1])
	if err != nil || len(expectedHash) == 0 {
		return false
	}
	gotHash := argon2.IDKey([]byte(password), salt, 1, 32*1024, 2, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(gotHash, expectedHash) == 1
}

// GetMaxAppAdmins reads the CLI-configured slot limit for personal accounts holding the App Admin badge.
func GetMaxAppAdmins(database *db.Database) int {
	var raw string
	err := database.GetConn().QueryRow(`SELECT value FROM app_settings WHERE key = 'max_app_admins'`).Scan(&raw)
	if err != nil {
		return 3
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		return 3
	}
	if n > 20 {
		return 20
	}
	return n
}

// SetMaxAppAdmins updates the maximum number of App Admin badge holders (CLI-only, never exposed on HTTP).
func SetMaxAppAdmins(database *db.Database, limit int) error {
	if limit < 1 || limit > 20 {
		return errors.New("batas max_app_admins harus antara 1 sampai 20")
	}
	_, err := database.GetConn().Exec(
		`INSERT INTO app_settings (key, value) VALUES ('max_app_admins', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		strconv.Itoa(limit),
	)
	return err
}

// UpsertAppAdmin creates or updates a standalone App Admin account (separate from personal finance accounts).
func UpsertAppAdmin(database *db.Database, username, password, displayName string) (AppAdminInfo, error) {
	cleanUser := strings.TrimSpace(username)
	if len(cleanUser) < 3 {
		return AppAdminInfo{}, errors.New("username Admin Aplikasi minimal 3 karakter")
	}
	if len(password) < 4 {
		return AppAdminInfo{}, errors.New("kata sandi Admin Aplikasi minimal 4 karakter")
	}
	cleanName := strings.TrimSpace(displayName)
	if cleanName == "" {
		cleanName = "Admin Aplikasi"
	}
	pwHash, err := HashPasswordArgon2(password)
	if err != nil {
		return AppAdminInfo{}, errors.New("gagal mengenkripsi kata sandi Admin Aplikasi")
	}
	conn := database.GetConn()
	var existingID string
	var existingCreated int64
	err = conn.QueryRow(`SELECT id, created_at FROM app_admins WHERE LOWER(username) = LOWER(?) LIMIT 1`, cleanUser).Scan(&existingID, &existingCreated)
	if err == nil {
		if _, updErr := conn.Exec(`UPDATE app_admins SET password_hash = ?, display_name = ? WHERE id = ?`, pwHash, cleanName, existingID); updErr != nil {
			return AppAdminInfo{}, updErr
		}
		return AppAdminInfo{
			ID:          existingID,
			Username:    cleanUser,
			DisplayName: cleanName,
			CreatedAt:   existingCreated,
		}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return AppAdminInfo{}, err
	}
	id, err := randomHexID("adm_", 8)
	if err != nil {
		return AppAdminInfo{}, err
	}
	now := time.Now().Unix()
	if _, err := conn.Exec(
		`INSERT INTO app_admins (id, username, password_hash, display_name, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, cleanUser, pwHash, cleanName, now,
	); err != nil {
		return AppAdminInfo{}, err
	}
	return AppAdminInfo{
		ID:          id,
		Username:    cleanUser,
		DisplayName: cleanName,
		CreatedAt:   now,
	}, nil
}

// IsUserAppAdmin checks whether a personal account currently holds the App Admin badge.
func IsUserAppAdmin(database *db.Database, userID string) bool {
	cleanID := strings.TrimSpace(userID)
	if cleanID == "" {
		return false
	}
	var one int
	err := database.GetConn().QueryRow(`SELECT 1 FROM app_admin_grants WHERE user_id = ? LIMIT 1`, cleanID).Scan(&one)
	return err == nil
}

// ListAppAdminsAndGrants lists standalone App Admin accounts and personal accounts holding the Admin badge.
func ListAppAdminsAndGrants(database *db.Database) ([]AppAdminInfo, []AppAdminGrantInfo, int, error) {
	conn := database.GetConn()
	admins := make([]AppAdminInfo, 0)
	rows, err := conn.Query(`SELECT id, username, display_name, created_at FROM app_admins ORDER BY created_at ASC`)
	if err != nil {
		return nil, nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var a AppAdminInfo
		if err := rows.Scan(&a.ID, &a.Username, &a.DisplayName, &a.CreatedAt); err == nil {
			admins = append(admins, a)
		}
	}

	grants := make([]AppAdminGrantInfo, 0)
	grows, err := conn.Query(`
		SELECT g.user_id, COALESCE(u.username, g.user_id), COALESCE(u.username, g.user_id), g.granted_by_admin_id, g.granted_at
		FROM app_admin_grants g
		LEFT JOIN users u ON u.id = g.user_id
		ORDER BY g.granted_at ASC
	`)
	if err != nil {
		return admins, nil, GetMaxAppAdmins(database), err
	}
	defer grows.Close()
	for grows.Next() {
		var g AppAdminGrantInfo
		if err := grows.Scan(&g.UserID, &g.Username, &g.DisplayName, &g.GrantedByAdminID, &g.GrantedAt); err == nil {
			grants = append(grants, g)
		}
	}
	return admins, grants, GetMaxAppAdmins(database), nil
}

// RevokeAppAdminGrantByRef revokes the Admin badge by user_id or username.
func RevokeAppAdminGrantByRef(database *db.Database, userRef string) (bool, error) {
	clean := strings.TrimSpace(userRef)
	if clean == "" {
		return false, nil
	}
	conn := database.GetConn()
	targetID := clean
	var foundID string
	if err := conn.QueryRow(`SELECT id FROM users WHERE id = ? OR LOWER(username) = LOWER(?) LIMIT 1`, clean, clean).Scan(&foundID); err == nil {
		targetID = foundID
	}
	res, err := conn.Exec(`DELETE FROM app_admin_grants WHERE user_id = ?`, targetID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (h *APIHandler) verifyAppAdminCredentials(username, password string) (AppAdminInfo, bool) {
	var a AppAdminInfo
	var storedHash string
	err := h.db.GetConn().QueryRow(
		`SELECT id, username, password_hash, display_name, created_at FROM app_admins WHERE LOWER(username) = LOWER(?) LIMIT 1`,
		strings.TrimSpace(username),
	).Scan(&a.ID, &a.Username, &storedHash, &a.DisplayName, &a.CreatedAt)
	if err != nil {
		return AppAdminInfo{}, false
	}
	if !VerifyPasswordArgon2(password, storedHash) {
		return AppAdminInfo{}, false
	}
	return a, true
}

func (h *APIHandler) verifyAppAdminSession(token string) (AppAdminSessionInfo, bool) {
	clean := strings.TrimSpace(token)
	if clean == "" {
		return AppAdminSessionInfo{}, false
	}
	now := time.Now().Unix()
	var s AppAdminSessionInfo
	err := h.db.GetConn().QueryRow(
		`SELECT token, admin_id, username, display_name, expires_at FROM app_admin_sessions WHERE token = ? AND expires_at > ? LIMIT 1`,
		clean, now,
	).Scan(&s.Token, &s.AdminID, &s.Username, &s.DisplayName, &s.ExpiresAt)
	if err != nil {
		return AppAdminSessionInfo{}, false
	}
	return s, true
}

func (h *APIHandler) verifyPersonalSession(token string) (UserInfo, bool) {
	clean := strings.TrimSpace(token)
	if clean == "" {
		return UserInfo{}, false
	}
	h.tokenMu.RLock()
	userInfo, exists := h.tokens[clean]
	h.tokenMu.RUnlock()
	if exists {
		return userInfo, true
	}
	var u UserInfo
	err := h.db.GetConn().QueryRow(
		`SELECT user_id, username, account_mode, role FROM sessions WHERE token = ? AND expires_at > datetime('now')`,
		clean,
	).Scan(&u.ID, &u.Username, &u.AccountMode, &u.Role)
	if err != nil {
		return UserInfo{}, false
	}
	h.tokenMu.Lock()
	h.tokens[clean] = u
	h.tokenMu.Unlock()
	return u, true
}

func (h *APIHandler) handleAppAdminStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED_405", "Metode tidak diizinkan")
		return
	}
	admins, grants, maxAdmins, err := ListAppAdminsAndGrants(h.db)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "ERR_DB_READ_500", "Gagal membaca status Admin Aplikasi.")
		return
	}
	tok := r.Header.Get("X-Auth-Token")
	var standalone interface{}
	standaloneOK := false
	if s, ok := h.verifyAppAdminSession(tok); ok {
		standaloneOK = true
		standalone = map[string]interface{}{
			"admin_id":     s.AdminID,
			"username":     s.Username,
			"display_name": s.DisplayName,
		}
	}
	userIsAdmin := false
	if u, ok := h.verifyPersonalSession(tok); ok {
		userIsAdmin = IsUserAppAdmin(h.db, u.ID)
	}
	visibleGrants := []AppAdminGrantInfo{}
	if standaloneOK || userIsAdmin {
		visibleGrants = grants
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":                true,
		"configured":        len(admins) > 0,
		"max_app_admins":    maxAdmins,
		"used_slots":        len(grants),
		"standalone_admin":  standalone,
		"user_is_app_admin": userIsAdmin,
		"grants":            visibleGrants,
		"note":              "Akun Admin Aplikasi terpisah dari akun keuangan pribadi dan tidak memiliki hak root atau pengaturan server. Batas jumlah pemegang lencana Admin hanya dapat diubah lewat terminal server (-set-max-app-admins).",
	})
}

func (h *APIHandler) handleAppAdminLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED_405", "Metode tidak diizinkan")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format JSON tidak valid.")
		return
	}
	if strings.TrimSpace(req.Username) == "" || req.Password == "" {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Username dan kata sandi Admin Aplikasi wajib diisi.")
		return
	}
	adm, ok := h.verifyAppAdminCredentials(req.Username, req.Password)
	if !ok {
		respondBridgeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Username atau kata sandi Admin Aplikasi tidak sesuai.")
		return
	}
	tok, err := randomHexID("admtok_", 24)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat token sesi Admin Aplikasi.")
		return
	}
	now := time.Now().Unix()
	exp := now + 30*24*3600
	_, _ = h.db.GetConn().Exec(`DELETE FROM app_admin_sessions WHERE expires_at < ?`, now)
	if _, err := h.db.GetConn().Exec(
		`INSERT INTO app_admin_sessions (token, admin_id, username, display_name, expires_at) VALUES (?, ?, ?, ?, ?)`,
		tok, adm.ID, adm.Username, adm.DisplayName, exp,
	); err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan sesi Admin Aplikasi.")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":           true,
		"token":        tok,
		"admin_id":     adm.ID,
		"username":     adm.Username,
		"display_name": adm.DisplayName,
		"message":      "Login Admin Aplikasi berhasil (terpisah dari akun pribadi dan tanpa hak server/root).",
	})
}

func (h *APIHandler) handleAppAdminLink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED_405", "Metode tidak diizinkan")
		return
	}
	user, ok := h.verifyPersonalSession(r.Header.Get("X-Auth-Token"))
	if !ok {
		respondBridgeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Masuk ke akun pribadi DompetMungil terlebih dahulu untuk menautkan lencana Admin.")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format JSON tidak valid.")
		return
	}
	adm, valid := h.verifyAppAdminCredentials(req.Username, req.Password)
	if !valid {
		respondBridgeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Username atau kata sandi Admin Aplikasi tidak sesuai.")
		return
	}
	conn := h.db.GetConn()
	if !IsUserAppAdmin(h.db, user.ID) {
		var used int
		_ = conn.QueryRow(`SELECT COUNT(*) FROM app_admin_grants`).Scan(&used)
		maxAdmins := GetMaxAppAdmins(h.db)
		if used >= maxAdmins {
			respondBridgeError(w, http.StatusConflict, "SLOT_FULL", fmt.Sprintf("Batas slot pemegang lencana Admin sudah penuh (%d/%d). Cabut salah satu atau ubah batas lewat terminal server (-set-max-app-admins).", used, maxAdmins))
			return
		}
		if _, err := conn.Exec(
			`INSERT INTO app_admin_grants (user_id, granted_by_admin_id, granted_at) VALUES (?, ?, ?)`,
			user.ID, adm.ID, time.Now().Unix(),
		); err != nil {
			respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menautkan lencana Admin ke akun.")
			return
		}
	}
	var usedAfter int
	_ = conn.QueryRow(`SELECT COUNT(*) FROM app_admin_grants`).Scan(&usedAfter)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":             true,
		"user_id":        user.ID,
		"username":       user.Username,
		"is_app_admin":   true,
		"max_app_admins": GetMaxAppAdmins(h.db),
		"used_slots":     usedAfter,
		"message":        "Lencana Admin Aplikasi berhasil ditautkan ke akun ini.",
	})
}

func (h *APIHandler) handleAppAdminGrantByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED_405", "Metode tidak diizinkan")
		return
	}
	targetID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/v1/app-admin/grants/"))
	if targetID == "" || strings.Contains(targetID, "/") {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Target tautan Admin tidak ditemukan.")
		return
	}
	tok := r.Header.Get("X-Auth-Token")
	_, isStandalone := h.verifyAppAdminSession(tok)
	user, hasUser := h.verifyPersonalSession(tok)
	isBadgedAdmin := hasUser && IsUserAppAdmin(h.db, user.ID)
	isSelf := hasUser && user.ID == targetID
	if !isStandalone && !isBadgedAdmin && !isSelf {
		respondBridgeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Akses Admin Aplikasi diperlukan untuk mencabut lencana Admin.")
		return
	}
	removed, err := RevokeAppAdminGrantByRef(h.db, targetID)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal melepas lencana Admin Aplikasi.")
		return
	}
	if !removed {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Tautan Admin untuk akun tersebut tidak ditemukan.")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":      true,
		"user_id": targetID,
		"message": "Lencana Admin Aplikasi berhasil dilepas.",
	})
}

func (h *APIHandler) handleAppAdminLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "ERR_METHOD_NOT_ALLOWED_405", "Metode tidak diizinkan")
		return
	}
	tok := strings.TrimSpace(r.Header.Get("X-Auth-Token"))
	if tok != "" {
		_, _ = h.db.GetConn().Exec(`DELETE FROM app_admin_sessions WHERE token = ?`, tok)
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":      true,
		"message": "Sesi Admin Aplikasi ditutup.",
	})
}
