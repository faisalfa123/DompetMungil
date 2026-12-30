/* Client-Side IndexedDB Local-First Adapter
 * Mirrors the exact contract of pkg/api so DompetMungil works instantly in any browser
 * without requiring login or a backend server, and cleanly syncs when connected.
 */

import { triggerDownload } from './api.js';
import { DEFAULT_SALARY_ALLOCATIONS, detectAutoSalaryForMonth } from './salary-allocation.js';
import { APP_VERSION } from './release-notes.js';

const DB_NAME = 'dompetmungil_local_v3';
const DB_VERSION = 1;
const STORE_KEY = 'state_snapshot';

export const DEFAULT_CATEGORIES = [
  { id: 'cat_makan', name: 'Makanan & Minuman', type: 'expense', icon: 'utensils', color: '#A33D26' },
  { id: 'cat_belanja', name: 'Belanja Harian', type: 'expense', icon: 'basket', color: '#0A5234' },
  { id: 'cat_tagihan', name: 'Listrik, Air & Internet', type: 'expense', icon: 'bolt', color: '#995B00' },
  { id: 'cat_pendidikan', name: 'Pendidikan Anak', type: 'expense', icon: 'book', color: '#2F5C7A' },
  { id: 'cat_hiburan', name: 'Jalan-jalan & Hiburan', type: 'expense', icon: 'compass', color: '#7E4863' },
  { id: 'cat_kesehatan', name: 'Kesehatan & Obat', type: 'expense', icon: 'heart', color: '#9C3642' },
  { id: 'cat_kendaraan', name: 'Bensin & Transportasi', type: 'expense', icon: 'bike', color: '#9B5624' },
  { id: 'cat_tarik_tunai', name: 'Tarik Tunai ATM', type: 'expense', icon: 'banknote', color: '#1F635B' },
  { id: 'cat_gaji', name: 'Gaji Bulanan', type: 'income', icon: 'wallet', color: '#0A5234' },
  { id: 'cat_bonus', name: 'Bonus & Hadiah', type: 'income', icon: 'gift', color: '#2F6F4E' },
  { id: 'cat_invest', name: 'Hasil Investasi', type: 'income', icon: 'sprout', color: '#2B5B84' },
];

export const DEFAULT_ACCOUNTS = [
  { id: 'acc_bank', name: 'Rekening Bank', type: 'bank', balance: 0, icon: 'landmark', color: '#0A5234' },
  { id: 'acc_ewallet', name: 'E-Wallet', type: 'ewallet', balance: 0, icon: 'smartphone', color: '#2F5C7A' },
  { id: 'acc_dompet', name: 'Dompet Tunai', type: 'cash', balance: 0, icon: 'wallet', color: '#995B00' },
];

export const DEFAULT_RULES = [
  { id: 'rule_1', keyword: 'indomaret,alfamart,alfamidi,superindo,hypermart,transmart,tokopedia,shopee,blibli', category_id: 'cat_belanja', tx_type: 'expense', priority: 10 },
  { id: 'rule_2', keyword: 'gofood,grabfood,shopeefood,kopi,warung,resto,mcd,kfc,hokben,starbucks,bakso,soto,nasi', category_id: 'cat_makan', tx_type: 'expense', priority: 10 },
  { id: 'rule_3', keyword: 'pln,pdam,indihome,biznet,firstmedia,telkomsel,xl,indosat,tri,by.u,bpjs,listrik,wifi', category_id: 'cat_tagihan', tx_type: 'expense', priority: 10 },
  { id: 'rule_4', keyword: 'pertamina,shell,spbu,bensin,gojek,grab,maxim,kai,commuter,mrt,transjakarta,tol,parkir', category_id: 'cat_kendaraan', tx_type: 'expense', priority: 10 },
  { id: 'rule_5', keyword: 'tarik tunai,penarikan tunai,atm,cash withdrawal', category_id: 'cat_tarik_tunai', tx_type: 'expense', priority: 20 },
  { id: 'rule_6', keyword: 'apotek,kimia farma,k24,halodoc,rumah sakit,klinik,dokter,obat', category_id: 'cat_kesehatan', tx_type: 'expense', priority: 10 },
  { id: 'rule_7', keyword: 'spp,sekolah,kuliah,gramedia,buku,kursus,les', category_id: 'cat_pendidikan', tx_type: 'expense', priority: 10 },
  { id: 'rule_8', keyword: 'bioskop,xxi,cgv,netflix,spotify,tiket,hotel,traveloka', category_id: 'cat_hiburan', tx_type: 'expense', priority: 10 },
  { id: 'rule_9', keyword: 'gaji,payroll,salary,honor,upah', category_id: 'cat_gaji', tx_type: 'income', priority: 20 },
  { id: 'rule_10', keyword: 'dividen,bunga,kupon,reksadana,bibit,bareksa,deposito', category_id: 'cat_invest', tx_type: 'income', priority: 15 },
  { id: 'rule_11', keyword: 'bonus,thr,cashback,hadiah,komisi', category_id: 'cat_bonus', tx_type: 'income', priority: 10 },
];

