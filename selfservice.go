package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const appVersion = "V 04.00.000"

const (
	defaultInstallDir = "/opt/keuangan-keluarga"
	defaultService    = "keuangan-keluarga"
	configDir         = "/etc/keuangan-keluarga"
	backupScriptPath  = "/usr/local/bin/keuangan-backup.sh"
)

type installConfig struct {
	InstallDir   string
	DataDir      string
	Port         int
	EnableBackup bool
	RcloneRemote string
}

func loadInstallConfig() installConfig {
	cfg := installConfig{
		InstallDir: defaultInstallDir,
		DataDir:    filepath.Join(defaultInstallDir, "data"),
		Port:       1100,
	}
	raw, err := os.ReadFile(filepath.Join(configDir, "config.env"))
	if err != nil {
		return cfg
	}
	for _, line := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		v = strings.Trim(v, `"' `)
		switch k {
		case "APP_DIR":
			if strings.HasPrefix(v, "/") {
				cfg.InstallDir = strings.TrimRight(v, "/")
			}
		case "DATA_DIR":
			if strings.HasPrefix(v, "/") {
				cfg.DataDir = strings.TrimRight(v, "/")
			}
		case "PORT":
			if p, err := strconv.Atoi(v); err == nil && p > 0 && p <= 65535 {
				cfg.Port = p
			}
		case "ENABLE_BACKUP":
			cfg.EnableBackup = v == "yes" || v == "true" || v == "1"
		case "RCLONE_REMOTE":
			cfg.RcloneRemote = v
		}
	}
	return cfg
}

func saveInstallConfig(cfg installConfig) error {
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return err
	}
	enableStr := "no"
	if cfg.EnableBackup {
		enableStr = "yes"
	}
	content := fmt.Sprintf("PORT=%d\nAPP_DIR=%s\nDATA_DIR=%s\nENABLE_BACKUP=%s\nRCLONE_REMOTE=%s\nVERSION=%s\n",
		cfg.Port, cfg.InstallDir, cfg.DataDir, enableStr, cfg.RcloneRemote, appVersion)
	return os.WriteFile(filepath.Join(configDir, "config.env"), []byte(content), 0600)
}

