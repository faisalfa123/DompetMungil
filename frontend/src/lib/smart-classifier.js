/* 100% Local 5-Layer Smart Transaction Classifier for Indonesian Statements
 * Layer 1: Noise & boilerplate cleaner + channel & merchant entity extraction
 * Layer 2: Internal transfer & e-wallet top-up detector (prevents double counting)
 * Layer 3: Multi-signal classification (Merchant Memory + Rules + Structural Context + Naive Bayes + Recurrence/Amount)
 * Layer 4: Automatic online self-learning from every user correction
 * Layer 5: Calibrated confidence score, tier, top alternatives, and human-readable explanation
 */

export const MEMORY_STORAGE_KEY = 'classifier_memory_v1';

const STOPWORDS = new Set([
  'pt', 'cv', 'tbk', 'ud', 'pd', 'ke', 'dari', 'dan', 'di', 'yg', 'yang', 'untuk',
  'db', 'cr', 'dr', 'debit', 'debet', 'kredit', 'credit', 'rp', 'idr', 'tgl',
  'tanggal', 'ref', 'no', 'id', 'trf', 'trsf', 'transfer', 'transaksi', 'pembayaran',
  'bayar', 'switching', 'ebanking', 'e-banking', 'mbanking', 'm-banking', 'bifast',
  'bi-fast', 'ftscy', 'qris', 'qr', 'va', 'briva', 'myva', 'edc', 'pos', 'idn',
]);

const CITY_SUFFIXES = /\b(jakarta(\s+(pusat|selatan|barat|timur|utara))?|bandung|surabaya|semarang|yogyakarta|jogja|medan|bekasi|tangerang(\s+selatan)?|depok|bogor|malang|solo|surakarta|denpasar|bali|makassar|palembang|balikpapan|batam|sidoarjo|cikarang|karawang|idn|indonesia)\s*$/gi;

