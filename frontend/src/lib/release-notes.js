/* Release Notes Registry & Startup Modal Resolver for DompetMungil */

export const APP_VERSION = 'V 04.04.003';
export const LAST_SEEN_VERSION_KEY = 'dm_last_seen_version';
export const TUTORIAL_DONE_KEY = 'dm_tutorial_completed';

export const RELEASE_HISTORY = [
  {
    version: 'V 04.04.003',
    date: '2027-01-02',
    badge: 'Patch & Integrasi',
    headline: 'Master Bridge Token & Akun Admin Aplikasi Terdedikasi',
    items: [
      {
        kind: 'Fitur Baru',
        title: '1 Master Bridge Token per Server (CLI)',
        detail: 'Buat 1 token Master (read, write, admin) lewat terminal server (-bridge-master-create) untuk menghubungkan semua akun terdaftar di Bumiayu Hall tanpa membuat token satu per satu.',
      },
      {
        kind: 'Keamanan Data',
        title: 'Akun Admin Aplikasi Terpisah (Tanpa Hak Root/Server)',
        detail: 'Akun pengelola khusus (-setup-admin) dapat menautkan lencana Admin ke akun pribadi sesuai kuota CLI (-set-max-app-admins, default 3) dan memantau atau mencabut Master Token.',
      },
    ],
  },
  {
    version: 'V 04.04.002',
    date: '2027-01-02',
    badge: 'Patch & Keamanan',
    headline: 'Kunci Kepemilikan Akun & Dompet Default pada Bridge API v1',
    items: [
      {
        kind: 'Keamanan Data',
        title: 'Atribusi Pemilik Token Bridge (owner_user_id)',
        detail: 'Setiap token Bridge API kini menyimpan owner_user_id, owner_username, owner_role, dan default_account_id opsional. Transaksi dari Bumiayu Hall tercatat atas pemilik asli dan menghormati privasi peran anak.',
      },
      {
        kind: 'Fitur Baru',
        title: 'Dompet Default & Badge Pemilik di Pengaturan',
        detail: 'Pilih dompet default opsional saat membuat token di tab Pengaturan atau via CLI (-bridge-owner dan -bridge-default-account), lalu lihat badge pemilik serta dompet default pada daftar token.',
      },
    ],
  },
  {
    version: 'V 04.04.001',
    date: '2027-01-01',
    badge: 'Patch & Integrasi',
    headline: 'REST JSON Bridge API (Bumiayu Hall) & Perbaikan Daftar Aturan Seluler',
    items: [
      {
        kind: 'Fitur Baru',
        title: 'REST JSON Bridge API (/api/bridge/v1/)',
        detail: 'Integrasi aman untuk Bumiayu Hall dengan scoped token X-Bridge-Token (disimpan sebagai hash SHA-256), validasi constant-time, CORS lokal, dan idempotency minimal 30 hari.',
      },
      {
        kind: 'Fitur Baru',
        title: 'Pengelolaan Token di Pengaturan & CLI Lokal',
        detail: 'Buat token sekali lihat dengan tombol Salin, lihat waktu terakhir dipakai, dan cabut token kapan saja dari Pengaturan atau lewat flag CLI binary.',
      },
      {
        kind: 'Perbaikan',
        title: 'Perbaikan Potongan Daftar Aturan di Seluler',
        detail: 'Kata kunci koma panjang di tab Pengaturan kini membungkus rapi tanpa terpotong di layar ponsel 390px.',
      },
    ],
  },
  {
    version: 'V 04.04.000',
    date: '2026-12-30',
    badge: 'Minor Update',
    headline: 'Catatan Rilis Otomatis & Tutorial Interaktif ala Video Game',
    items: [
      {
        kind: 'Fitur Baru',
        title: 'Popup Catatan Rilis & Selamat Datang',
        detail: 'Menampilkan ringkasan perubahan terbaru saat update versi (lengkap dengan tab Riwayat Rilis), atau info pengenalan ramah untuk instalasi baru.',
      },
      {
        kind: 'Fitur Baru',
        title: 'Tutorial Spotlight 10 Misi Lintas 6 Tab',
        detail: 'Panduan langkah demi langkah bernuansa RPG Cozy dengan maskot pilihanmu yang menyorot saldo, catat cepat, kalender, grafik harian, impor bank, Porsi Gaji, cetak A4, dan pengaturan.',
      },
      {
        kind: 'Akses Cepat',
        title: 'Tombol Bantuan "?" & Badge Versi',
        detail: 'Tekan ikon "?" di header atas kapan saja untuk memutar ulang tutorial, dan klik badge versi di header/menu atau footer Pengaturan untuk membuka Catatan Rilis.',
      },
    ],
  },
  {
    version: 'V 04.03.000',
    date: '2026-12-26',
    badge: 'Minor Update',
    headline: 'Porsi Gaji (%), Snapshot Bulanan & Penyempurnaan Anggaran',
    items: [
      {
        kind: 'Fitur Baru',
        title: 'Porsi Gaji (%) Default 50/20/20/10',
        detail: 'Atur batas Kebutuhan Pokok, Dana Darurat & Investasi (minimal), Gaya Hidup, dan Keluarga dengan validasi Total 100%, snapshot per bulan, dan integrasi setoran Celengan Impian.',
      },
      {
        kind: 'Fitur Baru',
        title: 'Strip Ringkas Beranda & Terapkan ke Anggaran',
        detail: 'Pantau porsi gaji langsung di kartu Total Saldo Aktif, lalu terapkan target ke Anggaran Bulanan dengan konfirmasi.',
      },
      {
        kind: 'Perbaikan',
        title: 'Label "Belum diatur", Simpan Semua & Title Case',
        detail: 'Kategori Rp 0 dikecualikan dari pembagi persen, nominal input disamarkan saat Mode Privasi, tombol Simpan Semua tersedia di header, dan nama kategori dirapikan ke Title Case.',
      },
    ],
  },
  {
    version: 'V 04.02.000',
    date: '2026-12-26',
    badge: 'Minor Update',
    headline: 'Grafik Garis Harian, Anti-Duplikat Bank & Animasi Maskot',
    items: [
      {
        kind: 'Fitur Baru',
        title: 'Grafik Garis Harian per Kotak Minggu',
        detail: 'Setiap minggu di tab Transaksi menampilkan kurva harian pemasukan dan pengeluaran lengkap dengan klik filter tanggal.',
      },
      {
        kind: 'Keamanan Data',
        title: 'Anti-Duplikat Impor Bank Berlapis',
        detail: 'Mencegah transaksi ganda di tanggal yang sama lintas format PDF, CSV, Excel, maupun catatan manual.',
      },
      {
        kind: 'Visual',
        title: 'Animasi Multi-Bagian 5 Maskot',
        detail: 'Mochi, Kibo, Yuzu, Usagi, dan Bambu memiliki gerakan khas dan partikel reaksi saat diklik.',
      },
    ],
  },
  {
    version: 'V 04.01.000',
    date: '2026-12-24',
    badge: 'Minor Update',
    headline: 'Diagram Pie, Grafik Mingguan & Perbaikan Cetak A4',
    items: [
      {
        kind: 'Fitur Baru',
        title: 'Diagram Pie Distribusi Pengeluaran',
        detail: 'Menampilkan persentase, nominal, perbandingan anggaran, dan sorotan kategori pengeluaran terbesar.',
      },
      {
        kind: 'Perbaikan',
        title: 'Studio Cetak A4 & Tombol Modal Transaksi',
        detail: 'Mendukung orientasi Potret dan Lanskap tanpa kolom terpotong, serta memperbaiki perpindahan tab di modal Catat.',
      },
    ],
  },
  {
    version: 'V 04.00.000',
    date: '2026-12-17',
    badge: 'Major Update',
    headline: 'Tampilan Zest Fresh Botanical & Dock Navigasi 5 Slot',
    items: [
      {
        kind: 'Desain Baru',
        title: 'Palet Zest Fresh Botanical & Starlight',
        detail: 'Tampilan segar dengan animasi pil geser di navigasi atas dan dock seluler 5 tombol.',
      },
      {
        kind: 'Fitur Baru',
        title: 'Ghost Input & Auto-Format Ribuan',
        detail: 'Nominal otomatis terformat 1.000 saat diketik dan kalender arus kas dapat dibuka menjadi 1 bulan penuh.',
      },
    ],
  },
];

