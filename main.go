package main

import (
	"bufio"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/faisalfa123/DompetMungil/pkg/api"
	"github.com/faisalfa123/DompetMungil/pkg/crypto"
	"github.com/faisalfa123/DompetMungil/pkg/db"
)

// Embed seluruh direktori web statis PWA langsung ke dalam binary Go
//
//go:embed web
var webFS embed.FS

func getAppDirectory() string {
	// 1. Coba deteksi dari lokasi path file executable (binary) yang sedang berjalan
	execPath, err := os.Executable()
	if err == nil {
		resolvedPath, err := filepath.EvalSymlinks(execPath)
		if err == nil {
			execPath = resolvedPath
		}
		dir := filepath.Dir(execPath)
		// Jika binary dijalankan langsung dari folder instalasi
		return dir
	}

	// 2. Fallback ke current working directory
	pwd, err := os.Getwd()
	if err == nil {
		return pwd
	}

	return "."
}

func isWritableDir(dir string) bool {
	if dir == "" {
		return false
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return false
	}
	testFile := filepath.Join(dir, fmt.Sprintf(".perm_test_%d", os.Getpid()))
	if err := os.WriteFile(testFile, []byte("1"), 0600); err != nil {
		return false
	}
	_ = os.Remove(testFile)
	return true
}