// Pre-seeded Indonesian financial domain lexicon (weights tuned for Naive Bayes prior + domain matching)
const DOMAIN_PRIORS = {
  cat_makan: {
    tokens: {
      makan: 3.0, minuman: 2.5, warung: 3.2, warteg: 3.4, resto: 3.2, restoran: 3.2,
      cafe: 3.0, kafe: 3.0, kopi: 3.2, coffee: 3.0, kenangan: 2.8, janji: 2.5, jiwa: 2.4,
      fore: 2.6, starbucks: 3.2, tuku: 2.9, point: 1.8, chatime: 3.0, mixue: 3.2,
      bakso: 3.3, soto: 3.3, sate: 3.3, mie: 2.8, ramen: 3.0, nasi: 2.9, padang: 3.0,
      geprek: 3.1, ayam: 2.4, penyet: 2.9, martabak: 3.2, seblak: 3.2, pecel: 3.1,
      gudeg: 3.1, bubur: 3.0, gorengan: 3.0, roti: 2.8, bakery: 3.0, holland: 2.6,
      kue: 2.5, snack: 2.6, jajan: 3.0, kantin: 3.1, catering: 3.0, katering: 3.0,
      gofood: 3.8, grabfood: 3.8, shopeefood: 3.8, mcd: 3.4, mcdonalds: 3.4, kfc: 3.4,
      hokben: 3.4, solaria: 3.3, pizza: 3.2, burger: 3.1, susi: 2.5, sushi: 3.1,
      teh: 2.4, boba: 3.0, sarapan: 3.0, kuliner: 2.8, dapur: 2.3, kedai: 2.8,
      rm: 2.5, bu: 1.3, pak: 1.1,
    },
    bigrams: {
      kopi_kenangan: 4.0, janji_jiwa: 4.0, makan_siang: 4.0, makan_malam: 4.0,
      warung_makan: 4.2, rumah_makan: 4.0, holland_bakery: 3.8, point_coffee: 3.8,
      nasi_padang: 4.0, ayam_geprek: 3.8,
    },
  },
  cat_belanja: {
    tokens: {
      indomaret: 3.3, alfamart: 3.3, alfamidi: 3.3, lawson: 2.8, familymart: 2.9,
      circle: 2.4, superindo: 3.6, hypermart: 3.6, transmart: 3.5, lottemart: 3.5,
      farmers: 3.0, ranch: 2.8, aeon: 3.1, tip: 1.6, tiptop: 3.4, yogya: 2.8,
      pasar: 2.8, sayur: 3.1, buah: 2.8, daging: 2.9, ikan: 2.6, sembako: 3.5,
      beras: 3.4, minyak: 2.5, telur: 3.0, belanja: 3.2, minimarket: 3.4,
      supermarket: 3.4, swalayan: 3.4, toko: 2.3, mart: 2.7, tokopedia: 3.2,
      shopee: 3.0, blibli: 3.2, lazada: 3.2, zalora: 3.1, uniqlo: 3.1, ikea: 3.2,
      ace: 2.6, informa: 3.0, mr: 1.8, diy: 2.6, galon: 3.2, aqua: 2.6, lpg: 3.2,
      sabun: 3.0, detergen: 3.0, popok: 3.3, pampers: 3.4, susu: 2.7,
    },
    bigrams: {
      belanja_harian: 4.2, belanja_bulanan: 4.2, pasar_minggu: 2.4, mr_diy: 3.6,
      isi_galon: 3.8, toko_kelontong: 3.8,
    },
  },
  cat_tagihan: {
    tokens: {
      pln: 4.0, listrik: 3.8, token: 3.2, pdam: 4.0, pam: 3.4, air: 2.0,
      indihome: 4.0, biznet: 4.0, firstmedia: 4.0, myrepublic: 4.0, oxygen: 3.6,
      cbn: 3.6, wifi: 3.6, internet: 3.4, telkom: 3.5, telkomsel: 3.4, halo: 3.0,
      xl: 3.2, indosat: 3.4, im3: 3.3, tri: 2.6, smartfren: 3.3, byu: 3.2,
      pulsa: 3.5, paket: 2.5, kuota: 3.2, bpjs: 3.9, asuransi: 3.6, prudential: 3.6,
      allianz: 3.6, axa: 3.4, pbb: 3.5, pajak: 3.2, samsat: 3.5, stnk: 3.5,
      ipl: 3.6, kebersihan: 3.0, keamanan: 2.8, kontrakan: 3.8, sewa: 3.2,
      kost: 3.6, kos: 3.4, cicilan: 3.6, angsuran: 3.6, kpr: 3.9, leasing: 3.6,
      kartu: 2.2, tagihan: 3.6, admin: 2.8, biaya: 2.4, materai: 3.2,
    },
    bigrams: {
      token_pln: 4.5, token_listrik: 4.5, biznet_home: 4.5, kartu_halo: 4.0,
      bpjs_kesehatan: 4.2, bpjs_ketenagakerjaan: 4.2, biaya_admin: 4.2,
      admin_bank: 4.2, biaya_bulanan: 4.0, paket_data: 3.8, iuran_ipl: 4.0,
    },
  },
  cat_pendidikan: {
    tokens: {
      spp: 4.0, sekolah: 3.8, kuliah: 3.8, ukt: 4.0, kampus: 3.5, universitas: 3.5,
      tk: 3.2, sd: 2.8, smp: 3.1, sma: 3.1, paud: 3.6, daycare: 3.6,
      kursus: 3.6, les: 3.4, bimbel: 3.8, ruangguru: 3.8, zenius: 3.8, kumon: 3.8,
      ef: 2.8, gramedia: 3.7, periplus: 3.5, buku: 3.4, kitab: 3.0, atk: 3.3,
      alat: 1.8, tulis: 2.4, seragam: 3.4, ujian: 3.2, pendaftaran: 2.8,
      ekskul: 3.4, pondok: 3.2, pesantren: 3.4, madrasah: 3.4, udemy: 3.5,
      coursera: 3.5, edukasi: 3.3, pendidikan: 3.6,
    },
    bigrams: {
      uang_pangkal: 4.4, uang_gedung: 4.4, uang_sekolah: 4.4, bayar_spp: 4.5,
      alat_tulis: 3.8, toko_buku: 4.0,
    },
  },
  cat_hiburan: {
    tokens: {
      bioskop: 3.8, xxi: 3.9, cgv: 3.9, cinepolis: 3.8, m_tix: 3.6, tix: 3.2,
      netflix: 3.9, spotify: 3.9, youtube: 3.4, disney: 3.8, vidio: 3.6,
      viu: 3.5, apple: 2.4, steam: 3.7, playstation: 3.7, nintendo: 3.7,
      roblox: 3.6, mlbb: 3.5, game: 3.2, tiket: 3.0, hotel: 3.6, villa: 3.5,
      airbnb: 3.8, traveloka: 3.6, tiketcom: 3.6, agoda: 3.8, pegipegi: 3.6,
      wisata: 3.6, liburan: 3.7, rekreasi: 3.6, taman: 2.4, ancol: 3.7,
      dufan: 3.8, timezone: 3.8, karaoke: 3.6, konser: 3.7, hiburan: 3.6,
      kado: 2.6, mainan: 3.1, hobi: 3.2,
    },
    bigrams: {
      taman_safari: 4.0, jalan_jalan: 4.0, cinema_xxi: 4.2, youtube_premium: 4.0,
      topup_game: 3.8,
    },
  },
  cat_kesehatan: {
    tokens: {
      apotek: 4.0, apotik: 4.0, kimia: 3.0, farma: 3.2, k24: 3.9, century: 3.5,
      guardian: 3.2, watsons: 3.0, halodoc: 4.0, alodokter: 4.0, klinik: 3.8,
      dokter: 3.9, drg: 3.9, gigi: 3.4, puskesmas: 3.9, rs: 3.2, rsud: 3.8,
      rsup: 3.8, hospital: 3.8, rumah: 1.5, sakit: 2.8, siloam: 3.8, hermina: 3.8,
      mitra: 2.0, prodia: 3.9, lab: 3.1, laboratorium: 3.6, obat: 3.7,
      vitamin: 3.5, suplemen: 3.4, imunisasi: 3.9, vaksin: 3.8, cek: 1.8,
      medis: 3.6, kesehatan: 3.7, kacamata: 3.5, optik: 3.6, melawai: 3.6,
    },
    bigrams: {
      rumah_sakit: 4.5, kimia_farma: 4.4, apotek_k24: 4.4, dokter_gigi: 4.3,
      cek_lab: 4.0, mitra_keluarga: 3.8, optik_melawai: 4.0,
    },
  },
  cat_kendaraan: {
    tokens: {
      pertamina: 3.9, shell: 3.9, bp: 3.4, vivo: 3.2, spbu: 3.8, bbm: 3.8,
      bensin: 3.9, pertalite: 3.9, pertamax: 3.9, solar: 3.6, mypertamina: 3.9,
      gojek: 3.4, goride: 3.8, gocar: 3.8, grab: 3.4, grabbike: 3.8, grabcar: 3.8,
      maxim: 3.7, indrive: 3.7, bluebird: 3.8, taksi: 3.6, ojek: 3.6,
      kai: 3.7, kereta: 3.6, whoosh: 3.8, krl: 3.8, commuter: 3.8, mrt: 3.8,
      lrt: 3.8, transjakarta: 3.9, jaklingko: 3.8, bus: 3.0, damri: 3.7,
      tol: 3.7, etoll: 3.8, jasamarga: 3.8, parkir: 3.7, secure: 2.2,
      bengkel: 3.8, servis: 3.5, service: 3.0, oli: 3.6, ban: 3.4, motor: 2.8,
      mobil: 2.8, ahass: 3.8, auto2000: 3.8, tambal: 3.5, cuci: 2.5,
      transport: 3.5, transportasi: 3.6,
    },
    bigrams: {
      blue_bird: 4.0, cuci_mobil: 3.8, cuci_motor: 3.8, isi_bensin: 4.2,
      tarif_tol: 4.0, tiket_kereta: 4.0, servis_motor: 4.0, servis_mobil: 4.0,
    },
  },
  cat_tarik_tunai: {
    tokens: {
      tarik: 3.8, tunai: 3.8, penarikan: 3.9, atm: 3.8, withdrawal: 3.9,
      cash: 2.8, crm: 3.2, setoran: 2.2,
    },
    bigrams: {
      tarik_tunai: 4.8, penarikan_tunai: 4.8, cash_withdrawal: 4.8, tarik_atm: 4.6,
      atm_bersama: 4.2, atm_prima: 4.2, atm_link: 4.2,
    },
  },
  cat_gaji: {
    tokens: {
      gaji: 4.2, payroll: 4.2, salary: 4.2, honor: 3.6, honorarium: 3.8,
      upah: 3.8, tunjangan: 3.6, insentif: 3.2, lembur: 3.5, freelance: 3.4,
      proyek: 3.0, project: 2.9, invoice: 3.2, klien: 3.1, jasa: 2.6,
      penghasilan: 3.5, pendapatan: 3.5,
    },
    bigrams: {
      gaji_bulanan: 4.5, transfer_masuk: 2.6, masuk_freelance: 3.8,
    },
  },
  cat_bonus: {
    tokens: {
      bonus: 4.0, thr: 4.2, cashback: 3.9, hadiah: 3.9, komisi: 3.8,
      reward: 3.6, angpao: 3.8, kado: 3.4, refund: 3.8, pengembalian: 3.5,
      reimburse: 3.8, reimbursement: 3.8, klaim: 3.2, hibah: 3.5,
    },
    bigrams: {
      cashback_promo: 4.2, bonus_tahunan: 4.2,
    },
  },
  cat_invest: {
    tokens: {
      dividen: 4.2, bunga: 3.8, kupon: 4.0, deposito: 4.0, reksadana: 4.2,
      bibit: 4.0, bareksa: 4.0, ajaib: 3.8, stockbit: 3.9, pluang: 3.8,
      saham: 4.0, obligasi: 4.0, sbn: 4.0, ori: 3.8, sbr: 3.8, sukuk: 4.0,
      bagi: 2.2, hasil: 2.4, nisbah: 3.9, giro: 3.4, tabungan: 2.5, emas: 3.4,
    },
    bigrams: {
      bagi_hasil: 4.2, bunga_tabungan: 4.3, jasa_giro: 4.2, bunga_rek: 4.2,
    },
  },
};

