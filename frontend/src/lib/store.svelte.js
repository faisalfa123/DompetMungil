/* DompetMungil Svelte 5 Reactive Store (Local-First + Optional Go Server Sync) */

import { serverApi, getToken, setSession, getSavedUser, clearSession, getSavedAppAdmin } from './api.js';
import { localApi } from './local-db.js';
import {
  MEMORY_STORAGE_KEY,
  createEmptyMemory,
  normalizeMemory,
  trainFromTransactions,
  learnCorrection,
  forgetMerchant,
} from './smart-classifier.js';
import {
  DEFAULT_SALARY_ALLOCATIONS,
  computeBudgetTotals,
  getBudgetWarningTier,
} from './salary-allocation.js';
import {
  APP_VERSION,
  LAST_SEEN_VERSION_KEY,
  TUTORIAL_DONE_KEY,
  resolveStartupModal,
} from './release-notes.js';
import { TUTORIAL_STEPS } from './tutorial-steps.js';

const MODE_STORAGE_KEY = 'dm_storage_mode';
const THEME_STORAGE_KEY = 'dm_theme';
const MASCOT_STORAGE_KEY = 'dm_selected_mascot';
const PRIVACY_STORAGE_KEY = 'dm_hide_amounts';

let startupPopupEvaluated = false;
let initialHadPriorModeOrSession = false;

export function currentMonthStr() {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
}

export function formatRupiah(num, hideAmounts = false) {
  if (hideAmounts) return 'Rp ••••••';
  const val = Math.round(Number(num) || 0);
  const sign = val < 0 ? '-' : '';
  return `${sign}Rp ${Math.abs(val).toLocaleString('id-ID')}`;
}

export function formatSignedRupiah(num, hideAmounts = false) {
  if (hideAmounts) return 'Rp ••••••';
  const val = Math.round(Number(num) || 0);
  const sign = val > 0 ? '+' : val < 0 ? '-' : '';
  return `${sign}Rp ${Math.abs(val).toLocaleString('id-ID')}`;
}

export function formatShortDate(iso) {
  if (!iso) return '';
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
  const m = String(iso).match(/^(\d{4})-(\d{2})-(\d{2})/);
  if (!m) return iso;
  return `${parseInt(m[3], 10)} ${months[parseInt(m[2], 10) - 1] || m[2]} ${m[1]}`;
}

export function formatMonthLabel(ym) {
  const months = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
  const m = String(ym || '').match(/^(\d{4})-(\d{2})/);
  if (!m) return ym;
  return `${months[parseInt(m[2], 10) - 1] || m[2]} ${m[1]}`;
}

