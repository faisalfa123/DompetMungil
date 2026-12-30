/* 10-Step RPG Cozy Spotlight Tutorial Definitions & Layout Geometry */

export const MASCOT_NPC_META = {
  mochi: {
    name: 'Mochi Kucing',
    role: 'Pemandu Hemat',
    greeting: 'Meow! Ayo keliling 6 ruang DompetMungil biar catatan uangmu makin rapi.',
    victoryLine: 'Meow, hebat! Semua 10 misi selesai. Sekarang dompetmu siap kupantau setiap hari.',
  },
  kibo: {
    name: 'Kibo Shiba',
    role: 'Pemandu Sigap',
    greeting: 'Siap bertugas! Aku tunjukkan jalan pintas terbaik di setiap tab.',
    victoryLine: 'Mantap! 10/10 misi tuntas. Saatnya menjaga arus kas tetap hijau bulan ini.',
  },
  yuzu: {
    name: 'Yuzu Capybara',
    role: 'Penjaga Tenang',
    greeting: 'Santai saja, kita kenali tiap fitur satu per satu tanpa terburu-buru.',
    victoryLine: 'Lega rasanya, semua 10 misi selesai dengan tenang. Selamat mengelola keuangan.',
  },
  usagi: {
    name: 'Usagi Kelinci',
    role: 'Pengingat Teliti',
    greeting: 'Yuk lompat dari tab ke tab! Aku akan tandai tombol penting di tiap halaman.',
    victoryLine: 'Yeay! Semua 10 misi beres tanpa ada yang terlewat. Kamu siap mulai mencatat.',
  },
  bambu: {
    name: 'Bambu Panda',
    role: 'Pelatih Tabungan',
    greeting: 'Satu misi kecil sekarang membangun kebiasaan hemat besar nanti. Ayo mulai!',
    victoryLine: 'Luar biasa! 10 misi selesai. Mari tumbuhkan tabungan impianmu pelan-pelan.',
  },
};

export function getMascotNpcMeta(id) {
  const key = id === 'leaf' || !MASCOT_NPC_META[id] ? 'mochi' : id;
  return { id: key, ...MASCOT_NPC_META[key] };
}

export const TUTORIAL_STEPS = [
  {
    id: 'dashboard-hero',
    route: 'dashboard',
    tabLabel: 'Beranda',
    selector: '[data-tour="dashboard-hero"]',
    title: 'Saldo Aktif & Strip Porsi Gaji',
    body: 'Di kartu utama ini kamu bisa memantau total saldo, pemasukan, pengeluaran, serta strip ringkas Porsi Gaji tepat di bawah progress bar. Tekan "Atur" kapan saja untuk mengubah pembagiannya.',
    tip: 'Klik area yang disorot atau tekan Lanjut.',
  },
  {
    id: 'quick-entry',
    route: 'dashboard',
    tabLabel: 'Beranda',
    selector: '[data-tour="quick-entry"]',
    title: 'Catat Cepat & Tombol +',
    body: 'Ketik langsung seperti "kopi 18000" di baris Catat Cepat ini, angka otomatis terformat 1.000. Untuk detail lengkap atau transfer antar-dompet, tekan tombol + di header atau tengah dock bawah.',
    tip: 'Ghost Input membantu menebak nama merchant lamamu.',
  },
  {
    id: 'dashboard-calendar',
    route: 'dashboard',
    tabLabel: 'Beranda',
    selector: '[data-tour="dashboard-calendar"]',
    title: 'Kalender Arus Kas, Grafik & Pie',
    body: 'Strip kalender 7 hari ini bisa dibuka menjadi 1 bulan penuh dan pindah antar-bulan. Tepat di bawahnya ada grafik naik-turun dan diagram pie untuk melihat pos pengeluaran terbesar.',
    tip: 'Klik salah satu tanggal untuk melihat rincian hari itu.',
  },
  {
    id: 'tx-filters',
    route: 'transactions',
    tabLabel: 'Transaksi',
    selector: '[data-tour="tx-filters"]',
    title: 'Cari, Saring & Latih Otak Pemilah',
    body: 'Saring catatan berdasarkan bulan, jenis, kategori, atau dompet di sini. Kalau kamu mengganti kategori satu transaksi di daftar, otak pemilah lokal otomatis mengingatnya untuk impor berikutnya.',
    tip: 'Gunakan kotak pencarian untuk melacak merchant tertentu.',
  },
  {
    id: 'tx-weekly-btn',
    route: 'transactions',
    tabLabel: 'Transaksi',
    selector: '[data-tour="tx-weekly-btn"]',
    title: 'Grafik Garis Harian per Minggu',
    body: 'Buka tombol ini untuk memunculkan grafik garis pemasukan dan pengeluaran harian di tiap kotak minggu. Klik judul minggu atau titik tanggal untuk langsung menyaring daftar transaksi.',
    tip: 'Disembunyikan secara default agar daftar tetap lapang.',
  },
  {
    id: 'import-panel',
    route: 'import',
    tabLabel: 'Impor Bank',
    selector: '[data-tour="import-panel"]',
    title: 'Impor Mutasi & Anti-Duplikat',
    body: 'Unggah CSV, Excel, atau PDF e-Statement bank Indonesia (atau tempel teks mutasi). Semuanya diolah lokal di perangkat dengan saringan anti-duplikat berlapis agar tidak tercatat dua kali.',
    tip: 'Gunakan tombol "Muat Contoh Mutasi Bank" bila ingin bereksperimen.',
    mobileHint: 'Di ponsel, halaman Impor Bank dapat dibuka lewat ikon menu ☰ di kanan atas.',
  },
  {
    id: 'planning-salary',
    route: 'planning',
    tabLabel: 'Rencana',
    selector: '#porsi-gaji',
    title: 'Porsi Gaji (%) 50/20/20/10',
    body: 'Masukkan Dasar Gaji atau klik "Ambil dari Gaji", sesuaikan 4 pos hingga Total 100%, dan petakan kategori. Setiap bulan punya snapshot terpisah supaya laporan bulan lalu tetap utuh.',
    tip: 'Setoran Celengan Impian otomatis masuk ke Dana Darurat & Investasi.',
  },
  {
    id: 'planning-budgets',
    route: 'planning',
    tabLabel: 'Rencana',
    selector: '[data-tour="planning-budgets"]',
    title: 'Anggaran Bulanan & Celengan Impian',
    body: 'Atur batas tiap kategori dan simpan sekaligus dengan "Simpan Semua". Kategori bernilai Rp 0 diberi label "Belum diatur" dan tidak mendistorsi persen pemakaian. Di bawahnya tersedia Celengan & Tagihan.',
    tip: 'Peringatan di Beranda aktif bertingkat saat pemakaian 80% dan 100%.',
  },
  {
    id: 'print-controls',
    route: 'print',
    tabLabel: 'Cetak',
    selector: '[data-tour="print-controls"]',
    title: 'Studio Cetak Laporan A4',
    body: 'Pilih rentang tanggal, dompet, mode Hemat Tinta, serta orientasi Potret atau Lanskap sebelum mencetak PDF A4 atau mengunduh CSV. Kolom nominal terkunci rapi agar tidak terpotong.',
    tip: 'Lanskap ideal untuk catatan dengan uraian merchant panjang.',
    mobileHint: 'Di ponsel, halaman Studio Cetak dapat dibuka lewat ikon menu ☰ di kanan atas.',
  },
  {
    id: 'settings-appearance',
    route: 'settings',
    tabLabel: 'Pengaturan',
    selector: '[data-tour="settings-appearance"]',
    title: 'Maskot, Tema Starlight & Privasi',
    body: 'Ganti teman maskot dan tema Terang atau Starlight di sini. Untuk menyamarkan nominal saat di tempat umum, klik ikon mata di header. Jangan lupa unduh cadangan JSON secara berkala.',
    tip: 'Ini misi terakhir! Tekan Selesai Misi untuk menutup panduan.',
  },
];

