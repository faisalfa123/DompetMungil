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

  it('skips cross-format and manual-entry duplicates on the same date while flagging different merchants', async () => {
    const existingTxs = [
      {
        id: 'tx_manual_1',
        client_tx_id: 'tx_random_manual',
        account_id: 'acc_bank',
        date: '2026-12-14',
        type: 'expense',
        amount: 25000,
        note: 'Kopi Kenangan',
      },
      {
        id: 'tx_manual_2',
        client_tx_id: 'tx_random_manual_2',
        account_id: 'acc_bank',
        date: '2026-12-15',
        type: 'expense',
        amount: 50000,
        note: 'Warteg Bahari',
      },
    ];

    const statement = [
      'Periode: Desember 2026',
      '14/12 QRIS BRIMO KOPI KENANGAN 123456789 25.000 DB',
      '14/12 QRIS KOPI KENANGAN 25.000 DB',
      '15/12 QRIS TOKO BUKU MERDEKA 50.000 DB',
    ].join('\n');

    const txs = await parseRawTextMutasi(statement, {
      categories: CATEGORIES,
      existingIds: new Set(['tx_random_manual', 'tx_random_manual_2']),
      existingTxs,
      sourceAccountId: 'acc_bank',
    });

    expect(txs).toHaveLength(3);
    // First coffee matches manual entry semantically -> duplicate skipped!
    expect(txs[0].duplicate).toBe(true);
    expect(txs[0].selected).toBe(false);
    // Second legitimate coffee on same day -> NOT skipped (pool consumed by row 1)!
    // Note: row 2 matches same-day/amount pool? Wait, existingTxs only had 1 coffee on 14th, so row 2 is fresh & NOT flagged!
    expect(txs[1].duplicate).toBe(false);
    expect(txs[1].selected).toBe(true);
    // Different merchant with same date & amount -> kept selected with soft warning!
    expect(txs[2].duplicate).toBe(false);
    expect(txs[2].possibleDuplicate).toBe(true);
    expect(txs[2].selected).toBe(true);
  });
});
