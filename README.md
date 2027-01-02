# DompetMungil (V 04.04.002)

Aplikasi pengelola keuangan pribadi dan keluarga bergaya **Zest Fresh Botanical** yang segar, ekspresif, cepat, dan dirancang untuk berjalan baik secara **100% Lokal di Browser (IndexedDB)** maupun di **Server Hemat Daya (Odroid C2 / STB HG680P / VPS)** dalam **satu file binary tunggal** (*all-in-one static binary*).

**Skema Penomoran Versi (`V XX.YY.ZZZ`):**
- `XX`: Major update (perombakan arsitektur atau tampilan besar)
- `YY`: Minor update (penambahan fitur baru)
- `ZZZ`: Bug fix dan perbaikan kecil

Seluruh aset web app (Svelte 5 + Tailwind CSS + SheetJS + PDF.js + font lokal), server Go, serta **Wizard TUI interaktif** sudah tertanam di dalam 1 file binary sehingga **tidak perlu `git clone`, tidak perlu NodeJS, dan tidak perlu koneksi internet eksternal saat berjalan**.

---

## Fitur Utama

1. **Tampilan Zest Fresh Botanical & 5 Studio SVG Mascots**:
   - Mode Terang & Starlight Zest Gelap kontras WCAG AA, dock seluler 5 tombol (4 menu + tombol `+` tengah) dengan animasi spring pill yang bergeser mengikuti menu aktif, serta 5 maskot vektor studio berlapis dengan animasi reaksi ekspresif.
2. **Ghost Input & Auto-Format Ribuan (`1.000`)**:
   - Seluruh kolom nominal otomatis memformat `1000` -> `1.000` secara real-time saat mengetik, ditambah baris **Catat Cepat Ghost Input** di Beranda dengan prediksi auto-complete nama merchant (`Tab`) dan tebakan kategori otomatis.
3. **Kalender Mingguan/Bulanan & Grafik Naik-Turun Pemasukan vs Pengeluaran**:
   - Strip kalender 7 hari yang menampilkan masuk-keluar harian dan dapat diperluas menjadi kalender 1 bulan penuh (lengkap dengan navigasi antar-bulan dan catat transaksi langsung di tanggal tertentu), serta grafik tren Pemasukan vs Pengeluaran lengkap dengan indikator naik/turun.
4. **All-in-One Single Binary + Wizard TUI Bawaan (Tanpa `git clone`)**:
   - Cukup unduh 1 file binary sesuai arsitektur perangkat, lalu jalankan `sudo ./dompetmungil -tui` untuk membuka **Wizard TUI interaktif** (cek RAM/CPU, pasang service `systemd`, ubah port & folder data, atur backup cloud `rclone`, cek log/IP LAN, hingga uninstall).
5. **Pemilah Pengeluaran Cerdas 5 Lapisan & Pembaca Mutasi Bank Indonesia**:
   - Mendukung CSV, Excel (`.xlsx`/`.xls`), PDF e-Statement ber-password, serta tempel teks untuk BCA, BRI/BRImo, Mandiri/Livin, BNI/wondr, BSI, Jago, SeaBank, GoPay, OVO, DANA, dan ShopeePay dengan *auto-learning* dari koreksi pengguna.
6. **Popup Catatan Rilis & Tutorial Interaktif 10 Misi**:
   - Otomatis menampilkan **Catatan Rilis** (lengkap dengan tab Riwayat Rilis) saat update versi, atau info pengenalan ramah saat instalasi baru. Tekan ikon **`?`** di header kapan saja untuk mengikuti panduan spotlight 10 misi bersama maskot pilihanmu, dan klik badge versi untuk membuka ulang Catatan Rilis.

---

## Diagram Kerja Sistem

