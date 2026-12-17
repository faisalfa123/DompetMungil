# DompetMungil (V 03.01.000)

Aplikasi pengelola keuangan pribadi dan keluarga bergaya **Warm Craft Editorial** yang ramah dipandang, cepat, dan dirancang untuk berjalan baik secara **100% Lokal di Browser (IndexedDB)** maupun di **Server Hemat Daya (Odroid C2 / STB HG680P / VPS)** dalam **satu file binary tunggal** (*all-in-one static binary*).

**Skema Penomoran Versi (`V XX.YY.ZZZ`):**
- `XX`: Major update (perombakan arsitektur atau tampilan besar)
- `YY`: Minor update (penambahan fitur baru)
- `ZZZ`: Bug fix dan perbaikan kecil

Seluruh aset web app (Svelte 5 + Tailwind CSS + SheetJS + PDF.js + font lokal), server Go, serta **Wizard TUI interaktif** sudah tertanam di dalam 1 file binary sehingga **tidak perlu `git clone`, tidak perlu NodeJS, dan tidak perlu koneksi internet eksternal saat berjalan**.

---

## Fitur Utama

1. **All-in-One Single Binary + Wizard TUI Bawaan (Tanpa `git clone`)**:
   - Cukup unduh 1 file binary sesuai arsitektur perangkat, lalu jalankan `sudo ./dompetmungil -tui` untuk membuka **Wizard TUI interaktif** (cek RAM/CPU, pasang service `systemd`, ubah port & folder data, atur backup cloud `rclone`, cek log/IP LAN, hingga uninstall).
2. **Langsung Pakai (Mode Lokal) atau Sinkron Server**:
   - Pengguna baru dapat langsung mencatat dan mengimpor mutasi di browser (IndexedDB) tanpa wajib login.
   - Jika terhubung ke server Go, seluruh catatan dienkripsi dengan **AES-256-GCM** di SQLite WAL (footprint RAM **< 20MB**).
3. **Pemilah Pengeluaran Cerdas 5 Lapisan (100% Lokal)**:
   - Membersihkan kode mutasi bank (`TRSF E-BANKING`, `FTSCY`, `QRIS`, `VA`) dan mengekstrak nama merchant bersih.
   - Mendeteksi top-up e-wallet dan transfer antar-dompet sendiri agar tidak terhitung ganda sebagai pengeluaran.
   - Menggabungkan aturan pengguna, konteks kanal/utilitas (misalnya `TARIK TUNAI ATM SPBU` masuk `Tarik Tunai ATM`, `INDOMARET TOKEN PLN` masuk `Listrik, Air & Internet`), Naive Bayes kosakata Indonesia, dan jadwal tagihan/gajian.
   - **Auto-Learning**: Setiap koreksi kategori oleh pengguna langsung diingat untuk transaksi berikutnya.
4. **Pembaca Mutasi Bank Indonesia**:
   - Mendukung CSV, TSV, Excel (`.xlsx`/`.xls`), PDF e-Statement (termasuk PDF ber-password), dan tempel teks untuk BCA, BRI/BRImo, Mandiri/Livin, BNI/wondr, BSI, Bank Jago, SeaBank, GoPay, OVO, DANA, ShopeePay, serta pemetaan kolom manual.
5. **Perencanaan & Studio Cetak A4**:
   - Anggaran bulanan per kategori, Celengan Impian, Pengingat Tagihan Rutin, Studio Cetak laporan A4 (termasuk mode hemat tinta), dan ekspor/pulihkan JSON & CSV.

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

## Panduan Instalasi (Installing) — Tanpa `git clone`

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

## Lisensi

Proyek ini dilisensikan di bawah **GNU General Public License v3.0 (GPL-3.0)**.
