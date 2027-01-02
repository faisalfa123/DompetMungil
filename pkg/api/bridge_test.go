package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faisalfa123/DompetMungil/pkg/db"
)

func setupBridgeTestServer(t *testing.T) (*APIHandler, *http.ServeMux, string, func()) {
	t.Helper()
	tmpDir := t.TempDir()
	database, err := db.InitDB(filepath.Join(tmpDir, "bridge_test.db"), []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	h := NewAPIHandler(database)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Create an admin user & session token via existing /api/v1/auth/init
	initBody, _ := json.Marshal(map[string]string{
		"username":     "admin_test",
		"password":     "secret123",
		"account_mode": "family",
		"role":         "suami",
	})
	wInit := httptest.NewRecorder()
	mux.ServeHTTP(wInit, httptest.NewRequest(http.MethodPost, "/api/v1/auth/init", bytes.NewReader(initBody)))
	if wInit.Code != http.StatusCreated {
		database.Close()
		t.Fatalf("init admin failed: %d %s", wInit.Code, wInit.Body.String())
	}
	var initResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(wInit.Body.Bytes(), &initResp)
	if initResp.Token == "" {
		database.Close()
		t.Fatalf("expected non-empty admin session token")
	}

	return h, mux, initResp.Token, func() { _ = database.Close() }
}

func createTestTokenViaAPI(t *testing.T, mux *http.ServeMux, adminToken, label string, scopes []string) BridgeTokenCreated {
	t.Helper()
	body, _ := json.Marshal(map[string]interface{}{
		"label":  label,
		"scopes": scopes,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", bytes.NewReader(body))
	req.Header.Set("X-Auth-Token", adminToken)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create bridge token failed: %d %s", w.Code, w.Body.String())
	}
	var created BridgeTokenCreated
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created token failed: %v", err)
	}
	if !created.OK || !strings.HasPrefix(created.Token, "bhb_") {
		t.Fatalf("unexpected created token: %+v", created)
	}
	return created
}

func TestBridgeTokenAuthLifecycleAndNoLeak(t *testing.T) {
	h, mux, adminToken, cleanup := setupBridgeTestServer(t)
	defer cleanup()

	// 1. Token management requires existing X-Auth-Token
	wNoAuth := httptest.NewRecorder()
	mux.ServeHTTP(wNoAuth, httptest.NewRequest(http.MethodGet, "/api/bridge/v1/tokens", nil))
	if wNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-Auth-Token, got %d", wNoAuth.Code)
	}

	// 2. Create read+write token
	created := createTestTokenViaAPI(t, mux, adminToken, "Bumiayu Hall", []string{"read", "write"})

	// 3. Stored DB value must be SHA-256 hex hash, NEVER plaintext token
	var storedHash string
	if err := h.db.GetConn().QueryRow(`SELECT token_hash FROM bridge_tokens WHERE id = ?`, created.ID).Scan(&storedHash); err != nil {
		t.Fatalf("query token_hash failed: %v", err)
	}
	if storedHash == created.Token || strings.Contains(storedHash, "bhb_") {
		t.Fatalf("token_hash must not store plaintext secret")
	}
	if storedHash != hashBridgeToken(created.Token) {
		t.Fatalf("token_hash mismatch")
	}

	// 4. GET /tokens must never leak raw token or token_hash
	reqList := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/tokens", nil)
	reqList.Header.Set("X-Auth-Token", adminToken)
	wList := httptest.NewRecorder()
	mux.ServeHTTP(wList, reqList)
	if wList.Code != http.StatusOK {
		t.Fatalf("list tokens failed: %d", wList.Code)
	}
	rawList := wList.Body.String()
	if strings.Contains(rawList, created.Token) || strings.Contains(rawList, storedHash) || strings.Contains(rawList, "token_hash") {
		t.Fatalf("GET /tokens leaked secret or hash: %s", rawList)
	}

	// 5. Missing/malformed/wrong token -> 401 INVALID_TOKEN
	for _, tok := range []string{"", "wrong", "bhb_invalid_token_value_12345"} {
		req := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
		if tok != "" {
			req.Header.Set("X-Bridge-Token", tok)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "INVALID_TOKEN") {
			t.Fatalf("token %q: expected 401 INVALID_TOKEN, got %d %s", tok, w.Code, w.Body.String())
		}
	}

	// 6. Valid token -> 200 on /health
	reqHealth := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqHealth.Header.Set("X-Bridge-Token", created.Token)
	wHealth := httptest.NewRecorder()
	mux.ServeHTTP(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK || !strings.Contains(wHealth.Body.String(), `"app":"dompetmungil"`) {
		t.Fatalf("health failed: %d %s", wHealth.Code, wHealth.Body.String())
	}

	// 7. Revoke token -> subsequent bridge call returns 401
	reqRev := httptest.NewRequest(http.MethodDelete, "/api/bridge/v1/tokens/"+created.ID, nil)
	reqRev.Header.Set("X-Auth-Token", adminToken)
	wRev := httptest.NewRecorder()
	mux.ServeHTTP(wRev, reqRev)
	if wRev.Code != http.StatusOK {
		t.Fatalf("revoke failed: %d %s", wRev.Code, wRev.Body.String())
	}
	wRevMissing := httptest.NewRecorder()
	reqRevMissing := httptest.NewRequest(http.MethodDelete, "/api/bridge/v1/tokens/bt_missing", nil)
	reqRevMissing.Header.Set("X-Auth-Token", adminToken)
	mux.ServeHTTP(wRevMissing, reqRevMissing)
	if wRevMissing.Code != http.StatusNotFound {
		t.Fatalf("expected 404 revoking unknown id, got %d", wRevMissing.Code)
	}

	reqAfter := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqAfter.Header.Set("X-Bridge-Token", created.Token)
	wAfter := httptest.NewRecorder()
	mux.ServeHTTP(wAfter, reqAfter)
	if wAfter.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked token, got %d", wAfter.Code)
	}
}

