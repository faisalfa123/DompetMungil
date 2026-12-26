/* Porsi Gaji (%) pure calculation, validation, status color, and formatting utilities */

export const DEFAULT_SALARY_ALLOCATIONS = [
  {
    id: 'alloc_pokok',
    name: 'Kebutuhan Pokok',
    short_name: 'Pokok',
    pct: 50,
    rule_type: 'max',
    category_ids: ['cat_makan', 'cat_belanja', 'cat_tagihan', 'cat_kendaraan', 'cat_kesehatan'],
    sort_order: 1,
  },
  {
    id: 'alloc_darurat',
    name: 'Dana Darurat & Investasi',
    short_name: 'Darurat',
    pct: 20,
    rule_type: 'min',
    category_ids: [],
    sort_order: 2,
  },
  {
    id: 'alloc_gaya',
    name: 'Gaya Hidup & Hiburan',
    short_name: 'Gaya Hidup',
    pct: 20,
    rule_type: 'max',
    category_ids: ['cat_hiburan'],
    sort_order: 3,
  },
  {
    id: 'alloc_keluarga',
    name: 'Keluarga, Sosial & Tahunan',
    short_name: 'Keluarga',
    pct: 10,
    rule_type: 'max',
    category_ids: ['cat_pendidikan'],
    sort_order: 4,
  },
];

const KEEP_UPPER = new Set(['atm', 'pln', 'pdam', 'bpjs', 'kpr', 'spp', 'thr', 'rt', 'rw', 'wifi', 'tv', 'sim', 'stnk', 'pbb', 'ppn', 'qris', 'umkm']);
const KEEP_LOWER = new Set(['dan', 'di', 'ke', 'dari', 'untuk', 'atau', 'yang', 'per']);

/**
 * Formats category display names into consistent Title Case without mutating stored names.
 * Example: "pengeluaran spesial" -> "Pengeluaran Spesial", "tarik tunai atm" -> "Tarik Tunai ATM".
 */
export function formatCategoryTitle(rawName) {
  const s = String(rawName || '').trim();
  if (!s) return 'Lainnya';
  const words = s.split(/\s+/);
  return words
    .map((word, idx) => {
      if (word === '&' || word === '-' || word === '/') return word;
      const parts = word.split('/');
      return parts
        .map((part) => {
          const clean = part.replace(/^[^A-Za-z0-9]+|[^A-Za-z0-9]+$/g, '');
          const low = clean.toLowerCase();
          if (!clean) return part;
          if (KEEP_UPPER.has(low)) return part.replace(clean, low.toUpperCase());
          if (idx > 0 && KEEP_LOWER.has(low)) return part.replace(clean, low);
          // Preserve intentional mixed case inside already-capitalized words like "e-Wallet"
          if (/[a-z][A-Z]/.test(clean) || /^e-/i.test(clean)) {
            return part.replace(clean, clean.charAt(0).toUpperCase() + clean.slice(1));
          }
          return part.replace(clean, low.charAt(0).toUpperCase() + low.slice(1));
        })
        .join('/');
    })
    .join(' ');
}

/**
 * Status color semantic key for Porsi Gaji (%) buckets:
 * - max: ok (<80%), warn (80%-99.99%), danger (>=100%)
 * - min: danger (<50%), warn (50%-99.99%), ok (>=100%)
 */
export function getAllocationStatus(ruleType, realized, target) {
  const t = Number(target) || 0;
  const r = Number(realized) || 0;
  if (t <= 0) {
    return { pct: 0, rawPct: 0, tone: 'neutral', label: 'Belum ada dasar gaji' };
  }
  const rawPct = (r / t) * 100;
  const pct = Math.round(rawPct * 10) / 10;

  if (ruleType === 'min') {
    if (rawPct >= 100) return { pct, rawPct, tone: 'ok', label: 'Target minimal tercapai' };
    if (rawPct >= 50) return { pct, rawPct, tone: 'warn', label: 'Belum mencapai minimal' };
    return { pct, rawPct, tone: 'danger', label: 'Perlu segera disisihkan' };
  }

  // ruleType === 'max'
  if (rawPct >= 100) return { pct, rawPct, tone: 'danger', label: 'Melewati batas maksimal' };
  if (rawPct >= 80) return { pct, rawPct, tone: 'warn', label: 'Mendekati batas maksimal' };
  return { pct, rawPct, tone: 'ok', label: 'Aman dalam batas' };
}

