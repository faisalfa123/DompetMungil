# CHANGELOG

Semua perubahan dan catatan rilis pada proyek **DompetMungil** didokumentasikan di berkas ini.
Format ini mengacu pada [Keep a Changelog](https://keepachangelog.com/id/1.0.0/) dengan skema proyek `V XX.YY.ZZZ` (`XX` = major update, `YY` = minor update, `ZZZ` = bug fix dan perbaikan kecil).

---

## [V 04.04.003] - 2027-01-02

### Integrasi & Keamanan (ZZZ)
- **Master Bridge Token (`scope: ["read", "write", "admin"]`)**:
  - Satu token Master per server DompetMungil dibuat khusus melalui terminal server (`dompetmungil -bridge-master-create "Bumiayu Hall"`). Permintaan scope `"admin"` lewat HTTP `POST /api/bridge/v1/tokens` ditolak `403 INSUFFICIENT_SCOPE`.
  - Endpoint Master baru: `GET /api/bridge/v1/users` (tanpa `password_hash`) dan `POST /api/bridge/v1/users/verify` (verifikasi Argon2id constant-time).
  - `GET /api/bridge/v1/health` mengembalikan `is_master: true` dan `users_count` untuk token Master.
  - `GET /api/bridge/v1/summary` dan `POST /api/bridge/v1/transactions` mewajibkan header `X-Bridge-Account-Id` saat menggunakan token Master (`400` jika kosong, `404` jika tidak ada) dengan isolasi `Idempotency-Key` per akun.
- **Akun Admin Aplikasi Terdedikasi (tanpa hak root/server)**:
  - Tabel SQLite idempoten baru: `app_admins`, `app_admin_grants`, dan `app_admin_sessions` beserta seed `max_app_admins = 3` di `app_settings`.
  - Modul `pkg/api/app_admin.go` menyediakan `/api/v1/app-admin/status`, `/api/v1/app-admin/login`, `/api/v1/app-admin/link`, `/api/v1/app-admin/grants/{user_id}`, dan `/api/v1/app-admin/logout` tanpa endpoint web untuk mengubah `max_app_admins`.
  - Flag CLI baru di `main.go` serta integrasi di `install.sh` dan menu `[7]` pada `tui_wizard.go`: `-setup-admin`, `-admin-username`, `-admin-password`, `-admin-display-name`, `-max-app-admins`, `-set-max-app-admins`, `-app-admin-list`, `-app-admin-revoke-grant`, dan `-bridge-master-create`.
- **Web UI**:
  - Komponen `AppAdminSection.svelte`, lencana **Admin** di `SettingsView.svelte`, serta lencana **Master Bridge (CLI)** dan perlindungan pencabutan di `BridgeTokenSection.svelte`.

---

## [V 04.04.002] - 2027-01-02

### Bug Fixes & Keamanan Integrasi (ZZZ)
- **Kunci Kepemilikan Akun & Dompet Default pada Token Bridge API v1**:
  - Menambahkan migrasi idempoten (`ALTER TABLE` aman) pada `bridge_tokens` di `pkg/db/db.go`: `owner_user_id`, `owner_username`, `owner_role`, dan `default_account_id` beserta indeks `idx_bridge_tokens_owner`.
  - `POST /api/bridge/v1/tokens` otomatis mengikat token ke pengguna login (`X-Auth-Token`), mengizinkan admin/orang tua menetapkan `owner_user_id` pengguna valid lain (peran non-admin `anak` ditolak `403 INSUFFICIENT_SCOPE`), serta memvalidasi `default_account_id` terhadap tabel `accounts`.
  - `GET /api/bridge/v1/tokens` menyertakan `owner_user_id`, `owner_username`, `owner_role`, dan `default_account_id` tanpa membocorkan token mentah atau `token_hash`; pengguna `anak` hanya dapat melihat/mencabut token miliknya sendiri.
  - `GET /api/bridge/v1/health` mengembalikan `owner_user_id`, `owner_username`, `owner_role`, dan `default_account_id`.
  - `POST /api/bridge/v1/transactions` mencatat `user_id` transaksi memakai `owner_user_id` asli (fallback `"bridge:<token_id>"` hanya untuk token lama tanpa owner), memakai `default_account_id` bila `account_id` tidak dikirim, dan menyertakan `"user_id"` pada respons.
  - `GET /api/bridge/v1/summary` menghormati privasi peran `anak`: token milik `anak` hanya membaca total dan 10 transaksi terakhir miliknya sendiri.
  - CLI lokal di `main.go` kini mendukung `-bridge-owner <username_or_id>` dan `-bridge-default-account <account_id>` serta menampilkan metadata pemilik dan dompet default pada `-bridge-token-list`.
  - UI `BridgeTokenSection.svelte` menambahkan pilihan **Dompet Default (Opsional)** saat membuat token serta badge pemilik akun dan dompet default pada setiap baris token (aman di layar `390x844`).

---

## [V 04.04.001] - 2027-01-01

### Bug Fixes & Integrasi (ZZZ)
- **REST JSON Bridge API (`/api/bridge/v1/...`) untuk Integrasi Bumiayu Hall**:
  - Menambahkan tabel SQLite idempoten `bridge_tokens` dan `bridge_idempotency` tanpa mengubah skema transaksi maupun autentikasi lama (`/api/v1/*`).
  - Autentikasi **Scoped Integration Token** lewat header `X-Bridge-Token` (`bhb_<random-32-byte-base64url>`), disimpan hanya sebagai hash **SHA-256** (tidak pernah plaintext maupun dicetak ke log), dibandingkan secara *constant-time*, lengkap dengan scope eksplisit `read` / `write` dan status pencabutan (`revoked_at`).
  - Endpoint manajemen token terautentikasi (`X-Auth-Token`): `POST /api/bridge/v1/tokens`, `GET /api/bridge/v1/tokens`, dan `DELETE /api/bridge/v1/tokens/{id}`, ditambah flag CLI lokal `-bridge-token-create`, `-bridge-scopes`, `-bridge-token-list`, dan `-bridge-token-revoke`.
  - Endpoint Bridge: `GET /api/bridge/v1/health`, `GET /api/bridge/v1/accounts`, `GET /api/bridge/v1/categories`, `GET /api/bridge/v1/summary?month=YYYY-MM`, dan `POST /api/bridge/v1/transactions` dengan **idempotency** (`Idempotency-Key` / `client_tx_id`, retensi >= 30 hari, replay mengembalikan `200 OK` + `idempotent_replay: true`), fallback akun/kategori default yang aman, validasi ketat (`400 VALIDATION_ERROR`), standar error JSON seragam Bahasa Indonesia, serta CORS lokal (`localhost`, `127.0.0.1`, `192.168.*.*`, `100.*.*.*`, dan env `BRIDGE_ALLOWED_ORIGINS`).
- **UI Pengaturan Token Bridge API (`BridgeTokenSection`)**:
  - Bagian baru **Bridge API (Bumiayu Hall)** di tab **Pengaturan** untuk membuat token (tampilan nilai mentah sekali + tombol **Salin Token**), melihat daftar token aktif/dicabut beserta waktu terakhir dipakai, dan mencabut token dengan 1 konfirmasi.
- **Perbaikan Tampilan Seluler `Aturan Kata Kunci Tambahan`**:
  - Menambahkan `min-w-0`, `overflow-x-hidden`, dan `break-all` pada daftar kata kunci di tab **Pengaturan** agar untaian kata kunci koma panjang tidak lagi terpotong di layar ponsel `390x844`.

---

## [V 04.04.000] - 2026-12-30

### Minor Update (YY)
- **Popup Catatan Rilis (Update) vs Info Selamat Datang (Install Baru)**:
  - Deteksi otomatis berbasis `last_seen_version` yang tersimpan di `localStorage` sekaligus disinkronkan ke `app_settings` (SQLite/IndexedDB) pada Mode Server/Lokal.
  - Pengguna lama (termasuk yang baru upgrade dari `V 04.03.000`) melihat **Popup Catatan Rilis** dengan tab **`Terbaru (V 04.04.000)`** dan **`Riwayat Rilis`** (`V 04.03.000` sampai `V 04.00.000`).
  - Pengguna baru setelah setup awal melihat **Popup Selamat Datang** ramah berisi ringkasan manfaat utama aplikasi dengan tombol **`Mulai Tutorial Interaktif`** dan **`Langsung Pakai`**.
- **Tutorial Interaktif 10 Misi ala Video Game (RPG Cozy Spotlight)**:
  - Backdrop gelap dengan lubang sorot bercincin Zest Lime yang mengikuti posisi elemen lintas 6 tab (`Beranda`, `Transaksi`, `Impor Bank`, `Rencana`, `Cetak`, `Pengaturan`).
  - Kotak dialog NPC memakai maskot pilihan (`Mochi`, `Kibo`, `Yuzu`, `Usagi`, atau `Bambu`) lengkap dengan badge `Misi X / 10`, progress bar, tips kontekstual, petunjuk menu seluler, mode hybrid (klik area sorotan atau tombol `Lanjut`/`Kembali`/`Lewati`), dukungan keyboard (`ArrowLeft`, `ArrowRight`, `Escape`), dan layar selebrasi `10/10` (menghormati `prefers-reduced-motion`).
- **Akses Ulang Cepat**:
  - Tombol ikon **`?`** di header atas langsung memulai Tutorial Interaktif dari tab mana pun.
  - Badge versi (`V 04.04.000`) di header/menu seluler dan footer tab **Pengaturan** dapat diklik kapan saja untuk membuka ulang Catatan Rilis.

---

## [V 04.03.000] - 2026-12-26

### Minor Update (YY)
- **Fitur Add-on Opsional "Porsi Gaji (%)"**:
  - 4 pos default yang dapat diedit dengan validasi `Total: 100%`: `Kebutuhan Pokok` (`50%`, tipe `max`), `Dana Darurat & Investasi` (`20%`, tipe `min`), `Gaya Hidup & Hiburan` (`20%`, tipe `max`), dan `Keluarga, Sosial & Tahunan` (`10%`, tipe `max`).
  - Logika warna berbeda menurut tipe (`max`: hijau `<80%`, kuning `80%–99%`, merah `≥100%`; `min`: merah `<50%`, kuning `50%–99%`, hijau `≥100%`).
  - Strip ringkas **Porsi Gaji** di bawah progress bar kartu `Total Saldo Aktif` pada **Beranda** (dengan expand/collapse, tombol `Atur` ke `#porsi-gaji`, serta penyamaran `Rp ••••••` saat Mode Privasi aktif).
  - Kartu detail **Porsi Gaji (%)** di tab **Rencana** antara `Distribusi Pengeluaran & Perbandingan Anggaran` dan `Anggaran Bulanan`, dilengkapi input Dasar Gaji manual / ambil otomatis dari pemasukan kategori Gaji, pemetaan kategori + penanda **`Belum masuk pos`**, penghitungan otomatis setoran **Celengan Impian** ke `Dana Darurat & Investasi`, dan tombol **`Terapkan ke Anggaran Bulanan`** dengan konfirmasi singkat (pembagian proporsional atau merata).
  - Penyimpanan terpisah dan aman tanpa mengubah skema transaksi utama: tabel/key `salary_allocations`, `salary_allocation_snapshots` (terisolasi per bulan `YYYY-MM`), dan `savings_goal_deposits`.
- **Penyempurnaan Anggaran & Distribusi Pengeluaran**:
  - Peringatan anggaran di Beranda bertingkat (`80%–99%`: *mendekati batas*, `≥100%`: *telah melewati batas anggaran*).
  - Kategori `Rp 0` di `Anggaran Bulanan` berlabel **`Belum diatur`** dan dikecualikan dari pembagi total persen agar tidak mendistorsi persentase pemakaian.
  - Penyamaran nominal input di kartu `Anggaran Bulanan` saat Mode Privasi aktif.
  - Tombol **`Simpan Semua`** di header kartu `Anggaran Bulanan` melalui endpoint batch atomik `/api/v1/budgets/batch`.
  - Normalisasi kapitalisasi *Title Case* pada nama kategori di `Distribusi Pengeluaran` (contoh: `pengeluaran spesial` -> `Pengeluaran Spesial`).

---

## [V 04.02.000] - 2026-12-26

### Minor Update (YY)
- **Grafik Garis Harian per Kotak Minggu (`WeeklyTxChart`)**: Setiap kotak minggu (`Minggu 1` sampai `Minggu 5`) di tab **Transaksi** kini menampilkan grafik garis ganda harian (Pemasukan Emerald & Pengeluaran Coral) dengan skala proporsional per minggu agar pola naik-turun minggu kecil tetap terbaca jelas. Lengkap dengan label angka tanggal pada sumbu X, baris detail harian saat hover/fokus, filter 1 minggu penuh (klik judul minggu), dan filter **1 hari penuh** (klik titik atau angka tanggal).
- **Anti-Duplikat Impor Bank Berlapis (Frontend, IndexedDB Lokal, & Server Go)**: Mencegah transaksi tertulis dua kali saat impor ulang di tanggal yang sama (termasuk lintas format PDF/CSV/Excel maupun bentrok dengan catatan manual) memakai lapisan `client_tx_id`, pencocokan semantik `tanggal + arah + nominal + dompet + merchant` dengan pool konsumsi (agar 2 pembelian sah yang identik di hari sama tetap tersimpan), serta peringatan **`Mirip di Tgl Sama`** jika nominal sama tapi uraian berbeda.
- **Animasi Maskot Multi-Bagian Berkarakter (`MascotAvatar` & `MascotCompanion`)**: Menggantikan animasi bob seragam menjadi koreografi unik tiap karakter di seluruh tab dan pratinjau Pengaturan: **Mochi** (kedutan telinga, ekor, kumis, koin berkilau), **Kibo** (ekor Shiba lincah, telinga siaga, bandana, pantulan energik), **Yuzu** (ayunan zen lambat, buah yuzu memantul, uap onsen naik), **Usagi** (telinga panjang bergantian, hidung berkedut, lompatan kelinci), dan **Bambu** (goyang gembul, tunas bambu melambai), ditambah kedip natural, partikel reaksi saat diklik, dan dukungan `prefers-reduced-motion`.

### Bug Fixes (ZZZ)
- **Akurasi Ringkasan Simpan Impor Server**: Memperbaiki `BankImportView` agar membaca `synced_count` dan `skipped_count` dari respons server Go dengan tepat.
- **Service Worker Cache `V 04.02.000`**: Memperbarui cache ke `dompetmungil-v4-2`.

---

## [V 04.01.000] - 2026-12-24

### Minor Update (YY)
- **Diagram Pie/Donut Distribusi Pengeluaran (`CategoryPieChart`)**: Ditambahkan di tab **Beranda** (menggantikan batang horizontal) dan **Rencana** (dilengkapi perbandingan terhadap batas anggaran bulanan). Menampilkan persentase, nominal Rupiah, irisan interaktif, dan sorotan khusus **Pengeluaran Terbesar**.
- **Grafik Mingguan di Tab Transaksi (`WeeklyTxChart`)**: Disembunyikan secara default dan dapat dibuka lewat tombol **"Tampilkan Grafik Mingguan"**. Mengelompokkan pemasukan dan pengeluaran per minggu (`Minggu 1` sampai `Minggu 5`) dalam kotak yang dapat diklik untuk menyaring daftar transaksi sekaligus tombol reset filter.
- **Maskot Pendamping Beranimasi Lintas Tab (`MascotCompanion`)**: Dipasang di seluruh 6 tab (`Beranda`, `Transaksi`, `Impor Bank`, `Rencana`, `Cetak`, `Pengaturan`) dengan sapaan/tips kontekstual sesuai karakter 5 maskot (`usagi`, `yuzu`, `mochi`, `kibo`, `bambu`). Mendukung aset animasi lokal `/assets/mascots/{mascotId}.gif` (atau `.mp4`/`.webm`) lewat `manifest.json` dengan fallback ke avatar SVG + animasi bob halus, sinkronisasi `localStorage` (`dm_selected_mascot`), bingkai `#0e1412` di mode Starlight, dan dukungan `prefers-reduced-motion`.

### Bug Fixes (ZZZ)
- **Perbaikan Tombol Jenis Transaksi di Modal (`TxModal`)**: Memperbaiki bug reaktif Svelte 5 `$effect` yang membuat pilihan `Pemasukan` dan `Transfer` kembali ke `Pengeluaran` saat diklik.
- **Perbaikan Tata Letak Pasca Impor Bank (`BankImportView`)**: Memperbaiki overflow horizontal pada layar seluler untuk nama file panjang (`min-w-0`, `break-all`), pembungkusan tombol simpan, dan menambahkan kartu sukses pasca impor dengan tombol **`Lihat Transaksi`**.
- **Perbaikan Fitur Cetak A4 (`PrintView` & `@media print`)**: Menambahkan pilihan orientasi **Potret / Lanskap**, aturan `@page` dinamis, `table-layout: fixed`, lebar kolom proporsional `100%`, pengulangan header tabel, `break-inside: avoid`, serta label **`Transfer Dompet`** agar kolom nominal tidak lagi terpotong.
- **Polesan Visual Starlight & Seluler**: Menyesuaikan `color-scheme: dark` pada checkbox di mode Starlight, meningkatkan keterbacaan `.nav-glass`, menata dua baris nilai ringkas pada tombol minggu `CashflowChart` seluler, serta menonaktifkan cache `immutable` untuk `/assets/mascots/` di server Go dan service worker (`dompetmungil-v4-1`).

---

## [V 04.00.000] - 2026-12-17

### Major Update (XX)
- **Tampilan Zest Fresh Botanical + Animasi Interaktif**: Perombakan total palet & token UI (`#057A44` Emerald, `#B9F34C` Zest Lime berpasangan teks kontras tinggi, `#D94626` Tangerine Coral, dan Starlight Zest mode malam) plus animasi transisi antar-halaman.
- **Bottom Navigation Dock 5 Tombol dengan Spring Pill**: 4 menu (`Beranda`, `Transaksi`, `Rencana`, `Pengaturan`) mengapit tombol `+` tengah, dilengkapi indikator pil spring yang bergeser mulus ke menu yang ditekan.
- **Perombakan Total 5 Studio Vector SVG Mascots**: Desain ulang total Mochi, Kibo, Yuzu, Usagi, dan Bambu dengan cel-shading berlapis, mata berkilau, aksesori khas, serta animasi lompat, miring, dan kedip saat interaksi/perubahan status.
- **Grafik Pemasukan vs Pengeluaran Naik-Turun**: Menampilkan perbandingan dua garis & batang mingguan di bulan aktif (atau 6 bulan terakhir) beserta indikator naik/turun terhadap bulan lalu.
- **Kalender Arus Kas Mingguan & Bulanan**: Strip ringkasan 7 hari yang bisa diperluas menjadi kalender 1 bulan penuh, pindah antar-bulan, dan klik tanggal untuk rincian serta catat cepat di tanggal tersebut.
- **Ghost Input & Auto-Format Ribuan (`1.000`)**: Seluruh kolom nominal (`RupiahInput`) otomatis memformat `1000` -> `1.000` saat diketik, dilengkapi baris `GhostQuickEntry` di Beranda dan auto-complete nama merchant di modal transaksi.

---

## [V 03.01.000] - 2026-12-17

### Minor Update (YY)
- **Wizard TUI Interaktif Bawaan Binary (`-tui` / `-wizard`)**: Menambahkan antarmuka terminal ANSI (*zero external dependency*) di dalam file binary (`tui_wizard.go`) untuk melihat spesifikasi CPU/RAM/IP LAN, memasang atau memperbarui service `systemd`, mengubah port & folder data, mengatur backup harian otomatis via `rclone`, memeriksa log, menjalankan server sekali jalan, serta menghapus instalasi (`-uninstall` / `-purge`).

---

## [V 03.00.002] - 2026-12-17

### Perbaikan & Kemudahan Instalasi (ZZZ)
- **All-in-One Binary Tanpa `git clone`**: Menambahkan flag bawaan `-install`, `-uninstall`, `-purge`, dan `-version` langsung di dalam binary Go (`selfservice.go`), sehingga pengguna cukup mengunduh 1 file binary dari GitHub Releases untuk menjalankan langsung atau memasang/menghapus service `systemd`.

---

## [V 03.00.001] - 2026-12-17

### Perbaikan Bug (ZZZ)
- **Alur Pembuatan Akun Awal Admin & Orang Tua**: Halaman awal otomatis membuka tab **Akun Server (Buat Akun)** saat server Go aktif, lengkap dengan pilihan mode **Keluarga / Pribadi**, peran **Suami / Ayah (Admin)**, **Istri / Ibu (Admin)**, **Orang Tua / Wali**, **Anak / Anggota**, serta tombol alih antara **Buat Akun** dan **Masuk**.
- **Standardisasi Versi `V XX.YY.ZZZ`**: Menyeragamkan format versi di API health, `install.sh`, cadangan JSON, dokumentasi, dan workflow rilis.

---

## [V 03.00.000] - 2026-12-17

### Major Update (XX)
- **Antarmuka Warm Craft Editorial (Svelte 5 + Tailwind CSS v4 + Vite)**: Navigasi *floating spring pill* (desktop), dock seluler, tema Terang & Starlight Gelap kontras WCAG AA, tipografi *self-hosted*, dan 6 pendamping SVG reaktif.
- **Mode Lokal Instan (IndexedDB) + Sinkronisasi Server Go**: Bisa langsung dipakai di browser tanpa wajib login, tetap kompatibel penuh dengan enkripsi AES-256-GCM dan SQLite WAL di server.
- **Pemilah Pengeluaran Cerdas 5 Lapisan (100% Lokal)**: Pembersih kode mutasi bank, deteksi transfer antar-dompet sendiri, klasifikasi multi-sinyal + Naive Bayes, dan *auto-learning* dari koreksi pengguna.

---

## [v0.04.0-beta] - 2026-11-06

### 🐛 Perbaikan Bug Kritis (Bug Fixes)
- **Modal Masuk / Login untuk Pengguna Lama**:
  - Menyediakan form Login (`loginForm`) di modal akun dengan tombol toggle bolak-balik antara form pendaftaran mode baru dan form masuk akun lama.
- **Penyimpanan `user_id` pada Transaksi**:
  - Endpoint `POST /api/v1/transactions` dan `POST /api/v1/sync` kini mengekstrak identitas pengguna dari header otentikasi (`X-Authenticated-ID`) dan menyimpannya ke kolom `user_id` pada tabel `transactions`.
  - Sistem transparansi terkontrol kini berfungsi optimal: peran **Anak** hanya dapat melihat transaksi yang dicatat oleh akunnya sendiri.
- **Sesi Token Persisten di SQLite**:
  - Menambahkan tabel `sessions` dengan kedaluwarsa 30 hari. Token otentikasi tidak lagi hilang saat server STB mengalami restart atau OOM recovery.
- **Penanganan 4 Tab Navigasi**:
  - Event listener navigasi bawah kini mendukung secara presisi ke-4 tab: Dompet, Anggaran, Bank Mutasi, dan Panduan.

### 🌟 Fitur Baru (Added)
- **Manajemen Anggaran Bulanan (Budgeting)**:
  - Tab baru **"🎯 Anggaran"** untuk memantau batas pengeluaran per kategori.
  - Progress bar visual yang dinamis dengan indikator peringatan (*⚠️ Overbudget*) ketika realisasi melebihi batas.
- **Visualisasi Komposisi Pengeluaran (Pie Chart SVG Murni)**:
  - Diagram lingkaran interaktif SVG murni di dashboard utama tanpa pustaka pihak ketiga eksternal, hemat memori dan ramah low-RAM SBC.
  - Dilengkapi legenda kategori dan persentase pengeluaran real-time.
- **Filter Rentang Tanggal**:
  - Pilihan filter cepat: **Semua**, **Bulan Ini**, **Bulan Lalu**, dan **Tahun Ini** untuk riwayat transaksi dan grafik pengeluaran.
- **Ekspor Laporan Transaksi ke CSV / Excel**:
  - Tombol **"📥 Ekspor CSV"** di dashboard yang mendukung pengunduhan server-side UTF-8 BOM (ramah Microsoft Excel) maupun fallback client-side IndexedDB lokal.
- **Peningkatan Cache PWA**:
  - Service worker cache diperbarui ke `dompetmungil-v12` untuk pembaruan aset otomatis pada perangkat ponsel.

---

## [v0.03.0-beta] - 2026-11-05

### 🌟 Fitur Baru & Perbaikan (Added & Fixed)
- **Pemisahan Kategori Pemasukan vs Pengeluaran**:
  - Modal pencatatan transaksi kini secara dinamis menampilkan kategori yang sesuai dengan tipe transaksi.
  - *Pengeluaran*: Makanan, Belanja Dapur, Listrik/Wifi, Pendidikan Anak, Rekreasi, Kesehatan, Transportasi.
  - *Pemasukan*: Gaji/Pendapatan Bulanan Tetap, Bonus, Usaha Sampingan, Investasi, Hadiah.
- **Sistem Jadwal Gaji Pokok Rutin & 1-Klik Recall**:
  - Pengguna dapat mengatur tanggal gajian pasti (1-31) dan nominal gaji bulanan.
  - Tombol **"⚡ Terapkan Gaji Bulan Ini"** pada kartu dompet untuk secara instan mencatat pemasukan bulanan tetap tanpa perlu mengetik ulang dari awal setiap bulan.
- **Auto-Recovery & Penyambungan Konfigurasi di Setup Wizard (`install.sh`)**:
  - Jika konfigurasi lama ditemukan, wizard otomatis menyambungkannya (*seamless update*) tanpa menanyakan ulang port atau backup.
  - Pada instalasi baru/fresh install di STB, jika terdeteksi `rclone` (Google Drive), wizard langsung menawarkan opsi **"Pulihkan Data dari Cloud (Recovery)"** untuk mengunduh snapshot `keuangan_snapshot_*.tar.gz` (database + kunci enkripsi) secara otomatis.

---

## [v0.02.2-beta] - 2026-11-04

### 🌟 Fitur Baru (Added)
- **Mode Akun: Personal vs Keluarga**:
  - Pilihan alur pendaftaran awal: *Personal* (langsung form daftar sederhana) vs *Keluarga*.
  - Pemilihan peran keluarga: **Suami**, **Istri**, dan **Anak**.
- **Sistem Transparansi Terkontrol (Role-Based Access)**:
  - Suami & Istri dapat memantau seluruh transaksi keluarga, saldo total, serta mengelola anggaran rumah tangga.
  - Peran Anak hanya dapat melihat dompet uang saku dan transaksi yang dicatat oleh dirinya sendiri demi privasi dan edukasi finansial yang sehat.
- **Jadwal Pendapatan Pokok Rutin & Kalender Nyata**:
  - Konfigurasi tanggal penerimaan gaji/pendapatan berkala (misal: tanggal 25 tiap bulan atau hari kerja tertentu) dengan integrasi kalender tahun nyata.
  - Pengelompokan visual (*grouping*) otomatis antara pemasukan dan pengeluaran.
- **Pilihan Maskot Hewan Kawaii (Cute Theme Switcher)**:
  - 5 maskot orisinal SVG: **Kucing Kawaii (Neko)**, **Shiba Inu (Anjing Lucu)**, **Capybara Santai**, **Kelinci Imut (Usagi)**, dan **Panda Menggemaskan**.
  - Pengguna dapat mengganti maskot dan warna tema favorit kapan saja melalui antarmuka aplikasi.
- **Opsi Ganda Impor Mutasi Rekening Bank**:
  - **Opsi 1**: Unggah/tempel berkas e-Statement & CSV (BCA, Mandiri, BRI, BNI, Jago/GoPay).
  - **Opsi 2**: *Sign in with Google* (OAuth2 Token berbasis Client-Side) untuk membaca notifikasi transaksi resmi dari bank secara terenkripsi tanpa perantara server luar.

---

## [v0.01.0-beta] - 2026-11-04

### 🚀 Rilis Awal (Initial Release)
- Arsitektur backend ultra-ringan berbasis Go (RAM footprint < 20MB) khusus server Odroid C2 / STB HG680P (Amlogic S905X).
- Database SQLite lokal WAL terenkripsi AES-256-GCM.
- PWA Offline-First dengan IndexedDB dan mekanisme pemulihan OOM Killer (*OOM-Resistant*).
- Wizard instalasi terminal TUI (`install.sh`) dengan dukungan pencadangan berpasangan (*Database + Secret Key*) ke remote storage `rclone` / `rsync`.
- GitHub Actions CI/CD untuk build binary multi-arsitektur (`arm64`, `armv7`, `x86_64`).
- Lisensi resmi GNU General Public License v3.0 (GPL-3.0).
