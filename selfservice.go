package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const appVersion = "V 03.00.002"

const (
	defaultInstallDir = "/opt/keuangan-keluarga"
	defaultService    = "keuangan-keluarga"
)

func runSelfInstall(port int, customDataDir string) {
	if os.Geteuid() != 0 {
		log.Fatalf("Perlu hak akses root untuk memasang service systemd. Jalankan: sudo %s -install -port %d", os.Args[0], port)
	}

	execPath, err := os.Executable()
	if err != nil {
		log.Fatalf("Gagal mendeteksi lokasi binary: %v", err)
	}
	if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = resolved
	}

	installDir := defaultInstallDir
	dataDir := customDataDir
	if dataDir == "" {
		dataDir = filepath.Join(installDir, "data")
	}
	targetBin := filepath.Join(installDir, defaultService)

	if err := os.MkdirAll(installDir, 0755); err != nil {
		log.Fatalf("Gagal membuat direktori %s: %v", installDir, err)
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		log.Fatalf("Gagal membuat direktori data %s: %v", dataDir, err)
	}

	// Stop service jika sudah terpasang sebelumnya agar binary bisa ditimpa
	_ = exec.Command("systemctl", "stop", defaultService).Run()

	if filepath.Clean(execPath) != filepath.Clean(targetBin) {
		src, err := os.Open(execPath)
		if err != nil {
			log.Fatalf("Gagal membaca binary sumber: %v", err)
		}
		defer src.Close()

		tmpBin := targetBin + ".tmp"
		dst, err := os.OpenFile(tmpBin, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			log.Fatalf("Gagal menulis binary ke %s: %v", tmpBin, err)
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			log.Fatalf("Gagal menyalin binary: %v", err)
		}
		dst.Close()
		if err := os.Rename(tmpBin, targetBin); err != nil {
			log.Fatalf("Gagal memindahkan binary ke %s: %v", targetBin, err)
		}
	}

	_ = os.WriteFile(filepath.Join(installDir, ".version"), []byte(appVersion+"\n"), 0644)

	unitContent := fmt.Sprintf(`[Unit]
Description=DompetMungil - Pengelola Keuangan Keluarga (%s)
After=network.target

[Service]
Type=simple
WorkingDirectory=%s
ExecStart=%s -port %d -data-dir %s
Restart=always
RestartSec=3
OOMScoreAdjust=-500

[Install]
WantedBy=multi-user.target
`, appVersion, installDir, targetBin, port, dataDir)

	unitPath := filepath.Join("/etc/systemd/system", defaultService+".service")
	if err := os.WriteFile(unitPath, []byte(unitContent), 0644); err != nil {
		log.Fatalf("Gagal menulis unit systemd %s: %v", unitPath, err)
	}

	for _, args := range [][]string{
		{"daemon-reload"},
		{"enable", "--now", defaultService},
	} {
		if out, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
			log.Fatalf("Gagal menjalankan systemctl %v: %v\n%s", args, err, string(out))
		}
	}

	fmt.Printf("\nDompetMungil %s berhasil dipasang & dijalankan!\n", appVersion)
	fmt.Printf("- Binary  : %s\n", targetBin)
	fmt.Printf("- Data    : %s\n", dataDir)
	fmt.Printf("- Service : %s.service (aktif otomatis saat boot)\n", defaultService)
	fmt.Printf("- Akses   : http://IP_SERVER_ANDA:%d\n\n", port)
}

func runSelfUninstall(purge bool) {
	if os.Geteuid() != 0 {
		log.Fatalf("Perlu hak akses root untuk menghapus service systemd. Jalankan: sudo %s -uninstall", os.Args[0])
	}

	_ = exec.Command("systemctl", "stop", defaultService).Run()
	_ = exec.Command("systemctl", "disable", defaultService).Run()
	_ = exec.Command("systemctl", "stop", "keuangan-backup.timer").Run()
	_ = exec.Command("systemctl", "disable", "keuangan-backup.timer").Run()

	for _, unit := range []string{
		"/etc/systemd/system/" + defaultService + ".service",
		"/etc/systemd/system/keuangan-backup.service",
		"/etc/systemd/system/keuangan-backup.timer",
	} {
		_ = os.Remove(unit)
	}
	_ = exec.Command("systemctl", "daemon-reload").Run()
	_ = os.Remove("/usr/local/bin/keuangan-backup.sh")
	_ = os.Remove("/usr/local/bin/" + defaultService)

	if purge {
		_ = os.RemoveAll(defaultInstallDir)
		_ = os.RemoveAll("/etc/" + defaultService)
		fmt.Println("DompetMungil dan seluruh data lokal di server berhasil dihapus bersih.")
	} else {
		_ = os.Remove(filepath.Join(defaultInstallDir, defaultService))
		_ = os.Remove(filepath.Join(defaultInstallDir, ".version"))
		fmt.Printf("Service DompetMungil dihentikan dan dihapus.\nFolder data tetap disimpan aman di %s/data (gunakan -uninstall -purge untuk menghapus data).\n", defaultInstallDir)
	}
}