/**
 * Computes auto salary base from income transactions categorized under Gaji Bulanan (`cat_gaji`).
 */
export function detectAutoSalaryForMonth(transactions = [], month = '', categories = []) {
  const gajiIds = new Set(
    categories
      .filter((c) => c.type === 'income' && (c.id === 'cat_gaji' || /\bgaji|payroll|salary\b/i.test(c.name || '')))
      .map((c) => c.id)
  );
  if (gajiIds.size === 0) gajiIds.add('cat_gaji');

  let sum = 0;
  for (const tx of transactions) {
    if (tx.type !== 'income') continue;
    if (month && !String(tx.date || '').startsWith(month)) continue;
    if (gajiIds.has(tx.category_id)) {
      sum += Number(tx.amount) || 0;
    }
  }
  return Math.round(sum);
}

/**
 * Computes targets, real spending (+ Celengan Impian deposits for Dana Darurat), status, and unmapped categories.
 */
export function computeSalaryAllocations({
  allocations = DEFAULT_SALARY_ALLOCATIONS,
  baseSalary = 0,
  month = '',
  transactions = [],
  categories = [],
  goalDepositsTotal = 0,
} = {}) {
  const base = Math.max(0, Math.round(Number(baseSalary) || 0));
  const sorted = [...allocations].sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
  const totalPct = Math.round(sorted.reduce((s, a) => s + (Number(a.pct) || 0), 0) * 100) / 100;
  const isValidPct = Math.abs(totalPct - 100) < 0.01;

  // Map expense category ID -> allocation bucket ID
  const expenseCats = categories.filter((c) => c.type === 'expense');
  const validExpIds = new Set(expenseCats.map((c) => c.id));
  const mappedCatSet = new Set();

  // Month expenses by category
  const spentByCat = {};
  for (const tx of transactions) {
    if (tx.type !== 'expense') continue;
    if (month && !String(tx.date || '').startsWith(month)) continue;
    spentByCat[tx.category_id] = (spentByCat[tx.category_id] || 0) + (Number(tx.amount) || 0);
  }

  let targetAssigned = 0;
  const items = sorted.map((alloc, idx) => {
    const pct = Number(alloc.pct) || 0;
    const rawTarget = Math.round((base * pct) / 100);
    // Keep exact sum === base on the last bucket when totalPct === 100
    const target = isValidPct && idx === sorted.length - 1 ? Math.max(0, base - targetAssigned) : rawTarget;
    targetAssigned += target;

    const cleanCatIds = (Array.isArray(alloc.category_ids) ? alloc.category_ids : []).filter((id) => validExpIds.has(id));
    for (const id of cleanCatIds) mappedCatSet.add(id);

    let spent = 0;
    for (const id of cleanCatIds) {
      spent += spentByCat[id] || 0;
    }

    const isDarurat = alloc.id === 'alloc_darurat' || alloc.rule_type === 'min';
    const goalPart = isDarurat ? Math.max(0, Math.round(Number(goalDepositsTotal) || 0)) : 0;
    const realized = Math.round(spent + goalPart);
    const status = getAllocationStatus(alloc.rule_type, realized, target);

    return {
      ...alloc,
      pct,
      category_ids: cleanCatIds,
      target,
      spent_transactions: Math.round(spent),
      goal_deposits: goalPart,
      realized,
      remaining: target - realized,
      status,
    };
  });

  const unmappedCategories = expenseCats
    .filter((c) => !mappedCatSet.has(c.id))
    .map((c) => ({
      ...c,
      displayName: formatCategoryTitle(c.name),
      spent: Math.round(spentByCat[c.id] || 0),
    }));

  return {
    baseSalary: base,
    totalPct,
    isValidPct,
    items,
    unmappedCategories,
  };
}