func main() {
	// Deteksi otomatis direktori di mana aplikasi ini terpasang / berjalan
	appDir := getAppDirectory()

	defaultPort := 1100
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil && p > 0 && p < 65536 {
			defaultPort = p
		}
	}

	// Parse CLI flags
	port := flag.Int("port", defaultPort, "Port kustom server PWA (atau env PORT)")
	dataDir := flag.String("data-dir", os.Getenv("DATA_DIR"), "Direktori penyimpanan database dan kunci rahasia (kosong = autodetect)")
	showVersion := flag.Bool("version", false, "Tampilkan versi DompetMungil")
	openTUI := flag.Bool("tui", false, "Buka Wizard TUI interaktif untuk instalasi & pengaturan")
	openWizard := flag.Bool("wizard", false, "Alias untuk -tui")
	doInstall := flag.Bool("install", false, "Pasang binary tunggal ini sebagai service systemd (tanpa git clone)")
	nonInteractive := flag.Bool("y", false, "Jalankan -install secara otomatis tanpa membuka Wizard TUI")
	doUninstall := flag.Bool("uninstall", false, "Hapus service systemd DompetMungil")
	doPurge := flag.Bool("purge", false, "Hapus juga folder data & secret.key saat -uninstall")
	bridgeTokenCreate := flag.String("bridge-token-create", "", "Buat token Bridge API baru dengan label tertentu (ditampilkan sekali)")
	bridgeScopes := flag.String("bridge-scopes", "read,write", "Daftar scope token Bridge API dipisah koma (read,write)")
	bridgeTokenList := flag.Bool("bridge-token-list", false, "Tampilkan daftar token Bridge API (tanpa secret/hash)")
	bridgeTokenRevoke := flag.String("bridge-token-revoke", "", "Cabut token Bridge API berdasarkan ID")
	bridgeOwner := flag.String("bridge-owner", "", "Username atau ID pengguna pemilik token Bridge API (opsional)")
	bridgeDefaultAccount := flag.String("bridge-default-account", "", "ID dompet/akun default untuk token Bridge API (opsional)")
	setupAdmin := flag.Bool("setup-admin", false, "Setup atau perbarui akun Admin Aplikasi mandiri (tanpa hak root/server)")
	adminUsername := flag.String("admin-username", "", "Username Admin Aplikasi (bersama -setup-admin)")
	adminPassword := flag.String("admin-password", "", "Kata sandi Admin Aplikasi (bersama -setup-admin)")
	adminDisplayName := flag.String("admin-display-name", "", "Nama tampilan Admin Aplikasi (opsional)")
	maxAppAdmins := flag.Int("max-app-admins", 0, "Batas slot pemegang lencana Admin (bersama -setup-admin)")
	setMaxAppAdmins := flag.Int("set-max-app-admins", 0, "Ubah batas maksimal pemegang lencana Admin Aplikasi (khusus terminal server)")
	appAdminList := flag.Bool("app-admin-list", false, "Tampilkan daftar akun Admin Aplikasi dan pemegang lencana Admin")
	appAdminRevokeGrant := flag.String("app-admin-revoke-grant", "", "Cabut lencana Admin dari user_id atau username")
	bridgeMasterCreate := flag.String("bridge-master-create", "", "Buat Master Bridge Token (read,write,admin) khusus Bumiayu Hall")
	flag.Parse()

	if *showVersion {
		fmt.Printf("DompetMungil %s\n", appVersion)
		return
	}
	if *openTUI || *openWizard || (*doInstall && !*nonInteractive) {
		runNow, tuiPort, tuiDataDir := runTUIWizard(*port, *dataDir)
		if !runNow {
			return
		}
		*port = tuiPort
		*dataDir = tuiDataDir
	} else if *doInstall {
		runSelfInstall(*port, *dataDir)
		return
	}
	if *doUninstall {
		runSelfUninstall(*doPurge)
		return
	}

	// Deteksi otomatis direktori data yang aman dan memiliki izin tulis (writable)
	resolvedDataDir := *dataDir
	if resolvedDataDir == "" {
		candidates := []string{}

		// 1. STATE_DIRECTORY (standar systemd saat StateDirectory=mastermind/dompetmungil aktif)
		if stateDir := os.Getenv("STATE_DIRECTORY"); stateDir != "" {
			for _, part := range strings.Split(stateDir, ":") {
				if part != "" {
					candidates = append(candidates, part)
				}
			}
		}

		// 2. Direktori jail Mastermind resmi
		candidates = append(candidates, "/var/lib/mastermind/dompetmungil")

		// 3. Current Working Directory (dalam jail Mastermind, WorkingDirectory adalah /var/lib/mastermind/dompetmungil)
		if pwd, err := os.Getwd(); err == nil && pwd != "/" {
			candidates = append(candidates, pwd, filepath.Join(pwd, "data"))
		}

		// 4. Folder instalasi binary / local
		candidates = append(candidates, filepath.Join(appDir, "data"))

		// 5. Direktori legacy Debian/Linux
		candidates = append(candidates, "/var/lib/dompetmungil", "/opt/dompetmungil/data")

		for _, candidate := range candidates {
			if isWritableDir(candidate) {
				resolvedDataDir = candidate
				break
			}
		}

		if resolvedDataDir == "" {
			resolvedDataDir = filepath.Join(appDir, "data")
		}
	}

	// Validasi kepastian izin tulis pada direktori yang terpilih
	if !isWritableDir(resolvedDataDir) {
		log.Printf("PERINGATAN: Direktori data terpilih (%s) tidak memiliki izin tulis!", resolvedDataDir)
		fallbacks := []string{
			os.Getenv("STATE_DIRECTORY"),
			"/var/lib/mastermind/dompetmungil",
			filepath.Join(os.TempDir(), "dompetmungil-data"),
		}
		for _, fb := range fallbacks {
			if fb != "" && isWritableDir(fb) {
				log.Printf("Mengalihkan lokasi data ke fallback yang aman: %s", fb)
				resolvedDataDir = fb
				break
			}
		}
	}

	bridgeCLIMode := strings.TrimSpace(*bridgeTokenCreate) != "" ||
		*bridgeTokenList ||
		strings.TrimSpace(*bridgeTokenRevoke) != "" ||
		*setupAdmin ||
		*setMaxAppAdmins > 0 ||
		*appAdminList ||
		strings.TrimSpace(*appAdminRevokeGrant) != "" ||
		strings.TrimSpace(*bridgeMasterCreate) != ""

	if !bridgeCLIMode {
		log.Printf("=====================================================")
		log.Printf(" DompetMungil - Catatan Keuangan Keluarga (PWA)      ")
		log.Printf(" Server Target: Odroid C2 / STB HG680P (Amlogic S905X)")
		log.Printf(" Lokasi Terdeteksi (App Dir): %s", appDir)
		log.Printf(" Lokasi Data (Data Dir)    : %s", resolvedDataDir)
		log.Printf("=====================================================")
	}

	if err := os.MkdirAll(resolvedDataDir, 0700); err != nil {
		log.Fatalf("FATAL: Gagal membuat direktori data: %v", err)
	}

	keyPath := filepath.Join(resolvedDataDir, "secret.key")
	dbPath := filepath.Join(resolvedDataDir, "data.db")

	// Coba pulihkan/salin data lama jika di lokasi baru masih kosong
	if _, err := os.Stat(keyPath); os.IsNotExist(err) {
		for _, legacyDir := range []string{"/opt/dompetmungil/data", "/var/lib/dompetmungil"} {
			if legacyDir == resolvedDataDir {
				continue
			}
			legacyKey := filepath.Join(legacyDir, "secret.key")
			legacyDB := filepath.Join(legacyDir, "data.db")
			if kData, err := os.ReadFile(legacyKey); err == nil && len(kData) == 32 {
				if !bridgeCLIMode {
					log.Printf("Menemukan kunci enkripsi lama di %s, menyalin ke %s...", legacyKey, keyPath)
				}
				_ = os.WriteFile(keyPath, kData, 0600)
				break
			}
			if dbData, err := os.ReadFile(legacyDB); err == nil && len(dbData) > 0 {
				if !bridgeCLIMode {
					log.Printf("Menemukan database lama di %s, menyalin ke %s...", legacyDB, dbPath)
				}
				_ = os.WriteFile(dbPath, dbData, 0600)
			}
		}
	}

	// 1. Muat atau buat kunci enkripsi AES-256 lokal
	if !bridgeCLIMode {
		log.Printf("[1/3] Memeriksa kunci enkripsi lokal...")
	}
	key, err := crypto.GenerateOrLoadKey(keyPath)
	if err != nil {
		log.Fatalf("FATAL: Gagal memuat kunci enkripsi: %v", err)
	}
	if !bridgeCLIMode {
		log.Printf(" -> Kunci enkripsi AES-256 aktif di: %s (Hanya pemilik yang dapat membaca)", keyPath)
	}

	// 2. Inisialisasi Database SQLite WAL terenkripsi
	if !bridgeCLIMode {
		log.Printf("[2/3] Membuka database SQLite WAL (Memory footprint < 15MB)...")
	}
	database, err := db.InitDB(dbPath, key)
	if err != nil {
		log.Fatalf("FATAL: Gagal membuka database: %v", err)
	}
	defer database.Close()
	if !bridgeCLIMode {
		log.Printf(" -> Database siap di: %s (Tahan OOM & Auto-migrasi aktif)", dbPath)
	}

	// Mode CLI lokal untuk manajemen Admin Aplikasi & token Bridge API (tidak mencetak hash/token ke log)
	if bridgeCLIMode {
		if *setMaxAppAdmins > 0 {
			if err := api.SetMaxAppAdmins(database, *setMaxAppAdmins); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Batas maksimal pemegang lencana Admin Aplikasi diperbarui menjadi %d.\n", *setMaxAppAdmins)
		}
		if *setupAdmin {
			fmt.Println("=====================================================")
			fmt.Println("  Setup Admin Aplikasi DompetMungil")
			fmt.Println("  Fungsi: akun pengelola khusus integrasi & lencana Admin.")
			fmt.Println("  Catatan: terpisah dari akun keuangan pribadi dan TIDAK")
			fmt.Println("  memiliki hak root maupun kendali pengaturan server.")
			fmt.Println("=====================================================")
			if *maxAppAdmins > 0 {
				if err := api.SetMaxAppAdmins(database, *maxAppAdmins); err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
			}
			reader := bufio.NewReader(os.Stdin)
			uName := strings.TrimSpace(*adminUsername)
			if uName == "" {
				fmt.Print("Username Admin Aplikasi: ")
				line, _ := reader.ReadString('\n')
				uName = strings.TrimSpace(line)
			}
			pw := *adminPassword
			if pw == "" {
				fmt.Print("Kata sandi Admin Aplikasi (min. 4 karakter): ")
				line, _ := reader.ReadString('\n')
				pw = strings.TrimSpace(line)
			}
			adm, err := api.UpsertAppAdmin(database, uName, pw, *adminDisplayName)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Akun Admin Aplikasi siap: %s (%s)\n", adm.Username, adm.DisplayName)
			fmt.Printf("Batas slot lencana Admin: %d\n", api.GetMaxAppAdmins(database))
		}
		if *appAdminList {
			admins, grants, maxSlots, err := api.ListAppAdminsAndGrants(database)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Akun Admin Aplikasi Mandiri (%d):\n", len(admins))
			if len(admins) == 0 {
				fmt.Println("  (belum ada, jalankan dompetmungil -setup-admin)")
			} else {
				for _, a := range admins {
					fmt.Printf("  - %s | %s (%s)\n", a.ID, a.Username, a.DisplayName)
				}
			}
			fmt.Printf("Pemegang Lencana Admin (%d/%d slot):\n", len(grants), maxSlots)
			if len(grants) == 0 {
				fmt.Println("  (belum ada akun pribadi yang ditautkan)")
			} else {
				for _, g := range grants {
					fmt.Printf("  - %s | @%s\n", g.UserID, g.Username)
				}
			}
		}
		if ref := strings.TrimSpace(*appAdminRevokeGrant); ref != "" {
			removed, err := api.RevokeAppAdminGrantByRef(database, ref)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if !removed {
				fmt.Printf("Tautan lencana Admin untuk '%s' tidak ditemukan.\n", ref)
			} else {
				fmt.Printf("Lencana Admin untuk '%s' berhasil dicabut.\n", ref)
			}
		}
		if label := strings.TrimSpace(*bridgeMasterCreate); label != "" {
			created, err := api.CreateBridgeMasterToken(database, label)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Master Bridge Token berhasil dibuat.")
			fmt.Printf("ID     : %s\n", created.ID)
			fmt.Printf("Label  : %s\n", created.Label)
			fmt.Printf("Scopes : %s\n", strings.Join(created.Scopes, ","))
			fmt.Printf("Token  : %s\n", created.Token)
			fmt.Println("PENTING: Token ini hanya ditampilkan sekali. Tempelkan ke menu Admin Bumiayu Hall.")
		}
		if label := strings.TrimSpace(*bridgeTokenCreate); label != "" {
			scopes := strings.Split(*bridgeScopes, ",")
			opts := api.BridgeTokenOptions{
				DefaultAccountID: strings.TrimSpace(*bridgeDefaultAccount),
			}
			if ownerRef := strings.TrimSpace(*bridgeOwner); ownerRef != "" {
				oID, oUser, oRole, err := api.ResolveBridgeOwnerByRef(database, ownerRef)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: %v\n", err)
					os.Exit(1)
				}
				opts.OwnerUserID = oID
				opts.OwnerUsername = oUser
				opts.OwnerRole = oRole
			}
			created, err := api.CreateBridgeTokenWithOptions(database, label, scopes, opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("ID     : %s\n", created.ID)
			fmt.Printf("Label  : %s\n", created.Label)
			fmt.Printf("Scopes : %s\n", strings.Join(created.Scopes, ","))
			if created.OwnerUsername != "" {
				fmt.Printf("Owner  : %s (%s, id=%s)\n", created.OwnerUsername, created.OwnerRole, created.OwnerUserID)
			}
			if created.DefaultAccountID != "" {
				fmt.Printf("Account: %s\n", created.DefaultAccountID)
			}
			fmt.Printf("Token  : %s\n", created.Token)
			fmt.Println("Catatan: Simpan token di atas sekarang karena hanya ditampilkan sekali.")
		}
		if *bridgeTokenList {
			list, err := api.ListBridgeTokens(database)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if len(list) == 0 {
				fmt.Println("Belum ada token Bridge API.")
			} else {
				for _, t := range list {
					status := "aktif"
					if !t.Active {
						status = "dicabut"
					}
					kind := "akun"
					if t.IsMaster {
						kind = "master"
					}
					ownerStr := "-"
					if t.OwnerUsername != "" {
						ownerStr = fmt.Sprintf("%s(%s)", t.OwnerUsername, t.OwnerRole)
					}
					accStr := "-"
					if t.DefaultAccountID != "" {
						accStr = t.DefaultAccountID
					}
					fmt.Printf("%s | %s | %s | scopes=%s | owner=%s | default_account=%s | status=%s\n", t.ID, t.Label, kind, strings.Join(t.Scopes, ","), ownerStr, accStr, status)
				}
			}
		}
		if revID := strings.TrimSpace(*bridgeTokenRevoke); revID != "" {
			revokedAt, found, err := api.RevokeBridgeToken(database, revID)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			if !found {
				fmt.Fprintf(os.Stderr, "Error: token '%s' tidak ditemukan\n", revID)
				os.Exit(1)
			}
			fmt.Printf("Token %s berhasil dicabut (revoked_at=%d).\n", revID, revokedAt)
		}
		return
	}

	// 3. Konfigurasi HTTP Router
	mux := http.NewServeMux()

	// Daftarkan endpoint API
	apiHandler := api.NewAPIHandler(database)
	apiHandler.SetPaths(appDir, resolvedDataDir)
	apiHandler.RegisterRoutes(mux)

	// Serve Frontend PWA dari Embedded FS
	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("FATAL: Gagal memuat asset statis PWA: %v", err)
	}
	fileServer := http.FileServer(http.FS(subFS))

	// Custom 404 & SPA router fallback
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/bridge/v1/") {
			api.HandleBridgeNotFound(w, r)
			return
		}
		// Jika request adalah API yang tidak ditemukan, berikan custom JSON 404
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"error":true,"code":"ERR_ENDPOINT_NOT_FOUND_404","message":"Endpoint API '%s' tidak ditemukan di server"}`, r.URL.Path)
			return
		}

		// Sajikan file statis atau index.html dengan header cache ramah PWA
		cleanPath := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		if cleanPath != "" && cleanPath != "." {
			if f, err := subFS.Open(cleanPath); err == nil {
				f.Close()
				if strings.HasPrefix(cleanPath, "assets/mascots/") {
					w.Header().Set("Cache-Control", "no-cache")
				} else if strings.HasPrefix(cleanPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if cleanPath == "sw.js" || cleanPath == "index.html" {
					w.Header().Set("Cache-Control", "no-cache")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// Fallback ke index.html untuk Single Page Application PWA
		w.Header().Set("Cache-Control", "no-cache")
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf(":%d", *port)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Tangani shutdown anggun (graceful shutdown) saat menerima SIGINT/SIGTERM dari systemd
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[3/3] Server aktif di http://0.0.0.0:%d", *port)
		log.Printf("Siap melayani client PWA (Android / iOS / Desktop)...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stopChan
	log.Printf("Menerima sinyal stop / OOM warning. Menutup koneksi database dengan aman...")
	_ = server.Close()
	log.Printf("Database aman. Server berhenti.")
}