func TestBridgeScopesReadAndWrite(t *testing.T) {
	_, mux, adminToken, cleanup := setupBridgeTestServer(t)
	defer cleanup()

	readTok := createTestTokenViaAPI(t, mux, adminToken, "Reader", []string{"read"})
	writeTok := createTestTokenViaAPI(t, mux, adminToken, "Writer", []string{"write"})

	// Read-only allowed on GET read endpoints
	for _, path := range []string{"/api/bridge/v1/health", "/api/bridge/v1/accounts", "/api/bridge/v1/categories", "/api/bridge/v1/summary?month=2027-01"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Bridge-Token", readTok.Token)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("read token expected 200 on %s, got %d: %s", path, w.Code, w.Body.String())
		}
	}

	// Read-only forbidden on POST /transactions
	txBody := `{"type":"expense","amount":18000,"date":"2027-01-01","note":"Bubur"}`
	reqForb := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(txBody))
	reqForb.Header.Set("X-Bridge-Token", readTok.Token)
	wForb := httptest.NewRecorder()
	mux.ServeHTTP(wForb, reqForb)
	if wForb.Code != http.StatusForbidden || !strings.Contains(wForb.Body.String(), "INSUFFICIENT_SCOPE") {
		t.Fatalf("expected 403 INSUFFICIENT_SCOPE, got %d: %s", wForb.Code, wForb.Body.String())
	}

	// Write-only allowed on /health and POST /transactions, forbidden on /accounts
	reqWH := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqWH.Header.Set("X-Bridge-Token", writeTok.Token)
	wWH := httptest.NewRecorder()
	mux.ServeHTTP(wWH, reqWH)
	if wWH.Code != http.StatusOK {
		t.Fatalf("write token expected 200 on health, got %d", wWH.Code)
	}

	reqWRead := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/accounts", nil)
	reqWRead.Header.Set("X-Bridge-Token", writeTok.Token)
	wWRead := httptest.NewRecorder()
	mux.ServeHTTP(wWRead, reqWRead)
	if wWRead.Code != http.StatusForbidden {
		t.Fatalf("write token expected 403 on accounts, got %d", wWRead.Code)
	}

	reqWTx := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(txBody))
	reqWTx.Header.Set("X-Bridge-Token", writeTok.Token)
	wWTx := httptest.NewRecorder()
	mux.ServeHTTP(wWTx, reqWTx)
	if wWTx.Code != http.StatusCreated {
		t.Fatalf("write token expected 201 on transaction, got %d: %s", wWTx.Code, wWTx.Body.String())
	}
}