/**
 * Splits each bucket target across its mapped categories:
 * - Evenly if none of the mapped categories have an existing budget > 0
 * - Proportionally to existing budgets if any > 0
 * Guarantees exact sum === bucket target (remainder assigned to first category).
 */
export function computeBudgetDistribution(allocItems = [], currentBudgets = []) {
  const budgetMap = new Map(currentBudgets.map((b) => [b.category_id, Math.max(0, Math.round(Number(b.budget) || 0))]));
  const updates = [];

  for (const alloc of allocItems) {
    const catIds = Array.isArray(alloc.category_ids) ? alloc.category_ids : [];
    const target = Math.max(0, Math.round(Number(alloc.target) || 0));
    if (catIds.length === 0 || target <= 0) continue;

    const existingSum = catIds.reduce((s, id) => s + (budgetMap.get(id) || 0), 0);
    let distributed = 0;
    const rows = catIds.map((catId, idx) => {
      const share = existingSum > 0
        ? (budgetMap.get(catId) || 0) / existingSum
        : 1 / catIds.length;
      const amt = Math.round(target * share);
      distributed += amt;
      const cur = budgetMap.get(catId) || 0;
      const catMeta = currentBudgets.find((b) => b.category_id === catId);
      return {
        category_id: catId,
        name: formatCategoryTitle(catMeta?.name || catId),
        allocation_id: alloc.id,
        allocation_name: alloc.name,
        old_budget: cur,
        new_budget: amt,
        idx,
      };
    });

    const diff = target - distributed;
    if (diff !== 0 && rows.length > 0) {
      rows[0].new_budget = Math.max(0, rows[0].new_budget + diff);
    }
    updates.push(...rows);
  }

  return updates;
}

/**
 * Computes Anggaran Bulanan summary EXCLUDING unconfigured (Rp 0 / "Belum diatur") categories
 * so unbudgeted spending never distorts overall budget usage percentage.
 */
export function computeBudgetTotals(budgets = []) {
  let totalBudget = 0;
  let totalSpentConfigured = 0;
  let totalSpentAll = 0;
  let configuredCount = 0;
  let unsetCount = 0;

  for (const b of budgets) {
    const bud = Math.max(0, Number(b.budget) || 0);
    const sp = Math.max(0, Number(b.spent) || 0);
    totalSpentAll += sp;
    if (bud > 0) {
      totalBudget += bud;
      totalSpentConfigured += sp;
      configuredCount += 1;
    } else {
      unsetCount += 1;
    }
  }

  const pct = totalBudget > 0 ? Math.round((totalSpentConfigured / totalBudget) * 100) : 0;
  return {
    totalBudget: Math.round(totalBudget),
    totalSpentConfigured: Math.round(totalSpentConfigured),
    totalSpentAll: Math.round(totalSpentAll),
    configuredCount,
    unsetCount,
    pct,
  };
}

/**
 * Tiered budget warning text per user specification:
 * - 80%-99%: mendekati batas anggaran
 * - >=100%: telah melewati batas anggaran
 */
export function getBudgetWarningTier(budgetPct) {
  const pct = Math.round(Number(budgetPct) || 0);
  if (pct >= 100) {
    return {
      level: 'over',
      mood: 'careful',
      title: `Anggaran telah terpakai ${pct}%`,
      body: 'Pengeluaran bulan ini telah melewati batas anggaran yang diatur. Tinjau pos terbesar di Rencana agar arus kas segera terkendali.',
    };
  }
  if (pct >= 80) {
    return {
      level: 'near',
      mood: 'careful',
      title: `Anggaran sudah terpakai ${pct}%`,
      body: 'Pengeluaran bulan ini mendekati batas anggaran. Tinjau kategori belanja di Rencana agar akhir bulan tetap tenang.',
    };
  }
  return null;
}