```mermaid
flowchart TB
    User["Pengguna (Desktop / Mobile PWA)"] --> UI["Antarmuka Web (Svelte 5 + Tailwind)"]

    subgraph SmartEngine["Otak Pemilah Mutasi 100% Lokal"]
        direction TB
        Parser["Parser Mutasi: CSV / Excel / PDF / Teks"] --> L1["Lapis 1: Bersihkan Kode Bank & Ekstrak Merchant"]
        L1 --> L2["Lapis 2: Deteksi Transfer Antar-Dompet Sendiri"]
        L2 --> L3["Lapis 3: Skor Multi-Sinyal (Memori + Aturan + Naive Bayes + Konteks)"]
        L3 --> Review["Pratinjau Cerdas & Koreksi Pengguna"]
        Review -->|"Koreksi Kategori"| L4["Lapis 4: Auto-Learning Bobot Merchant"]
        L4 -.-> L3
    end

    UI -->|"Unggah / Tempel Mutasi"| Parser
    Review -->|"Simpan Batch"| StorageChoice{"Mode Penyimpanan"}

    StorageChoice -->|"Mode Lokal (Tanpa Server)"| IDB["IndexedDB Browser"]
    StorageChoice -->|"Mode Server (Opsional)"| GoAPI["Server Go (:1100 / Custom Port)"]

    subgraph Server["1 File Binary Go Ultra-Ringan (RAM < 20MB)"]
        GoAPI --> Crypto["Enkripsi AES-256-GCM"]
        Crypto --> SQLite["SQLite WAL (data.db + secret.key)"]
    end
```

---

## Panduan Instalasi (Installing): Tanpa `git clone`

### 1. Cara Paling Mudah: Unduh 1 File Binary Rilis & Buka Wizard TUI
Login ke terminal Linux / Odroid C2 / STB HG680P / VPS Anda, lalu unduh 1 file sesuai arsitektur CPU:

- **ARM64 (Odroid C2 / STB HG680P / Raspberry Pi 64-bit)**:
  ```bash
  curl -L https://github.com/faisalfa123/DompetMungil/releases/latest/download/keuangan-server-linux-aarch64 -o dompetmungil
  chmod +x dompetmungil
  ```
- **ARMv7 (STB 32-bit / Raspberry Pi 32-bit)**:
  ```bash
  curl -L https://github.com/faisalfa123/DompetMungil/releases/latest/download/keuangan-server-linux-armv7l -o dompetmungil
  chmod +x dompetmungil
  ```
- **AMD64 / x86_64 (PC / Laptop Linux / VPS)**:
  ```bash
  curl -L https://github.com/faisalfa123/DompetMungil/releases/latest/download/keuangan-server-linux-x86_64 -o dompetmungil
  chmod +x dompetmungil
  ```

Setelah diunduh, pilih salah satu cara berikut:

- **A. Buka Wizard TUI Interaktif (Direkomendasikan):**
  ```bash
  sudo ./dompetmungil -tui
  ```
  Di dalam Wizard TUI Anda bisa mengatur folder instalasi, folder data, port web, backup cloud `rclone`, mengecek IP akses LAN, hingga uninstall dengan tampilan menu terminal yang rapi.
- **B. Pasang Otomatis Tanpa Interaksi (`-install -y`):**
  ```bash
  sudo ./dompetmungil -install -y -port 1100
  ```
- **C. Langsung Jalankan Sekali Jalan:**
  ```bash
  ./dompetmungil -port 1100
  ```

### 2. Cara Instan di Browser (Tanpa Server)
Buka halaman web app (misalnya GitHub Pages) di browser HP atau desktop, lalu pilih **"Mode Lokal (Tanpa Akun)"**.

### 3. Build dari Source (Opsional untuk Developer)
```bash
cd frontend && npm install && npm test && npm run build
cd .. && CGO_ENABLED=0 go build -ldflags="-s -w" -o dompetmungil .
```

---

## Panduan Menghapus (Removing / Uninstall)

Cukup jalankan perintah bawaan dari binary:

- **Hapus service saja (database & `secret.key` tetap aman di `/opt/keuangan-keluarga/data`):**
  ```bash
  sudo /opt/keuangan-keluarga/keuangan-keluarga -uninstall
  ```
- **Hapus total beserta seluruh database dan kunci enkripsi:**
  ```bash
  sudo /opt/keuangan-keluarga/keuangan-keluarga -uninstall -purge
  ```

Jika Anda menggunakan **Mode Lokal di Browser**, Anda cukup menekan **Reset Data Lokal** di halaman **Pengaturan**.

---

## Perintah Berguna di Server

- **Mengecek Status Service:**
  ```bash
  systemctl status keuangan-keluarga
  ```
- **Melihat Log Server:**
  ```bash
  journalctl -u keuangan-keluarga -f
  ```
- **Restart Aplikasi:**
  ```bash
  sudo systemctl restart keuangan-keluarga
  ```

---

## REST JSON Bridge API (Integrasi Bumiayu Hall)

DompetMungil menyediakan Bridge API lokal di bawah prefix `/api/bridge/v1/` agar Asisten AI Bumiayu Hall dapat membaca ringkasan keuangan dan menyimpan transaksi setelah konfirmasi pengguna (*Human-in-the-Loop*). Seluruh endpoint `/api/v1/*` lama tetap tidak berubah.