func TestBridgeIdempotencyValidationAndDefaults(t *testing.T) {
	h, mux, adminToken, cleanup := setupBridgeTestServer(t)
	defer cleanup()

	rw := createTestTokenViaAPI(t, mux, adminToken, "Hall RW", []string{"read", "write"})

	// 1. Validation errors -> 400 VALIDATION_ERROR
	badPayloads := []string{
		`{not-json`,
		`{"type":"expense","amount":0}`,
		`{"type":"expense","amount":-5000}`,
		`{"type":"donation","amount":5000}`,
		`{"type":"expense","amount":5000,"date":"01-01-2027"}`,
		`{"type":"expense","amount":5000,"account_id":"acc_nonexistent"}`,
		`{"type":"transfer","amount":5000,"account_id":"acc_dompet","to_account_id":"acc_dompet"}`,
	}
	for _, p := range badPayloads {
		req := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(p))
		req.Header.Set("X-Bridge-Token", rw.Token)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "VALIDATION_ERROR") {
			t.Fatalf("payload %s: expected 400 VALIDATION_ERROR, got %d: %s", p, w.Code, w.Body.String())
		}
	}

	// 2. Idempotency via Idempotency-Key header (with fallback account/category)
	body1 := `{"type":"expense","amount":18000,"date":"2027-01-01","note":"Sarapan bubur"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(body1))
	req1.Header.Set("X-Bridge-Token", rw.Token)
	req1.Header.Set("Idempotency-Key", "hall-idem-001")
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("expected 201 on 1st call, got %d: %s", w1.Code, w1.Body.String())
	}
	var r1 struct {
		OK               bool   `json:"ok"`
		ID               string `json:"id"`
		AccountID        string `json:"account_id"`
		CategoryID       string `json:"category_id"`
		IdempotentReplay bool   `json:"idempotent_replay"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &r1)
	if !r1.OK || r1.IdempotentReplay || r1.AccountID != "acc_dompet" || r1.CategoryID == "" {
		t.Fatalf("unexpected 1st tx response: %+v", r1)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(body1))
	req2.Header.Set("X-Bridge-Token", rw.Token)
	req2.Header.Set("Idempotency-Key", "hall-idem-001")
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 on replay call, got %d: %s", w2.Code, w2.Body.String())
	}
	var r2 struct {
		ID               string `json:"id"`
		IdempotentReplay bool   `json:"idempotent_replay"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &r2)
	if !r2.IdempotentReplay || r2.ID != r1.ID {
		t.Fatalf("expected replay with same id %s, got %+v", r1.ID, r2)
	}

	// Verify strictly 1 row and single balance deduction (-18000)
	var txCount int
	var cashBal float64
	_ = h.db.GetConn().QueryRow(`SELECT COUNT(*) FROM transactions`).Scan(&txCount)
	_ = h.db.GetConn().QueryRow(`SELECT balance FROM accounts WHERE id = 'acc_dompet'`).Scan(&cashBal)
	if txCount != 1 || cashBal != -18000 {
		t.Fatalf("expected 1 tx & balance -18000, got count=%d bal=%v", txCount, cashBal)
	}

	// 3. Idempotency via client_tx_id without Idempotency-Key header
	body3 := `{"client_tx_id":"hall-draft-uuid","account_id":"acc_bank","category_id":"cat_makan","type":"expense","amount":25000,"date":"2027-01-01","note":"Makan siang"}`
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(body3))
		req.Header.Set("X-Bridge-Token", rw.Token)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if i == 0 && w.Code != http.StatusCreated {
			t.Fatalf("client_tx_id 1st expected 201, got %d: %s", w.Code, w.Body.String())
		}
		if i == 1 && (w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"idempotent_replay":true`)) {
			t.Fatalf("client_tx_id 2nd expected 200 replay, got %d: %s", w.Code, w.Body.String())
		}
	}

	// Verify summary returns decrypted recent notes
	reqSum := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/summary?month=2027-01", nil)
	reqSum.Header.Set("X-Bridge-Token", rw.Token)
	wSum := httptest.NewRecorder()
	mux.ServeHTTP(wSum, reqSum)
	if wSum.Code != http.StatusOK || !strings.Contains(wSum.Body.String(), "Sarapan bubur") || !strings.Contains(wSum.Body.String(), "Makan siang") {
		t.Fatalf("summary mismatch: %d %s", wSum.Code, wSum.Body.String())
	}

	// 4. Deleting all accounts causes 400 VALIDATION_ERROR on empty account_id
	_, _ = h.db.GetConn().Exec(`DELETE FROM accounts`)
	reqNoAcc := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(`{"type":"expense","amount":5000}`))
	reqNoAcc.Header.Set("X-Bridge-Token", rw.Token)
	wNoAcc := httptest.NewRecorder()
	mux.ServeHTTP(wNoAcc, reqNoAcc)
	if wNoAcc.Code != http.StatusBadRequest || !strings.Contains(wNoAcc.Body.String(), "VALIDATION_ERROR") {
		t.Fatalf("expected 400 when no default account exists, got %d: %s", wNoAcc.Code, wNoAcc.Body.String())
	}
}

