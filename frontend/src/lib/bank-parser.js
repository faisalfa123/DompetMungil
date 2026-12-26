/* 100% Client-Side Indonesian Bank & E-Wallet Statement Parser
 * Supports: Dedicated profiles for BCA, BRI/BRImo, Mandiri/Livin', BNI/wondr, BSI, Jago, SeaBank,
 * GoPay/OVO/DANA/ShopeePay + manual column mapper fallback.
 * Formats: CSV/TSV/TXT, Excel (.xlsx/.xls via lazy bundled xlsx), PDF e-Statement (via lazy bundled pdfjs-dist).
 */

import { classifyTransaction, extractTransactionSignals } from './smart-classifier.js';

export const INDONESIAN_BANKS = [
  { id: 'auto', short: 'Deteksi Otomatis', name: 'Deteksi Otomatis (Semua Bank & E-Wallet)' },
  { id: 'bca', short: 'BCA', name: 'BCA (KlikBCA / myBCA)' },
  { id: 'bri', short: 'BRI / BRImo', name: 'BRI / BRImo' },
  { id: 'mandiri', short: 'Mandiri / Livin', name: 'Bank Mandiri / Livin' },
  { id: 'bni', short: 'BNI / wondr', name: 'BNI / wondr' },
  { id: 'bsi', short: 'BSI', name: 'BSI (Bank Syariah Indonesia)' },
  { id: 'jago', short: 'Bank Jago', name: 'Bank Jago' },
  { id: 'seabank', short: 'SeaBank', name: 'SeaBank' },
  { id: 'ewallet', short: 'GoPay/OVO/DANA', name: 'GoPay / OVO / DANA / ShopeePay' },
  { id: 'other', short: 'Lainnya', name: 'Bank Daerah (BPD) / Pemetaan Manual' },
];

const ID_MONTHS = {
  jan: '01', januari: '01', january: '01',
  feb: '02', februari: '02', february: '02',
  mar: '03', maret: '03', march: '03',
  apr: '04', april: '04',
  mei: '05', may: '05',
  jun: '06', juni: '06', june: '06',
  jul: '07', juli: '07', july: '07',
  agu: '08', ags: '08', agustus: '08', aug: '08', august: '08',
  sep: '09', sept: '09', september: '09',
  okt: '10', oct: '10', oktober: '10', october: '10',
  nov: '11', november: '11',
  des: '12', dec: '12', desember: '12', december: '12',
};

export function detectBankFromText(text) {
  const low = (text || '').toLowerCase();
  if (low.includes('bank central asia') || low.includes('klikbca') || low.includes('mybca') || low.includes('trsf e-banking') || low.includes('ftscy')) return 'bca';
  if (low.includes('bank rakyat indonesia') || low.includes('brimo') || low.includes('briva') || low.includes('tgl_tran')) return 'bri';
  if (low.includes('bank mandiri') || low.includes('livin') || low.includes('mcm ')) return 'mandiri';
  if (low.includes('bank negara indonesia') || low.includes('bni ') || low.includes('wondr')) return 'bni';
  if (low.includes('syariah indonesia') || low.includes('bsi mobile') || low.includes('byond')) return 'bsi';
  if (low.includes('bank jago') || low.includes('kantong jago')) return 'jago';
  if (low.includes('seabank')) return 'seabank';
  if (low.includes('gopay') && low.includes('riwayat')) return 'ewallet';
  if (low.includes('shopeepay') && low.includes('riwayat')) return 'ewallet';
  if (low.includes('ovo') && low.includes('riwayat')) return 'ewallet';
  if (low.includes('dana') && low.includes('riwayat')) return 'ewallet';
  return 'auto';
}

export function extractStatementPeriodYear(text, defaultYear = new Date().getFullYear()) {
  const m = String(text || '').match(/periode\s*:?\s*[^\n]*?(\b20\d{2}\b)/i)
    || String(text || '').match(/\b(20\d{2})\b/);
  return m ? parseInt(m[1], 10) : defaultYear;
}

