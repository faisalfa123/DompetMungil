package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiCyan   = "\033[36m"
	ansiRed    = "\033[31m"
)

type systemSnapshot struct {
	Arch           string
	TotalRamMB     int
	AvailRamMB     int
	LanIPs         []string
	ServiceActive  bool
	ServiceEnabled bool
	InstalledVer   string
	Config         installConfig
	RcloneRemotes  []string
}

func readMemInfoMB() (totalMB, availMB int) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		kb, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		if fields[0] == "MemTotal:" {
			totalMB = kb / 1024
		} else if fields[0] == "MemAvailable:" {
			availMB = kb / 1024
		}
	}
	return totalMB, availMB
}

func detectLanIPs() []string {
	var ips []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP != nil {
				if v4 := ipnet.IP.To4(); v4 != nil {
					ips = append(ips, v4.String())
				}
			}
		}
	}
	return ips
}

func detectRcloneRemotes() []string {
	if _, err := exec.LookPath("rclone"); err != nil {
		return nil
	}
	out, err := exec.Command("rclone", "listremotes").Output()
	if err != nil {
		return nil
	}
	var remotes []string
	for _, line := range strings.Split(string(out), "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			remotes = append(remotes, t)
		}
	}
	return remotes
}

func gatherSnapshot() systemSnapshot {
	cfg := loadInstallConfig()
	totalRam, availRam := readMemInfoMB()
	verBytes, _ := os.ReadFile(filepath.Join(cfg.InstallDir, ".version"))
	activeErr := exec.Command("systemctl", "is-active", "--quiet", defaultService).Run()
	enabledErr := exec.Command("systemctl", "is-enabled", "--quiet", defaultService).Run()

	return systemSnapshot{
		Arch:           runtime.GOARCH,
		TotalRamMB:     totalRam,
		AvailRamMB:     availRam,
		LanIPs:         detectLanIPs(),
		ServiceActive:  activeErr == nil,
		ServiceEnabled: enabledErr == nil,
		InstalledVer:   strings.TrimSpace(string(verBytes)),
		Config:         cfg,
		RcloneRemotes:  detectRcloneRemotes(),
	}
}

func tuiBox(title string, subtitle string) {
	const w = 68
	border := strings.Repeat("═", w)
	fmt.Printf("\n%s╔%s╗%s\n", ansiGreen, border, ansiReset)
	fmt.Printf("%s║%s %-*s %s║%s\n", ansiGreen, ansiBold, w-2, title, ansiGreen, ansiReset)
	if subtitle != "" {
		fmt.Printf("%s║%s %-*s %s║%s\n", ansiGreen, ansiDim, w-2, subtitle, ansiGreen, ansiReset)
	}
	fmt.Printf("%s╚%s╝%s\n", ansiGreen, border, ansiReset)
}

func readLine(reader *bufio.Reader, prompt, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("%s%s%s [%s%s%s]: ", ansiCyan, prompt, ansiReset, ansiYellow, defaultVal, ansiReset)
	} else {
		fmt.Printf("%s%s%s: ", ansiCyan, prompt, ansiReset)
	}
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultVal
	}
	return line
}

func readYesNo(reader *bufio.Reader, prompt string, defaultYes bool) bool {
	hint := "y/N"
	if defaultYes {
		hint = "Y/n"
	}
	fmt.Printf("%s%s (%s)%s: ", ansiCyan, prompt, hint, ansiReset)
	line, _ := reader.ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	if ans == "" {
		return defaultYes
	}
	return ans == "y" || ans == "ya" || ans == "yes"
}

func readPort(reader *bufio.Reader, prompt string, defaultPort int) int {
	for {
		raw := readLine(reader, prompt, strconv.Itoa(defaultPort))
		p, err := strconv.Atoi(raw)
		if err == nil && p >= 1 && p <= 65535 {
			return p
		}
		fmt.Printf("%sPort harus angka antara 1 sampai 65535.%s\n", ansiRed, ansiReset)
	}
}

func waitEnter(reader *bufio.Reader) {
	fmt.Printf("\n%sTekan Enter untuk kembali ke menu...%s", ansiDim, ansiReset)
	_, _ = reader.ReadString('\n')
}