func TestBridgeCORSAndUnknownRoute(t *testing.T) {
	t.Setenv("BRIDGE_ALLOWED_ORIGINS", "https://hall.rumah.id")
	_, mux, _, cleanup := setupBridgeTestServer(t)
	defer cleanup()

	allowedOrigins := []string{
		"http://localhost:3000",
		"http://127.0.0.1:8080",
		"http://192.168.1.42:5173",
		"http://100.88.12.5:3000",
		"https://hall.rumah.id",
	}
	for _, orig := range allowedOrigins {
		req := httptest.NewRequest(http.MethodOptions, "/api/bridge/v1/health", nil)
		req.Header.Set("Origin", orig)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != orig {
			t.Fatalf("origin %s expected 204 + ACAO, got %d ACAO=%q", orig, w.Code, w.Header().Get("Access-Control-Allow-Origin"))
		}
	}

	// Unknown public origin denied with 403 and no ACAO
	reqEvil := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqEvil.Header.Set("Origin", "https://evil.example.com")
	wEvil := httptest.NewRecorder()
	mux.ServeHTTP(wEvil, reqEvil)
	if wEvil.Code != http.StatusForbidden || wEvil.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("evil origin expected 403 without ACAO, got %d ACAO=%q", wEvil.Code, wEvil.Header().Get("Access-Control-Allow-Origin"))
	}

	// Unknown bridge path returns uniform 404 NOT_FOUND
	req404 := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/unknown", nil)
	w404 := httptest.NewRecorder()
	mux.ServeHTTP(w404, req404)
	if w404.Code != http.StatusNotFound || !strings.Contains(w404.Body.String(), "NOT_FOUND") {
		t.Fatalf("expected 404 NOT_FOUND, got %d %s", w404.Code, w404.Body.String())
	}
}