export function recentMonths(count = 6) {
  const out = [];
  const d = new Date();
  d.setDate(1);
  for (let i = 0; i < count; i++) {
    const dt = new Date(d.getFullYear(), d.getMonth() - i, 1);
    const ym = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}`;
    out.push({ value: ym, label: formatMonthLabel(ym) });
  }
  return out;
}

export const dm = $state({
  // Mode: 'booting' | 'onboarding' | 'local' | 'server'
  mode: 'booting',
  serverReachable: false,
  serverInitialized: false,
  serverVersion: '',
  user: getSavedUser(),
  appAdmin: getSavedAppAdmin(),

  // Navigation & UI
  route: 'dashboard',
  month: currentMonthStr(),
  theme: 'light', // 'light' | 'dark'
  mascot: 'mochi',
  hideAmounts: false,
  loading: false,
  error: '',
  mobileMenuOpen: false,

  // Data
  overview: {
    month: currentMonthStr(),
    total_balance: 0,
    total_income: 0,
    total_expense: 0,
    net_savings: 0,
    month_income: 0,
    month_expense: 0,
    month_net: 0,
    tx_count: 0,
    goals_total: 0,
    bills_due_count: 0,
  },
  transactions: [],
  categories: [],
  accounts: [],
  budgets: [],
  goals: [],
  bills: [],
  rules: [],
  salaryAllocation: {
    month: currentMonthStr(),
    has_snapshot: false,
    base_salary: 0,
    base_source: 'auto_gaji',
    auto_gaji_total: 0,
    goal_deposits_total: 0,
    allocations: DEFAULT_SALARY_ALLOCATIONS.map((a) => ({ ...a, category_ids: [...a.category_ids] })),
  },
  scrollTarget: '',
  settings: {
    family_title: 'DompetMungil',
    family_subtitle: 'Buku Catatan Keuangan Keluarga',
    payday_day: '25',
    account_mode: 'personal',
    mascot: 'mochi',
    theme: 'light',
  },

  // 5-Layer Smart Classifier Memory
  classifierMemory: createEmptyMemory(),

  // Modal & Toasts
  txModal: { open: false, tx: null, presetType: 'expense', presetDate: '' },
  releaseModal: { open: false, kind: 'changelog', initialTab: 'latest' },
  tour: { active: false, stepIndex: 0, completedView: false },
  toasts: [],
  mascotPulse: 0,
});

export function activeApi() {
  return dm.mode === 'server' ? serverApi : localApi;
}

export function toast(message, kind = 'info') {
  const id = `toast_${Date.now()}_${Math.random().toString(36).slice(2, 6)}`;
  dm.toasts = [...dm.toasts, { id, message, kind }];
  setTimeout(() => {
    dm.toasts = dm.toasts.filter((t) => t.id !== id);
  }, 3600);
}

export function applyThemeDom(theme) {
  dm.theme = theme === 'dark' || theme === 'lantern' ? 'dark' : 'light';
  localStorage.setItem(THEME_STORAGE_KEY, dm.theme);
  if (typeof document !== 'undefined') {
    document.documentElement.classList.toggle('dark', dm.theme === 'dark');
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', dm.theme === 'dark' ? '#0B120F' : '#057A44');
  }
}

export function toggleTheme() {
  const next = dm.theme === 'dark' ? 'light' : 'dark';
  applyThemeDom(next);
  if (dm.mode === 'local' || dm.mode === 'server') {
    activeApi().saveSettings({ theme: next }).catch(() => {});
  }
}

export function togglePrivacy() {
  dm.hideAmounts = !dm.hideAmounts;
  localStorage.setItem(PRIVACY_STORAGE_KEY, dm.hideAmounts ? '1' : '0');
}

export function navigate(routeId, opts = {}) {
  const valid = ['dashboard', 'transactions', 'import', 'planning', 'print', 'settings'];
  dm.route = valid.includes(routeId) ? routeId : 'dashboard';
  dm.mobileMenuOpen = false;
  dm.scrollTarget = opts.scrollTo || '';
  if (typeof window !== 'undefined') {
    if (!opts.scrollTo) {
      window.scrollTo({ top: 0, behavior: 'auto' });
    } else {
      setTimeout(() => {
        const el = document.getElementById(opts.scrollTo);
        if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
        dm.scrollTarget = '';
      }, 220);
    }
  }
}

export function openTxModal(tx = null, presetType = 'expense', presetDate = '') {
  dm.txModal = { open: true, tx, presetType, presetDate };
}

export function closeTxModal() {
  dm.txModal = { open: false, tx: null, presetType: 'expense', presetDate: '' };
}

function persistMetaSetting(key, value) {
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem(key, value);
  }
  if (dm.mode === 'local' || dm.mode === 'server') {
    const settingKey = key === LAST_SEEN_VERSION_KEY ? 'last_seen_version' : key === TUTORIAL_DONE_KEY ? 'tutorial_completed' : key;
    dm.settings = { ...dm.settings, [settingKey]: value };
    activeApi().saveSettings({ [settingKey]: value }).catch(() => {});
  }
}

export function openChangelogModal(initialTab = 'latest') {
  dm.mobileMenuOpen = false;
  dm.releaseModal = { open: true, kind: 'changelog', initialTab };
}

export function openWelcomeModal() {
  dm.mobileMenuOpen = false;
  dm.releaseModal = { open: true, kind: 'welcome', initialTab: 'latest' };
}

export function closeReleaseModal({ markSeen = true } = {}) {
  dm.releaseModal = { ...dm.releaseModal, open: false };
  if (markSeen) {
    persistMetaSetting(LAST_SEEN_VERSION_KEY, APP_VERSION);
  }
}

export function startTutorial(stepIndex = 0) {
  dm.mobileMenuOpen = false;
  if (dm.releaseModal.open) {
    closeReleaseModal({ markSeen: true });
  }
  if (dm.txModal.open) {
    closeTxModal();
  }
  const safeIndex = Math.max(0, Math.min(TUTORIAL_STEPS.length - 1, Number(stepIndex) || 0));
  const targetStep = TUTORIAL_STEPS[safeIndex];
  if (targetStep && dm.route !== targetStep.route) {
    navigate(targetStep.route);
  }
  dm.tour = { active: true, stepIndex: safeIndex, completedView: false };
  triggerMascotReaction();
}

export function goToTutorialStep(idx) {
  if (idx >= TUTORIAL_STEPS.length) {
    completeTutorial();
    return;
  }
  const safeIndex = Math.max(0, idx);
  const targetStep = TUTORIAL_STEPS[safeIndex];
  if (targetStep && dm.route !== targetStep.route) {
    navigate(targetStep.route);
  }
  dm.tour = { active: true, stepIndex: safeIndex, completedView: false };
}

export function completeTutorial() {
  persistMetaSetting(TUTORIAL_DONE_KEY, '1');
  persistMetaSetting(LAST_SEEN_VERSION_KEY, APP_VERSION);
  dm.tour = { active: true, stepIndex: TUTORIAL_STEPS.length - 1, completedView: true };
  triggerMascotReaction();
}

export function closeTutorial({ markDone = false } = {}) {
  if (markDone) {
    persistMetaSetting(TUTORIAL_DONE_KEY, '1');
  }
  persistMetaSetting(LAST_SEEN_VERSION_KEY, APP_VERSION);
  dm.tour = { active: false, stepIndex: 0, completedView: false };
}

export function evaluateStartupPopup({ hasPriorModeOrSession = false, justCompletedFreshOnboarding = false } = {}) {
  if (startupPopupEvaluated) return;
  startupPopupEvaluated = true;

  const lastSeenLocal = typeof localStorage !== 'undefined' ? (localStorage.getItem(LAST_SEEN_VERSION_KEY) || '') : '';
  const lastSeenServer = dm.settings?.last_seen_version || '';

  const decision = resolveStartupModal({
    currentVersion: APP_VERSION,
    lastSeenLocal,
    lastSeenServer,
    hasPriorModeOrSession,
    existingTxCount: dm.transactions.length,
    justCompletedFreshOnboarding,
  });

  if (decision === 'welcome') {
    openWelcomeModal();
  } else if (decision === 'changelog') {
    openChangelogModal('latest');
  }
}

export function triggerMascotReaction() {
  dm.mascotPulse += 1;
}

export async function setMascot(id) {
  const valid = ['usagi', 'yuzu', 'mochi', 'kibo', 'bambu'];
  const next = valid.includes(id) ? id : 'mochi';
  dm.mascot = next;
  if (typeof localStorage !== 'undefined') {
    localStorage.setItem(MASCOT_STORAGE_KEY, next);
  }
  triggerMascotReaction();
  if (dm.mode === 'local' || dm.mode === 'server') {
    try {
      await activeApi().saveSettings({ mascot: next });
    } catch {
      // Non-blocking: localStorage keeps instant cross-tab sync
    }
  }
}

export function getCompanionInsight() {
  const totalTx = dm.transactions.length;
  const { month_income, month_expense, bills_due_count } = dm.overview;
  const budTotals = computeBudgetTotals(dm.budgets);
  const warning = budTotals.totalBudget > 0 ? getBudgetWarningTier(budTotals.pct) : null;

  if (totalTx === 0) {
    return {
      mood: 'calm',
      title: 'Siap mencatat bersama',
      body: 'Belum ada transaksi tercatat. Unggah mutasi bank untuk dipilah otomatis atau catat pengeluaran pertamamu.',
      ctaLabel: 'Impor Mutasi Bank',
      ctaRoute: 'import',
    };
  }
  if (warning) {
    return {
      mood: warning.mood,
      title: warning.title,
      body: warning.body,
      ctaLabel: 'Cek Anggaran',
      ctaRoute: 'planning',
    };
  }
  if (bills_due_count > 0) {
    return {
      mood: 'careful',
      title: `${bills_due_count} tagihan bulan ini belum ditandai lunas`,
      body: 'Pastikan tagihan rutin seperti listrik atau internet sudah tercatat di Rencana agar arus kas akurat.',
      ctaLabel: 'Buka Tagihan',
      ctaRoute: 'planning',
    };
  }
  if (month_income > month_expense && month_income > 0) {
    const surplus = month_income - month_expense;
    return {
      mood: 'happy',
      title: 'Arus kas bulan ini sehat',
      body: `Surplus bersih sementara ${formatRupiah(surplus, dm.hideAmounts)}. Cocok untuk menyisihkan sebagian ke Celengan Impian.`,
      ctaLabel: 'Lihat Celengan',
      ctaRoute: 'planning',
    };
  }
  return {
    mood: 'calm',
    title: `${totalTx} catatan tersimpan rapi`,
    body: 'Pemilah lokal terus mempelajari pola merchant dari setiap perubahan kategori yang Anda buat.',
    ctaLabel: 'Riwayat Transaksi',
    ctaRoute: 'transactions',
  };
}

async function persistClassifierMemory(mem) {
  dm.classifierMemory = mem;
  try {
    const serialized = JSON.stringify(mem);
    if (serialized.length <= 120000) {
      await activeApi().saveSettings({ [MEMORY_STORAGE_KEY]: serialized });
    }
  } catch {
    // Non-blocking
  }
}

export async function learnTxCorrection(rawNote, oldCatId, newCatId, txType, amount) {
  const updated = learnCorrection(dm.classifierMemory, rawNote, oldCatId, newCatId, txType, amount);
  await persistClassifierMemory(updated);
  triggerMascotReaction();
}

export async function forgetLearnedMerchant(merchantKey) {
  const updated = forgetMerchant(dm.classifierMemory, merchantKey);
  await persistClassifierMemory(updated);
}

export async function retrainClassifierFromHistory() {
  const retrained = trainFromTransactions(dm.classifierMemory, dm.transactions);
  await persistClassifierMemory(retrained);
  triggerMascotReaction();
}

export async function resetClassifierMemory() {
  await persistClassifierMemory(createEmptyMemory());
}

export async function refreshAll() {
  if (dm.mode !== 'local' && dm.mode !== 'server') return;
  dm.loading = true;
  dm.error = '';
  const client = activeApi();
  try {
    const [overview, transactions, categories, accounts, budgets, goals, bills, rules, settings, salaryAlloc] = await Promise.all([
      client.overview(dm.month),
      client.getTransactions({}),
      client.getCategories(),
      client.getAccounts(),
      client.getBudgets(dm.month),
      client.getGoals(),
      client.getBills(),
      client.getRules(),
      client.getSettings(),
      client.getSalaryAllocations(dm.month).catch(() => null),
    ]);

    dm.overview = overview;
    dm.transactions = Array.isArray(transactions) ? transactions : [];
    dm.categories = Array.isArray(categories) ? categories : [];
    dm.accounts = Array.isArray(accounts) ? accounts : [];
    dm.budgets = Array.isArray(budgets) ? budgets : [];
    dm.goals = Array.isArray(goals) ? goals : [];
    dm.bills = Array.isArray(bills) ? bills : [];
    dm.rules = Array.isArray(rules) ? rules : [];
    dm.settings = { ...dm.settings, ...(settings || {}) };
    if (salaryAlloc && Array.isArray(salaryAlloc.allocations)) {
      dm.salaryAllocation = salaryAlloc;
    }

    const savedLocalMascot = typeof localStorage !== 'undefined' ? localStorage.getItem(MASCOT_STORAGE_KEY) : null;
    if (savedLocalMascot) {
      dm.mascot = savedLocalMascot;
    } else if (settings?.mascot) {
      dm.mascot = settings.mascot === 'leaf' ? 'mochi' : settings.mascot;
      if (typeof localStorage !== 'undefined') {
        localStorage.setItem(MASCOT_STORAGE_KEY, dm.mascot);
      }
    }
    if (settings?.theme && !localStorage.getItem(THEME_STORAGE_KEY)) {
      applyThemeDom(settings.theme);
    }

    // Hydrate or bootstrap classifier memory
    let mem = createEmptyMemory();
    if (settings?.[MEMORY_STORAGE_KEY]) {
      try {
        mem = normalizeMemory(JSON.parse(settings[MEMORY_STORAGE_KEY]));
      } catch {
        mem = createEmptyMemory();
      }
    }
    if (dm.transactions.length > 0 && mem.stats.trainedFromHistory === 0) {
      mem = trainFromTransactions(mem, dm.transactions);
    }
    dm.classifierMemory = mem;
  } catch (err) {
    dm.error = err?.message || 'Gagal memuat data keuangan';
  } finally {
    dm.loading = false;
  }
}

export async function switchMonth(newMonth) {
  dm.month = newMonth;
  if (dm.mode === 'local' || dm.mode === 'server') {
    try {
      const client = activeApi();
      const [overview, budgets, salaryAlloc] = await Promise.all([
        client.overview(newMonth),
        client.getBudgets(newMonth),
        client.getSalaryAllocations(newMonth).catch(() => null),
      ]);
      dm.overview = overview;
      dm.budgets = Array.isArray(budgets) ? budgets : [];
      if (salaryAlloc && Array.isArray(salaryAlloc.allocations)) {
        dm.salaryAllocation = salaryAlloc;
      }
    } catch (err) {
      toast(err.message || 'Gagal mengganti bulan', 'error');
    }
  }
}

export async function startLocalMode(options = {}) {
  localStorage.setItem(MODE_STORAGE_KEY, 'local');
  dm.mode = 'local';
  if (options.title || options.account_mode || options.openingBalance) {
    await localApi.saveSettings({
      family_title: options.title || 'DompetMungil',
      account_mode: options.account_mode || 'personal',
    });
    if (Number(options.openingBalance) > 0) {
      const accs = await localApi.getAccounts();
      if (accs[0]) {
        await localApi.updateAccount({ ...accs[0], balance: Number(options.openingBalance) });
      }
    }
  }
  await refreshAll();
  if (options.route) navigate(options.route);
  evaluateStartupPopup({
    hasPriorModeOrSession: options.isFreshSetup ? false : initialHadPriorModeOrSession,
    justCompletedFreshOnboarding: Boolean(options.isFreshSetup),
  });
  triggerMascotReaction();
}

export async function connectToServerSuccess(authResponse, options = {}) {
  setSession(authResponse);
  localStorage.setItem(MODE_STORAGE_KEY, 'server');
  dm.user = getSavedUser();
  dm.mode = 'server';
  await refreshAll();
  evaluateStartupPopup({
    hasPriorModeOrSession: options.isFreshSetup ? false : true,
    justCompletedFreshOnboarding: Boolean(options.isFreshSetup),
  });
  triggerMascotReaction();
}

export async function logoutToLocal() {
  if (dm.mode === 'server') {
    await serverApi.logout().catch(() => {});
  }
  clearSession();
  localStorage.setItem(MODE_STORAGE_KEY, 'local');
  dm.user = null;
  dm.mode = 'local';
  startupPopupEvaluated = false;
  await refreshAll();
  toast('Beralih ke mode lokal perangkat.', 'info');
}

export async function initApp() {
  initialHadPriorModeOrSession = Boolean(localStorage.getItem(MODE_STORAGE_KEY) || getToken());
  const savedTheme = localStorage.getItem(THEME_STORAGE_KEY) || 'light';
  applyThemeDom(savedTheme);
  const savedMascot = localStorage.getItem(MASCOT_STORAGE_KEY);
  if (savedMascot) dm.mascot = savedMascot === 'leaf' ? 'mochi' : savedMascot;
  dm.hideAmounts = localStorage.getItem(PRIVACY_STORAGE_KEY) === '1';

  window.addEventListener('dm:unauthorized', () => {
    dm.user = null;
    if (dm.mode === 'server') {
      dm.mode = 'onboarding';
      toast('Sesi server berakhir. Masuk kembali atau lanjutkan di mode lokal.', 'error');
    }
  });

  // Probe optional Go backend briefly
  try {
    const health = await serverApi.health();
    dm.serverReachable = Boolean(health && health.server);
    dm.serverInitialized = Boolean(health?.initialized);
    dm.serverVersion = health?.server?.version || '';
  } catch {
    dm.serverReachable = false;
  }

  const savedMode = localStorage.getItem(MODE_STORAGE_KEY);
  const token = getToken();

  if (token && dm.serverReachable) {
    dm.mode = 'server';
    await refreshAll();
    evaluateStartupPopup({ hasPriorModeOrSession: true, justCompletedFreshOnboarding: false });
    return;
  }

  if (savedMode === 'local') {
    dm.mode = 'local';
    await refreshAll();
    evaluateStartupPopup({ hasPriorModeOrSession: true, justCompletedFreshOnboarding: false });
    return;
  }

  // First-time user -> non-blocking welcome / onboarding
  dm.mode = 'onboarding';
}
