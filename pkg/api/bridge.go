package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/faisalfa123/DompetMungil/pkg/db"
)

const (
	bridgeTokenPrefix         = "bhb_"
	bridgeIdempotencyKeepDays = 31
)

var (
	bridgeMonthPattern = regexp.MustCompile(`^\d{4}-\d{2}$`)
	bridgeDatePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

type BridgeTokenOptions struct {
	OwnerUserID      string
	OwnerUsername    string
	OwnerRole        string
	DefaultAccountID string
}

type BridgeTokenCreated struct {
	OK               bool     `json:"ok"`
	ID               string   `json:"id"`
	Token            string   `json:"token"`
	Label            string   `json:"label"`
	Scopes           []string `json:"scopes"`
	OwnerUserID      string   `json:"owner_user_id"`
	OwnerUsername    string   `json:"owner_username"`
	OwnerRole        string   `json:"owner_role"`
	DefaultAccountID string   `json:"default_account_id"`
	CreatedAt        int64    `json:"created_at"`
}

type BridgeTokenView struct {
	ID               string   `json:"id"`
	Label            string   `json:"label"`
	Scopes           []string `json:"scopes"`
	OwnerUserID      string   `json:"owner_user_id"`
	OwnerUsername    string   `json:"owner_username"`
	OwnerRole        string   `json:"owner_role"`
	DefaultAccountID string   `json:"default_account_id"`
	IsMaster         bool     `json:"is_master"`
	CreatedAt        int64    `json:"created_at"`
	LastUsedAt       *int64   `json:"last_used_at"`
	RevokedAt        *int64   `json:"revoked_at"`
	Active           bool     `json:"active"`
}

type bridgeTokenPrincipal struct {
	ID               string
	Label            string
	Scopes           []string
	OwnerUserID      string
	OwnerUsername    string
	OwnerRole        string
	DefaultAccountID string
}

func isBridgeAdminRole(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin", "suami", "istri", "personal":
		return true
	default:
		return false
	}
}

// ResolveBridgeOwnerByRef resolves a user by exact ID or username for token ownership binding.
func ResolveBridgeOwnerByRef(database *db.Database, ref string) (string, string, string, error) {
	clean := strings.TrimSpace(ref)
	if clean == "" {
		return "", "", "", errors.New("referensi pemilik token tidak boleh kosong")
	}
	var id, username, role string
	err := database.GetConn().QueryRow(
		`SELECT id, username, role FROM users WHERE id = ? OR username = ? LIMIT 1`,
		clean, clean,
	).Scan(&id, &username, &role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", fmt.Errorf("pengguna pemilik '%s' tidak ditemukan", clean)
	}
	if err != nil {
		return "", "", "", errors.New("gagal memeriksa pengguna pemilik token")
	}
	return id, username, role, nil
}

func (p bridgeTokenPrincipal) hasScope(scope string) bool {
	for _, s := range p.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

func respondBridgeError(w http.ResponseWriter, status int, errorCode, message string) {
	respondJSON(w, status, map[string]interface{}{
		"ok":         false,
		"error_code": errorCode,
		"message":    message,
	})
}

func hashBridgeToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

var errBridgeAdminScopeForbidden = errors.New("Master Bridge Token (scope 'admin') hanya boleh dibuat melalui terminal server (-bridge-master-create).")

func normalizeBridgeScopes(scopes []string) ([]string, error) {
	if scopes == nil {
		return []string{"read", "write"}, nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(scopes))
	for _, raw := range scopes {
		s := strings.ToLower(strings.TrimSpace(raw))
		if s == "" {
			continue
		}
		if s == "admin" {
			return nil, errBridgeAdminScopeForbidden
		}
		if s != "read" && s != "write" {
			return nil, fmt.Errorf("scope '%s' tidak didukung; gunakan 'read' atau 'write'", s)
		}
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("minimal satu scope ('read' atau 'write') wajib dipilih")
	}
	return out, nil
}

func randomHexID(prefix string, byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(buf), nil
}

// CreateBridgeMasterToken creates a Master Bridge Token (read, write, admin) exclusively from server CLI.
func CreateBridgeMasterToken(database *db.Database, label string) (BridgeTokenCreated, error) {
	cleanLabel := strings.TrimSpace(label)
	if cleanLabel == "" || len([]rune(cleanLabel)) > 80 {
		return BridgeTokenCreated{}, errors.New("label Master Token wajib diisi (1 sampai 80 karakter)")
	}
	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return BridgeTokenCreated{}, errors.New("gagal membuat entropi token acak")
	}
	rawToken := bridgeTokenPrefix + base64.RawURLEncoding.EncodeToString(rawBytes)
	tokenHash := hashBridgeToken(rawToken)
	id, err := randomHexID("bt_master_", 8)
	if err != nil {
		return BridgeTokenCreated{}, errors.New("gagal membuat ID Master Token")
	}
	scopes := []string{"read", "write", "admin"}
	scopesJSON, _ := json.Marshal(scopes)
	now := time.Now().Unix()

	_, err = database.GetConn().Exec(
		`INSERT INTO bridge_tokens (id, label, token_hash, scopes, owner_user_id, owner_username, owner_role, default_account_id, created_at)
		 VALUES (?, ?, ?, ?, '', 'Master Bridge (Admin)', 'admin', '', ?)`,
		id, cleanLabel, tokenHash, string(scopesJSON), now,
	)
	if err != nil {
		return BridgeTokenCreated{}, errors.New("gagal menyimpan Master Bridge Token ke database")
	}

	return BridgeTokenCreated{
		OK:            true,
		ID:            id,
		Token:         rawToken,
		Label:         cleanLabel,
		Scopes:        scopes,
		OwnerUsername: "Master Bridge (Admin)",
		OwnerRole:     "admin",
		CreatedAt:     now,
	}, nil
}