func TestBridgeOwnershipMigrationAttributionAndPrivacy(t *testing.T) {
	// 1. Simulate pre-V04.04.002 bridge_tokens schema without ownership/default columns
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "legacy.db")
	key := []byte("01234567890123456789012345678901")
	legacyDB, err := db.InitDB(dbPath, key)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	// Replace bridge_tokens with old schema + insert a legacy row
	legacyTok := "bhb_legacy_token_value_1234567890abcdef"
	legacyHash := hashBridgeToken(legacyTok)
	_, err = legacyDB.GetConn().Exec(`
		DROP TABLE bridge_tokens;
		CREATE TABLE bridge_tokens (
			id TEXT PRIMARY KEY,
			label TEXT NOT NULL,
			token_hash TEXT UNIQUE NOT NULL,
			scopes TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			last_used_at INTEGER,
			revoked_at INTEGER
		);
		INSERT INTO bridge_tokens (id, label, token_hash, scopes, created_at)
		VALUES ('bt_legacy', 'Legacy Bot', ?, '["read","write"]', 1700000000);
	`, legacyHash)
	if err != nil {
		legacyDB.Close()
		t.Fatalf("setup legacy table failed: %v", err)
	}
	_ = legacyDB.Close()

	// Re-open via db.InitDB to trigger idempotent ALTER TABLE migration
	database, err := db.InitDB(dbPath, key)
	if err != nil {
		t.Fatalf("re-InitDB migration failed: %v", err)
	}
	defer database.Close()

	h := NewAPIHandler(database)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Legacy token must still authenticate and fall back user_id to bridge:bt_legacy
	reqLegacyTx := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(`{"type":"expense","amount":5000,"date":"2027-01-02","note":"Legacy tx"}`))
	reqLegacyTx.Header.Set("X-Bridge-Token", legacyTok)
	wLegacyTx := httptest.NewRecorder()
	mux.ServeHTTP(wLegacyTx, reqLegacyTx)
	if wLegacyTx.Code != http.StatusCreated {
		t.Fatalf("legacy tx failed: %d %s", wLegacyTx.Code, wLegacyTx.Body.String())
	}
	var legacyResp struct {
		ID     string `json:"id"`
		UserID string `json:"user_id"`
	}
	_ = json.Unmarshal(wLegacyTx.Body.Bytes(), &legacyResp)
	if legacyResp.UserID != "bridge:bt_legacy" {
		t.Fatalf("expected legacy fallback user_id bridge:bt_legacy, got %q", legacyResp.UserID)
	}

	// 2. Create parent admin user (suami) and child user (anak)
	initParent, _ := json.Marshal(map[string]string{
		"username":     "ayah_budi",
		"password":     "password123",
		"account_mode": "family",
		"role":         "suami",
	})
	wP := httptest.NewRecorder()
	mux.ServeHTTP(wP, httptest.NewRequest(http.MethodPost, "/api/v1/auth/init", bytes.NewReader(initParent)))
	if wP.Code != http.StatusCreated {
		t.Fatalf("init parent failed: %d %s", wP.Code, wP.Body.String())
	}
	var parentAuth struct {
		Token  string `json:"token"`
		UserID string `json:"user_id"`
	}
	_ = json.Unmarshal(wP.Body.Bytes(), &parentAuth)

	// Add distinct anak user directly (initAdmin uses Unix seconds for ID)
	_, err = database.GetConn().Exec(
		`INSERT INTO users (id, username, password_hash, account_mode, role) VALUES ('usr_anak_1', 'adik_rani', 'unused', 'family', 'anak')`,
	)
	if err != nil {
		t.Fatalf("insert anak user failed: %v", err)
	}
	anakSession := "sess_anak_test_token"
	_, err = database.GetConn().Exec(
		`INSERT INTO sessions (token, user_id, username, account_mode, role, expires_at) VALUES (?, 'usr_anak_1', 'adik_rani', 'family', 'anak', datetime('now', '+1 day'))`,
		anakSession,
	)
	if err != nil {
		t.Fatalf("insert anak session failed: %v", err)
	}

	// 3. Invalid default_account_id -> 400 VALIDATION_ERROR
	badAccReq := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", strings.NewReader(`{"label":"Bad Acc","scopes":["read"],"default_account_id":"acc_missing"}`))
	badAccReq.Header.Set("X-Auth-Token", parentAuth.Token)
	wBadAcc := httptest.NewRecorder()
	mux.ServeHTTP(wBadAcc, badAccReq)
	if wBadAcc.Code != http.StatusBadRequest || !strings.Contains(wBadAcc.Body.String(), "VALIDATION_ERROR") {
		t.Fatalf("expected 400 for missing default_account_id, got %d %s", wBadAcc.Code, wBadAcc.Body.String())
	}

	// 4. Anak cannot create token for another user -> 403 INSUFFICIENT_SCOPE
	anakOverrideBody, _ := json.Marshal(map[string]interface{}{
		"label":         "Spoof",
		"scopes":        []string{"read"},
		"owner_user_id": parentAuth.UserID,
	})
	reqSpoof := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", bytes.NewReader(anakOverrideBody))
	reqSpoof.Header.Set("X-Auth-Token", anakSession)
	wSpoof := httptest.NewRecorder()
	mux.ServeHTTP(wSpoof, reqSpoof)
	if wSpoof.Code != http.StatusForbidden || !strings.Contains(wSpoof.Body.String(), "INSUFFICIENT_SCOPE") {
		t.Fatalf("expected 403 for anak owner override, got %d %s", wSpoof.Code, wSpoof.Body.String())
	}

	// 5. Parent creates own token (auto-bound owner) with default_account_id = acc_bank
	pTokBody, _ := json.Marshal(map[string]interface{}{
		"label":              "Hall Ayah",
		"scopes":             []string{"read", "write"},
		"default_account_id": "acc_bank",
	})
	reqPTok := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", bytes.NewReader(pTokBody))
	reqPTok.Header.Set("X-Auth-Token", parentAuth.Token)
	wPTok := httptest.NewRecorder()
	mux.ServeHTTP(wPTok, reqPTok)
	if wPTok.Code != http.StatusCreated {
		t.Fatalf("parent create token failed: %d %s", wPTok.Code, wPTok.Body.String())
	}
	var parentTok BridgeTokenCreated
	_ = json.Unmarshal(wPTok.Body.Bytes(), &parentTok)
	if parentTok.OwnerUserID != parentAuth.UserID || parentTok.OwnerUsername != "ayah_budi" || parentTok.OwnerRole != "suami" || parentTok.DefaultAccountID != "acc_bank" {
		t.Fatalf("unexpected parent token metadata: %+v", parentTok)
	}

	// 6. Admin creates token on behalf of anak user with default_account_id = acc_ewallet
	aTokBody, _ := json.Marshal(map[string]interface{}{
		"label":              "Hall Rani",
		"scopes":             []string{"read", "write"},
		"owner_user_id":      "usr_anak_1",
		"default_account_id": "acc_ewallet",
	})
	reqATok := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", bytes.NewReader(aTokBody))
	reqATok.Header.Set("X-Auth-Token", parentAuth.Token)
	wATok := httptest.NewRecorder()
	mux.ServeHTTP(wATok, reqATok)
	if wATok.Code != http.StatusCreated {
		t.Fatalf("admin create anak token failed: %d %s", wATok.Code, wATok.Body.String())
	}
	var anakTok BridgeTokenCreated
	_ = json.Unmarshal(wATok.Body.Bytes(), &anakTok)
	if anakTok.OwnerUserID != "usr_anak_1" || anakTok.OwnerUsername != "adik_rani" || anakTok.OwnerRole != "anak" || anakTok.DefaultAccountID != "acc_ewallet" {
		t.Fatalf("unexpected anak token metadata: %+v", anakTok)
	}

	// 7. GET /health returns owner metadata and default_account_id
	reqHealth := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqHealth.Header.Set("X-Bridge-Token", parentTok.Token)
	wHealth := httptest.NewRecorder()
	mux.ServeHTTP(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK {
		t.Fatalf("health failed: %d %s", wHealth.Code, wHealth.Body.String())
	}
	var hResp map[string]interface{}
	_ = json.Unmarshal(wHealth.Body.Bytes(), &hResp)
	if hResp["owner_user_id"] != parentAuth.UserID || hResp["owner_username"] != "ayah_budi" || hResp["owner_role"] != "suami" || hResp["default_account_id"] != "acc_bank" {
		t.Fatalf("unexpected /health owner fields: %+v", hResp)
	}

	// 8. POST /transactions without account_id uses owner_user_id and default_account_id
	reqPTx := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(`{"type":"expense","amount":50000,"date":"2027-01-02","note":"Belanja Ayah"}`))
	reqPTx.Header.Set("X-Bridge-Token", parentTok.Token)
	wPTx := httptest.NewRecorder()
	mux.ServeHTTP(wPTx, reqPTx)
	if wPTx.Code != http.StatusCreated {
		t.Fatalf("parent tx failed: %d %s", wPTx.Code, wPTx.Body.String())
	}
	var pTxResp struct {
		ID        string `json:"id"`
		UserID    string `json:"user_id"`
		AccountID string `json:"account_id"`
	}
	_ = json.Unmarshal(wPTx.Body.Bytes(), &pTxResp)
	if pTxResp.UserID != parentAuth.UserID || pTxResp.AccountID != "acc_bank" {
		t.Fatalf("expected parent owner_user_id & acc_bank, got %+v", pTxResp)
	}
	var dbUserID string
	_ = database.GetConn().QueryRow(`SELECT user_id FROM transactions WHERE id = ?`, pTxResp.ID).Scan(&dbUserID)
	if dbUserID != parentAuth.UserID {
		t.Fatalf("DB user_id mismatch: got %q want %q", dbUserID, parentAuth.UserID)
	}

	// Anak tx omits account_id -> uses acc_ewallet and usr_anak_1
	reqATx := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(`{"type":"expense","amount":12000,"date":"2027-01-02","note":"Jajan Rani"}`))
	reqATx.Header.Set("X-Bridge-Token", anakTok.Token)
	wATx := httptest.NewRecorder()
	mux.ServeHTTP(wATx, reqATx)
	if wATx.Code != http.StatusCreated {
		t.Fatalf("anak tx failed: %d %s", wATx.Code, wATx.Body.String())
	}

	// Explicit account_id overrides default_account_id
	reqOverrideTx := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", strings.NewReader(`{"account_id":"acc_dompet","type":"expense","amount":8000,"date":"2027-01-02","note":"Parkir"}`))
	reqOverrideTx.Header.Set("X-Bridge-Token", parentTok.Token)
	wOverrideTx := httptest.NewRecorder()
	mux.ServeHTTP(wOverrideTx, reqOverrideTx)
	if wOverrideTx.Code != http.StatusCreated || !strings.Contains(wOverrideTx.Body.String(), `"account_id":"acc_dompet"`) {
		t.Fatalf("explicit account_id override failed: %d %s", wOverrideTx.Code, wOverrideTx.Body.String())
	}

	// 9. GET /summary privacy: anak sees only own transaction (12000), parent sees all (75000)
	reqAnakSum := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/summary?month=2027-01", nil)
	reqAnakSum.Header.Set("X-Bridge-Token", anakTok.Token)
	wAnakSum := httptest.NewRecorder()
	mux.ServeHTTP(wAnakSum, reqAnakSum)
	if wAnakSum.Code != http.StatusOK {
		t.Fatalf("anak summary failed: %d %s", wAnakSum.Code, wAnakSum.Body.String())
	}
	if !strings.Contains(wAnakSum.Body.String(), "Jajan Rani") || strings.Contains(wAnakSum.Body.String(), "Belanja Ayah") {
		t.Fatalf("anak summary leaked other user transactions: %s", wAnakSum.Body.String())
	}

	reqParentSum := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/summary?month=2027-01", nil)
	reqParentSum.Header.Set("X-Bridge-Token", parentTok.Token)
	wParentSum := httptest.NewRecorder()
	mux.ServeHTTP(wParentSum, reqParentSum)
	if !strings.Contains(wParentSum.Body.String(), "Belanja Ayah") || !strings.Contains(wParentSum.Body.String(), "Jajan Rani") {
		t.Fatalf("parent summary missing household transactions: %s", wParentSum.Body.String())
	}

	// 10. GET /tokens scoping & no secret leak
	reqAnakList := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/tokens", nil)
	reqAnakList.Header.Set("X-Auth-Token", anakSession)
	wAnakList := httptest.NewRecorder()
	mux.ServeHTTP(wAnakList, reqAnakList)
	rawAnakList := wAnakList.Body.String()
	if !strings.Contains(rawAnakList, "Hall Rani") || strings.Contains(rawAnakList, "Hall Ayah") || strings.Contains(rawAnakList, "bhb_") || strings.Contains(rawAnakList, "token_hash") {
		t.Fatalf("unexpected anak GET /tokens response: %s", rawAnakList)
	}
	// Anak cannot revoke parent's token
	reqAnakDel := httptest.NewRequest(http.MethodDelete, "/api/bridge/v1/tokens/"+parentTok.ID, nil)
	reqAnakDel.Header.Set("X-Auth-Token", anakSession)
	wAnakDel := httptest.NewRecorder()
	mux.ServeHTTP(wAnakDel, reqAnakDel)
	if wAnakDel.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when anak tries revoking parent token, got %d", wAnakDel.Code)
	}
}