- **Autentikasi Scoped Token (`X-Bridge-Token`)**: Format token `bhb_<random-32-byte-base64url>` hanya ditampilkan sekali saat pembuatan. Database SQLite (`bridge_tokens`) hanya menyimpan hash **SHA-256** dan memvalidasinya secara *constant-time*.
- **Kepemilikan Akun & Dompet Default**: Token terikat ke `owner_user_id`, `owner_username`, `owner_role`, dan `default_account_id` opsional. Transaksi yang disimpan lewat Bridge tercatat atas `owner_user_id` asli (fallback `bridge:<token_id>` hanya untuk token lama tanpa owner), memakai `default_account_id` bila `account_id` tidak dikirim, dan memfilter `/summary` khusus transaksi milik sendiri saat `owner_role` adalah `anak`.
- **Idempotency**: `POST /api/bridge/v1/transactions` mendukung header `Idempotency-Key` atau field `client_tx_id` (disimpan di `bridge_idempotency` minimal 30 hari). Permintaan ulang mengembalikan `200 OK` dengan `"idempotent_replay": true` tanpa menduplikasi transaksi.
- **CORS Lokal**: Mengizinkan origin `localhost`, `127.0.0.1`, `192.168.*.*`, `100.*.*.*`, dan daftar env `BRIDGE_ALLOWED_ORIGINS` (dipisah koma). Origin publik tak dikenal ditolak secara default (`403`).

### Daftar Endpoint
| Endpoint | Auth / Scope | Keterangan |
|---|---|---|
| `POST /api/bridge/v1/tokens` | `X-Auth-Token` | Buat token per-akun (`read`/`write`; scope `admin` ditolak `403`) |
| `GET /api/bridge/v1/tokens` | `X-Auth-Token` | Daftar token dengan metadata `is_master`, pemilik, dan dompet default |
| `DELETE /api/bridge/v1/tokens/{id}` | `X-Auth-Token` | Cabut token (token Master wajib sesi/lencana Admin Aplikasi) |
| `GET /api/bridge/v1/health` | `read`/`write`/`admin` | Cek status Bridge API (`is_master`, `users_count` untuk Master) |
| `GET /api/bridge/v1/users` | `admin` | Daftar akun terdaftar tanpa `password_hash` (khusus Master Bridge) |
| `POST /api/bridge/v1/users/verify` | `admin` | Verifikasi username/account_id dan kata sandi Argon2id constant-time |
| `GET /api/bridge/v1/accounts` | `read` | Daftar akun/dompet (`id`, `name`, `type`, `balance`) |
| `GET /api/bridge/v1/categories` | `read` | Daftar kategori (`id`, `name`, `type`) |
| `GET /api/bridge/v1/summary?month=YYYY-MM` | `read` | Ringkasan `overview` dan 10 transaksi terakhir (Master wajib `X-Bridge-Account-Id`) |
| `POST /api/bridge/v1/transactions` | `write` | Simpan transaksi (Master wajib `X-Bridge-Account-Id`, idempotency per akun) |

### Setup Admin Aplikasi & Master Bridge (CLI Terminal Server)
Akun Admin Aplikasi terpisah dari akun keuangan pribadi dan tidak memiliki hak root atau pengaturan server. Batas slot pemegang lencana Admin (`max_app_admins`, default `3`) hanya dapat diubah melalui terminal server:

```bash
# Buat akun Admin Aplikasi mandiri
./dompetmungil -data-dir /opt/dompetmungil/data -setup-admin

# Ubah batas maksimal pemegang lencana Admin Aplikasi
./dompetmungil -data-dir /opt/dompetmungil/data -set-max-app-admins 3

# Buat 1 Master Bridge Token khusus Bumiayu Hall (hanya tampil sekali)
./dompetmungil -data-dir /opt/dompetmungil/data -bridge-master-create "Bumiayu Hall"

# Lihat daftar Admin Aplikasi & token Bridge (tanpa secret/hash)
./dompetmungil -data-dir /opt/dompetmungil/data -app-admin-list
./dompetmungil -data-dir /opt/dompetmungil/data -bridge-token-list
./dompetmungil -data-dir /opt/dompetmungil/data -bridge-token-revoke bt_xxxxxxxx
```

---

## Lisensi

Proyek ini dilisensikan di bawah **GNU General Public License v3.0 (GPL-3.0)**.