const EWALLET_HINTS = [
  { keywords: ['gopay', 'go-pay'], accountHint: 'gopay', label: 'GoPay' },
  { keywords: ['ovo'], accountHint: 'ovo', label: 'OVO' },
  { keywords: ['dana'], accountHint: 'dana', label: 'DANA' },
  { keywords: ['shopeepay', 'spay'], accountHint: 'shopee', label: 'ShopeePay' },
  { keywords: ['linkaja'], accountHint: 'linkaja', label: 'LinkAja' },
  { keywords: ['flazz', 'emoney', 'e-money', 'brizzi', 'tapcash'], accountHint: 'ewallet', label: 'Uang Elektronik' },
];

export const SAMPLE_STATEMENT_TEXT = [
  '01/12/2026 TRANSFER MASUK GAJI BULANAN PT NUSANTARA 12.500.000 CR',
  '02/12/2026 TRSF E-BANKING DB 0212/FTSCY/WS95051 VA BIZNET HOME 375.000 DB',
  '04/12/2026 QRIS 936000140000128 WARUNG BU SITI 38.000 DB',
  '06/12/2026 TARIK TUNAI ATM SPBU PERTAMINA 500.000 DB',
  '08/12/2026 QRIS INDOMARET TOKEN PLN LISTRIK 202.500 DB',
  '10/12/2026 TRSF E-BANKING CR 1012/FTSCY FREELANCE DESAIN UI 2.250.000 CR',
  '12/12/2026 BI-FAST DB TOP UP GOPAY 081234567890 300.000 DB',
  '14/12/2026 QRIS KOPI KENANGAN JAKARTA 48.000 DB',
  '15/12/2026 QRIS 936000140000991 WARUNG BU SITI 42.000 DB',
  '16/12/2026 BIAYA ADMIN BULANAN 15.000 DB',
].join('\n');