func TestMasterBridgeAndAppAdminLifecycle(t *testing.T) {
	h, mux, adminToken, cleanup := setupBridgeTestServer(t)
	defer cleanup()

	// Create second personal user (anak)
	hashB, err := HashPasswordArgon2("passB123")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	if _, err := h.db.GetConn().Exec(`INSERT INTO users (id, username, password_hash, account_mode, role) VALUES ('usr_b', 'anak_test', ?, 'family', 'anak')`, hashB); err != nil {
		t.Fatalf("insert second user failed: %v", err)
	}
	anakSession := "sess_anak_v443"
	if _, err := h.db.GetConn().Exec(`INSERT INTO sessions (token, user_id, username, account_mode, role, expires_at) VALUES (?, 'usr_b', 'anak_test', 'family', 'anak', datetime('now', '+1 day'))`, anakSession); err != nil {
		t.Fatalf("insert second session failed: %v", err)
	}

	// Setup standalone App Admin + max_app_admins = 1
	if err := SetMaxAppAdmins(h.db, 1); err != nil {
		t.Fatalf("SetMaxAppAdmins failed: %v", err)
	}
	if _, err := UpsertAppAdmin(h.db, "adm_dm", "admSecret99", "Admin Utama"); err != nil {
		t.Fatalf("UpsertAppAdmin failed: %v", err)
	}

	// Create Master Bridge Token via CLI helper
	masterTok, err := CreateBridgeMasterToken(h.db, "Bumiayu Hall")
	if err != nil {
		t.Fatalf("CreateBridgeMasterToken failed: %v", err)
	}

	// 1. HTTP POST /api/bridge/v1/tokens requesting "admin" must be rejected 403
	badBody, _ := json.Marshal(map[string]interface{}{"label": "Bad", "scopes": []string{"read", "write", "admin"}})
	reqBad := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/tokens", bytes.NewReader(badBody))
	reqBad.Header.Set("X-Auth-Token", adminToken)
	wBad := httptest.NewRecorder()
	mux.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when requesting admin scope over HTTP, got %d %s", wBad.Code, wBad.Body.String())
	}

	// 2. Regular user (not badged App Admin) cannot revoke Master token (403)
	reqRevDeny := httptest.NewRequest(http.MethodDelete, "/api/bridge/v1/tokens/"+masterTok.ID, nil)
	reqRevDeny.Header.Set("X-Auth-Token", adminToken)
	wRevDeny := httptest.NewRecorder()
	mux.ServeHTTP(wRevDeny, reqRevDeny)
	if wRevDeny.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when non-app-admin tries revoking Master token, got %d %s", wRevDeny.Code, wRevDeny.Body.String())
	}

	// 3. Standalone App Admin login works
	admLoginBody, _ := json.Marshal(map[string]string{"username": "adm_dm", "password": "admSecret99"})
	wAdmLogin := httptest.NewRecorder()
	mux.ServeHTTP(wAdmLogin, httptest.NewRequest(http.MethodPost, "/api/v1/app-admin/login", bytes.NewReader(admLoginBody)))
	if wAdmLogin.Code != http.StatusOK {
		t.Fatalf("app-admin login failed: %d %s", wAdmLogin.Code, wAdmLogin.Body.String())
	}
	var admLoginResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(wAdmLogin.Body.Bytes(), &admLoginResp)
	if admLoginResp.Token == "" {
		t.Fatalf("expected standalone admin token")
	}

	// Link personal admin_test -> gets badge (1/1 slot used)
	reqLinkA := httptest.NewRequest(http.MethodPost, "/api/v1/app-admin/link", bytes.NewReader(admLoginBody))
	reqLinkA.Header.Set("X-Auth-Token", adminToken)
	wLinkA := httptest.NewRecorder()
	mux.ServeHTTP(wLinkA, reqLinkA)
	if wLinkA.Code != http.StatusOK {
		t.Fatalf("link badge A failed: %d %s", wLinkA.Code, wLinkA.Body.String())
	}

	// Second user blocked due to max_app_admins = 1 -> 409 SLOT_FULL
	reqLinkB := httptest.NewRequest(http.MethodPost, "/api/v1/app-admin/link", bytes.NewReader(admLoginBody))
	reqLinkB.Header.Set("X-Auth-Token", anakSession)
	wLinkB := httptest.NewRecorder()
	mux.ServeHTTP(wLinkB, reqLinkB)
	if wLinkB.Code != http.StatusConflict {
		t.Fatalf("expected 409 SLOT_FULL, got %d %s", wLinkB.Code, wLinkB.Body.String())
	}

	// 4. Master health, /users, /users/verify
	reqHealth := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/health", nil)
	reqHealth.Header.Set("X-Bridge-Token", masterTok.Token)
	wHealth := httptest.NewRecorder()
	mux.ServeHTTP(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK || !strings.Contains(wHealth.Body.String(), `"is_master":true`) {
		t.Fatalf("unexpected master health: %d %s", wHealth.Code, wHealth.Body.String())
	}

	reqUsers := httptest.NewRequest(http.MethodGet, "/api/bridge/v1/users", nil)
	reqUsers.Header.Set("X-Bridge-Token", masterTok.Token)
	wUsers := httptest.NewRecorder()
	mux.ServeHTTP(wUsers, reqUsers)
	if wUsers.Code != http.StatusOK || strings.Contains(wUsers.Body.String(), "password_hash") || !strings.Contains(wUsers.Body.String(), "anak_test") {
		t.Fatalf("unexpected master /users response: %d %s", wUsers.Code, wUsers.Body.String())
	}

	verifyOK, _ := json.Marshal(map[string]string{"username": "anak_test", "password": "passB123"})
	reqVOK := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/users/verify", bytes.NewReader(verifyOK))
	reqVOK.Header.Set("X-Bridge-Token", masterTok.Token)
	wVOK := httptest.NewRecorder()
	mux.ServeHTTP(wVOK, reqVOK)
	if wVOK.Code != http.StatusOK || !strings.Contains(wVOK.Body.String(), `"id":"usr_b"`) {
		t.Fatalf("expected 200 on verify OK, got %d %s", wVOK.Code, wVOK.Body.String())
	}

	verifyBad, _ := json.Marshal(map[string]string{"username": "anak_test", "password": "wrong"})
	reqVBad := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/users/verify", bytes.NewReader(verifyBad))
	reqVBad.Header.Set("X-Bridge-Token", masterTok.Token)
	wVBad := httptest.NewRecorder()
	mux.ServeHTTP(wVBad, reqVBad)
	if wVBad.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", wVBad.Code)
	}

	// 5. Master requires X-Bridge-Account-Id (400 missing, 404 unknown)
	txBody, _ := json.Marshal(map[string]interface{}{"type": "expense", "amount": 15000, "date": "2027-01-02", "note": "Jajan B"})
	reqMiss := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", bytes.NewReader(txBody))
	reqMiss.Header.Set("X-Bridge-Token", masterTok.Token)
	wMiss := httptest.NewRecorder()
	mux.ServeHTTP(wMiss, reqMiss)
	if wMiss.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when X-Bridge-Account-Id missing, got %d", wMiss.Code)
	}

	req404 := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", bytes.NewReader(txBody))
	req404.Header.Set("X-Bridge-Token", masterTok.Token)
	req404.Header.Set("X-Bridge-Account-Id", "missing_user")
	w404 := httptest.NewRecorder()
	mux.ServeHTTP(w404, req404)
	if w404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown account id, got %d", w404.Code)
	}

	// 6. Master writes under usr_b with per-user idempotency key
	reqWrite := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", bytes.NewReader(txBody))
	reqWrite.Header.Set("X-Bridge-Token", masterTok.Token)
	reqWrite.Header.Set("X-Bridge-Account-Id", "usr_b")
	reqWrite.Header.Set("Idempotency-Key", "shared-key-1")
	wWrite := httptest.NewRecorder()
	mux.ServeHTTP(wWrite, reqWrite)
	if wWrite.Code != http.StatusCreated || !strings.Contains(wWrite.Body.String(), `"user_id":"usr_b"`) {
		t.Fatalf("expected 201 under usr_b, got %d %s", wWrite.Code, wWrite.Body.String())
	}

	// Replay returns 200 with idempotent_replay=true
	reqReplay := httptest.NewRequest(http.MethodPost, "/api/bridge/v1/transactions", bytes.NewReader(txBody))
	reqReplay.Header.Set("X-Bridge-Token", masterTok.Token)
	reqReplay.Header.Set("X-Bridge-Account-Id", "usr_b")
	reqReplay.Header.Set("Idempotency-Key", "shared-key-1")
	wReplay := httptest.NewRecorder()
	mux.ServeHTTP(wReplay, reqReplay)
	if wReplay.Code != http.StatusOK || !strings.Contains(wReplay.Body.String(), `"idempotent_replay":true`) {
		t.Fatalf("expected 200 replay, got %d %s", wReplay.Code, wReplay.Body.String())
	}

	// 7. Standalone App Admin can revoke Master token -> 200
	reqRevOK := httptest.NewRequest(http.MethodDelete, "/api/bridge/v1/tokens/"+masterTok.ID, nil)
	reqRevOK.Header.Set("X-Auth-Token", admLoginResp.Token)
	wRevOK := httptest.NewRecorder()
	mux.ServeHTTP(wRevOK, reqRevOK)
	if wRevOK.Code != http.StatusOK {
		t.Fatalf("expected 200 when App Admin revokes Master token, got %d %s", wRevOK.Code, wRevOK.Body.String())
	}
}