func performInstall(cfg installConfig) error {
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("gagal mendeteksi lokasi binary: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = resolved
	}

	if cfg.InstallDir == "" {
		cfg.InstallDir = defaultInstallDir
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(cfg.InstallDir, "data")
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		cfg.Port = 1100
	}
	targetBin := filepath.Join(cfg.InstallDir, defaultService)

	if err := os.MkdirAll(cfg.InstallDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori %s: %w", cfg.InstallDir, err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0700); err != nil {
		return fmt.Errorf("gagal membuat direktori data %s: %w", cfg.DataDir, err)
	}

	_ = exec.Command("systemctl", "stop", defaultService).Run()

	if filepath.Clean(execPath) != filepath.Clean(targetBin) {
		src, err := os.Open(execPath)
		if err != nil {
			return fmt.Errorf("gagal membaca binary sumber: %w", err)
		}
		defer src.Close()

		tmpBin := targetBin + ".tmp"
		dst, err := os.OpenFile(tmpBin, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return fmt.Errorf("gagal menulis binary ke %s: %w", tmpBin, err)
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			return fmt.Errorf("gagal menyalin binary: %w", err)
		}
		dst.Close()
		if err := os.Rename(tmpBin, targetBin); err != nil {
			return fmt.Errorf("gagal memindahkan binary ke %s: %w", targetBin, err)
		}
	}

	_ = os.WriteFile(filepath.Join(cfg.InstallDir, ".version"), []byte(appVersion+"\n"), 0644)
	if err := saveInstallConfig(cfg); err != nil {
		return fmt.Errorf("gagal menyimpan konfigurasi: %w", err)
	}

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
`, appVersion, cfg.InstallDir, targetBin, cfg.Port, cfg.DataDir)

	unitPath := filepath.Join("/etc/systemd/system", defaultService+".service")
	if err := os.WriteFile(unitPath, []byte(unitContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis unit systemd %s: %w", unitPath, err)
	}

	for _, args := range [][]string{
		{"daemon-reload"},
		{"enable", "--now", defaultService},
	} {
		if out, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("gagal menjalankan systemctl %v: %w (%s)", args, err, string(out))
		}
	}

	if cfg.EnableBackup && cfg.RcloneRemote != "" {
		if err := setupRcloneBackup(cfg); err != nil {
			fmt.Printf("Peringatan: service aktif, namun setup backup rclone gagal: %v\n", err)
		}
	}

	fmt.Printf("\nDompetMungil %s berhasil dipasang & dijalankan!\n", appVersion)
	fmt.Printf("- Binary  : %s\n", targetBin)
	fmt.Printf("- Data    : %s\n", cfg.DataDir)
	fmt.Printf("- Port    : %d\n", cfg.Port)
	fmt.Printf("- Service : %s.service (aktif otomatis saat boot)\n", defaultService)
	return nil
}

func setupRcloneBackup(cfg installConfig) error {
	remote := strings.TrimRight(cfg.RcloneRemote, "/")
	if !strings.Contains(remote, ":") {
		remote += ":"
	}
	script := fmt.Sprintf(`#!/bin/bash
set -e
DATA_DIR="%s"
REMOTE="%s/dompetmungil-backup"
TMP_DIR="/tmp/dm_backup_$$"
mkdir -p "$TMP_DIR"
trap 'rm -rf "$TMP_DIR"' EXIT
if [ -f "$DATA_DIR/data.db" ]; then
  cp "$DATA_DIR/data.db" "$TMP_DIR/data.db"
fi
if [ -f "$DATA_DIR/secret.key" ]; then
  cp "$DATA_DIR/secret.key" "$TMP_DIR/secret.key"
fi
rclone copy "$TMP_DIR" "$REMOTE" --quiet
`, cfg.DataDir, remote)

	if err := os.WriteFile(backupScriptPath, []byte(script), 0700); err != nil {
		return err
	}

	svcUnit := fmt.Sprintf(`[Unit]
Description=Cadangan Harian DompetMungil ke Cloud (rclone)

[Service]
Type=oneshot
ExecStart=%s
`, backupScriptPath)
	timerUnit := `[Unit]
Description=Jadwal Cadangan Harian DompetMungil (02:00)

[Timer]
OnCalendar=*-*-* 02:00:00
Persistent=true

[Install]
WantedBy=timers.target
`
	if err := os.WriteFile("/etc/systemd/system/keuangan-backup.service", []byte(svcUnit), 0644); err != nil {
		return err
	}
	if err := os.WriteFile("/etc/systemd/system/keuangan-backup.timer", []byte(timerUnit), 0644); err != nil {
		return err
	}
	_ = exec.Command("systemctl", "daemon-reload").Run()
	if out, err := exec.Command("systemctl", "enable", "--now", "keuangan-backup.timer").CombinedOutput(); err != nil {
		return fmt.Errorf("%w (%s)", err, string(out))
	}
	return nil
}

func disableRcloneBackup() {
	_ = exec.Command("systemctl", "stop", "keuangan-backup.timer").Run()
	_ = exec.Command("systemctl", "disable", "keuangan-backup.timer").Run()
	_ = os.Remove("/etc/systemd/system/keuangan-backup.service")
	_ = os.Remove("/etc/systemd/system/keuangan-backup.timer")
	_ = os.Remove(backupScriptPath)
	_ = exec.Command("systemctl", "daemon-reload").Run()
}

func runSelfInstall(port int, customDataDir string) {
	if os.Geteuid() != 0 {
		log.Fatalf("Perlu hak akses root untuk memasang service systemd. Jalankan: sudo %s -install -port %d", os.Args[0], port)
	}
	cfg := loadInstallConfig()
	if port > 0 {
		cfg.Port = port
	}
	if customDataDir != "" {
		cfg.DataDir = customDataDir
	}
	if err := performInstall(cfg); err != nil {
		log.Fatalf("Gagal memasang service: %v", err)
	}
}

func runSelfUninstall(purge bool) {
	if os.Geteuid() != 0 {
		log.Fatalf("Perlu hak akses root untuk menghapus service systemd. Jalankan: sudo %s -uninstall", os.Args[0])
	}

	_ = exec.Command("systemctl", "stop", defaultService).Run()
	_ = exec.Command("systemctl", "disable", defaultService).Run()
	disableRcloneBackup()

	_ = os.Remove("/etc/systemd/system/" + defaultService + ".service")
	_ = exec.Command("systemctl", "daemon-reload").Run()
	_ = os.Remove("/usr/local/bin/" + defaultService)

	if purge {
		_ = os.RemoveAll(defaultInstallDir)
		_ = os.RemoveAll(configDir)
		fmt.Println("DompetMungil dan seluruh data lokal di server berhasil dihapus bersih.")
	} else {
		_ = os.Remove(filepath.Join(defaultInstallDir, defaultService))
		_ = os.Remove(filepath.Join(defaultInstallDir, ".version"))
		fmt.Printf("Service DompetMungil dihentikan dan dihapus.\nFolder data tetap disimpan aman di %s/data (gunakan -uninstall -purge untuk menghapus data).\n", defaultInstallDir)
	}
}
