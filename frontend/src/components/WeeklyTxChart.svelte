<script>
  import { slide } from 'svelte/transition';
  import { dm, formatRupiah, formatMonthLabel } from '../lib/store.svelte.js';

  let {
    month = '',
    transactions = [],
    selectedWeek = 0, // 0 = all weeks, 1..5 = M1..M5
    onSelectWeek = () => {},
  } = $props();

  function compactRp(val) {
    if (dm.hideAmounts) return '•••';
    const v = Math.round(Math.abs(Number(val) || 0));
    if (v === 0) return '0';
    if (v >= 1000000) return `${(v / 1000000).toFixed(1).replace(/\.0$/, '')}jt`;
    if (v >= 1000) return `${Math.round(v / 1000)}rb`;
    return String(v);
  }

  const weeks = $derived.by(() => {
    const buckets = [
      { week: 1, label: 'Minggu 1', short: 'M1', range: 'Tgl 1-7', income: 0, expense: 0, count: 0 },
      { week: 2, label: 'Minggu 2', short: 'M2', range: 'Tgl 8-14', income: 0, expense: 0, count: 0 },
      { week: 3, label: 'Minggu 3', short: 'M3', range: 'Tgl 15-21', income: 0, expense: 0, count: 0 },
      { week: 4, label: 'Minggu 4', short: 'M4', range: 'Tgl 22-28', income: 0, expense: 0, count: 0 },
      { week: 5, label: 'Minggu 5', short: 'M5', range: 'Tgl 29-31', income: 0, expense: 0, count: 0 },
    ];

    for (const tx of transactions) {
      if (month && !String(tx.date || '').startsWith(month)) continue;
      const day = parseInt(String(tx.date || '').slice(8, 10), 10) || 1;
      const idx = Math.min(4, Math.floor((day - 1) / 7));
      const amt = Number(tx.amount) || 0;
      buckets[idx].count += 1;
      if (tx.type === 'income') buckets[idx].income += amt;
      else if (tx.type === 'expense') buckets[idx].expense += amt;
    }
    return buckets.map((b) => ({ ...b, net: b.income - b.expense }));
  });

  const maxBar = $derived(Math.max(100000, ...weeks.flatMap((w) => [w.income, w.expense])));
  const hasData = $derived(weeks.some((w) => w.count > 0));
  const headingLabel = $derived(month ? `Grafik Mingguan ${formatMonthLabel(month)}` : 'Grafik Mingguan (Semua Bulan)');
</script>

<section
  transition:slide={{ duration: 220 }}
  class="card-surface p-4 sm:p-5 space-y-4 overflow-hidden"
  aria-label={headingLabel}
>
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="min-w-0">
      <h2 class="text-base font-bold tracking-tight">{headingLabel}</h2>
      <p class="text-xs text-[var(--text-muted)]">
        Klik kotak minggu untuk menyaring daftar transaksi di bawah.
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-3 text-xs font-semibold">
      <span class="inline-flex items-center gap-1.5 text-[var(--primary)]">
        <span class="w-2.5 h-2.5 rounded-sm bg-[var(--primary)]" aria-hidden="true"></span>
        <span>Masuk</span>
      </span>
      <span class="inline-flex items-center gap-1.5 text-[var(--secondary)]">
        <span class="w-2.5 h-2.5 rounded-sm bg-[var(--secondary)]" aria-hidden="true"></span>
        <span>Keluar</span>
      </span>
      {#if selectedWeek > 0}
        <button
          type="button"
          onclick={() => onSelectWeek(0)}
          class="px-2.5 min-h-[32px] rounded-full bg-[var(--zest)] text-[var(--on-zest)] text-xs font-bold"
        >
          Tampilkan Semua Minggu
        </button>
      {/if}
    </div>
  </div>

  {#if !hasData}
    <p class="text-xs text-[var(--text-muted)] py-4 text-center rounded-xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)]">
      Belum ada transaksi pada periode ini untuk dikelompokkan per minggu.
    </p>
  {:else}
    <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-5 gap-2.5">
      {#each weeks as wk (wk.week)}
        {@const active = selectedWeek === wk.week}
        {@const incH = wk.income > 0 ? Math.max(8, Math.round((wk.income / maxBar) * 100)) : 2}
        {@const expH = wk.expense > 0 ? Math.max(8, Math.round((wk.expense / maxBar) * 100)) : 2}
        <button
          type="button"
          onclick={() => onSelectWeek(active ? 0 : wk.week)}
          aria-pressed={active}
          class="min-w-0 text-left rounded-2xl p-3 border transition-all active:scale-[0.98] flex flex-col gap-2
            {active
              ? 'bg-[var(--zest)]/18 border-[var(--zest)] ring-2 ring-[var(--zest)]'
              : 'bg-[var(--bg-low)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'}"
        >
          <div class="flex items-start justify-between gap-1">
            <div class="min-w-0">
              <span class="block text-xs font-bold text-[var(--text-primary)] truncate">{wk.label}</span>
              <span class="block text-[10px] font-medium text-[var(--text-muted)]">{wk.range}</span>
            </div>
            {#if active}
              <span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-[var(--zest)] text-[var(--on-zest)] shrink-0">
                Aktif
              </span>
            {:else}
              <span class="text-[10px] font-semibold num text-[var(--text-muted)] shrink-0">{wk.count} tx</span>
            {/if}
          </div>

          <!-- Dual Income / Expense Vertical Bars inside each Week Box -->
          <div class="h-20 flex items-end justify-center gap-3 px-2 pt-2 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <div class="flex flex-col items-center justify-end h-full w-7 gap-1">
              <div
                class="w-full rounded-t-md bg-[var(--primary)] transition-all duration-300"
                style="height: {incH}%; opacity: {wk.income > 0 ? 1 : 0.25};"
                title={`Masuk ${wk.label}: ${formatRupiah(wk.income, dm.hideAmounts)}`}
              ></div>
            </div>
            <div class="flex flex-col items-center justify-end h-full w-7 gap-1">
              <div
                class="w-full rounded-t-md bg-[var(--secondary)] transition-all duration-300"
                style="height: {expH}%; opacity: {wk.expense > 0 ? 1 : 0.25};"
                title={`Keluar ${wk.label}: ${formatRupiah(wk.expense, dm.hideAmounts)}`}
              ></div>
            </div>
          </div>

          <div class="space-y-0.5 text-[11px] num">
            <div class="flex items-center justify-between gap-1 text-[var(--primary)] font-semibold">
              <span>+</span>
              <span class="truncate">{compactRp(wk.income)}</span>
            </div>
            <div class="flex items-center justify-between gap-1 text-[var(--secondary)] font-semibold">
              <span>-</span>
              <span class="truncate">{compactRp(wk.expense)}</span>
            </div>
          </div>
        </button>
      {/each}
    </div>
  {/if}
</section>