function clamp(val, min, max) {
  if (max < min) return min;
  return Math.max(min, Math.min(max, val));
}

/**
 * Compute spotlight cutout rect and clamped dialogue box coordinates
 * so the RPG dialogue card never clips off-screen on desktop or 390px mobile.
 */
export function computeSpotlightLayout(targetRect, viewport, dialogDims = { width: 380, height: 250 }) {
  const vw = Math.max(320, Number(viewport?.width) || 1280);
  const vh = Math.max(480, Number(viewport?.height) || 800);
  const margin = 12;
  const gap = 14;
  const pad = 8;

  const dialogWidth = Math.min(Math.max(260, Number(dialogDims?.width) || 380), vw - margin * 2);
  const dialogHeight = Math.min(Math.max(180, Number(dialogDims?.height) || 250), vh - margin * 2);

  if (!targetRect || targetRect.width <= 0 || targetRect.height <= 0) {
    return {
      spotlight: null,
      dialog: {
        left: clamp(Math.round((vw - dialogWidth) / 2), margin, vw - dialogWidth - margin),
        top: clamp(Math.round((vh - dialogHeight) / 2), margin, vh - dialogHeight - margin),
        width: Math.round(dialogWidth),
        placement: 'center',
      },
    };
  }

  // Clamp visible cutout to viewport with modest padding
  const rawLeft = Number(targetRect.left) - pad;
  const rawTop = Number(targetRect.top) - pad;
  const rawRight = Number(targetRect.left) + Number(targetRect.width) + pad;
  const rawBottom = Number(targetRect.top) + Number(targetRect.height) + pad;

  const sLeft = clamp(rawLeft, 4, vw - 44);
  const sTop = clamp(rawTop, 4, vh - 44);
  const sRight = clamp(rawRight, sLeft + 40, vw - 4);
  const sBottom = clamp(rawBottom, sTop + 40, vh - 4);
  const sWidth = Math.round(sRight - sLeft);
  const sHeight = Math.round(sBottom - sTop);

  const spotlight = {
    left: Math.round(sLeft),
    top: Math.round(sTop),
    width: sWidth,
    height: sHeight,
    radius: sHeight < 72 ? 14 : 20,
  };

  const spaceBelow = vh - sBottom - margin - gap;
  const spaceAbove = sTop - margin - gap;

  let placement = 'bottom';
  let top = sBottom + gap;

  if (spaceBelow >= dialogHeight) {
    placement = 'bottom';
    top = sBottom + gap;
  } else if (spaceAbove >= dialogHeight) {
    placement = 'top';
    top = sTop - gap - dialogHeight;
  } else {
    // Target is taller than remaining vertical space: dock dialogue near bottom safe edge
    // or top if target is heavily skewed toward bottom half of screen.
    if (sTop > vh * 0.45 && spaceAbove >= 140) {
      placement = 'top';
      top = Math.max(margin, sTop - gap - dialogHeight);
    } else {
      placement = 'overlay-bottom';
      top = vh - dialogHeight - margin;
    }
  }

  top = clamp(Math.round(top), margin, vh - dialogHeight - margin);

  // Horizontally center relative to target on desktop, clamp to viewport margins
  const preferredLeft = Math.round(spotlight.left + spotlight.width / 2 - dialogWidth / 2);
  const left = clamp(preferredLeft, margin, vw - dialogWidth - margin);

  return {
    spotlight,
    dialog: {
      left,
      top,
      width: Math.round(dialogWidth),
      placement,
    },
  };
}