export const DEFAULT_SETTINGS = {
  family_title: 'DompetMungil',
  family_subtitle: 'Buku Catatan Keuangan Keluarga',
  theme: 'light',
  mascot: 'mochi',
  payday_day: '25',
  account_mode: 'personal',
  currency: 'IDR',
};

function createSeedState() {
  return {
    settings: { ...DEFAULT_SETTINGS },
    accounts: DEFAULT_ACCOUNTS.map((a) => ({ ...a })),
    categories: DEFAULT_CATEGORIES.map((c) => ({ ...c })),
    transactions: [],
    budgets: [],
    savings_goals: [],
    savings_goal_deposits: [],
    salary_allocations: DEFAULT_SALARY_ALLOCATIONS.map((a) => ({ ...a, category_ids: [...a.category_ids] })),
    salary_allocation_snapshots: {},
    recurring_bills: [],
    category_rules: DEFAULT_RULES.map((r) => ({ ...r })),
  };
}

let memFallback = null;

function openDB() {
  return new Promise((resolve, reject) => {
    if (typeof indexedDB === 'undefined') {
      reject(new Error('IndexedDB unavailable'));
      return;
    }
    const req = indexedDB.open(DB_NAME, DB_VERSION);
    req.onupgradeneeded = () => {
      const db = req.result;
      if (!db.objectStoreNames.contains('kv')) {
        db.createObjectStore('kv');
      }
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

async function loadState() {
  try {
    const db = await openDB();
    const val = await new Promise((resolve, reject) => {
      const tx = db.transaction('kv', 'readonly');
      const req = tx.objectStore('kv').get(STORE_KEY);
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => reject(req.error);
    });
    if (val) return val;
    const init = createSeedState();
    await saveState(init);
    return init;
  } catch {
    if (!memFallback) memFallback = createSeedState();
    return memFallback;
  }
}

async function saveState(data) {
  memFallback = data;
  try {
    const db = await openDB();
    await new Promise((resolve, reject) => {
      const tx = db.transaction('kv', 'readwrite');
      tx.objectStore('kv').put(data, STORE_KEY);
      tx.oncomplete = () => resolve();
      tx.onerror = () => reject(tx.error);
    });
  } catch {
    // Fallback uses memFallback
  }
}

function applyBalanceDelta(accounts, txType, accountId, toAccountId, amount, sign) {
  const delta = Number(amount || 0) * sign;
  const src = accounts.find((a) => a.id === accountId);
  if (txType === 'expense' && src) {
    src.balance = (Number(src.balance) || 0) - delta;
  } else if (txType === 'income' && src) {
    src.balance = (Number(src.balance) || 0) + delta;
  } else if (txType === 'transfer') {
    if (src) src.balance = (Number(src.balance) || 0) - delta;
    if (toAccountId) {
      const dst = accounts.find((a) => a.id === toAccountId);
      if (dst) dst.balance = (Number(dst.balance) || 0) + delta;
    }
  }
}

function hydrateTx(tx, s) {
  const acc = s.accounts.find((a) => a.id === tx.account_id);
  const toAcc = s.accounts.find((a) => a.id === tx.to_account_id);
  const cat = s.categories.find((c) => c.id === tx.category_id);
  return {
    ...tx,
    account_name: acc?.name || 'Dompet',
    to_account_name: toAcc?.name || '',
    category_name: tx.type === 'transfer' ? 'Transfer Dompet' : (cat?.name || 'Lainnya'),
    color: cat?.color || '#0A5234',
    icon: cat?.icon || 'tag',
    author: tx.author || s.settings.owner_name || 'Saya',
  };
}

function genId(prefix) {
  return `${prefix}_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 7)}`;
}

export const localApi = {
  async overview(month) {
    const s = await loadState();
    const targetMonth = month || new Date().toISOString().slice(0, 7);
    let totalIncome = 0;
    let totalExpense = 0;
    let monthIncome = 0;
    let monthExpense = 0;

    for (const tx of s.transactions) {
      const amt = Number(tx.amount) || 0;
      const m = String(tx.date || '').slice(0, 7);
      if (tx.type === 'income') {
        totalIncome += amt;
        if (m === targetMonth) monthIncome += amt;
      } else if (tx.type === 'expense') {
        totalExpense += amt;
        if (m === targetMonth) monthExpense += amt;
      }
    }

    const totalBalance = s.accounts.reduce((sum, a) => sum + (Number(a.balance) || 0), 0);
    const goalsTotal = s.savings_goals.reduce((sum, g) => sum + (Number(g.current_amount) || 0), 0);
    const billsDueCount = s.recurring_bills.filter((b) => b.active !== false && b.last_paid_month !== targetMonth).length;

    return {
      month: targetMonth,
      total_balance: totalBalance,
      total_income: totalIncome,
      total_expense: totalExpense,
      net_savings: totalIncome - totalExpense,
      month_income: monthIncome,
      month_expense: monthExpense,
      month_net: monthIncome - monthExpense,
      tx_count: s.transactions.length,
      goals_total: goalsTotal,
      bills_due_count: billsDueCount,
      updated_at: new Date().toISOString(),
    };
  },

  async getTransactions(params = {}) {
    const s = await loadState();
    let list = s.transactions.map((t) => hydrateTx(t, s));
    if (params.month) {
      list = list.filter((t) => String(t.date || '').startsWith(params.month));
    }
    if (params.type) {
      list = list.filter((t) => t.type === params.type);
    }
    if (params.category_id) {
      list = list.filter((t) => t.category_id === params.category_id);
    }
    if (params.account_id) {
      list = list.filter((t) => t.account_id === params.account_id || t.to_account_id === params.account_id);
    }
    if (params.q) {
      const q = params.q.toLowerCase();
      list = list.filter((t) =>
        (t.note || '').toLowerCase().includes(q) ||
        (t.category_name || '').toLowerCase().includes(q) ||
        (t.account_name || '').toLowerCase().includes(q)
      );
    }
    list.sort((a, b) => {
      if (a.date !== b.date) return (b.date || '').localeCompare(a.date || '');
      return (b.created_at || '').localeCompare(a.created_at || '');
    });
    return list;
  },

  async createTransaction(body) {
    const s = await loadState();
    const id = genId('tx');
    const tx = {
      id,
      client_tx_id: body.client_tx_id || id,
      account_id: body.account_id || s.accounts[0]?.id || 'acc_bank',
      to_account_id: body.to_account_id || '',
      category_id: body.type === 'transfer' ? '' : (body.category_id || ''),
      type: body.type || 'expense',
      amount: Number(body.amount) || 0,
      date: body.date || new Date().toISOString().slice(0, 10),
      note: body.note || '',
      created_at: new Date().toISOString(),
    };
    s.transactions.unshift(tx);
    applyBalanceDelta(s.accounts, tx.type, tx.account_id, tx.to_account_id, tx.amount, 1);
    await saveState(s);
    return { id, status: 'created' };
  },

  async updateTransaction(body) {
    const s = await loadState();
    const idx = s.transactions.findIndex((t) => t.id === body.id || (body.client_tx_id && t.client_tx_id === body.client_tx_id));
    if (idx === -1) throw new Error('Transaksi tidak ditemukan');
    const old = s.transactions[idx];
    applyBalanceDelta(s.accounts, old.type, old.account_id, old.to_account_id, old.amount, -1);

    const updated = {
      ...old,
      type: body.type || old.type,
      account_id: body.account_id || old.account_id,
      to_account_id: body.to_account_id !== undefined ? body.to_account_id : old.to_account_id,
      category_id: (body.type || old.type) === 'transfer' ? '' : (body.category_id ?? old.category_id),
      date: body.date || old.date,
      note: body.note !== undefined ? body.note : old.note,
      amount: body.amount !== undefined ? Number(body.amount) : old.amount,
    };
    s.transactions[idx] = updated;
    applyBalanceDelta(s.accounts, updated.type, updated.account_id, updated.to_account_id, updated.amount, 1);
    await saveState(s);
    return { status: 'updated', id: updated.id };
  },

  async deleteTransaction(params) {
    const s = await loadState();
    if (params.scope === 'all') {
      s.transactions = [];
      s.accounts.forEach((a) => { a.balance = 0; });
      await saveState(s);
      return { status: 'deleted', message: 'Semua transaksi berhasil direset' };
    }
    if (params.scope === 'bank_import') {
      const kept = [];
      for (const tx of s.transactions) {
        if (String(tx.client_tx_id || '').startsWith('ctx_bank_')) {
          applyBalanceDelta(s.accounts, tx.type, tx.account_id, tx.to_account_id, tx.amount, -1);
        } else {
          kept.push(tx);
        }
      }
      const count = s.transactions.length - kept.length;
      s.transactions = kept;
      await saveState(s);
      return { status: 'deleted', count };
    }
    if (params.ids) {
      const idSet = new Set(String(params.ids).split(','));
      const kept = [];
      for (const tx of s.transactions) {
        if (idSet.has(tx.id) || idSet.has(tx.client_tx_id)) {
          applyBalanceDelta(s.accounts, tx.type, tx.account_id, tx.to_account_id, tx.amount, -1);
        } else {
          kept.push(tx);
        }
      }
      const count = s.transactions.length - kept.length;
      s.transactions = kept;
      await saveState(s);
      return { status: 'deleted', count };
    }
    const idx = s.transactions.findIndex((t) =>
      (params.id && t.id === params.id) || (params.client_tx_id && t.client_tx_id === params.client_tx_id)
    );
    if (idx >= 0) {
      const [removed] = s.transactions.splice(idx, 1);
      applyBalanceDelta(s.accounts, removed.type, removed.account_id, removed.to_account_id, removed.amount, -1);
      await saveState(s);
    }
    return { status: 'deleted' };
  },

  async syncBatch(batch = []) {
    const s = await loadState();
    const normNote = (str) => String(str || '')
      .toLowerCase()
      .replace(/[^a-z0-9\s]/g, ' ')
      .replace(/\b(qris|qrisms|qristrf|brimo|briva|livin|wondr|mybca|klikbca|trsf|transfer|e-banking|mbanking|pembayaran|bayar|ke|dari|via|atm|db|dr|cr|debit|debet|kredit|credit|id|ref|no|rp|idr|ftscy)\b/gi, ' ')
      .replace(/\b\d{6,}\b/g, ' ')
      .replace(/\s+/g, ' ')
      .trim();
    const sameNote = (a, b) => {
      if (!a && !b) return true;
      if (!a || !b) return false;
      if (a === b) return true;
      if (a.length >= 4 && b.length >= 4 && (a.includes(b) || b.includes(a))) return true;
      const ta = new Set(a.split(' ').filter((w) => w.length >= 2));
      const tb = new Set(b.split(' ').filter((w) => w.length >= 2));
      if (!ta.size || !tb.size) return false;
      let shared = 0;
      for (const w of ta) if (tb.has(w)) shared++;
      return shared / (ta.size + tb.size - shared) >= 0.55;
    };
    const sameDir = (a, b) => a === b || (a !== 'income' && b !== 'income');

    const existing = new Set(s.transactions.map((t) => t.client_tx_id).filter(Boolean));
    const pool = s.transactions.map((t) => ({ tx: t, norm: normNote(t.note), used: false }));
    let syncedCount = 0;
    let skippedCount = 0;

    for (const item of batch) {
      if (!item.client_tx_id || Number(item.amount) <= 0) continue;
      if (existing.has(item.client_tx_id)) {
        skippedCount++;
        const byId = pool.find((p) => !p.used && p.tx.client_tx_id === item.client_tx_id);
        if (byId) byId.used = true;
        continue;
      }

      const accId = item.account_id || s.accounts[0]?.id || 'acc_bank';
      const itemType = item.type || 'expense';
      const itemAmt = Math.round(Number(item.amount));
      const itemNorm = normNote(item.note);
      const semMatch = pool.find((p) =>
        !p.used &&
        String(p.tx.date || '') === String(item.date || '') &&
        Math.round(Number(p.tx.amount) || 0) === itemAmt &&
        sameDir(p.tx.type, itemType) &&
        (!p.tx.account_id || p.tx.account_id === accId) &&
        sameNote(itemNorm, p.norm)
      );
      if (semMatch) {
        semMatch.used = true;
        skippedCount++;
        continue;
      }

      existing.add(item.client_tx_id);
      const tx = {
        id: genId('tx_sync'),
        client_tx_id: item.client_tx_id,
        account_id: accId,
        to_account_id: item.to_account_id || '',
        category_id: item.type === 'transfer' ? '' : (item.category_id || ''),
        type: itemType,
        amount: Number(item.amount),
        date: item.date,
        note: item.note || '',
        created_at: new Date().toISOString(),
      };
      s.transactions.unshift(tx);
      applyBalanceDelta(s.accounts, tx.type, tx.account_id, tx.to_account_id, tx.amount, 1);
      syncedCount++;
    }

    await saveState(s);
    return {
      status: 'synced',
      synced_count: syncedCount,
      skipped_count: skippedCount,
      message: `${syncedCount} transaksi berhasil disimpan (${skippedCount} duplikat dilewati).`,
    };
  },

  async getCategories() {
    const s = await loadState();
    return [...s.categories];
  },

  async createCategory(body) {
    const s = await loadState();
    const id = genId('cat');
    s.categories.push({
      id,
      name: String(body.name || '').trim(),
      type: body.type || 'expense',
      icon: body.icon || 'tag',
      color: body.color || '#0A5234',
    });
    await saveState(s);
    return { id, status: 'created' };
  },

  async updateCategory(body) {
    const s = await loadState();
    const c = s.categories.find((x) => x.id === body.id);
    if (c) Object.assign(c, { name: body.name, type: body.type, icon: body.icon, color: body.color });
    await saveState(s);
    return { id: body.id, status: 'updated' };
  },

  async deleteCategory(id) {
    const s = await loadState();
    s.categories = s.categories.filter((c) => c.id !== id);
    s.budgets = s.budgets.filter((b) => b.category_id !== id);
    s.category_rules = s.category_rules.filter((r) => r.category_id !== id);
    await saveState(s);
    return { id, status: 'deleted' };
  },

  async getAccounts() {
    const s = await loadState();
    return [...s.accounts];
  },

  async createAccount(body) {
    const s = await loadState();
    const id = genId('acc');
    s.accounts.push({
      id,
      name: String(body.name || '').trim(),
      type: body.type || 'bank',
      balance: Number(body.balance) || 0,
      icon: body.icon || 'wallet',
      color: body.color || '#0A5234',
    });
    await saveState(s);
    return { id, status: 'created' };
  },

  async updateAccount(body) {
    const s = await loadState();
    const a = s.accounts.find((x) => x.id === body.id);
    if (a) {
      a.name = body.name ?? a.name;
      a.type = body.type ?? a.type;
      if (body.balance !== undefined) a.balance = Number(body.balance);
      a.icon = body.icon ?? a.icon;
      a.color = body.color ?? a.color;
    }
    await saveState(s);
    return { id: body.id, status: 'updated' };
  },

  async deleteAccount(id) {
    const s = await loadState();
    s.accounts = s.accounts.filter((a) => a.id !== id);
    await saveState(s);
    return { id, status: 'deleted' };
  },

  async getBudgets(month) {
    const s = await loadState();
    const targetMonth = month || new Date().toISOString().slice(0, 7);
    const spentByCat = {};
    for (const tx of s.transactions) {
      if (tx.type === 'expense' && String(tx.date || '').startsWith(targetMonth)) {
        spentByCat[tx.category_id] = (spentByCat[tx.category_id] || 0) + (Number(tx.amount) || 0);
      }
    }
    return s.categories
      .filter((c) => c.type === 'expense')
      .map((c) => {
        const b = s.budgets.find((x) => x.category_id === c.id);
        return {
          category_id: c.id,
          name: c.name,
          icon: c.icon,
          color: c.color,
          budget: Number(b?.amount) || 0,
          spent: spentByCat[c.id] || 0,
        };
      });
  },

  async saveBudget(category_id, amount) {
    const s = await loadState();
    const existing = s.budgets.find((b) => b.category_id === category_id);
    if (existing) {
      existing.amount = Math.round(Number(amount) || 0);
    } else {
      s.budgets.push({ id: `bud_${category_id}`, category_id, amount: Math.round(Number(amount) || 0), period: 'monthly' });
    }
    await saveState(s);
    return { status: 'saved' };
  },

  async saveBudgetsBatch(items = []) {
    const s = await loadState();
    let saved = 0;
    for (const it of items) {
      if (!it.category_id || Number(it.amount) < 0) continue;
      const existing = s.budgets.find((b) => b.category_id === it.category_id);
      const amt = Math.round(Number(it.amount) || 0);
      if (existing) {
        existing.amount = amt;
      } else {
        s.budgets.push({ id: `bud_${it.category_id}`, category_id: it.category_id, amount: amt, period: 'monthly' });
      }
      saved++;
    }
    await saveState(s);
    return { status: 'ok', saved };
  },

  async getSalaryAllocations(month) {
    const s = await loadState();
    const targetMonth = month && month.length === 7 ? month : new Date().toISOString().slice(0, 7);
    if (!Array.isArray(s.salary_allocations) || s.salary_allocations.length === 0) {
      s.salary_allocations = DEFAULT_SALARY_ALLOCATIONS.map((a) => ({ ...a, category_ids: [...a.category_ids] }));
    }
    if (!s.salary_allocation_snapshots || typeof s.salary_allocation_snapshots !== 'object') {
      s.salary_allocation_snapshots = {};
    }
    if (!Array.isArray(s.savings_goal_deposits)) {
      s.savings_goal_deposits = [];
    }

    const autoGaji = detectAutoSalaryForMonth(s.transactions, targetMonth, s.categories);
    const goalDeposits = Math.round(
      s.savings_goal_deposits
        .filter((d) => String(d.month || '') === targetMonth)
        .reduce((acc, d) => acc + (Number(d.amount) || 0), 0)
    );

    const snap = s.salary_allocation_snapshots[targetMonth];
    if (snap) {
      return {
        month: targetMonth,
        has_snapshot: true,
        base_salary: Math.round(Number(snap.base_salary) || 0),
        base_source: snap.base_source || 'manual',
        auto_gaji_total: autoGaji,
        goal_deposits_total: goalDeposits,
        allocations: (snap.allocations || s.salary_allocations).map((a) => ({
          ...a,
          category_ids: Array.isArray(a.category_ids) ? [...a.category_ids] : [],
        })),
      };
    }

    return {
      month: targetMonth,
      has_snapshot: false,
      base_salary: autoGaji,
      base_source: 'auto_gaji',
      auto_gaji_total: autoGaji,
      goal_deposits_total: goalDeposits,
      allocations: s.salary_allocations.map((a) => ({
        ...a,
        category_ids: Array.isArray(a.category_ids) ? [...a.category_ids] : [],
      })),
    };
  },

  async saveSalaryAllocations(body = {}) {
    const s = await loadState();
    const targetMonth = body.month && body.month.length === 7 ? body.month : new Date().toISOString().slice(0, 7);
    const items = Array.isArray(body.allocations) ? body.allocations : [];
    const totalPct = Math.round(items.reduce((acc, a) => acc + (Number(a.pct) || 0), 0) * 100) / 100;
    if (items.length === 0 || Math.abs(totalPct - 100) >= 0.01) {
      throw new Error(`Total persentase harus tepat 100% (saat ini ${totalPct}%).`);
    }
    const normalized = items.map((a, idx) => ({
      ...a,
      pct: Number(a.pct) || 0,
      rule_type: a.rule_type === 'min' ? 'min' : 'max',
      category_ids: Array.isArray(a.category_ids) ? [...a.category_ids] : [],
      sort_order: idx + 1,
    }));

    if (!s.salary_allocation_snapshots || typeof s.salary_allocation_snapshots !== 'object') {
      s.salary_allocation_snapshots = {};
    }
    s.salary_allocation_snapshots[targetMonth] = {
      month: targetMonth,
      base_salary: Math.max(0, Math.round(Number(body.base_salary) || 0)),
      base_source: body.base_source === 'auto_gaji' ? 'auto_gaji' : 'manual',
      allocations: normalized.map((a) => ({ ...a, category_ids: [...a.category_ids] })),
      updated_at: new Date().toISOString(),
    };
    // Update default template for future months without snapshots
    s.salary_allocations = normalized.map((a) => ({ ...a, category_ids: [...a.category_ids] }));
    await saveState(s);
    return {
      status: 'ok',
      month: targetMonth,
      base_salary: s.salary_allocation_snapshots[targetMonth].base_salary,
      base_source: s.salary_allocation_snapshots[targetMonth].base_source,
      allocations: normalized,
    };
  },

  async getGoals() {
    const s = await loadState();
    return [...s.savings_goals];
  },

  async createGoal(body) {
    const s = await loadState();
    const id = genId('goal');
    const initAmt = Number(body.current_amount) || 0;
    const depositMonth = body.month && body.month.length === 7 ? body.month : new Date().toISOString().slice(0, 7);
    s.savings_goals.push({
      id,
      title: String(body.title || '').trim(),
      icon: body.icon || 'sprout',
      target_amount: Number(body.target_amount) || 0,
      current_amount: initAmt,
      color: body.color || '#0A5234',
    });
    if (initAmt > 0) {
      if (!Array.isArray(s.savings_goal_deposits)) s.savings_goal_deposits = [];
      s.savings_goal_deposits.push({
        id: genId('dep'),
        goal_id: id,
        amount: initAmt,
        month: depositMonth,
        note: `Saldo Awal Celengan: ${String(body.title || '').trim()}`,
        created_at: new Date().toISOString(),
      });
    }
    await saveState(s);
    return { id, status: 'created' };
  },

  async addGoalFunds(id, add_amount, month = '') {
    const s = await loadState();
    const amt = Number(add_amount) || 0;
    const g = s.savings_goals.find((x) => x.id === id);
    if (g) g.current_amount = (Number(g.current_amount) || 0) + amt;
    if (amt > 0) {
      if (!Array.isArray(s.savings_goal_deposits)) s.savings_goal_deposits = [];
      const depositMonth = month && month.length === 7 ? month : new Date().toISOString().slice(0, 7);
      s.savings_goal_deposits.push({
        id: genId('dep'),
        goal_id: id,
        amount: amt,
        month: depositMonth,
        note: 'Setoran Celengan',
        created_at: new Date().toISOString(),
      });
    }
    await saveState(s);
    return { status: 'added' };
  },

  async updateGoal(body) {
    const s = await loadState();
    const g = s.savings_goals.find((x) => x.id === body.id);
    if (g) Object.assign(g, body);
    await saveState(s);
    return { status: 'updated' };
  },

  async deleteGoal(id) {
    const s = await loadState();
    s.savings_goals = s.savings_goals.filter((g) => g.id !== id);
    await saveState(s);
    return { id, status: 'deleted' };
  },

  async getBills() {
    const s = await loadState();
    return s.recurring_bills.map((b) => {
      const cat = s.categories.find((c) => c.id === b.category_id);
      const acc = s.accounts.find((a) => a.id === b.account_id);
      return {
        ...b,
        category_name: cat?.name || '',
        account_name: acc?.name || '',
      };
    });
  },

  async createBill(body) {
    const s = await loadState();
    const id = genId('bill');
    s.recurring_bills.push({
      id,
      title: String(body.title || '').trim(),
      amount: Number(body.amount) || 0,
      category_id: body.category_id || 'cat_tagihan',
      account_id: body.account_id || s.accounts[0]?.id || 'acc_bank',
      due_day: Math.min(31, Math.max(1, parseInt(body.due_day || '1', 10))),
      type: body.type || 'expense',
      last_paid_month: '',
      active: true,
    });
    await saveState(s);
    return { id, status: 'created' };
  },

  async payBill(id) {
    const s = await loadState();
    const bill = s.recurring_bills.find((b) => b.id === id);
    if (!bill) throw new Error('Tagihan tidak ditemukan');
    const curMonth = new Date().toISOString().slice(0, 7);
    const today = new Date().toISOString().slice(0, 10);
    const txId = genId('tx_bill');
    s.transactions.unshift({
      id: txId,
      client_tx_id: txId,
      account_id: bill.account_id,
      to_account_id: '',
      category_id: bill.category_id,
      type: bill.type || 'expense',
      amount: Number(bill.amount),
      date: today,
      note: `Bayar Tagihan: ${bill.title}`,
      created_at: new Date().toISOString(),
    });
    applyBalanceDelta(s.accounts, bill.type || 'expense', bill.account_id, '', bill.amount, 1);
    bill.last_paid_month = curMonth;
    await saveState(s);
    return { status: 'paid' };
  },

  async updateBill(body) {
    const s = await loadState();
    const b = s.recurring_bills.find((x) => x.id === body.id);
    if (b) Object.assign(b, body);
    await saveState(s);
    return { status: 'updated' };
  },

  async deleteBill(id) {
    const s = await loadState();
    s.recurring_bills = s.recurring_bills.filter((b) => b.id !== id);
    await saveState(s);
    return { id, status: 'deleted' };
  },

  async getRules() {
    const s = await loadState();
    return s.category_rules.map((r) => ({
      ...r,
      category_name: s.categories.find((c) => c.id === r.category_id)?.name || '',
    }));
  },

  async createRule(body) {
    const s = await loadState();
    const id = genId('rule');
    s.category_rules.unshift({
      id,
      keyword: String(body.keyword || '').trim(),
      category_id: body.category_id,
      tx_type: body.tx_type || 'any',
      priority: Number(body.priority) || 20,
    });
    await saveState(s);
    return { id, status: 'created' };
  },

  async updateRule(body) {
    const s = await loadState();
    const r = s.category_rules.find((x) => x.id === body.id);
    if (r) Object.assign(r, body);
    await saveState(s);
    return { status: 'updated' };
  },

  async deleteRule(id) {
    const s = await loadState();
    s.category_rules = s.category_rules.filter((r) => r.id !== id);
    await saveState(s);
    return { id, status: 'deleted' };
  },

  async getSettings() {
    const s = await loadState();
    return { ...s.settings };
  },

  async saveSettings(body) {
    const s = await loadState();
    Object.assign(s.settings, body);
    await saveState(s);
    return { status: 'updated' };
  },

  async exportBackupJson() {
    const s = await loadState();
    return {
      version: APP_VERSION,
      exported_at: new Date().toISOString(),
      ...s,
    };
  },

  async restoreBackupJson(payload) {
    const base = createSeedState();
    const next = {
      settings: { ...base.settings, ...(payload.settings || {}) },
      accounts: Array.isArray(payload.accounts) && payload.accounts.length ? payload.accounts : base.accounts,
      categories: Array.isArray(payload.categories) && payload.categories.length ? payload.categories : base.categories,
      transactions: Array.isArray(payload.transactions) ? payload.transactions : [],
      budgets: Array.isArray(payload.budgets) ? payload.budgets : [],
      savings_goals: Array.isArray(payload.savings_goals) ? payload.savings_goals : [],
      recurring_bills: Array.isArray(payload.recurring_bills) ? payload.recurring_bills : [],
      category_rules: Array.isArray(payload.category_rules) ? payload.category_rules : base.category_rules,
    };
    await saveState(next);
    return { status: 'restored' };
  },

  async downloadCsv() {
    const s = await loadState();
    const rows = [['Tanggal', 'Jenis', 'Kategori', 'Dompet', 'Nominal', 'Catatan']];
    for (const tx of s.transactions) {
      const h = hydrateTx(tx, s);
      rows.push([
        h.date,
        h.type,
        h.category_name,
        h.account_name,
        String(Math.round(h.amount)),
        `"${String(h.note || '').replace(/"/g, '""')}"`,
      ]);
    }
    const csv = rows.map((r) => r.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' });
    triggerDownload(blob, `dompetmungil_${new Date().toISOString().slice(0, 10)}.csv`);
  },

  async resetAllData() {
    const fresh = createSeedState();
    await saveState(fresh);
    return { status: 'reset' };
  },
};
