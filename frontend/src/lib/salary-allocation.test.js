import { describe, it, expect } from 'vitest';
import {
  DEFAULT_SALARY_ALLOCATIONS,
  formatCategoryTitle,
  getAllocationStatus,
  computeSalaryAllocations,
  computeBudgetDistribution,
  computeBudgetTotals,
  getBudgetWarningTier,
} from './salary-allocation.js';

const CATS = [
  { id: 'cat_makan', name: 'Makanan & Minuman', type: 'expense' },
  { id: 'cat_belanja', name: 'Belanja Harian', type: 'expense' },
  { id: 'cat_tagihan', name: 'Listrik, Air & Internet', type: 'expense' },
  { id: 'cat_kendaraan', name: 'Bensin & Transportasi', type: 'expense' },
  { id: 'cat_kesehatan', name: 'Kesehatan & Obat', type: 'expense' },
  { id: 'cat_hiburan', name: 'Jalan-jalan & Hiburan', type: 'expense' },
  { id: 'cat_pendidikan', name: 'Pendidikan Anak', type: 'expense' },
  { id: 'cat_tarik_tunai', name: 'Tarik Tunai ATM', type: 'expense' },
  { id: 'cat_custom', name: 'pengeluaran spesial', type: 'expense' },
  { id: 'cat_gaji', name: 'Gaji Bulanan', type: 'income' },
];

describe('salary-allocation math and rules', () => {
  it('splits Rp 6.000.000 accurately into 50/20/20/10 targets', () => {
    const res = computeSalaryAllocations({
      allocations: DEFAULT_SALARY_ALLOCATIONS,
      baseSalary: 6000000,
      month: '2026-12',
      categories: CATS,
      transactions: [
        { date: '2026-12-03', type: 'expense', category_id: 'cat_makan', amount: 1500000 },
        { date: '2026-12-05', type: 'expense', category_id: 'cat_tagihan', amount: 1000000 },
        { date: '2026-12-08', type: 'expense', category_id: 'cat_hiburan', amount: 1300000 },
        { date: '2026-12-10', type: 'expense', category_id: 'cat_custom', amount: 200000 },
        { date: '2026-11-10', type: 'expense', category_id: 'cat_makan', amount: 900000 }, // other month ignored
      ],
      goalDepositsTotal: 1200000,
    });

    expect(res.isValidPct).toBe(true);
    expect(res.totalPct).toBe(100);
    expect(res.items.map((i) => i.target)).toEqual([3000000, 1200000, 1200000, 600000]);

    const pokok = res.items[0];
    expect(pokok.realized).toBe(2500000);
    expect(pokok.status.tone).toBe('warn'); // 83.3% of max

    const darurat = res.items[1];
    expect(darurat.goal_deposits).toBe(1200000);
    expect(darurat.realized).toBe(1200000);
    expect(darurat.status.tone).toBe('ok'); // 100% of min

    const gaya = res.items[2];
    expect(gaya.realized).toBe(1300000);
    expect(gaya.status.tone).toBe('danger'); // >100% of max

    const unmappedIds = res.unmappedCategories.map((c) => c.id);
    expect(unmappedIds).toEqual(['cat_tarik_tunai', 'cat_custom']);
  });

  it('applies distinct color logic for max vs min rule types', () => {
    expect(getAllocationStatus('max', 790000, 1000000).tone).toBe('ok');
    expect(getAllocationStatus('max', 800000, 1000000).tone).toBe('warn');
    expect(getAllocationStatus('max', 1000000, 1000000).tone).toBe('danger');

    expect(getAllocationStatus('min', 400000, 1200000).tone).toBe('danger');
    expect(getAllocationStatus('min', 600000, 1200000).tone).toBe('warn');
    expect(getAllocationStatus('min', 1200000, 1200000).tone).toBe('ok');
  });

  it('distributes targets evenly when unset and proportionally when budgets exist', () => {
    const allocs = [
      { id: 'alloc_pokok', name: 'Kebutuhan Pokok', target: 3000000, category_ids: ['cat_makan', 'cat_belanja', 'cat_tagihan'] },
    ];
    const even = computeBudgetDistribution(allocs, [
      { category_id: 'cat_makan', name: 'Makanan', budget: 0 },
      { category_id: 'cat_belanja', name: 'Belanja', budget: 0 },
      { category_id: 'cat_tagihan', name: 'Tagihan', budget: 0 },
    ]);
    expect(even.map((u) => u.new_budget)).toEqual([1000000, 1000000, 1000000]);

    const prop = computeBudgetDistribution(allocs, [
      { category_id: 'cat_makan', name: 'Makanan', budget: 200000 },
      { category_id: 'cat_belanja', name: 'Belanja', budget: 100000 },
      { category_id: 'cat_tagihan', name: 'Tagihan', budget: 0 },
    ]);
    expect(prop.reduce((s, u) => s + u.new_budget, 0)).toBe(3000000);
    expect(prop[0].new_budget).toBe(2000000);
    expect(prop[1].new_budget).toBe(1000000);
    expect(prop[2].new_budget).toBe(0);
  });

  it('excludes Rp 0 budgets from total percentage denominator and tiers warnings', () => {
    const totals = computeBudgetTotals([
      { category_id: 'a', budget: 500000, spent: 450000 },
      { category_id: 'b', budget: 0, spent: 1200000 }, // Belum diatur: must NOT inflate %
    ]);
    expect(totals.configuredCount).toBe(1);
    expect(totals.unsetCount).toBe(1);
    expect(totals.totalBudget).toBe(500000);
    expect(totals.totalSpentConfigured).toBe(450000);
    expect(totals.pct).toBe(90);

    expect(getBudgetWarningTier(79)).toBeNull();
    expect(getBudgetWarningTier(90)?.body).toContain('mendekati batas');
    expect(getBudgetWarningTier(100)?.body).toContain('melewati batas anggaran');
    expect(getBudgetWarningTier(125)?.level).toBe('over');
  });

  it('formats category names into clean Title Case while preserving acronyms', () => {
    expect(formatCategoryTitle('pengeluaran spesial')).toBe('Pengeluaran Spesial');
    expect(formatCategoryTitle('tarik tunai atm')).toBe('Tarik Tunai ATM');
    expect(formatCategoryTitle('listrik, air & internet')).toBe('Listrik, Air & Internet');
    expect(formatCategoryTitle('makanan dan minuman')).toBe('Makanan dan Minuman');
  });
});