export function parseIndonesianDate(raw, fallbackYear = new Date().getFullYear()) {
  if (!raw) return '';
  const s = String(raw).trim().replace(/['"]/g, '');

  // YYYY-MM-DD or YYYY/MM/DD
  let m = s.match(/(\d{4})[-/](\d{1,2})[-/](\d{1,2})/);
  if (m) {
    const mo = parseInt(m[2], 10);
    const d = parseInt(m[3], 10);
    if (d >= 1 && d <= 31 && mo >= 1 && mo <= 12) {
      return `${m[1]}-${String(mo).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    }
  }

  // DD/MM/YYYY or DD-MM-YYYY or DD.MM.YYYY
  m = s.match(/(\d{1,2})[-/.](\d{1,2})[-/.](\d{2,4})/);
  if (m) {
    const year = m[3].length === 2 ? `20${m[3]}` : m[3];
    const d = parseInt(m[1], 10);
    const mo = parseInt(m[2], 10);
    if (d >= 1 && d <= 31 && mo >= 1 && mo <= 12) {
      return `${year}-${String(mo).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    }
  }

  // DD MMM YYYY or DD MMM YY (e.g. 12 Des 2026)
  m = s.match(/(\d{1,2})\s+([A-Za-z]{3,10})\s+(\d{2,4})/);
  if (m) {
    const mo = ID_MONTHS[m[2].toLowerCase()];
    if (mo) {
      const year = m[3].length === 2 ? `20${m[3]}` : m[3];
      return `${year}-${mo}-${m[1].padStart(2, '0')}`;
    }
  }

  // Short DD/MM or DD-MM (KlikBCA style)
  m = s.match(/^(\d{1,2})[-/](\d{1,2})$/);
  if (m) {
    const d = parseInt(m[1], 10);
    const mo = parseInt(m[2], 10);
    if (d >= 1 && d <= 31 && mo >= 1 && mo <= 12) {
      return `${fallbackYear}-${String(mo).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    }
  }

  return '';
}

export function parseIndonesianAmount(raw) {
  if (raw === null || raw === undefined) return { amount: 0, hintType: '' };
  let s = String(raw).trim();
  if (!s || s === '-' || s === '0' || s === '0.00' || s === '0,00') {
    return { amount: 0, hintType: '' };
  }

  let hintType = '';
  if (/\b(db|dr|debit|debet|keluar|out)\b/i.test(s) || s.startsWith('-') || (s.startsWith('(') && s.endsWith(')'))) {
    hintType = 'expense';
  } else if (/\b(cr|kredit|credit|masuk|in)\b/i.test(s) || s.startsWith('+')) {
    hintType = 'income';
  }

  s = s.replace(/rp\.?|idr|\s|[a-zA-Z()+-]/gi, '');
  if (!s) return { amount: 0, hintType };

  const lastDot = s.lastIndexOf('.');
  const lastComma = s.lastIndexOf(',');

  if (lastDot !== -1 && lastComma !== -1) {
    if (lastComma > lastDot) {
      // Indonesian: 1.250.000,50
      s = s.replace(/\./g, '').replace(',', '.');
    } else {
      // US/BCA: 1,250,000.50
      s = s.replace(/,/g, '');
    }
  } else if (lastComma !== -1) {
    const after = s.length - lastComma - 1;
    if (after === 2) s = s.replace(',', '.');
    else s = s.replace(/,/g, '');
  } else if (lastDot !== -1) {
    const after = s.length - lastDot - 1;
    if (after === 3) s = s.replace(/\./g, '');
  }

  const val = Math.abs(parseFloat(s));
  return { amount: Number.isFinite(val) ? Math.round(val) : 0, hintType };
}

export function parseDelimitedText(text) {
  const lines = String(text || '').replace(/\r\n/g, '\n').replace(/\r/g, '\n').split('\n').filter((l) => l.trim().length > 0);
  if (lines.length === 0) return [];

  const sample = lines.slice(0, 15).join('\n');
  const counts = {
    ',': (sample.match(/,/g) || []).length,
    ';': (sample.match(/;/g) || []).length,
    '\t': (sample.match(/\t/g) || []).length,
  };
  let delim = ',';
  if (counts[';'] > counts[delim]) delim = ';';
  if (counts['\t'] > counts[delim]) delim = '\t';

  const rows = [];
  for (const line of lines) {
    const cols = [];
    let cur = '';
    let inQuotes = false;
    for (let i = 0; i < line.length; i++) {
      const ch = line[i];
      if (ch === '"') {
        if (inQuotes && line[i + 1] === '"') {
          cur += '"';
          i++;
        } else {
          inQuotes = !inQuotes;
        }
      } else if (ch === delim && !inQuotes) {
        cols.push(cur.trim());
        cur = '';
      } else {
        cur += ch;
      }
    }
    cols.push(cur.trim());
    rows.push(cols);
  }
  return rows;
}

export function detectHeaderAndColumns(rows, bankId = 'auto') {
  const headerKeywords = {
    date: ['tanggal', 'tgl', 'tgl_tran', 'date', 'posting date', 'waktu', 'value date'],
    note: ['keterangan', 'uraian', 'deskripsi', 'remark', 'uraia', 'berita', 'description', 'note', 'transaksi', 'rincian', 'detail'],
    debit: ['debit', 'debet', 'mutasi debet', 'mutasi_debet', 'keluar', 'db', 'penarikan'],
    credit: ['kredit', 'credit', 'mutasi kredit', 'mutasi_kredit', 'masuk', 'cr', 'setoran'],
    amount: ['jumlah', 'nominal', 'mutasi', 'amount', 'nilai', 'total'],
    type: ['tipe', 'jenis', 'd/k', 'db/cr', 'dk', 'type'],
  };

  let headerIdx = -1;
  let bestScore = 0;
  for (let i = 0; i < Math.min(25, rows.length); i++) {
    const cells = rows[i].map((c) => String(c || '').toLowerCase().trim());
    let score = 0;
    for (const group of Object.values(headerKeywords)) {
      if (cells.some((cell) => group.some((kw) => cell === kw || cell.includes(kw)))) score += 1;
    }
    if (score >= 2 && score > bestScore) {
      bestScore = score;
      headerIdx = i;
    }
  }

  const mapping = {
    headerIdx,
    dateCol: -1,
    noteCol: -1,
    debitCol: -1,
    creditCol: -1,
    amountCol: -1,
    typeCol: -1,
    bankId,
  };

  const headerRow = headerIdx >= 0 ? rows[headerIdx] : (rows[0] || []);
  headerRow.forEach((cell, idx) => {
    const low = String(cell || '').toLowerCase().trim();
    if (!low) return;
    if (mapping.dateCol === -1 && headerKeywords.date.some((k) => low === k || low.includes(k))) mapping.dateCol = idx;
    else if (mapping.noteCol === -1 && headerKeywords.note.some((k) => low === k || low.includes(k))) mapping.noteCol = idx;
    else if (mapping.debitCol === -1 && headerKeywords.debit.some((k) => low === k || low.includes(k))) mapping.debitCol = idx;
    else if (mapping.creditCol === -1 && headerKeywords.credit.some((k) => low === k || low.includes(k))) mapping.creditCol = idx;
    else if (mapping.amountCol === -1 && headerKeywords.amount.some((k) => low === k || low.includes(k))) mapping.amountCol = idx;
    else if (mapping.typeCol === -1 && headerKeywords.type.some((k) => low === k || low.includes(k))) mapping.typeCol = idx;
  });

  if (mapping.dateCol === -1 && rows.length > 0) {
    mapping.dateCol = 0;
    mapping.noteCol = Math.min(1, rows[0].length - 1);
    mapping.amountCol = Math.min(2, rows[0].length - 1);
  }

  return mapping;
}

export async function fingerprintTx(date, type, amount, note, seqIndex = 0) {
  const sig = extractTransactionSignals(note, amount, type);
  const core = `${date}|${type}|${Math.round(amount)}|${sig.merchantKey || String(note || '').trim().toLowerCase().slice(0, 60)}|${seqIndex}`;
  if (typeof globalThis !== 'undefined' && globalThis.crypto?.subtle) {
    const enc = new TextEncoder().encode(core);
    const buf = await globalThis.crypto.subtle.digest('SHA-256', enc);
    const hex = Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('');
    return `ctx_bank_${hex.slice(0, 18)}`;
  }
  let h = 2166136261;
  for (let i = 0; i < core.length; i++) {
    h ^= core.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return `ctx_bank_${(h >>> 0).toString(16).padStart(8, '0')}_${Math.round(amount)}_${seqIndex}`;
}

function isSummaryOrNoiseRow(rowText) {
  return /\b(saldo\s*awal|saldo\s*akhir|mutasi\s*debet|mutasi\s*kredit|total\s*mutasi|halaman\s*\d+|page\s*\d+|opening\s*balance|closing\s*balance)\b/i.test(rowText);
}

function enrichWithClassifier(rawItem, context) {
  const result = classifyTransaction(rawItem, context);
  return {
    ...rawItem,
    category_id: result.category_id,
    suggested_type: result.suggested_type,
    to_account_id: result.to_account_id,
    is_internal_transfer: result.is_internal_transfer,
    type: result.suggested_type, // default to smart detected type (transfer/income/expense)
    confidence: result.confidence,
    tier: result.tier,
    reason: result.reason,
    cleanMerchant: result.cleanMerchant,
    merchantKey: result.merchantKey,
    channel: result.channel,
    alternatives: result.alternatives,
  };
}

export async function extractTransactionsFromTable(rows, mapping, context = {}) {
  const existingIds = context.existingIds || new Set();
  const fallbackYear = context.fallbackYear || new Date().getFullYear();
  const startRow = mapping.headerIdx >= 0 ? mapping.headerIdx + 1 : 0;
  const rawItems = [];

  for (let i = startRow; i < rows.length; i++) {
    const r = rows[i];
    if (!r || r.length < 2) continue;
    const joined = r.join(' ');
    if (isSummaryOrNoiseRow(joined)) continue;

    const date = parseIndonesianDate(r[mapping.dateCol], fallbackYear);
    if (!date) continue;

    const note = mapping.noteCol >= 0 ? String(r[mapping.noteCol] || '').trim() : '';
    let amount = 0;
    let type = 'expense';

    if (mapping.debitCol >= 0 || mapping.creditCol >= 0) {
      const deb = mapping.debitCol >= 0 ? parseIndonesianAmount(r[mapping.debitCol]) : { amount: 0 };
      const cre = mapping.creditCol >= 0 ? parseIndonesianAmount(r[mapping.creditCol]) : { amount: 0 };
      if (cre.amount > 0 && deb.amount === 0) {
        amount = cre.amount;
        type = 'income';
      } else if (deb.amount > 0) {
        amount = deb.amount;
        type = 'expense';
      }
    }

    if (amount === 0 && mapping.amountCol >= 0) {
      const parsed = parseIndonesianAmount(r[mapping.amountCol]);
      amount = parsed.amount;
      if (parsed.hintType) type = parsed.hintType;
      if (mapping.typeCol >= 0) {
        const tStr = String(r[mapping.typeCol] || '').toLowerCase();
        if (/\b(cr|kredit|credit|masuk|in)\b/.test(tStr)) type = 'income';
        else if (/\b(db|dr|debit|debet|keluar|out)\b/.test(tStr)) type = 'expense';
      }
    }

    if (amount <= 0) continue;

    rawItems.push({
      date,
      type,
      amount,
      note: note || 'Mutasi Bank',
    });
  }

  return finalizeParsedBatch(rawItems, existingIds, context);
}

const LEAD_DATE_RE = /^(\d{4}[-/]\d{1,2}[-/]\d{1,2}|\d{1,2}[-/.]\d{1,2}[-/.]\d{2,4}|\d{1,2}\s+(?:Jan|Feb|Mar|Apr|Mei|May|Jun|Jul|Agu|Ags|Aug|Sep|Okt|Oct|Nov|Des|Dec)[a-z]*\s+\d{2,4}|\d{1,2}\/\d{1,2})(?:\s|$)/i;

// Stitch multi-line PDF/text bank statements anchored by a leading date
function stitchStatementLines(lines) {
  const stitched = [];
  for (const line of lines) {
    if (isSummaryOrNoiseRow(line)) continue;
    if (LEAD_DATE_RE.test(line)) {
      stitched.push(line);
    } else if (stitched.length > 0) {
      // Append continuation lines (e.g. KlikBCA multi-line remark or Mandiri PDF wrap)
      stitched[stitched.length - 1] = `${stitched[stitched.length - 1]} ${line}`;
    }
  }
  return stitched;
}

export async function parseRawTextMutasi(text, context = {}) {
  const existingIds = context.existingIds || new Set();
  const fallbackYear = extractStatementPeriodYear(text, context.fallbackYear || new Date().getFullYear());
  const rawLines = String(text || '').replace(/\r\n/g, '\n').split('\n').map((l) => l.trim()).filter(Boolean);

  // Stitch multi-line statements if continuation lines exist without leading dates
  const hasUnanchoredContinuation = rawLines.some((l, idx) => idx > 0 && !LEAD_DATE_RE.test(l));
  const lines = hasUnanchoredContinuation ? stitchStatementLines(rawLines) : rawLines;

  const dateRegex = /(\d{4}[-/]\d{1,2}[-/]\d{1,2}|\d{1,2}[-/.]\d{1,2}[-/.]\d{2,4}|\d{1,2}\s+(?:Jan|Feb|Mar|Apr|Mei|May|Jun|Jul|Agu|Ags|Aug|Sep|Okt|Oct|Nov|Des|Dec)[a-z]*\s+\d{2,4}|\b\d{1,2}\/\d{1,2}\b)/i;
  const amountRegex = /(?:rp\.?\s*)?([+-]?\d{1,3}(?:[.,]\d{3})+(?:[.,]\d{2})?|[+-]?\d+(?:[.,]\d{2}))\s*(db|cr|dr|debit|kredit)?/gi;

  const rawItems = [];
  for (const line of lines) {
    if (isSummaryOrNoiseRow(line)) continue;
    const dm = line.match(dateRegex);
    if (!dm) continue;
    const date = parseIndonesianDate(dm[1], fallbackYear);
    if (!date) continue;

    const rest = line.slice(dm.index + dm[0].length);
    const matches = [...rest.matchAll(amountRegex)];
    if (matches.length === 0) continue;

    // Pick explicit DB/CR amount if marked; if trailing balance column exists (>=2 numbers), take penultimate
    let chosen = matches[0];
    if (matches.length >= 2) {
      const marked = matches.find((m) => m[2]);
      chosen = marked || matches[matches.length - 2];
    }

    const parsed = parseIndonesianAmount(`${chosen[1]} ${chosen[2] || ''}`);
    if (parsed.amount <= 0) continue;

    let type = parsed.hintType || 'expense';
    if (!parsed.hintType && /\b(cr|kredit|credit|masuk|terima|setor|gaji|bunga|dividen|cashback|refund)\b/i.test(line) && !/\b(db|debit|debet|keluar|bayar|tarik)\b/i.test(line)) {
      type = 'income';
    }

    let note = line.replace(dm[0], '').replace(chosen[0], '');
    // Strip trailing balance number if two numbers were on the line
    if (matches.length >= 2 && matches[matches.length - 1] !== chosen) {
      note = note.replace(matches[matches.length - 1][0], '');
    }
    note = note.replace(/\s+/g, ' ').trim() || 'Mutasi Teks';

    rawItems.push({ date, type, amount: parsed.amount, note });
  }

  return finalizeParsedBatch(rawItems, existingIds, context);
}

const DEDUP_NOISE_RE = /\b(qris|qrisms|qristrf|brimo|briva|livin|wondr|mybca|klikbca|trsf|transfer|e-banking|mbanking|pembayaran|bayar|ke|dari|via|atm|db|dr|cr|debit|debet|kredit|credit|id|ref|no|rp|idr|ftscy)\b/gi;

export function normalizeNoteForDedup(note) {
  return String(note || '')
    .toLowerCase()
    .replace(/[^a-z0-9\s]/g, ' ')
    .replace(DEDUP_NOISE_RE, ' ')
    .replace(/\b\d{6,}\b/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

export function isSameMerchantNote(normA, normB) {
  if (!normA && !normB) return true;
  if (!normA || !normB) return false;
  if (normA === normB) return true;
  if (normA.length >= 4 && normB.length >= 4 && (normA.includes(normB) || normB.includes(normA))) {
    return true;
  }
  const tokA = new Set(normA.split(' ').filter((w) => w.length >= 2));
  const tokB = new Set(normB.split(' ').filter((w) => w.length >= 2));
  if (tokA.size === 0 || tokB.size === 0) return false;
  let shared = 0;
  for (const w of tokA) {
    if (tokB.has(w)) shared++;
  }
  const union = tokA.size + tokB.size - shared;
  return union > 0 && shared / union >= 0.55;
}

function compatibleTxDirection(typeA, typeB) {
  if (typeA === typeB) return true;
  const outGroup = new Set(['expense', 'transfer']);
  return outGroup.has(typeA) && outGroup.has(typeB);
}

async function finalizeParsedBatch(rawItems, existingIds, context) {
  const seenInBatch = new Map();
  const batchContext = { ...context, batch: rawItems };
  const sourceAccountId = context.sourceAccountId || '';
  const existingPool = (Array.isArray(context.existingTxs) ? context.existingTxs : []).map((tx) => ({
    tx,
    normNote: normalizeNoteForDedup(tx.note || tx.cleanMerchant || ''),
    used: false,
  }));
  const results = [];

  for (const item of rawItems) {
    const sig = extractTransactionSignals(item.note, item.amount, item.type);
    const baseKey = `${item.date}|${item.type}|${Math.round(item.amount)}|${sig.merchantKey}`;
    const seqIndex = seenInBatch.get(baseKey) || 0;
    seenInBatch.set(baseKey, seqIndex + 1);

    const client_tx_id = await fingerprintTx(item.date, item.type, item.amount, item.note, seqIndex);
    const enriched = enrichWithClassifier(item, batchContext);
    const roundedAmt = Math.round(Number(item.amount) || 0);
    const normItem = normalizeNoteForDedup(enriched.cleanMerchant && enriched.cleanMerchant !== 'Transaksi Bank' ? `${enriched.cleanMerchant} ${item.note}` : item.note);
    const normRaw = normalizeNoteForDedup(item.note);

    let duplicate = false;
    let possibleDuplicate = false;
    let duplicateReason = '';

    // Layer 1: Exact fingerprint ID match
    if (existingIds.has(client_tx_id)) {
      duplicate = true;
      duplicateReason = 'Sudah tersimpan sebelumnya (ID mutasi sama).';
      const byId = existingPool.find((p) => !p.used && p.tx.client_tx_id === client_tx_id);
      if (byId) byId.used = true;
    } else {
      // Layer 2: Semantic match against unconsumed existing DB transactions (cross-format & manual entries)
      const sameDayAmtCandidates = existingPool.filter((p) => {
        if (p.used) return false;
        if (String(p.tx.date || '') !== String(item.date || '')) return false;
        if (Math.round(Number(p.tx.amount) || 0) !== roundedAmt) return false;
        if (!compatibleTxDirection(p.tx.type, enriched.type) && !compatibleTxDirection(p.tx.type, item.type)) return false;
        if (sourceAccountId && p.tx.account_id && p.tx.account_id !== sourceAccountId) return false;
        return true;
      });

      const strongMatch = sameDayAmtCandidates.find((p) =>
        isSameMerchantNote(normRaw, p.normNote) || isSameMerchantNote(normItem, p.normNote) || isSameMerchantNote(normalizeNoteForDedup(enriched.cleanMerchant), p.normNote)
      );

      if (strongMatch) {
        strongMatch.used = true;
        duplicate = true;
        duplicateReason = `Duplikat tanggal & nominal dengan "${strongMatch.tx.note || 'transaksi tersimpan'}".`;
      } else if (sameDayAmtCandidates.length > 0) {
        // Layer 3: Soft warning when date + amount + wallet match but merchant differs
        possibleDuplicate = true;
        const refNote = sameDayAmtCandidates[0].tx.note || 'transaksi tersimpan';
        duplicateReason = `Mirip di tanggal sama (nominal cocok dengan "${refNote}").`;
      }
    }

    const tier = !duplicate && possibleDuplicate && enriched.tier === 'high' ? 'medium' : enriched.tier;
    const reason = duplicateReason ? `${duplicateReason} ${enriched.reason}`.trim() : enriched.reason;

    results.push({
      ...enriched,
      tier,
      reason,
      client_tx_id,
      duplicate,
      possibleDuplicate,
      duplicateReason,
      selected: !duplicate,
    });
  }

  return results;
}

export async function parseUploadedFile(file, password = '') {
  const name = (file.name || '').toLowerCase();

  if (name.endsWith('.xlsx') || name.endsWith('.xls')) {
    const XLSX = await import('xlsx');
    const buf = await file.arrayBuffer();
    const wb = XLSX.read(buf, { type: 'array', raw: false });
    const firstSheet = wb.Sheets[wb.SheetNames[0]];
    const rows = XLSX.utils.sheet_to_json(firstSheet, { header: 1, defval: '' });
    const textSample = rows.slice(0, 20).map((r) => r.join(' ')).join('\n');
    return {
      kind: 'table',
      rows,
      detectedBank: detectBankFromText(textSample),
      fallbackYear: extractStatementPeriodYear(textSample),
    };
  }

  if (name.endsWith('.pdf')) {
    const pdfjsLib = await import('pdfjs-dist');
    const { default: workerUrl } = await import('pdfjs-dist/build/pdf.worker.min.mjs?url');
    if (pdfjsLib.GlobalWorkerOptions) {
      pdfjsLib.GlobalWorkerOptions.workerSrc = workerUrl;
    }

    const buf = await file.arrayBuffer();
    const loadingTask = pdfjsLib.getDocument({ data: buf, password: password || undefined });
    const pdf = await loadingTask.promise;
    const allLines = [];

    for (let p = 1; p <= pdf.numPages; p++) {
      const page = await pdf.getPage(p);
      const tc = await page.getTextContent();
      const byY = new Map();
      for (const item of tc.items) {
        const y = Math.round(item.transform[5] / 4) * 4;
        if (!byY.has(y)) byY.set(y, []);
        byY.get(y).push({ x: item.transform[4], str: item.str });
      }
      const sortedYs = [...byY.keys()].sort((a, b) => b - a);
      for (const y of sortedYs) {
        const rowText = byY.get(y)
          .sort((a, b) => a.x - b.x)
          .map((it) => it.str)
          .join(' ')
          .replace(/\s+/g, ' ')
          .trim();
        if (rowText) allLines.push(rowText);
      }
    }

    const fullText = allLines.join('\n');
    return {
      kind: 'text',
      text: fullText,
      detectedBank: detectBankFromText(fullText),
      fallbackYear: extractStatementPeriodYear(fullText),
    };
  }

  // CSV / TSV / TXT
  const text = await file.text();
  const rows = parseDelimitedText(text);
  const detectedBank = detectBankFromText(text.slice(0, 2000));
  const fallbackYear = extractStatementPeriodYear(text.slice(0, 2000));
  if (rows.length > 0 && rows.some((r) => r.length >= 3)) {
    return { kind: 'table', rows, detectedBank, fallbackYear };
  }
  return { kind: 'text', text, detectedBank, fallbackYear };
}