// CreateBridgeToken creates a scoped integration token without explicit owner binding
// (kept backward-compatible for callers that do not pass ownership options).
func CreateBridgeToken(database *db.Database, label string, scopes []string) (BridgeTokenCreated, error) {
	return CreateBridgeTokenWithOptions(database, label, scopes, BridgeTokenOptions{})
}

// CreateBridgeTokenWithOptions creates a scoped integration token bound to an optional
// owner user and default account, persisting only its SHA-256 hash.
func CreateBridgeTokenWithOptions(database *db.Database, label string, scopes []string, opts BridgeTokenOptions) (BridgeTokenCreated, error) {
	cleanLabel := strings.TrimSpace(label)
	if cleanLabel == "" || len([]rune(cleanLabel)) > 80 {
		return BridgeTokenCreated{}, errors.New("label token wajib diisi (1 sampai 80 karakter)")
	}
	normScopes, err := normalizeBridgeScopes(scopes)
	if err != nil {
		return BridgeTokenCreated{}, err
	}

	ownerID := strings.TrimSpace(opts.OwnerUserID)
	ownerUser := strings.TrimSpace(opts.OwnerUsername)
	ownerRole := strings.TrimSpace(opts.OwnerRole)
	defaultAccID := strings.TrimSpace(opts.DefaultAccountID)

	if defaultAccID != "" {
		var foundID string
		err := database.GetConn().QueryRow(`SELECT id FROM accounts WHERE id = ?`, defaultAccID).Scan(&foundID)
		if errors.Is(err, sql.ErrNoRows) {
			return BridgeTokenCreated{}, fmt.Errorf("dompet default '%s' tidak ditemukan", defaultAccID)
		}
		if err != nil {
			return BridgeTokenCreated{}, errors.New("gagal memvalidasi dompet default")
		}
		defaultAccID = foundID
	}

	rawBytes := make([]byte, 32)
	if _, err := rand.Read(rawBytes); err != nil {
		return BridgeTokenCreated{}, errors.New("gagal membuat entropi token acak")
	}
	rawToken := bridgeTokenPrefix + base64.RawURLEncoding.EncodeToString(rawBytes)
	tokenHash := hashBridgeToken(rawToken)

	id, err := randomHexID("bt_", 8)
	if err != nil {
		return BridgeTokenCreated{}, errors.New("gagal membuat ID token")
	}
	scopesJSON, err := json.Marshal(normScopes)
	if err != nil {
		return BridgeTokenCreated{}, errors.New("gagal memproses scope token")
	}
	now := time.Now().Unix()

	_, err = database.GetConn().Exec(
		`INSERT INTO bridge_tokens (id, label, token_hash, scopes, owner_user_id, owner_username, owner_role, default_account_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, cleanLabel, tokenHash, string(scopesJSON), ownerID, ownerUser, ownerRole, defaultAccID, now,
	)
	if err != nil {
		return BridgeTokenCreated{}, errors.New("gagal menyimpan token bridge ke database")
	}

	return BridgeTokenCreated{
		OK:               true,
		ID:               id,
		Token:            rawToken,
		Label:            cleanLabel,
		Scopes:           normScopes,
		OwnerUserID:      ownerID,
		OwnerUsername:    ownerUser,
		OwnerRole:        ownerRole,
		DefaultAccountID: defaultAccID,
		CreatedAt:        now,
	}, nil
}

// ListBridgeTokens returns all bridge token metadata without exposing token hashes or plaintext secrets.
func ListBridgeTokens(database *db.Database) ([]BridgeTokenView, error) {
	return ListBridgeTokensForUser(database, "", "admin")
}

// ListBridgeTokensForUser lists all tokens for admin roles or only tokens owned by userID for non-admin roles.
func ListBridgeTokensForUser(database *db.Database, userID, role string) ([]BridgeTokenView, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if isBridgeAdminRole(role) {
		rows, err = database.GetConn().Query(`
			SELECT id, label, scopes, COALESCE(owner_user_id, ''), COALESCE(owner_username, ''), COALESCE(owner_role, ''), COALESCE(default_account_id, ''), created_at, last_used_at, revoked_at
			FROM bridge_tokens
			ORDER BY created_at DESC, id DESC
		`)
	} else {
		rows, err = database.GetConn().Query(`
			SELECT id, label, scopes, COALESCE(owner_user_id, ''), COALESCE(owner_username, ''), COALESCE(owner_role, ''), COALESCE(default_account_id, ''), created_at, last_used_at, revoked_at
			FROM bridge_tokens
			WHERE owner_user_id = ?
			ORDER BY created_at DESC, id DESC
		`, strings.TrimSpace(userID))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]BridgeTokenView, 0)
	for rows.Next() {
		var (
			id, label, scopesRaw                        string
			ownerID, ownerUser, ownerRole, defaultAccID string
			createdAt                                   int64
			lastUsedAt, revoked                         sql.NullInt64
		)
		if err := rows.Scan(&id, &label, &scopesRaw, &ownerID, &ownerUser, &ownerRole, &defaultAccID, &createdAt, &lastUsedAt, &revoked); err != nil {
			continue
		}
		var scopes []string
		if err := json.Unmarshal([]byte(scopesRaw), &scopes); err != nil || scopes == nil {
			scopes = []string{}
		}
		isMaster := false
		for _, sc := range scopes {
			if sc == "admin" {
				isMaster = true
				break
			}
		}
		item := BridgeTokenView{
			ID:               id,
			Label:            label,
			Scopes:           scopes,
			OwnerUserID:      ownerID,
			OwnerUsername:    ownerUser,
			OwnerRole:        ownerRole,
			DefaultAccountID: defaultAccID,
			IsMaster:         isMaster,
			CreatedAt:        createdAt,
			Active:           !revoked.Valid,
		}
		if lastUsedAt.Valid {
			v := lastUsedAt.Int64
			item.LastUsedAt = &v
		}
		if revoked.Valid {
			v := revoked.Int64
			item.RevokedAt = &v
		}
		list = append(list, item)
	}
	return list, nil
}

// RevokeBridgeToken marks a token as revoked. Returns (revokedAt, found, err).
func RevokeBridgeToken(database *db.Database, id string) (int64, bool, error) {
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return 0, false, nil
	}
	conn := database.GetConn()
	var existingRevoked sql.NullInt64
	err := conn.QueryRow(`SELECT revoked_at FROM bridge_tokens WHERE id = ?`, cleanID).Scan(&existingRevoked)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if existingRevoked.Valid {
		return existingRevoked.Int64, true, nil
	}
	now := time.Now().Unix()
	if _, err := conn.Exec(`UPDATE bridge_tokens SET revoked_at = ? WHERE id = ?`, now, cleanID); err != nil {
		return 0, false, err
	}
	return now, true, nil
}

func isAllowedBridgeOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	for _, entry := range strings.Split(os.Getenv("BRIDGE_ALLOWED_ORIGINS"), ",") {
		allowed := strings.TrimSpace(entry)
		if allowed != "" && allowed == origin {
			return true
		}
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			if ip4[0] == 192 && ip4[1] == 168 {
				return true
			}
			if ip4[0] == 100 {
				return true
			}
		}
	}
	return false
}

func (h *APIHandler) bridgeCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin != "" {
			if !isAllowedBridgeOrigin(origin) {
				respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Origin tidak diizinkan mengakses Bridge API.")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Bridge-Token, X-Bridge-Account-Id, X-Auth-Token, Idempotency-Key")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func (h *APIHandler) bridgeAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Auth-Token")
		if token == "" {
			respondBridgeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi login diperlukan untuk mengelola token bridge.")
			return
		}

		// Allow standalone App Admin session tokens to view/revoke Master Bridge tokens
		if admSess, ok := h.verifyAppAdminSession(token); ok {
			r.Header.Set("X-Authenticated-ID", admSess.AdminID)
			r.Header.Set("X-Authenticated-User", admSess.Username)
			r.Header.Set("X-Authenticated-Role", "app_admin")
			r.Header.Set("X-Authenticated-Mode", "app_admin")
			r.Header.Set("X-Authenticated-App-Admin", "1")
			next(w, r)
			return
		}

		userInfo, ok := h.verifyPersonalSession(token)
		if !ok {
			respondBridgeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Sesi login tidak sah atau telah kedaluwarsa.")
			return
		}

		r.Header.Set("X-Authenticated-ID", userInfo.ID)
		r.Header.Set("X-Authenticated-User", userInfo.Username)
		r.Header.Set("X-Authenticated-Role", userInfo.Role)
		r.Header.Set("X-Authenticated-Mode", userInfo.AccountMode)
		if IsUserAppAdmin(h.db, userInfo.ID) {
			r.Header.Set("X-Authenticated-App-Admin", "1")
		}
		next(w, r)
	}
}

func (h *APIHandler) authenticateBridgeToken(r *http.Request) (bridgeTokenPrincipal, bool) {
	rawToken := strings.TrimSpace(r.Header.Get("X-Bridge-Token"))
	if rawToken == "" || !strings.HasPrefix(rawToken, bridgeTokenPrefix) || len(rawToken) < 20 {
		return bridgeTokenPrincipal{}, false
	}

	candHash := []byte(hashBridgeToken(rawToken))
	rows, err := h.db.GetConn().Query(`
		SELECT id, label, token_hash, scopes,
		       COALESCE(owner_user_id, ''), COALESCE(owner_username, ''), COALESCE(owner_role, ''), COALESCE(default_account_id, '')
		FROM bridge_tokens
		WHERE revoked_at IS NULL
	`)
	if err != nil {
		return bridgeTokenPrincipal{}, false
	}
	defer rows.Close()

	var (
		matched           bool
		matchedID         string
		matchedLabel      string
		matchedScope      string
		matchedOwnerID    string
		matchedOwnerUser  string
		matchedOwnerRole  string
		matchedDefaultAcc string
	)
	for rows.Next() {
		var id, label, storedHash, scopesRaw, ownerID, ownerUser, ownerRole, defaultAcc string
		if err := rows.Scan(&id, &label, &storedHash, &scopesRaw, &ownerID, &ownerUser, &ownerRole, &defaultAcc); err != nil {
			continue
		}
		if subtle.ConstantTimeCompare(candHash, []byte(storedHash)) == 1 {
			matched = true
			matchedID = id
			matchedLabel = label
			matchedScope = scopesRaw
			matchedOwnerID = ownerID
			matchedOwnerUser = ownerUser
			matchedOwnerRole = ownerRole
			matchedDefaultAcc = defaultAcc
		}
	}
	if !matched {
		return bridgeTokenPrincipal{}, false
	}

	var scopes []string
	if err := json.Unmarshal([]byte(matchedScope), &scopes); err != nil || scopes == nil {
		scopes = []string{}
	}
	_, _ = h.db.GetConn().Exec(`UPDATE bridge_tokens SET last_used_at = ? WHERE id = ?`, time.Now().Unix(), matchedID)

	return bridgeTokenPrincipal{
		ID:               matchedID,
		Label:            matchedLabel,
		Scopes:           scopes,
		OwnerUserID:      matchedOwnerID,
		OwnerUsername:    matchedOwnerUser,
		OwnerRole:        matchedOwnerRole,
		DefaultAccountID: matchedDefaultAcc,
	}, true
}

func (h *APIHandler) bridgeScopeAuth(requiredScopes []string, next func(http.ResponseWriter, *http.Request, bridgeTokenPrincipal)) http.HandlerFunc {
	return h.bridgeCORS(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := h.authenticateBridgeToken(r)
		if !ok {
			respondBridgeError(w, http.StatusUnauthorized, "INVALID_TOKEN", "Token bridge tidak valid, tidak ditemukan, atau sudah dicabut.")
			return
		}
		allowed := false
		for _, sc := range requiredScopes {
			if principal.hasScope(sc) {
				allowed = true
				break
			}
		}
		if !allowed {
			respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Scope token bridge tidak mencukupi untuk aksi ini.")
			return
		}
		next(w, r, principal)
	})
}

func (h *APIHandler) registerBridgeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/bridge/v1/tokens", h.bridgeCORS(h.bridgeAdminAuth(h.handleBridgeTokens)))
	mux.HandleFunc("/api/bridge/v1/tokens/", h.bridgeCORS(h.bridgeAdminAuth(h.handleBridgeTokenByID)))
	mux.HandleFunc("/api/bridge/v1/health", h.bridgeScopeAuth([]string{"read", "write", "admin"}, h.handleBridgeHealth))
	mux.HandleFunc("/api/bridge/v1/users", h.bridgeScopeAuth([]string{"admin"}, h.handleBridgeUsers))
	mux.HandleFunc("/api/bridge/v1/users/verify", h.bridgeScopeAuth([]string{"admin"}, h.handleBridgeVerifyUser))
	mux.HandleFunc("/api/bridge/v1/accounts", h.bridgeScopeAuth([]string{"read"}, h.handleBridgeAccounts))
	mux.HandleFunc("/api/bridge/v1/categories", h.bridgeScopeAuth([]string{"read"}, h.handleBridgeCategories))
	mux.HandleFunc("/api/bridge/v1/summary", h.bridgeScopeAuth([]string{"read"}, h.handleBridgeSummary))
	mux.HandleFunc("/api/bridge/v1/transactions", h.bridgeScopeAuth([]string{"write"}, h.handleBridgeTransactions))
	mux.HandleFunc("/api/bridge/v1/", h.bridgeCORS(func(w http.ResponseWriter, r *http.Request) {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint Bridge API tidak ditemukan.")
	}))
}

// HandleBridgeNotFound writes a uniform Bridge API 404 JSON response.
func HandleBridgeNotFound(w http.ResponseWriter, r *http.Request) {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" {
		if !isAllowedBridgeOrigin(origin) {
			respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Origin tidak diizinkan mengakses Bridge API.")
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	}
	respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Endpoint Bridge API tidak ditemukan.")
}

func (h *APIHandler) handleBridgeTokens(w http.ResponseWriter, r *http.Request) {
	authID := r.Header.Get("X-Authenticated-ID")
	authUser := r.Header.Get("X-Authenticated-User")
	authRole := r.Header.Get("X-Authenticated-Role")
	isAppAdmin := r.Header.Get("X-Authenticated-App-Admin") == "1"

	switch r.Method {
	case http.MethodGet:
		listRole := authRole
		if isAppAdmin {
			listRole = "admin"
		}
		list, err := ListBridgeTokensForUser(h.db, authID, listRole)
		if err != nil {
			respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca daftar token bridge.")
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"ok":     true,
			"tokens": list,
		})
	case http.MethodPost:
		var req struct {
			Label            string   `json:"label"`
			Scopes           []string `json:"scopes"`
			OwnerUserID      string   `json:"owner_user_id"`
			DefaultAccountID string   `json:"default_account_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format JSON permintaan token tidak valid.")
			return
		}
		for _, sc := range req.Scopes {
			if strings.EqualFold(strings.TrimSpace(sc), "admin") {
				respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", errBridgeAdminScopeForbidden.Error())
				return
			}
		}

		opts := BridgeTokenOptions{
			OwnerUserID:      authID,
			OwnerUsername:    authUser,
			OwnerRole:        authRole,
			DefaultAccountID: strings.TrimSpace(req.DefaultAccountID),
		}

		reqOwnerID := strings.TrimSpace(req.OwnerUserID)
		if reqOwnerID != "" && reqOwnerID != authID {
			if !isBridgeAdminRole(authRole) && !isAppAdmin {
				respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Hanya admin/orang tua yang dapat membuat token untuk pengguna lain.")
				return
			}
			var oID, oUser, oRole string
			err := h.db.GetConn().QueryRow(`SELECT id, username, role FROM users WHERE id = ? LIMIT 1`, reqOwnerID).Scan(&oID, &oUser, &oRole)
			if errors.Is(err, sql.ErrNoRows) {
				respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", fmt.Sprintf("owner_user_id '%s' tidak ditemukan.", reqOwnerID))
				return
			}
			if err != nil {
				respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memvalidasi pengguna pemilik token.")
				return
			}
			opts.OwnerUserID = oID
			opts.OwnerUsername = oUser
			opts.OwnerRole = oRole
		}

		created, err := CreateBridgeTokenWithOptions(h.db, req.Label, req.Scopes, opts)
		if err != nil {
			if errors.Is(err, errBridgeAdminScopeForbidden) {
				respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", err.Error())
				return
			}
			respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		respondJSON(w, http.StatusCreated, created)
	default:
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
	}
}