func runTUIWizard(initialPort int, initialDataDir string) (runNow bool, runPort int, runDataDir string) {
	reader := bufio.NewReader(os.Stdin)

	for {
		snap := gatherSnapshot()
		if initialPort > 0 && snap.InstalledVer == "" {
			snap.Config.Port = initialPort
		}
		if initialDataDir != "" && snap.InstalledVer == "" {
			snap.Config.DataDir = initialDataDir
		}

		fmt.Print("\033[H\033[2J")
		tuiBox("DOMPETMUNGIL "+appVersion+" - WIZARD INSTALASI & PENGATURAN", "All-in-One Go Binary (Tanpa git clone, Hemat RAM < 20MB)")

		ramText := "Tidak terdeteksi"
		if snap.TotalRamMB > 0 {
			ramText = fmt.Sprintf("%d MB bebas / %d MB total", snap.AvailRamMB, snap.TotalRamMB)
		}
		svcText := ansiYellow + "Belum terpasang" + ansiReset
		if snap.ServiceActive {
			svcText = ansiGreen + "AKTIF (" + snap.InstalledVer + ")" + ansiReset
		} else if snap.InstalledVer != "" {
			svcText = ansiRed + "TERPASANG / NONAKTIF (" + snap.InstalledVer + ")" + ansiReset
		}

		fmt.Printf("\n  CPU / Arch     : %s%s%s\n", ansiBold, snap.Arch, ansiReset)
		fmt.Printf("  Memori RAM     : %s\n", ramText)
		fmt.Printf("  Status Service : %s\n", svcText)
		fmt.Printf("  Konfigurasi    : Port %s%d%s | Data: %s%s%s\n",
			ansiBold, snap.Config.Port, ansiReset,
			ansiDim, snap.Config.DataDir, ansiReset)
		if snap.Config.EnableBackup && snap.Config.RcloneRemote != "" {
			fmt.Printf("  Backup rclone  : %sAktif (%s)%s\n", ansiGreen, snap.Config.RcloneRemote, ansiReset)
		} else if len(snap.RcloneRemotes) > 0 {
			fmt.Printf("  Backup rclone  : %sSiap (%s)%s\n", ansiCyan, strings.Join(snap.RcloneRemotes, ", "), ansiReset)
		}
		if len(snap.LanIPs) > 0 {
			fmt.Printf("  Akses LAN      : %shttp://%s:%d%s\n", ansiGreen, snap.LanIPs[0], snap.Config.Port, ansiReset)
		}

		fmt.Printf("\n%sPilih Tindakan:%s\n", ansiBold, ansiReset)
		fmt.Println("  [1] Pasang / Perbarui Service Systemd (Instalasi Otomatis)")
		fmt.Println("  [2] Ubah Port & Folder Data (Restart Otomatis)")
		fmt.Println("  [3] Atur Backup Cloud Otomatis (rclone)")
		fmt.Println("  [4] Cek Status Service & Log Terakhir")
		fmt.Println("  [5] Jalankan Server Langsung Sekarang (Mode Sekali Jalan)")
		fmt.Println("  [6] Hapus Instalasi Service (Uninstall / Purge)")
		fmt.Println("  [7] Setup Admin Aplikasi & Master Bridge (Bumiayu Hall)")
		fmt.Println("  [0] Keluar")

		choice := readLine(reader, "\nMasukkan pilihan [0-7]", "1")

		switch choice {
		case "1":
			if os.Geteuid() != 0 {
				fmt.Printf("\n%s[!] Memasang service systemd memerlukan akses root.%s\n", ansiRed, ansiReset)
				fmt.Printf("Jalankan ulang dengan: %ssudo %s -tui%s\n", ansiBold, os.Args[0], ansiReset)
				waitEnter(reader)
				continue
			}
			fmt.Println()
			installDir := strings.TrimRight(readLine(reader, "Folder instalasi aplikasi", snap.Config.InstallDir), "/")
			defaultData := filepath.Join(installDir, "data")
			if snap.Config.DataDir != "" && strings.HasPrefix(snap.Config.DataDir, installDir) {
				defaultData = snap.Config.DataDir
			}
			dataDir := strings.TrimRight(readLine(reader, "Folder penyimpanan database & kunci", defaultData), "/")
			port := readPort(reader, "Port web server PWA", snap.Config.Port)

			enableBackup := snap.Config.EnableBackup
			remoteName := snap.Config.RcloneRemote
			if len(snap.RcloneRemotes) > 0 {
				fmt.Printf("\n%sTerdeteksi remote rclone: %s%s\n", ansiGreen, strings.Join(snap.RcloneRemotes, ", "), ansiReset)
				if readYesNo(reader, "Aktifkan backup harian otomatis ke rclone?", true) {
					enableBackup = true
					defRem := remoteName
					if defRem == "" {
						defRem = snap.RcloneRemotes[0]
					}
					remoteName = readLine(reader, "Nama remote rclone (misal gdrive:)", defRem)
				} else {
					enableBackup = false
					remoteName = ""
				}
			}

			cfg := installConfig{
				InstallDir:   installDir,
				DataDir:      dataDir,
				Port:         port,
				EnableBackup: enableBackup,
				RcloneRemote: remoteName,
			}
			if err := performInstall(cfg); err != nil {
				fmt.Printf("\n%sGagal memasang: %v%s\n", ansiRed, err, ansiReset)
			} else if len(snap.LanIPs) > 0 {
				fmt.Printf("%sBuka di HP/Browser: http://%s:%d%s\n", ansiGreen, snap.LanIPs[0], port, ansiReset)
			}
			waitEnter(reader)

		case "2":
			if os.Geteuid() != 0 {
				fmt.Printf("\n%s[!] Mengubah konfigurasi service memerlukan sudo.%s\n", ansiRed, ansiReset)
				waitEnter(reader)
				continue
			}
			if snap.InstalledVer == "" {
				fmt.Printf("\n%sService belum terpasang. Pilih menu [1] terlebih dahulu.%s\n", ansiYellow, ansiReset)
				waitEnter(reader)
				continue
			}
			cfg := snap.Config
			cfg.Port = readPort(reader, "Port web server baru", cfg.Port)
			cfg.DataDir = strings.TrimRight(readLine(reader, "Folder data baru", cfg.DataDir), "/")
			if err := performInstall(cfg); err != nil {
				fmt.Printf("\n%sGagal memperbarui konfigurasi: %v%s\n", ansiRed, err, ansiReset)
			}
			waitEnter(reader)

		case "3":
			if os.Geteuid() != 0 {
				fmt.Printf("\n%s[!] Mengatur timer backup memerlukan sudo.%s\n", ansiRed, ansiReset)
				waitEnter(reader)
				continue
			}
			if len(snap.RcloneRemotes) == 0 {
				fmt.Printf("\n%srclone belum terpasang atau belum memiliki remote.%s\n", ansiYellow, ansiReset)
				fmt.Println("Pasang & login rclone terlebih dahulu (`rclone config`), lalu buka menu ini lagi.")
				waitEnter(reader)
				continue
			}
			fmt.Printf("\nRemote tersedia: %s%s%s\n", ansiCyan, strings.Join(snap.RcloneRemotes, ", "), ansiReset)
			cfg := snap.Config
			if readYesNo(reader, "Aktifkan backup otomatis harian jam 02:00 ke rclone?", true) {
				defRem := cfg.RcloneRemote
				if defRem == "" {
					defRem = snap.RcloneRemotes[0]
				}
				cfg.RcloneRemote = readLine(reader, "Nama remote rclone", defRem)
				cfg.EnableBackup = true
				if err := setupRcloneBackup(cfg); err != nil {
					fmt.Printf("\n%sGagal mengatur backup: %v%s\n", ansiRed, err, ansiReset)
				} else {
					_ = saveInstallConfig(cfg)
					fmt.Printf("%sBackup harian aktif ke %s (database + secret.key).%s\n", ansiGreen, cfg.RcloneRemote, ansiReset)
					if readYesNo(reader, "Jalankan uji coba backup sekarang?", false) {
						out, err := exec.Command("/usr/local/bin/keuangan-backup.sh").CombinedOutput()
						if err != nil {
							fmt.Printf("%sBackup gagal: %v\n%s%s\n", ansiRed, err, string(out), ansiReset)
						} else {
							fmt.Printf("%sUji coba backup berhasil!%s\n", ansiGreen, ansiReset)
						}
					}
				}
			} else {
				cfg.EnableBackup = false
				cfg.RcloneRemote = ""
				disableRcloneBackup()
				_ = saveInstallConfig(cfg)
				fmt.Printf("%sBackup otomatis dinonaktifkan.%s\n", ansiYellow, ansiReset)
			}
			waitEnter(reader)

		case "4":
			fmt.Printf("\n%s--- Status Service %s ---%s\n", ansiBold, defaultService, ansiReset)
			out, _ := exec.Command("systemctl", "status", defaultService, "--no-pager", "-n", "8").CombinedOutput()
			fmt.Println(string(out))
			if len(snap.LanIPs) > 0 {
				fmt.Println("URL Akses Jaringan Lokal:")
				for _, ip := range snap.LanIPs {
					fmt.Printf("  - http://%s:%d\n", ip, snap.Config.Port)
				}
			}
			waitEnter(reader)

		case "5":
			port := readPort(reader, "Port server sementara", snap.Config.Port)
			dataDir := readLine(reader, "Folder data (kosong = deteksi otomatis)", "")
			return true, port, dataDir

		case "6":
			if os.Geteuid() != 0 {
				fmt.Printf("\n%s[!] Menghapus service systemd memerlukan sudo.%s\n", ansiRed, ansiReset)
				waitEnter(reader)
				continue
			}
			fmt.Printf("\n%sPilih mode hapus:%s\n", ansiYellow, ansiReset)
			fmt.Println("  [1] Hapus service saja (database & kunci enkripsi TETAP AMAN)")
			fmt.Println("  [2] Hapus total beserta seluruh database & secret.key (-purge)")
			fmt.Println("  [0] Batal")
			sub := readLine(reader, "Pilihan", "0")
			if sub == "1" {
				runSelfUninstall(false)
				waitEnter(reader)
			} else if sub == "2" {
				confirm := readLine(reader, "Ketik HAPUS untuk konfirmasi penghapusan permanen data", "")
				if confirm == "HAPUS" {
					runSelfUninstall(true)
				} else {
					fmt.Println("Dibatalkan.")
				}
				waitEnter(reader)
			}

		case "7":
			fmt.Println("\n--- Setup Admin Aplikasi & Master Bridge (Bumiayu Hall) ---")
			fmt.Println("Akun Admin Aplikasi terpisah dari akun keuangan pribadi dan TIDAK memiliki hak root/server.")
			dataDir := snap.Config.DataDir
			if dataDir == "" {
				dataDir = readLine(reader, "Folder data DompetMungil", filepath.Join(snap.Config.InstallDir, "data"))
			}
			selfExe, err := os.Executable()
			if err != nil {
				selfExe = os.Args[0]
			}
			if readYesNo(reader, "Buat atau perbarui akun Admin Aplikasi sekarang?", true) {
				admUser := readLine(reader, "Username Admin Aplikasi", "admin_dm")
				admPass := readLine(reader, "Kata sandi Admin Aplikasi (min. 4 karakter)", "")
				admMax := readLine(reader, "Batas maksimal pemegang lencana Admin", "3")
				if admPass != "" {
					cmd := exec.Command(selfExe, "-data-dir", dataDir, "-setup-admin", "-admin-username", admUser, "-admin-password", admPass, "-max-app-admins", admMax)
					cmd.Stdout = os.Stdout
					cmd.Stderr = os.Stderr
					_ = cmd.Run()
				}
			}
			if readYesNo(reader, "Buat Master Bridge Token untuk Bumiayu Hall sekarang?", false) {
				label := readLine(reader, "Label Master Token", "Bumiayu Hall")
				cmd := exec.Command(selfExe, "-data-dir", dataDir, "-bridge-master-create", label)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				_ = cmd.Run()
			}
			waitEnter(reader)

		case "0", "q", "exit":
			fmt.Println("Sampai jumpa!")
			return false, 0, ""

		default:
			fmt.Printf("%sPilihan tidak dikenali.%s\n", ansiRed, ansiReset)
		}
	}
}