export function parseVersionTuple(ver) {
  const match = String(ver || '').match(/(\d+)\.(\d+)\.(\d+)/);
  if (!match) return null;
  return [parseInt(match[1], 10), parseInt(match[2], 10), parseInt(match[3], 10)];
}

export function compareVersions(a, b) {
  const ta = parseVersionTuple(a);
  const tb = parseVersionTuple(b);
  if (!ta && !tb) return 0;
  if (!ta) return -1;
  if (!tb) return 1;
  for (let i = 0; i < 3; i++) {
    if (ta[i] !== tb[i]) return ta[i] > tb[i] ? 1 : -1;
  }
  return 0;
}

export function pickNewerVersion(a, b) {
  const va = parseVersionTuple(a) ? String(a).trim() : '';
  const vb = parseVersionTuple(b) ? String(b).trim() : '';
  if (!va) return vb;
  if (!vb) return va;
  return compareVersions(va, vb) >= 0 ? va : vb;
}

/**
 * Determine which startup modal to show: 'none' | 'welcome' | 'changelog'.
 */
export function resolveStartupModal({
  currentVersion = APP_VERSION,
  lastSeenLocal = '',
  lastSeenServer = '',
  hasPriorModeOrSession = false,
  existingTxCount = 0,
  justCompletedFreshOnboarding = false,
} = {}) {
  const lastSeen = pickNewerVersion(lastSeenLocal, lastSeenServer);

  if (lastSeen) {
    const cmp = compareVersions(lastSeen, currentVersion);
    if (cmp >= 0) return 'none';
    return 'changelog';
  }

  if (justCompletedFreshOnboarding && Number(existingTxCount) === 0 && !hasPriorModeOrSession) {
    return 'welcome';
  }

  if (hasPriorModeOrSession || Number(existingTxCount) > 0) {
    return 'changelog';
  }

  return 'welcome';
}