func (h *APIHandler) handleBridgeTokenByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	id := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/bridge/v1/tokens/"))
	if id == "" || strings.Contains(id, "/") {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Token bridge tidak ditemukan.")
		return
	}

	var tokenOwner, scopesRaw string
	err := h.db.GetConn().QueryRow(`SELECT COALESCE(owner_user_id, ''), scopes FROM bridge_tokens WHERE id = ?`, id).Scan(&tokenOwner, &scopesRaw)
	if errors.Is(err, sql.ErrNoRows) {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Token bridge tidak ditemukan.")
		return
	}
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa metadata token bridge.")
		return
	}
	var scopes []string
	_ = json.Unmarshal([]byte(scopesRaw), &scopes)
	isMaster := false
	for _, s := range scopes {
		if s == "admin" {
			isMaster = true
			break
		}
	}

	authID := r.Header.Get("X-Authenticated-ID")
	authRole := r.Header.Get("X-Authenticated-Role")
	isAppAdmin := r.Header.Get("X-Authenticated-App-Admin") == "1"

	if isMaster && !isAppAdmin {
		respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Hanya Admin Aplikasi yang dapat mencabut Master Bridge Token.")
		return
	}
	if !isMaster && !isBridgeAdminRole(authRole) && !isAppAdmin && tokenOwner != authID {
		respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Tidak diizinkan mencabut token milik pengguna lain.")
		return
	}

	revokedAt, found, err := RevokeBridgeToken(h.db, id)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mencabut token bridge.")
		return
	}
	if !found {
		respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Token bridge tidak ditemukan.")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":         true,
		"id":         id,
		"revoked_at": revokedAt,
	})
}

