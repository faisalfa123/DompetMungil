import { describe, it, expect } from 'vitest';
import {
  detectBankFromText,
  parseIndonesianDate,
  parseIndonesianAmount,
  parseDelimitedText,
  detectHeaderAndColumns,
  extractTransactionsFromTable,
  parseRawTextMutasi,
} from './bank-parser.js';

const CATEGORIES = [
  { id: 'cat_makan', name: 'Makanan & Minuman', type: 'expense' },
  { id: 'cat_belanja', name: 'Belanja Harian', type: 'expense' },
  { id: 'cat_tagihan', name: 'Listrik, Air & Internet', type: 'expense' },
  { id: 'cat_tarik_tunai', name: 'Tarik Tunai ATM', type: 'expense' },
  { id: 'cat_gaji', name: 'Gaji Bulanan', type: 'income' },
];

describe('bank-parser Indonesian statement parsing', () => {
  it('parses Indonesian dates and short KlikBCA dates with fallback year', () => {
    expect(parseIndonesianDate('15 Des 2026')).toBe('2026-12-15');
    expect(parseIndonesianDate('04/12/2026')).toBe('2026-12-04');
    expect(parseIndonesianDate('12/05', 2026)).toBe('2026-05-12');
    expect(parseIndonesianDate('2026-12-01')).toBe('2026-12-01');
  });

  it('parses Indonesian and US/BCA currency amounts accurately', () => {
    expect(parseIndonesianAmount('Rp 1.250.000,00 DB')).toEqual({ amount: 1250000, hintType: 'expense' });
    expect(parseIndonesianAmount('2,500,000.00 CR')).toEqual({ amount: 2500000, hintType: 'income' });
    expect(parseIndonesianAmount('-48.000')).toEqual({ amount: 48000, hintType: 'expense' });
  });

  it('detects BRImo CSV columns and skips summary rows', async () => {
    const csv = [
      'TGL_TRAN;REMARK;MUTASI_DEBET;MUTASI_KREDIT;SALDO',
      '01/12/2026;GAJI BULANAN PT NUSANTARA;0;12.000.000,00;15.000.000,00',
      '04/12/2026;QRIS WARUNG SOTO;35.000,00;0;14.965.000,00',
      'Saldo Akhir;;35.000,00;12.000.000,00;14.965.000,00',
    ].join('\n');

    expect(detectBankFromText(csv)).toBe('bri');
    const rows = parseDelimitedText(csv);
    const mapping = detectHeaderAndColumns(rows, 'bri');
    const txs = await extractTransactionsFromTable(rows, mapping, { categories: CATEGORIES });

    expect(txs).toHaveLength(2);
    expect(txs[0].type).toBe('income');
    expect(txs[0].amount).toBe(12000000);
    expect(txs[0].category_id).toBe('cat_gaji');
    expect(txs[1].type).toBe('expense');
    expect(txs[1].amount).toBe(35000);
    expect(txs[1].category_id).toBe('cat_makan');
  });

  it('assigns distinct fingerprints to two same-day identical purchases while matching on re-upload', async () => {
    const text = [
      'Periode: Desember 2026',
      '14/12 QRIS KOPI KENANGAN 25.000 DB',
      '14/12 QRIS KOPI KENANGAN 25.000 DB',
    ].join('\n');

    const firstPass = await parseRawTextMutasi(text, { categories: CATEGORIES });
    expect(firstPass).toHaveLength(2);
    expect(firstPass[0].client_tx_id).not.toBe(firstPass[1].client_tx_id);

    const existingIds = new Set(firstPass.map((t) => t.client_tx_id));
    const reuploadPass = await parseRawTextMutasi(text, { categories: CATEGORIES, existingIds });
    expect(reuploadPass.every((t) => t.duplicate === true)).toBe(true);
  });

  it('stitches multi-line KlikBCA/PDF statements cleanly', async () => {
    const multiLine = [
      'KlikBCA Statement Periode: Desember 2026',
      '02/12 TRSF E-BANKING DB',
      '0212/FTSCY/WS95051 VA BIZNET HOME 375.000 DB 14.625.000',
    ].join('\n');

    expect(detectBankFromText(multiLine)).toBe('bca');
    const txs = await parseRawTextMutasi(multiLine, { categories: CATEGORIES });
    expect(txs).toHaveLength(1);
    expect(txs[0].date).toBe('2026-12-02');
    expect(txs[0].amount).toBe(375000);
    expect(txs[0].category_id).toBe('cat_tagihan');
  });
});
