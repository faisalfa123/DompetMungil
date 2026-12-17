/* Formatting & Ghost Quick-Entry Utilities for DompetMungil */

const DEFAULT_MERCHANTS = [
  'Kopi Kenangan',
  'Indomaret',
  'Alfamart',
  'Warung Makan',
  'Token PLN Listrik',
  'Bensin Pertamina',
  'GoFood',
  'ShopeePay',
  'Transfer Gaji',
  'Internet Biznet',
  'Apotek K24',
];

export function formatThousandInput(raw) {
  if (raw === null || raw === undefined) return '';
  const digitsOnly = String(raw).replace(/\D/g, '');
  if (!digitsOnly) return '';
  const normalized = digitsOnly.replace(/^0+(?=\d)/, '');
  return normalized.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

export function parseFormattedNumber(raw) {
  if (raw === null || raw === undefined) return 0;
  const digits = String(raw).replace(/\D/g, '');
  if (!digits) return 0;
  const val = parseInt(digits, 10);
  return Number.isFinite(val) ? val : 0;
}

export function parseQuickEntryText(rawText) {
  let text = String(rawText || '').trim();
  if (!text) {
    return { type: 'expense', amount: 0, note: '', formattedAmount: '' };
  }

  let type = 'expense';
  if (text.startsWith('+')) {
    type = 'income';
    text = text.slice(1).trim();
  } else if (text.startsWith('-')) {
    type = 'expense';
    text = text.slice(1).trim();
  }

  // Match the last numeric amount token, optionally followed by k/rb/ribu/jt/juta
  const matches = [...text.matchAll(/(?:^|\s)(?:rp\.?\s*)?(\d{1,3}(?:\.\d{3})+|\d+)(?:\s*(k|rb|ribu|jt|juta))?(?=\s|$)/gi)];
  let amount = 0;
  let note = text;

  if (matches.length > 0) {
    const last = matches[matches.length - 1];
    const baseNum = parseInt(String(last[1]).replace(/\./g, ''), 10) || 0;
    const unit = (last[2] || '').toLowerCase();
    let mult = 1;
    if (unit === 'k' || unit === 'rb' || unit === 'ribu') mult = 1000;
    else if (unit === 'jt' || unit === 'juta') mult = 1000000;
    amount = baseNum * mult;

    const start = last.index;
    const end = start + last[0].length;
    note = (text.slice(0, start) + ' ' + text.slice(end)).replace(/\s+/g, ' ').trim();
  }

  return {
    type,
    amount,
    note,
    formattedAmount: amount > 0 ? formatThousandInput(amount) : '',
  };
}

export function findGhostCompletion(rawInput, learnedMerchants = []) {
  const str = String(rawInput || '');
  // Only suggest merchant completion before the user starts typing a trailing number
  if (!str || /\d/.test(str)) return null;
  const trimmedLeft = str.replace(/^[+-]\s*/, '');
  if (trimmedLeft.length < 2) return null;

  const low = trimmedLeft.toLowerCase();
  const pool = [...new Set([...learnedMerchants.filter(Boolean), ...DEFAULT_MERCHANTS])];

  for (const candidate of pool) {
    const candLow = candidate.toLowerCase();
    if (candLow.startsWith(low) && candidate.length > trimmedLeft.length) {
      return {
        fullMatch: candidate,
        suffix: candidate.slice(trimmedLeft.length),
      };
    }
  }
  return null;
}