func (h *APIHandler) handleBridgeHealth(w http.ResponseWriter, r *http.Request, p bridgeTokenPrincipal) {
	if r.Method != http.MethodGet {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	isMaster := p.hasScope("admin")
	if isMaster {
		var usersCount int
		_ = h.db.GetConn().QueryRow(`SELECT COUNT(*) FROM users`).Scan(&usersCount)
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"ok":          true,
			"app":         "dompetmungil",
			"api_version": "1",
			"scopes":      p.Scopes,
			"is_master":   true,
			"users_count": usersCount,
			"server_time": time.Now().UTC().Format(time.RFC3339),
		})
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":                 true,
		"app":                "dompetmungil",
		"api_version":        "1",
		"scopes":             p.Scopes,
		"is_master":          false,
		"owner_user_id":      p.OwnerUserID,
		"owner_username":     p.OwnerUsername,
		"owner_role":         p.OwnerRole,
		"default_account_id": p.DefaultAccountID,
		"server_time":        time.Now().UTC().Format(time.RFC3339),
	})
}

func (h *APIHandler) handleBridgeUsers(w http.ResponseWriter, r *http.Request, _ bridgeTokenPrincipal) {
	if r.Method != http.MethodGet {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	rows, err := h.db.GetConn().Query(`
		SELECT u.id, u.username, u.account_mode, u.role,
		       CASE WHEN g.user_id IS NOT NULL THEN 1 ELSE 0 END AS is_admin
		FROM users u
		LEFT JOIN app_admin_grants g ON g.user_id = u.id
		ORDER BY u.created_at ASC
	`)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca daftar pengguna terdaftar.")
		return
	}
	defer rows.Close()

	type dirUser struct {
		ID           string `json:"id"`
		Username     string `json:"username"`
		DisplayName  string `json:"display_name"`
		AccountMode  string `json:"account_mode"`
		Role         string `json:"role"`
		HasPassword  bool   `json:"has_password"`
		IsAppAdmin   bool   `json:"is_app_admin"`
	}
	users := make([]dirUser, 0)
	for rows.Next() {
		var u dirUser
		var admInt int
		if err := rows.Scan(&u.ID, &u.Username, &u.AccountMode, &u.Role, &admInt); err == nil {
			u.DisplayName = u.Username
			u.HasPassword = true
			u.IsAppAdmin = admInt == 1
			users = append(users, u)
		}
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":    true,
		"users": users,
	})
}

