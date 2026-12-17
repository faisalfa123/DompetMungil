# DompetMungil (V 03.00.001)

Aplikasi pengelola keuangan pribadi dan keluarga bergaya **Warm Craft Editorial** yang ramah dipandang, cepat, dan dirancang untuk berjalan baik secara **100% Lokal di Browser (IndexedDB)** maupun di **Server Hemat Daya (Odroid C2 / STB HG680P / VPS)** dengan binary Go tunggal (*single static binary*).

**Skema Penomoran Versi (`V XX.YY.ZZZ`):**
- `XX`: Major update (perombakan arsitektur atau tampilan besar)
- `YY`: Minor update (penambahan fitur baru)
- `ZZZ`: Bug fix dan perbaikan kecil

Seluruh aset web app (Svelte 5 + Tailwind CSS + SheetJS + PDF.js + font lokal) di-embed langsung ke dalam binary Go sehingga **tidak memerlukan NodeJS maupun koneksi internet eksternal saat berjalan**.

---

## Fitur Utama

1. **Langsung Pakai (Mode Lokal) atau Sinkron Server**:
   - Pengguna baru dapat langsung mencatat dan mengimpor mutasi di browser (IndexedDB) tanpa wajib login.
   - Jika terhubung ke server Go, seluruh catatan dienkripsi dengan **AES-256-GCM** di SQLite WAL (footprint RAM **< 20MB**).
2. **Pemilah Pengeluaran Cerdas 5 Lapisan (100% Lokal)**:
   - Membersihkan kode mutasi bank (`TRSF E-BANKING`, `FTSCY`, `QRIS`, `VA`) dan mengekstrak nama merchant bersih.
   - Mendeteksi top-up e-wallet dan transfer antar-dompet sendiri agar tidak terhitung ganda sebagai pengeluaran.
   - Menggabungkan aturan pengguna, konteks kanal/utilitas (misalnya `TARIK TUNAI ATM SPBU` masuk `Tarik Tunai ATM`, `INDOMARET TOKEN PLN` masuk `Listrik, Air & Internet`), Naive Bayes kosakata Indonesia, dan jadwal tagihan/gajian.
   - **Auto-Learning**: Setiap koreksi kategori oleh pengguna langsung diingat untuk transaksi berikutnya.
3. **Pembaca Mutasi Bank Indonesia**:
   - Mendukung CSV, TSV, Excel (`.xlsx`/`.xls`), PDF e-Statement (termasuk PDF ber-password), dan tempel teks untuk BCA, BRI/BRImo, Mandiri/Livin, BNI/wondr, BSI, Bank Jago, SeaBank, GoPay, OVO, DANA, ShopeePay, serta pemetaan kolom manual.
4. **Perencanaan & Studio Cetak A4**:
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

    subgraph Server["Server Go Ultra-Ringan (RAM < 20MB)"]
        GoAPI --> Crypto["Enkripsi AES-256-GCM"]
        Crypto --> SQLite["SQLite WAL (data.db + secret.key)"]
    end
```

---

## Panduan Instalasi (Installing)

### 1. Cara Instan di Browser (Tanpa Server)
Buka halaman web app (misalnya GitHub Pages) di browser HP atau desktop, lalu pilih **"Mulai Instan (Lokal)"**. Data tersimpan aman di browser Anda dan dapat dipasang ke layar utama (*Add to Home Screen* / PWA).

### 2. Instalasi di Server Linux / Odroid C2 / STB HG680P
Login ke terminal server melalui SSH, lalu jalankan wizard TUI resmi:

```bash
git clone https://github.com/faisalfa123/DompetMungil.git /tmp/dompetmungil
cd /tmp/dompetmungil
sudo bash install.sh
```

Wizard `install.sh` akan otomatis:
1. Memeriksa arsitektur CPU (`aarch64`, `armv7l`, `x86_64`) dan sisa RAM.
2. Memasang aplikasi ke `/opt/keuangan-keluarga` beserta folder data `/opt/keuangan-keluarga/data`.
3. Meminta port akses kustom (default `1100` atau sesuai pilihan Anda).
4. Mengaktifkan service `systemd` (`keuangan-keluarga.service`) dengan proteksi OOM Killer.

### 3. Build dari Source (Untuk Developer)
Jika Anda mengubah kode frontend di `frontend/` atau backend Go:

```bash
# 1. Build aset frontend ke folder web/
cd frontend
npm install
npm test
npm run build

# 2. Build binary Go tunggal (web/ otomatis ter-embed)
cd ..
CGO_ENABLED=0 go build -ldflags="-s -w" -o dompetmungil main.go
./dompetmungil -port 1100
```

---

## Panduan Menghapus (Removing / Uninstall)

Untuk menghapus instalasi DompetMungil dari server Linux/STB secara bersih:

```bash
# 1. Hentikan dan nonaktifkan service systemd
sudo systemctl stop keuangan-keluarga
sudo systemctl disable keuangan-keluarga

# 2. Hapus file unit systemd dan reload daemon
sudo rm -f /etc/systemd/system/keuangan-keluarga.service
sudo rm -f /etc/systemd/system/keuangan-backup.service
sudo rm -f /etc/systemd/system/keuangan-backup.timer
sudo systemctl daemon-reload

# 3. Hapus direktori aplikasi, konfigurasi, dan skrip backup
# (PERINGATAN: langkah ini menghapus database & secret.key di server. Cadangkan dulu jika masih dibutuhkan!)
sudo rm -rf /opt/keuangan-keluarga
sudo rm -rf /etc/keuangan-keluarga
sudo rm -f /usr/local/bin/keuangan-backup.sh
sudo rm -f /usr/local/bin/keuangan-keluarga
```

Jika Anda menggunakan **Mode Lokal di Browser**, Anda cukup menekan **Reset Data Lokal** di halaman **Pengaturan** atau menghapus *Site Data* pada pengaturan browser.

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
