import { describe, it, expect } from 'vitest';
import {
  extractTransactionSignals,
  classifyTransaction,
  createEmptyMemory,
  learnCorrection,
  trainFromTransactions,
} from './smart-classifier.js';

const DEFAULT_CATEGORIES = [
  { id: 'cat_makan', name: 'Makanan & Minuman', type: 'expense' },
  { id: 'cat_belanja', name: 'Belanja Harian', type: 'expense' },
  { id: 'cat_tagihan', name: 'Listrik, Air & Internet', type: 'expense' },
  { id: 'cat_pendidikan', name: 'Pendidikan Anak', type: 'expense' },
  { id: 'cat_hiburan', name: 'Jalan-jalan & Hiburan', type: 'expense' },
  { id: 'cat_kesehatan', name: 'Kesehatan & Obat', type: 'expense' },
  { id: 'cat_kendaraan', name: 'Bensin & Transportasi', type: 'expense' },
  { id: 'cat_tarik_tunai', name: 'Tarik Tunai ATM', type: 'expense' },
  { id: 'cat_gaji', name: 'Gaji Bulanan', type: 'income' },
  { id: 'cat_bonus', name: 'Bonus & Hadiah', type: 'income' },
  { id: 'cat_invest', name: 'Hasil Investasi', type: 'income' },
];

const DEFAULT_ACCOUNTS = [
  { id: 'acc_dompet', name: 'Dompet Tunai', type: 'cash' },
  { id: 'acc_bank', name: 'Rekening Bank', type: 'bank' },
  { id: 'acc_ewallet', name: 'E-Wallet GoPay', type: 'ewallet' },
];

const DEFAULT_RULES = [
  { id: 'r1', keyword: 'indomaret,alfamart', category_id: 'cat_belanja', tx_type: 'expense', priority: 10 },
  { id: 'r2', keyword: 'pertamina,spbu,bensin', category_id: 'cat_kendaraan', tx_type: 'expense', priority: 10 },
  { id: 'r3', keyword: 'tarik tunai,atm', category_id: 'cat_tarik_tunai', tx_type: 'expense', priority: 20 },
];

describe('smart-classifier 5-layer engine', () => {
  it('strips bank boilerplate and extracts clean merchant + channel', () => {
    const sig = extractTransactionSignals('TRSF E-BANKING DB 0212/FTSCY/WS95051 QRIS 936000140000128 KOPI KENANGAN JAKARTA', 48000, 'expense');
    expect(sig.channel).toBe('qris');
    expect(sig.cleanMerchant).toBe('Kopi Kenangan');
    expect(sig.merchantKey).toBe('kopi kenangan');
  });

  it('prioritizes Tarik Tunai ATM over SPBU Pertamina location keyword', () => {
    const res = classifyTransaction(
      { date: '2026-12-06', type: 'expense', amount: 500000, note: 'TARIK TUNAI ATM SPBU PERTAMINA' },
      { categories: DEFAULT_CATEGORIES, rules: DEFAULT_RULES, accounts: DEFAULT_ACCOUNTS }
    );
    expect(res.category_id).toBe('cat_tarik_tunai');
    expect(res.tier).toBe('high');
  });

  it('prioritizes utility biller PLN even when paid through Indomaret retail', () => {
    const res = classifyTransaction(
      { date: '2026-12-08', type: 'expense', amount: 202500, note: 'QRIS INDOMARET TOKEN PLN LISTRIK' },
      { categories: DEFAULT_CATEGORIES, rules: DEFAULT_RULES, accounts: DEFAULT_ACCOUNTS }
    );
    expect(res.category_id).toBe('cat_tagihan');
    expect(res.tier).toBe('high');
  });

  it('detects e-wallet top-up as internal transfer instead of expense', () => {
    const res = classifyTransaction(
      { date: '2026-12-12', type: 'expense', amount: 300000, note: 'BI-FAST DB TOP UP GOPAY 081234567890' },
      { categories: DEFAULT_CATEGORIES, rules: DEFAULT_RULES, accounts: DEFAULT_ACCOUNTS, sourceAccountId: 'acc_bank' }
    );
    expect(res.is_internal_transfer).toBe(true);
    expect(res.suggested_type).toBe('transfer');
    expect(res.to_account_id).toBe('acc_ewallet');
  });

  it('learns immediately from a single user correction and recalls on next occurrence', () => {
    const initial = classifyTransaction(
      { date: '2026-12-04', type: 'expense', amount: 45000, note: 'QRIS 93600014 TOKO BERKAH MAKMUR' },
      { categories: DEFAULT_CATEGORIES, rules: DEFAULT_RULES, accounts: DEFAULT_ACCOUNTS }
    );
    expect(initial.tier).toBe('low');

    let memory = createEmptyMemory();
    memory = learnCorrection(memory, 'QRIS 93600014 TOKO BERKAH MAKMUR', initial.category_id, 'cat_pendidikan', 'expense', 45000);

    const recalled = classifyTransaction(
      { date: '2026-12-15', type: 'expense', amount: 52000, note: 'QRIS 93600088 TOKO BERKAH MAKMUR' },
      { categories: DEFAULT_CATEGORIES, rules: DEFAULT_RULES, accounts: DEFAULT_ACCOUNTS, memory }
    );
    expect(recalled.category_id).toBe('cat_pendidikan');
    expect(recalled.tier).toBe('high');
    expect(recalled.reason).toContain('Belajar dari koreksi');
  });

  it('uses recurring bills and payday schedule signals', () => {
    const bills = [
      { id: 'b1', title: 'Les Piano Anak', amount: 450000, due_day: 10, category_id: 'cat_pendidikan', active: true },
    ];
    const billMatch = classifyTransaction(
      { date: '2026-12-11', type: 'expense', amount: 450000, note: 'TRANSFER KE YAYASAN MELODI' },
      { categories: DEFAULT_CATEGORIES, rules: [], bills }
    );
    expect(billMatch.category_id).toBe('cat_pendidikan');
    expect(billMatch.reason).toContain('Les Piano Anak');

    const memory = trainFromTransactions(createEmptyMemory(), [
      { date: '2026-11-01', type: 'income', amount: 12000000, category_id: 'cat_gaji', note: 'CR PT MAJU BERSAMA' },
    ]);
    const salaryMatch = classifyTransaction(
      { date: '2026-12-01', type: 'income', amount: 12000000, note: 'CR PT MAJU BERSAMA' },
      { categories: DEFAULT_CATEGORIES, memory, settings: { payday_day: '1' } }
    );
    expect(salaryMatch.category_id).toBe('cat_gaji');
  });
});