func (h *APIHandler) handleBridgeVerifyUser(w http.ResponseWriter, r *http.Request, _ bridgeTokenPrincipal) {
	if r.Method != http.MethodPost {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	var req struct {
		AccountID string `json:"account_id"`
		Username  string `json:"username"`
		Password  string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format JSON tidak valid.")
		return
	}
	accID := strings.TrimSpace(req.AccountID)
	uname := strings.TrimSpace(req.Username)
	if (accID == "" && uname == "") || req.Password == "" {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Akun (username atau account_id) dan kata sandi wajib diisi.")
		return
	}

	var id, username, storedHash, mode, role string
	var err error
	if accID != "" {
		err = h.db.GetConn().QueryRow(`SELECT id, username, password_hash, account_mode, role FROM users WHERE id = ? LIMIT 1`, accID).Scan(&id, &username, &storedHash, &mode, &role)
	} else {
		err = h.db.GetConn().QueryRow(`SELECT id, username, password_hash, account_mode, role FROM users WHERE LOWER(username) = LOWER(?) LIMIT 1`, uname).Scan(&id, &username, &storedHash, &mode, &role)
	}
	if err != nil || !VerifyPasswordArgon2(req.Password, storedHash) {
		respondBridgeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Username atau kata sandi DompetMungil tidak sesuai.")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok": true,
		"user": map[string]interface{}{
			"id":           id,
			"username":     username,
			"display_name": username,
			"account_mode": mode,
			"role":         role,
			"is_app_admin": IsUserAppAdmin(h.db, id),
		},
	})
}

func (h *APIHandler) resolveBridgeTargetUser(w http.ResponseWriter, r *http.Request, p bridgeTokenPrincipal) (userID, username, role string, ok bool) {
	hdrID := strings.TrimSpace(r.Header.Get("X-Bridge-Account-Id"))
	if p.hasScope("admin") {
		if hdrID == "" {
			respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Master Bridge Token wajib menyertakan header X-Bridge-Account-Id.")
			return "", "", "", false
		}
		err := h.db.GetConn().QueryRow(`SELECT id, username, role FROM users WHERE id = ? LIMIT 1`, hdrID).Scan(&userID, &username, &role)
		if errors.Is(err, sql.ErrNoRows) {
			respondBridgeError(w, http.StatusNotFound, "NOT_FOUND", "Akun dengan X-Bridge-Account-Id tersebut tidak ditemukan.")
			return "", "", "", false
		}
		if err != nil {
			respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa akun tujuan.")
			return "", "", "", false
		}
		return userID, username, role, true
	}

	if hdrID != "" && strings.TrimSpace(p.OwnerUserID) != "" && hdrID != strings.TrimSpace(p.OwnerUserID) {
		respondBridgeError(w, http.StatusForbidden, "INSUFFICIENT_SCOPE", "Token per-akun tidak boleh mengakses akun lain melalui X-Bridge-Account-Id.")
		return "", "", "", false
	}
	return strings.TrimSpace(p.OwnerUserID), strings.TrimSpace(p.OwnerUsername), strings.TrimSpace(p.OwnerRole), true
}