function titleCase(str) {
  return str
    .split(/\s+/)
    .filter(Boolean)
    .map((w, idx) => {
      if (/^(pln|pdam|atm|spbu|va|qris|bpjs|spp|ukt|kpr|tk|sd|smp|sma|ui|rs|k24|xl|bri|bca|bni|bsi|ovo|rm)$/i.test(w)) {
        return w.toUpperCase();
      }
      if (idx > 0 && /^(di|ke|dari|dan|di)$/i.test(w)) return w.toLowerCase();
      return w.charAt(0).toUpperCase() + w.slice(1).toLowerCase();
    })
    .join(' ');
}

export function extractTransactionSignals(rawNote, amount = 0, txType = 'expense') {
  const raw = String(rawNote || '').trim();
  const low = raw.toLowerCase();

  // 1. Detect banking channel
  let channel = 'other';
  if (/\b(tarik\s*tunai|penarikan\s*tunai|cash\s*withdrawal|tarik\s*atm)\b/i.test(low) || /\batm\b/i.test(low) && /\b(tarik|tunai|withdrawal|bersama|prima|link)\b/i.test(low)) {
    channel = 'atm';
  } else if (/\b(top\s*up|topup|isi\s*saldo|isian)\b/i.test(low) && /\b(gopay|go-pay|ovo|dana|shopeepay|spay|linkaja|flazz|e-?money|brizzi|tapcash|sakuku)\b/i.test(low)) {
    channel = 'ewallet_topup';
  } else if (/\b(biaya\s*adm(?:in)?|admin\s*bank|biaya\s*bulanan|biaya\s*transfer|biaya\s*bi-?fast|biaya\s*sms|materai|pajak\s*bunga)\b/i.test(low)) {
    channel = 'fee';
  } else if (/\b(bunga\s*(tabungan|rek|deposito)|jasa\s*giro|bagi\s*hasil|nisbah|dividen|kupon)\b/i.test(low)) {
    channel = 'interest';
  } else if (/\b(qris|qr\s*payment|pembayaran\s*qr|qr\s*bayar)\b/i.test(low)) {
    channel = 'qris';
  } else if (/\b(briva|myva|virtual\s*account|\bva\b)\b/i.test(low)) {
    channel = 'va';
  } else if (/\b(autodebet|auto\s*debit)\b/i.test(low)) {
    channel = 'autodebet';
  } else if (/\b(bi-?fast|bifast)\b/i.test(low)) {
    channel = 'bifast';
  } else if (/\b(trsf|transfer|trf|switching|pemindahbukuan)\b/i.test(low)) {
    channel = 'transfer';
  } else if (/\b(debit\s*card|edc|visa|mastercard|gpn)\b/i.test(low)) {
    channel = 'card';
  }

  // 2. Clean banking boilerplate to isolate merchant/description
  let cleaned = raw
    .replace(/\b\d{4}\/[a-z0-9/]+\b/gi, ' ')
    .replace(/\b(trsf\s*e-?banking|ftscy\/ws\d*|ftscy|switching\s*(db|cr)?|bi-?fast\s*(db|cr)?|pembayaran\s*qr(?:is)?|qr\s*payment|qr\s*bayar|qris|briva|myva|virtual\s*account|autodebet|auto\s*debit)\b/gi, ' ')
    .replace(/\b(tanggal|tgl)\s*:?\s*\d{1,2}[-/.]\d{1,2}(?:[-/.]\d{2,4})?\b/gi, ' ')
    .replace(/\b(ref|no\.?\s*ref|id)\s*[:.#-]?\s*[a-z0-9-]{4,}\b/gi, ' ')
    .replace(/\b(db|cr|dr|debit|debet|kredit|credit)\b/gi, ' ')
    .replace(/\b\d{6,}\b/g, ' ') // Strip long VA, phone, QRIS NMID codes
    .replace(/[^\p{L}\p{N}\s.&'/-]/gu, ' ')
    .replace(/\s+/g, ' ')
    .trim();

  // Trim trailing city noise only if we still have words before it
  const withoutCity = cleaned.replace(CITY_SUFFIXES, '').replace(/\s+/g, ' ').trim();
  if (withoutCity.split(/\s+/).length >= 1 && withoutCity.length >= 3) {
    cleaned = withoutCity;
  }

  if (!cleaned || cleaned.length < 2) {
    cleaned = raw.replace(/\s+/g, ' ').trim() || 'Transaksi Bank';
  }

  const cleanMerchant = titleCase(cleaned).slice(0, 64);

  // 3. Tokenize from cleaned + channel context (keep tokens like tarik, tunai, spbu, pln, indomaret)
  const tokenSource = raw
    .toLowerCase()
    .replace(/\b\d{4}\/[a-z0-9]+\b/g, ' ')
    .replace(/\b\d{5,}\b/g, ' ')
    .replace(/[^a-z0-9\s]/g, ' ');

  const rawWords = tokenSource.split(/\s+/).filter(Boolean);
  const tokens = [];
  for (const w of rawWords) {
    if (w.length < 2) continue;
    if (/^\d+$/.test(w)) continue;
    if (STOPWORDS.has(w)) continue;
    tokens.push(w);
  }

  const bigrams = [];
  for (let i = 0; i < tokens.length - 1; i++) {
    bigrams.push(`${tokens[i]}_${tokens[i + 1]}`);
  }

  // Canonical merchant key for learning & duplicate grouping
  const keyTokens = cleanMerchant
    .toLowerCase()
    .replace(/[^a-z0-9\s]/g, ' ')
    .split(/\s+/)
    .filter((w) => w.length >= 2 && !/^\d+$/.test(w) && !STOPWORDS.has(w));
  const merchantKey = (keyTokens.slice(0, 5).join(' ') || cleanMerchant.toLowerCase()).slice(0, 48);

  return {
    channel,
    cleanMerchant,
    merchantKey,
    tokens: [...new Set(tokens)],
    bigrams: [...new Set(bigrams)],
    amount: Number(amount) || 0,
    txType,
  };
}

export function createEmptyMemory() {
  return {
    version: 1,
    merchants: {}, // merchantKey -> { [txType]: { category_id, count, updatedAt } }
    nb: {
      catCounts: {},    // category_id -> count
      tokenCounts: {},  // category_id -> { token: count }
      bigramCounts: {}, // category_id -> { bigram: count }
    },
    stats: {
      learnedCorrections: 0,
      trainedFromHistory: 0,
    },
  };
}

export function normalizeMemory(raw) {
  const base = createEmptyMemory();
  if (!raw || typeof raw !== 'object') return base;
  return {
    version: 1,
    merchants: raw.merchants && typeof raw.merchants === 'object' ? raw.merchants : {},
    nb: {
      catCounts: raw.nb?.catCounts || {},
      tokenCounts: raw.nb?.tokenCounts || {},
      bigramCounts: raw.nb?.bigramCounts || {},
    },
    stats: {
      learnedCorrections: Number(raw.stats?.learnedCorrections || 0),
      trainedFromHistory: Number(raw.stats?.trainedFromHistory || 0),
    },
  };
}

function addObservationToNB(memory, signals, categoryId, weight = 1) {
  if (!categoryId || !signals) return;
  const nb = memory.nb;
  nb.catCounts[categoryId] = (nb.catCounts[categoryId] || 0) + weight;
  if (!nb.tokenCounts[categoryId]) nb.tokenCounts[categoryId] = {};
  if (!nb.bigramCounts[categoryId]) nb.bigramCounts[categoryId] = {};

  for (const tok of signals.tokens) {
    nb.tokenCounts[categoryId][tok] = (nb.tokenCounts[categoryId][tok] || 0) + weight;
  }
  for (const bg of signals.bigrams) {
    nb.bigramCounts[categoryId][bg] = (nb.bigramCounts[categoryId][bg] || 0) + weight;
  }
}

export function trainFromTransactions(memoryInput, transactions = []) {
  const memory = createEmptyMemory();
  // Preserve explicit manual corrections in merchants
  const prevMerchants = memoryInput?.merchants || {};
  for (const [k, v] of Object.entries(prevMerchants)) {
    memory.merchants[k] = JSON.parse(JSON.stringify(v));
  }
  memory.stats.learnedCorrections = Number(memoryInput?.stats?.learnedCorrections || 0);

  let trained = 0;
  for (const tx of transactions) {
    if (!tx || tx.type === 'transfer' || !tx.category_id || !tx.note) continue;
    const sig = extractTransactionSignals(tx.note, tx.amount, tx.type);
    if (!sig.merchantKey || sig.tokens.length === 0) continue;

    addObservationToNB(memory, sig, tx.category_id, 1);

    // Record historical merchant frequency softly (don't overwrite higher manual count unless same)
    if (!memory.merchants[sig.merchantKey]) memory.merchants[sig.merchantKey] = {};
    const cur = memory.merchants[sig.merchantKey][tx.type];
    if (!cur) {
      memory.merchants[sig.merchantKey][tx.type] = {
        category_id: tx.category_id,
        count: 1,
        manual: false,
        cleanMerchant: sig.cleanMerchant,
        updatedAt: tx.date || new Date().toISOString().slice(0, 10),
      };
    } else if (cur.category_id === tx.category_id && !cur.manual) {
      cur.count += 1;
    }
    trained += 1;
  }
  memory.stats.trainedFromHistory = trained;
  return memory;
}

export function learnCorrection(memoryInput, rawNote, oldCategoryId, newCategoryId, txType = 'expense', amount = 0) {
  const memory = normalizeMemory(JSON.parse(JSON.stringify(memoryInput || createEmptyMemory())));
  if (!newCategoryId || txType === 'transfer') return memory;

  const sig = extractTransactionSignals(rawNote, amount, txType);
  if (sig.merchantKey) {
    if (!memory.merchants[sig.merchantKey]) memory.merchants[sig.merchantKey] = {};
    memory.merchants[sig.merchantKey][txType] = {
      category_id: newCategoryId,
      count: (memory.merchants[sig.merchantKey][txType]?.category_id === newCategoryId
        ? (memory.merchants[sig.merchantKey][txType]?.count || 0)
        : 0) + 2,
      manual: true,
      cleanMerchant: sig.cleanMerchant,
      updatedAt: new Date().toISOString().slice(0, 10),
    };
  }

  // Boost positive weights for newCategoryId in Naive Bayes
  addObservationToNB(memory, sig, newCategoryId, 3);

  // Dampen oldCategoryId slightly if it existed
  if (oldCategoryId && oldCategoryId !== newCategoryId && memory.nb.tokenCounts[oldCategoryId]) {
    for (const tok of sig.tokens) {
      if (memory.nb.tokenCounts[oldCategoryId][tok]) {
        memory.nb.tokenCounts[oldCategoryId][tok] = Math.max(0, memory.nb.tokenCounts[oldCategoryId][tok] - 1);
      }
    }
  }

  memory.stats.learnedCorrections += 1;
  return memory;
}

export function forgetMerchant(memoryInput, merchantKey) {
  const memory = normalizeMemory(JSON.parse(JSON.stringify(memoryInput || createEmptyMemory())));
  delete memory.merchants[merchantKey];
  return memory;
}

export function detectInternalTransfer(tx, signals, context = {}) {
  const { accounts = [], sourceAccountId = '', batch = [], existingTxs = [] } = context;
  const low = String(tx.note || '').toLowerCase();
  const txType = tx.type || 'expense';

  // Case 1: Explicit e-wallet top-up / self-funding pattern on expense
  if (txType === 'expense' && (signals.channel === 'ewallet_topup' || /\b(pindah\s*dana|pindah\s*buku|top\s*up\s*(saldo|dompet)|isi\s*saldo)\b/i.test(low))) {
    let targetAcc = null;
    for (const hint of EWALLET_HINTS) {
      if (hint.keywords.some((kw) => low.includes(kw))) {
        targetAcc = accounts.find(
          (a) => a.id !== sourceAccountId && (
            a.name.toLowerCase().includes(hint.accountHint) ||
            a.type === 'ewallet'
          )
        );
        if (targetAcc) break;
      }
    }
    if (!targetAcc) {
      targetAcc = accounts.find((a) => a.id !== sourceAccountId && a.type === 'ewallet')
        || accounts.find((a) => a.id !== sourceAccountId);
    }
    return {
      isInternalTransfer: true,
      suggestedType: 'transfer',
      toAccountId: targetAcc?.id || '',
      reason: targetAcc
        ? `Terdeteksi top-up / pindah dana ke ${targetAcc.name} (bukan pengeluaran)`
        : 'Terdeteksi top-up e-wallet / pindah dana antar-dompet sendiri',
    };
  }

  // Case 2: Transfer note mentions one of the user's other accounts explicitly
  if (txType === 'expense' && (signals.channel === 'transfer' || signals.channel === 'bifast')) {
    const matchedAcc = accounts.find((a) => {
      if (a.id === sourceAccountId) return false;
      const nameLow = (a.name || '').toLowerCase().trim();
      return nameLow.length >= 4 && low.includes(nameLow);
    });
    if (matchedAcc) {
      return {
        isInternalTransfer: true,
        suggestedType: 'transfer',
        toAccountId: matchedAcc.id,
        reason: `Transfer menuju dompet sendiri (${matchedAcc.name})`,
      };
    }
  }

  // Case 3: Matching opposing transaction within ±1 day & exact same amount across different account
  if (tx.date && tx.amount > 0) {
    const tTime = new Date(tx.date).getTime();
    const oppositeType = txType === 'expense' ? 'income' : 'expense';
    const pool = [...existingTxs, ...batch];
    const match = pool.find((other) => {
      if (!other || other === tx) return false;
      if (other.type !== oppositeType) return false;
      if (Math.round(other.amount) !== Math.round(tx.amount)) return false;
      if (other.account_id && sourceAccountId && other.account_id === sourceAccountId) return false;
      const oTime = new Date(other.date).getTime();
      return Number.isFinite(tTime) && Number.isFinite(oTime) && Math.abs(tTime - oTime) <= 86400000;
    });
    if (match) {
      const targetAcc = accounts.find((a) => a.id === match.account_id)
        || accounts.find((a) => a.id !== sourceAccountId);
      return {
        isInternalTransfer: true,
        suggestedType: 'transfer',
        toAccountId: txType === 'expense' ? (targetAcc?.id || '') : sourceAccountId,
        reason: 'Cocok pasangan masuk/keluar nominal sama antar-dompet dalam 1 hari',
      };
    }
  }

  return { isInternalTransfer: false, suggestedType: txType, toAccountId: '', reason: '' };
}

function getDayFromDate(dateStr) {
  const m = String(dateStr || '').match(/^\d{4}-\d{2}-(\d{2})/);
  return m ? parseInt(m[1], 10) : 0;
}

export function classifyTransaction(tx, context = {}) {
  const {
    rules = [],
    categories = [],
    memory: rawMemory = null,
    accounts = [],
    bills = [],
    settings = {},
    sourceAccountId = '',
    batch = [],
    existingTxs = [],
  } = context;

  const memory = normalizeMemory(rawMemory);
  const rawNote = String(tx.note || '');
  const lowNote = rawNote.toLowerCase();
  const txType = tx.type === 'income' ? 'income' : (tx.type === 'transfer' ? 'transfer' : 'expense');
  const signals = extractTransactionSignals(rawNote, tx.amount, txType);

  // Layer 2 check: internal transfer
  const transferCheck = detectInternalTransfer(tx, signals, {
    accounts,
    sourceAccountId: sourceAccountId || tx.account_id || '',
    batch,
    existingTxs,
  });

  // Candidate categories matching txType
  const candidates = categories.filter((c) => c.type === txType);
  const fallbackCat = candidates[0]?.id || (txType === 'income' ? 'cat_gaji' : 'cat_belanja');
  if (candidates.length === 0) {
    return {
      category_id: fallbackCat,
      suggested_type: transferCheck.suggestedType,
      to_account_id: transferCheck.toAccountId,
      is_internal_transfer: transferCheck.isInternalTransfer,
      confidence: 0.35,
      tier: 'low',
      reason: transferCheck.isInternalTransfer ? transferCheck.reason : 'Menggunakan kategori bawaan',
      cleanMerchant: signals.cleanMerchant,
      merchantKey: signals.merchantKey,
      channel: signals.channel,
      alternatives: [],
    };
  }

  // Score accumulator per category
  const scores = {};
  const reasons = {};
  for (const c of candidates) {
    scores[c.id] = 0.05; // Small baseline prior
    reasons[c.id] = [];
  }

  const addScore = (catId, delta, reasonText) => {
    if (scores[catId] === undefined) return;
    scores[catId] += delta;
    if (reasonText) reasons[catId].push({ delta, text: reasonText });
  };

  // Signal 1: Structural context disambiguators (override naive keyword collisions)
  if (txType === 'expense') {
    if (signals.channel === 'atm' && scores.cat_tarik_tunai !== undefined) {
      addScore('cat_tarik_tunai', 6.5, 'Kanal penarikan tunai ATM');
    }
    if (
      /\b(pln|token\s*pln|listrik|pdam|indihome|biznet|firstmedia|myrepublic|bpjs|pbb|samsat|telkom|telkomsel|indosat|xl|smartfren|pulsa|kuota|paket\s*data|ipl|cicilan|kpr)\b/i.test(lowNote) &&
      scores.cat_tagihan !== undefined
    ) {
      addScore('cat_tagihan', 5.8, 'Layanan utilitas / tagihan teridentifikasi');
    }
    if (signals.channel === 'fee' && scores.cat_tagihan !== undefined) {
      addScore('cat_tagihan', 5.2, 'Biaya administrasi / layanan bank');
    }
  } else if (txType === 'income') {
    if (signals.channel === 'interest' && scores.cat_invest !== undefined) {
      addScore('cat_invest', 5.8, 'Bunga / bagi hasil / imbal investasi');
    }
  }

  // Signal 2: Learned Merchant Memory (self-learning from user corrections & history)
  const memEntry = memory.merchants[signals.merchantKey]?.[txType];
  if (memEntry && scores[memEntry.category_id] !== undefined) {
    const boost = memEntry.manual ? Math.min(9.5, 6.8 + memEntry.count * 0.6) : Math.min(4.6, 2.2 + memEntry.count * 0.45);
    addScore(
      memEntry.category_id,
      boost,
      memEntry.manual
        ? `Belajar dari koreksi Anda pada "${signals.cleanMerchant}"`
        : `Cocok histori "${signals.cleanMerchant}" (${memEntry.count}x)`
    );
  }

  // Signal 3: Explicit User Category Rules (priority-weighted)
  const sortedRules = [...rules].sort((a, b) => (b.priority || 0) - (a.priority || 0));
  for (const rule of sortedRules) {
    if (rule.tx_type && rule.tx_type !== 'any' && rule.tx_type !== txType) continue;
    if (scores[rule.category_id] === undefined) continue;
    const keywords = String(rule.keyword || '').split(',').map((k) => k.trim().toLowerCase()).filter(Boolean);
    const matchedKw = keywords.find((kw) => lowNote.includes(kw));
    if (matchedKw) {
      const ruleBoost = 2.6 + Math.min(2.0, (rule.priority || 10) / 15);
      addScore(rule.category_id, ruleBoost, `Cocok aturan kata kunci "${matchedKw}"`);
    }
  }

  // Signal 4: Domain Priors + Online Naive Bayes Log-Likelihood
  const totalNbDocs = Object.values(memory.nb.catCounts).reduce((a, b) => a + b, 0);
  for (const c of candidates) {
    const prior = DOMAIN_PRIORS[c.id];
    if (prior) {
      for (const tok of signals.tokens) {
        if (prior.tokens[tok]) {
          addScore(c.id, prior.tokens[tok] * 0.72, `Pola merchant "${tok}"`);
        }
      }
      for (const bg of signals.bigrams) {
        if (prior.bigrams[bg]) {
          addScore(c.id, prior.bigrams[bg] * 0.95, `Frasa khas "${bg.replace(/_/g, ' ')}"`);
        }
      }
    }

    // Online user Naive Bayes contribution
    const catDocCount = memory.nb.catCounts[c.id] || 0;
    if (catDocCount > 0 && totalNbDocs > 0) {
      const tokMap = memory.nb.tokenCounts[c.id] || {};
      const bgMap = memory.nb.bigramCounts[c.id] || {};
      let nbBonus = 0;
      for (const tok of signals.tokens) {
        if (tokMap[tok]) nbBonus += Math.min(1.4, Math.log1p(tokMap[tok]) * 0.65);
      }
      for (const bg of signals.bigrams) {
        if (bgMap[bg]) nbBonus += Math.min(1.8, Math.log1p(bgMap[bg]) * 0.85);
      }
      if (nbBonus > 0) {
        addScore(c.id, Math.min(4.5, nbBonus), 'Pola kata terlatih dari catatan Anda');
      }
    }
  }

  // Signal 5: Recurrence, Payday, & Amount Range heuristics
  const txDay = getDayFromDate(tx.date);
  const amount = Number(tx.amount) || 0;

  if (txType === 'expense' && bills.length > 0 && amount > 0) {
    for (const bill of bills) {
      if (!bill.active || !bill.category_id || scores[bill.category_id] === undefined) continue;
      const diffRatio = Math.abs(bill.amount - amount) / Math.max(1, bill.amount);
      const dayGap = txDay && bill.due_day ? Math.abs(txDay - bill.due_day) : 99;
      if (diffRatio <= 0.08 && dayGap <= 5) {
        addScore(bill.category_id, 3.8, `Nominal & tanggal cocok tagihan "${bill.title}"`);
      } else if (diffRatio <= 0.02 && bill.amount >= 50000) {
        addScore(bill.category_id, 2.2, `Nominal mirip tagihan rutin "${bill.title}"`);
      }
    }
  }

  if (txType === 'income' && scores.cat_gaji !== undefined) {
    const payday = parseInt(settings.payday_day || '0', 10);
    if (payday >= 1 && payday <= 31 && txDay && Math.abs(txDay - payday) <= 3 && amount >= 1000000) {
      addScore('cat_gaji', 2.4, 'Pemasukan nominal besar dekat tanggal gajian');
    }
  }

  // Gentle QRIS/amount contextual prior ONLY as a subtle tie-breaker
  if (txType === 'expense' && signals.channel === 'qris' && amount > 0) {
    if (amount <= 55000 && scores.cat_makan !== undefined) {
      addScore('cat_makan', 0.45, 'Transaksi QRIS nominal ringan');
    } else if (amount >= 250000 && scores.cat_belanja !== undefined) {
      addScore('cat_belanja', 0.35, 'Transaksi QRIS nominal belanja');
    }
  }

  // Convert scores to softmax probabilities
  const ranked = candidates
    .map((c) => ({ id: c.id, score: scores[c.id] || 0 }))
    .sort((a, b) => b.score - a.score);

  const maxScore = ranked[0].score;
  const exps = ranked.map((r) => Math.exp(Math.min(12, r.score - maxScore)));
  const sumExp = exps.reduce((a, b) => a + b, 0) || 1;
  const probs = ranked.map((r, i) => ({
    category_id: r.id,
    score: r.score,
    prob: exps[i] / sumExp,
  }));

  const best = probs[0];
  // Scale confidence meaningfully so bare baseline (0.05) maps to low ~0.35, while strong signal >= 0.82
  const evidenceStrength = Math.max(0, best.score - 0.05);
  const rawConf = evidenceStrength < 0.6
    ? Math.min(0.46, 0.25 + evidenceStrength * 0.3)
    : best.prob * Math.min(0.99, 0.58 + Math.min(0.41, evidenceStrength * 0.08));
  const confidence = Number(Math.max(0.2, Math.min(0.99, rawConf)).toFixed(2));

  const tier = confidence >= 0.76 ? 'high' : (confidence >= 0.50 ? 'medium' : 'low');

  const topReasonList = (reasons[best.category_id] || []).sort((a, b) => b.delta - a.delta);
  let reason = topReasonList[0]?.text || 'Belum cukup pola; mohon pilih kategori';
  if (transferCheck.isInternalTransfer) {
    reason = transferCheck.reason;
  } else if (tier === 'low' && topReasonList.length === 0) {
    reason = `Merchant "${signals.cleanMerchant}" belum dikenal; pilih sekali agar diingat`;
  }

  return {
    category_id: best.category_id,
    suggested_type: transferCheck.suggestedType,
    to_account_id: transferCheck.toAccountId,
    is_internal_transfer: transferCheck.isInternalTransfer,
    confidence: transferCheck.isInternalTransfer ? Math.max(confidence, 0.88) : confidence,
    tier: transferCheck.isInternalTransfer ? 'high' : tier,
    reason,
    cleanMerchant: signals.cleanMerchant,
    merchantKey: signals.merchantKey,
    channel: signals.channel,
    alternatives: probs.slice(1, 3).map((p) => ({
      category_id: p.category_id,
      confidence: Number((p.prob * 0.9).toFixed(2)),
    })),
  };
}
