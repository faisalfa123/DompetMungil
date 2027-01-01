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