func (h *APIHandler) handleBridgeAccounts(w http.ResponseWriter, r *http.Request, _ bridgeTokenPrincipal) {
	if r.Method != http.MethodGet {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	rows, err := h.db.GetConn().Query("SELECT id, name, type, balance FROM accounts ORDER BY created_at ASC")
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca daftar akun.")
		return
	}
	defer rows.Close()

	type bridgeAccount struct {
		ID      string  `json:"id"`
		Name    string  `json:"name"`
		Type    string  `json:"type"`
		Balance float64 `json:"balance"`
	}
	accs := make([]bridgeAccount, 0)
	for rows.Next() {
		var a bridgeAccount
		if err := rows.Scan(&a.ID, &a.Name, &a.Type, &a.Balance); err == nil {
			accs = append(accs, a)
		}
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":       true,
		"accounts": accs,
	})
}

func (h *APIHandler) handleBridgeCategories(w http.ResponseWriter, r *http.Request, _ bridgeTokenPrincipal) {
	if r.Method != http.MethodGet {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	rows, err := h.db.GetConn().Query("SELECT id, name, type FROM categories ORDER BY type DESC, name ASC")
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca daftar kategori.")
		return
	}
	defer rows.Close()

	type bridgeCategory struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type string `json:"type"`
	}
	cats := make([]bridgeCategory, 0)
	for rows.Next() {
		var c bridgeCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.Type); err == nil {
			cats = append(cats, c)
		}
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":         true,
		"categories": cats,
	})
}

func (h *APIHandler) handleBridgeSummary(w http.ResponseWriter, r *http.Request, p bridgeTokenPrincipal) {
	if r.Method != http.MethodGet {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	if month == "" {
		month = time.Now().Format("2006-01")
	} else if !bridgeMonthPattern.MatchString(month) {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format parameter month harus YYYY-MM.")
		return
	} else if _, err := time.Parse("2006-01", month); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Nilai parameter month tidak valid.")
		return
	}

	ownerID, _, targetRole, ok := h.resolveBridgeTargetUser(w, r, p)
	if !ok {
		return
	}
	conn := h.db.GetConn()
	var totalIncome, totalExpense, monthIncome, monthExpense, totalBalance, goalsTotal float64
	var txCount, billsDueCount int
	filterByOwner := strings.EqualFold(targetRole, "anak") && strings.TrimSpace(ownerID) != ""

	if filterByOwner {
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'income' AND user_id = ?", ownerID).Scan(&totalIncome)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'expense' AND user_id = ?", ownerID).Scan(&totalExpense)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'income' AND strftime('%Y-%m', date) = ? AND user_id = ?", month, ownerID).Scan(&monthIncome)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'expense' AND strftime('%Y-%m', date) = ? AND user_id = ?", month, ownerID).Scan(&monthExpense)
		_ = conn.QueryRow("SELECT COUNT(*) FROM transactions WHERE user_id = ?", ownerID).Scan(&txCount)
	} else {
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'income'").Scan(&totalIncome)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'expense'").Scan(&totalExpense)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'income' AND strftime('%Y-%m', date) = ?", month).Scan(&monthIncome)
		_ = conn.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE type = 'expense' AND strftime('%Y-%m', date) = ?", month).Scan(&monthExpense)
		_ = conn.QueryRow("SELECT COUNT(*) FROM transactions").Scan(&txCount)
	}
	_ = conn.QueryRow("SELECT COALESCE(SUM(balance), 0) FROM accounts").Scan(&totalBalance)
	_ = conn.QueryRow("SELECT COALESCE(SUM(current_amount), 0) FROM savings_goals").Scan(&goalsTotal)
	_ = conn.QueryRow("SELECT COUNT(*) FROM recurring_bills WHERE active = 1 AND last_paid_month != ?", month).Scan(&billsDueCount)

	var (
		rows *sql.Rows
		err  error
	)
	if filterByOwner {
		rows, err = conn.Query(`
			SELECT t.id, COALESCE(t.client_tx_id, ''), t.type, t.amount, t.date, COALESCE(t.note_enc, ''),
			       t.account_id, COALESCE(a.name, ''), COALESCE(t.transfer_to_account_id, ''), COALESCE(a2.name, ''),
			       t.category_id, COALESCE(c.name, '')
			FROM transactions t
			LEFT JOIN accounts a ON t.account_id = a.id
			LEFT JOIN accounts a2 ON t.transfer_to_account_id = a2.id
			LEFT JOIN categories c ON t.category_id = c.id
			WHERE t.user_id = ?
			ORDER BY t.date DESC, t.created_at DESC
			LIMIT 10
		`, ownerID)
	} else {
		rows, err = conn.Query(`
			SELECT t.id, COALESCE(t.client_tx_id, ''), t.type, t.amount, t.date, COALESCE(t.note_enc, ''),
			       t.account_id, COALESCE(a.name, ''), COALESCE(t.transfer_to_account_id, ''), COALESCE(a2.name, ''),
			       t.category_id, COALESCE(c.name, '')
			FROM transactions t
			LEFT JOIN accounts a ON t.account_id = a.id
			LEFT JOIN accounts a2 ON t.transfer_to_account_id = a2.id
			LEFT JOIN categories c ON t.category_id = c.id
			ORDER BY t.date DESC, t.created_at DESC
			LIMIT 10
		`)
	}
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca ringkasan transaksi.")
		return
	}
	defer rows.Close()

	type recentTx struct {
		ID            string  `json:"id"`
		ClientTxID    string  `json:"client_tx_id"`
		Type          string  `json:"type"`
		Amount        float64 `json:"amount"`
		Date          string  `json:"date"`
		Note          string  `json:"note"`
		AccountID     string  `json:"account_id"`
		AccountName   string  `json:"account_name"`
		ToAccountID   string  `json:"to_account_id"`
		ToAccountName string  `json:"to_account_name"`
		CategoryID    string  `json:"category_id"`
		CategoryName  string  `json:"category_name"`
	}
	recent := make([]recentTx, 0, 10)
	for rows.Next() {
		var it recentTx
		var noteEnc string
		if err := rows.Scan(
			&it.ID, &it.ClientTxID, &it.Type, &it.Amount, &it.Date, &noteEnc,
			&it.AccountID, &it.AccountName, &it.ToAccountID, &it.ToAccountName,
			&it.CategoryID, &it.CategoryName,
		); err == nil {
			it.Note = h.db.DecryptNote(noteEnc)
			recent = append(recent, it)
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"ok":    true,
		"month": month,
		"overview": map[string]interface{}{
			"month":           month,
			"total_balance":   totalBalance,
			"total_income":    totalIncome,
			"total_expense":   totalExpense,
			"net_savings":     totalIncome - totalExpense,
			"month_income":    monthIncome,
			"month_expense":   monthExpense,
			"month_net":       monthIncome - monthExpense,
			"tx_count":        txCount,
			"goals_total":     goalsTotal,
			"bills_due_count": billsDueCount,
		},
		"recent_transactions": recent,
	})
}

func (h *APIHandler) resolveBridgeAccountID(conn *sql.DB, requested string) (string, error) {
	if requested != "" {
		var id string
		err := conn.QueryRow(`SELECT id FROM accounts WHERE id = ?`, requested).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("akun '%s' tidak ditemukan", requested)
		}
		if err != nil {
			return "", err
		}
		return id, nil
	}
	var id string
	err := conn.QueryRow(`SELECT id FROM accounts WHERE type = 'cash' ORDER BY created_at ASC LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = conn.QueryRow(`SELECT id FROM accounts ORDER BY created_at ASC LIMIT 1`).Scan(&id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("belum ada akun atau dompet default di DompetMungil")
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

func (h *APIHandler) resolveBridgeCategoryID(conn *sql.DB, requested, txType string) (string, error) {
	if requested != "" {
		var id string
		err := conn.QueryRow(`SELECT id FROM categories WHERE id = ?`, requested).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("kategori '%s' tidak ditemukan", requested)
		}
		if err != nil {
			return "", err
		}
		return id, nil
	}
	var id string
	if txType == "transfer" {
		err := conn.QueryRow(`SELECT id FROM categories WHERE id = 'cat_tarik_tunai' LIMIT 1`).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			err = conn.QueryRow(`SELECT id FROM categories WHERE type = 'expense' ORDER BY rowid ASC LIMIT 1`).Scan(&id)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return "", errors.New("belum ada kategori default untuk transfer")
		}
		return id, err
	}
	err := conn.QueryRow(`SELECT id FROM categories WHERE type = ? ORDER BY rowid ASC LIMIT 1`, txType).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("belum ada kategori default untuk jenis '%s'", txType)
	}
	return id, err
}

func writeIdempotentReplay(w http.ResponseWriter, rawJSON string) {
	var body map[string]interface{}
	if err := json.Unmarshal([]byte(rawJSON), &body); err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membaca hasil idempotency tersimpan.")
		return
	}
	body["idempotent_replay"] = true
	respondJSON(w, http.StatusOK, body)
}

func (h *APIHandler) handleBridgeTransactions(w http.ResponseWriter, r *http.Request, p bridgeTokenPrincipal) {
	if r.Method != http.MethodPost {
		respondBridgeError(w, http.StatusMethodNotAllowed, "VALIDATION_ERROR", "Metode HTTP tidak diizinkan.")
		return
	}

	var req struct {
		ClientTxID  string  `json:"client_tx_id"`
		AccountID   string  `json:"account_id"`
		ToAccountID string  `json:"to_account_id"`
		CategoryID  string  `json:"category_id"`
		Type        string  `json:"type"`
		Amount      float64 `json:"amount"`
		Date        string  `json:"date"`
		Note        string  `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format JSON transaksi tidak valid.")
		return
	}

	req.ClientTxID = strings.TrimSpace(req.ClientTxID)
	req.AccountID = strings.TrimSpace(req.AccountID)
	req.ToAccountID = strings.TrimSpace(req.ToAccountID)
	req.CategoryID = strings.TrimSpace(req.CategoryID)
	req.Type = strings.ToLower(strings.TrimSpace(req.Type))
	req.Date = strings.TrimSpace(req.Date)
	req.Note = strings.TrimSpace(req.Note)

	if math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) || req.Amount <= 0 {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Nominal transaksi (amount) harus lebih dari 0.")
		return
	}
	if req.Type != "income" && req.Type != "expense" && req.Type != "transfer" {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Jenis transaksi (type) harus bernilai income, expense, atau transfer.")
		return
	}
	if req.Date == "" {
		req.Date = time.Now().Format("2006-01-02")
	} else if !bridgeDatePattern.MatchString(req.Date) {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Format tanggal (date) harus YYYY-MM-DD.")
		return
	} else if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Nilai tanggal (date) tidak valid.")
		return
	}

	targetUserID, _, _, ok := h.resolveBridgeTargetUser(w, r, p)
	if !ok {
		return
	}

	conn := h.db.GetConn()
	const endpointKey = "POST /api/bridge/v1/transactions"
	idemKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idemKey == "" {
		idemKey = req.ClientTxID
	}
	scopedIdemKey := idemKey
	if p.hasScope("admin") && idemKey != "" {
		scopedIdemKey = targetUserID + "::" + idemKey
	}

	if scopedIdemKey != "" {
		var savedJSON string
		err := conn.QueryRow(`SELECT response_json FROM bridge_idempotency WHERE key = ? AND endpoint = ?`, scopedIdemKey, endpointKey).Scan(&savedJSON)
		if err == nil {
			writeIdempotentReplay(w, savedJSON)
			return
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memeriksa idempotency transaksi.")
			return
		}
	}

	if req.ClientTxID != "" {
		var existingID, existingAcc, existingCat, existingType, existingDate string
		var existingAmt float64
		err := conn.QueryRow(`
			SELECT id, account_id, category_id, type, amount, date
			FROM transactions
			WHERE client_tx_id = ?
		`, req.ClientTxID).Scan(&existingID, &existingAcc, &existingCat, &existingType, &existingAmt, &existingDate)
		if err == nil {
			respondJSON(w, http.StatusOK, map[string]interface{}{
				"ok":                true,
				"id":                existingID,
				"client_tx_id":      req.ClientTxID,
				"account_id":        existingAcc,
				"category_id":       existingCat,
				"type":              existingType,
				"amount":            existingAmt,
				"date":              existingDate,
				"idempotent_replay": true,
			})
			return
		}
	}

	if req.AccountID == "" && strings.TrimSpace(p.DefaultAccountID) != "" {
		if resolvedDefault, defErr := h.resolveBridgeAccountID(conn, strings.TrimSpace(p.DefaultAccountID)); defErr == nil {
			req.AccountID = resolvedDefault
		}
	}
	accountID, err := h.resolveBridgeAccountID(conn, req.AccountID)
	if err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}
	toAccountID := ""
	if req.Type == "transfer" {
		if req.ToAccountID == "" || req.ToAccountID == accountID {
			respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Transfer membutuhkan to_account_id yang valid dan berbeda dari account_id.")
			return
		}
		resolvedTo, err := h.resolveBridgeAccountID(conn, req.ToAccountID)
		if err != nil {
			respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}
		toAccountID = resolvedTo
	}

	categoryID, err := h.resolveBridgeCategoryID(conn, req.CategoryID, req.Type)
	if err != nil {
		respondBridgeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	clientTxID := req.ClientTxID
	if clientTxID == "" {
		if scopedIdemKey != "" {
			clientTxID = scopedIdemKey
		} else {
			genID, genErr := randomHexID("ctx_bridge_", 8)
			if genErr != nil {
				respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat ID referensi transaksi.")
				return
			}
			clientTxID = genID
		}
	}

	txID, err := randomHexID("tx_", 8)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal membuat ID transaksi.")
		return
	}
	noteEnc, err := h.db.EncryptNote(req.Note)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal mengenkripsi catatan transaksi.")
		return
	}

	txUserID := strings.TrimSpace(targetUserID)
	if txUserID == "" {
		txUserID = "bridge:" + p.ID
	}

	respPayload := map[string]interface{}{
		"ok":                true,
		"id":                txID,
		"client_tx_id":      clientTxID,
		"user_id":           txUserID,
		"account_id":        accountID,
		"to_account_id":     toAccountID,
		"category_id":       categoryID,
		"type":              req.Type,
		"amount":            req.Amount,
		"date":              req.Date,
		"idempotent_replay": false,
	}
	respBytes, err := json.Marshal(respPayload)
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyusun respons transaksi.")
		return
	}

	sqlTx, err := conn.Begin()
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memulai transaksi database.")
		return
	}
	defer func() {
		_ = sqlTx.Rollback()
	}()

	_, err = sqlTx.Exec(`
		INSERT INTO transactions (id, client_tx_id, account_id, transfer_to_account_id, category_id, type, amount, date, note_enc, user_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, txID, clientTxID, accountID, toAccountID, categoryID, req.Type, req.Amount, req.Date, noteEnc, txUserID)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			respondBridgeError(w, http.StatusConflict, "CONFLICT", "Transaksi dengan client_tx_id tersebut sudah tercatat.")
			return
		}
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan transaksi bridge.")
		return
	}

	switch req.Type {
	case "expense":
		_, err = sqlTx.Exec(`UPDATE accounts SET balance = balance - ? WHERE id = ?`, req.Amount, accountID)
	case "income":
		_, err = sqlTx.Exec(`UPDATE accounts SET balance = balance + ? WHERE id = ?`, req.Amount, accountID)
	case "transfer":
		_, err = sqlTx.Exec(`UPDATE accounts SET balance = balance - ? WHERE id = ?`, req.Amount, accountID)
		if err == nil {
			_, err = sqlTx.Exec(`UPDATE accounts SET balance = balance + ? WHERE id = ?`, req.Amount, toAccountID)
		}
	}
	if err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui saldo dompet.")
		return
	}

	now := time.Now().Unix()
	if scopedIdemKey != "" {
		if _, err := sqlTx.Exec(`
			INSERT INTO bridge_idempotency (key, endpoint, status_code, response_json, created_at)
			VALUES (?, ?, ?, ?, ?)
		`, scopedIdemKey, endpointKey, http.StatusCreated, string(respBytes), now); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				respondBridgeError(w, http.StatusConflict, "CONFLICT", "Idempotency-Key sedang atau sudah digunakan pada endpoint lain.")
				return
			}
			respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan status idempotency.")
			return
		}
	}

	// Keep idempotency entries at least 30 days (prune strictly older than 31 days).
	cutoff := now - bridgeIdempotencyKeepDays*86400
	_, _ = sqlTx.Exec(`DELETE FROM bridge_idempotency WHERE created_at < ?`, cutoff)

	if err := sqlTx.Commit(); err != nil {
		respondBridgeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan transaksi secara atomik.")
		return
	}

	respondJSON(w, http.StatusCreated, respPayload)
}
