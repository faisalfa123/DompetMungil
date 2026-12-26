<script>
  import { dm, formatRupiah, formatMonthLabel, navigate } from '../lib/store.svelte.js';
  import { formatCategoryTitle } from '../lib/salary-allocation.js';

  let {
    title = 'Distribusi Pengeluaran',
    showBudgetComparison = false,
    showActionLink = true,
  } = $props();

  // Distinct botanical & warm editorial palette with strong contrast on both Light & Starlight
  const SLICE_COLORS_LIGHT = ['#D94626', '#057A44', '#C27400', '#2E6F95', '#7C4D8C', '#5C6F63'];
  const SLICE_COLORS_DARK = ['#FF8A70', '#34D399', '#F6BD60', '#7CC4FA', '#D3A6E8', '#98B0A1'];

  const palette = $derived(dm.theme === 'dark' ? SLICE_COLORS_DARK : SLICE_COLORS_LIGHT);

  const slices = $derived.by(() => {
    const sums = {};
    let total = 0;
    for (const tx of dm.transactions) {
      if (tx.type !== 'expense' || !String(tx.date || '').startsWith(dm.month)) continue;
      const amt = Number(tx.amount) || 0;
      if (amt <= 0) continue;
      total += amt;
      sums[tx.category_id] = (sums[tx.category_id] || 0) + amt;
    }

    const sorted = Object.entries(sums)
      .map(([catId, amount]) => {
        const cat = dm.categories.find((c) => c.id === catId);
        const bud = dm.budgets.find((b) => b.category_id === catId);
        return {
          id: catId,
          name: formatCategoryTitle(cat?.name || 'Lainnya'),
          amount,
          budget: Number(bud?.budget) || 0,
        };
      })
      .sort((a, b) => b.amount - a.amount);

    // Group tail beyond top 5 into "Lainnya" so pie slices stay crisp & legible
    const primary = sorted.slice(0, 5);
    const rest = sorted.slice(5);
    if (rest.length > 0) {
      primary.push({
        id: '__other__',
        name: `Lainnya (${rest.length} pos)`,
        amount: rest.reduce((s, r) => s + r.amount, 0),
        budget: rest.reduce((s, r) => s + r.budget, 0),
      });
    }

    let offsetPct = 0;
    return primary.map((item, idx) => {
      const pct = total > 0 ? (item.amount / total) * 100 : 0;
      const displayPct = total > 0 ? Math.round(pct * 10) / 10 : 0;
      const out = {
        ...item,
        pct,
        displayPct,
        color: palette[idx % palette.length],
        offsetPct,
        isTop: idx === 0 && total > 0,
      };
      offsetPct += pct;
      return out;
    });
  });

  const totalExpense = $derived(slices.reduce((s, sl) => s + sl.amount, 0));
  const topSlice = $derived(slices[0] || null);
  let activeId = $state('');

  const focusedSlice = $derived(slices.find((s) => s.id === activeId) || topSlice);
</script>

<section
  class="min-w-0 card-surface p-5 sm:p-6 flex flex-col justify-between gap-4"
  aria-label={title}
>
  <div class="flex flex-wrap items-start justify-between gap-2">
    <div class="min-w-0">
      <h2 class="text-base sm:text-lg font-bold tracking-tight">{title}</h2>
      <p class="text-xs text-[var(--text-muted)]">
        Sebaran pengeluaran {formatMonthLabel(dm.month)}
      </p>
    </div>
    {#if showActionLink}
      <button
        type="button"
        onclick={() => navigate('planning')}
        class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px] shrink-0"
      >
        Atur Batas
      </button>
    {/if}
  </div>

  {#if dm.loading}
    <p class="text-sm text-[var(--text-muted)] py-8 text-center">Menghitung rincian kategori...</p>
  {:else if slices.length === 0 || totalExpense <= 0}
    <div class="rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] p-6 text-center my-auto space-y-2">
      <p class="text-sm font-semibold">Belum ada pengeluaran bulan ini</p>
      <p class="text-xs text-[var(--text-muted)]">
        Catat pengeluaran atau impor mutasi agar diagram pie kategori langsung terbentuk.
      </p>
    </div>
  {:else}
    <!-- Clear Callout Highlighting Biggest Expense Category -->
    {#if topSlice}
      <div class="rounded-2xl px-3.5 py-2.5 bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)] flex flex-wrap items-center justify-between gap-2">
        <div class="min-w-0">
          <span class="block text-[11px] font-bold uppercase tracking-wider opacity-85">Pengeluaran Terbesar</span>
          <span class="block text-sm font-bold truncate">{topSlice.name}</span>
        </div>
        <div class="text-right shrink-0">
          <span class="block text-sm font-bold num">{formatRupiah(topSlice.amount, dm.hideAmounts)}</span>
          <span class="block text-[11px] font-semibold num">{topSlice.displayPct}% dari total</span>
        </div>
      </div>
    {/if}

    <div class="flex flex-col {showBudgetComparison ? 'md:flex-row md:items-center' : 'items-center'} gap-4">
      <!-- Interactive SVG Donut Pie Chart -->
      <div class="relative w-48 h-48 shrink-0 flex items-center justify-center mx-auto">
        <svg
          viewBox="0 0 180 180"
          width="192"
          height="192"
          class="w-48 h-48 -rotate-90 overflow-visible"
          role="img"
          aria-label="Diagram pie proporsi pengeluaran berdasarkan kategori"
        >
          <circle
            cx="90"
            cy="90"
            r="68"
            fill="none"
            stroke="var(--bg-low)"
            stroke-width="22"
          />
          {#each slices as sl (sl.id)}
            {@const isFocused = focusedSlice?.id === sl.id}
            {@const circ = 2 * Math.PI * 68}
            {@const segLen = (sl.pct / 100) * circ}
            {@const segOffset = -(sl.offsetPct / 100) * circ}
            <circle
              cx="90"
              cy="90"
              r="68"
              fill="none"
              stroke={sl.color}
              stroke-width={isFocused ? 26 : 20}
              stroke-dasharray={`${Math.max(1.5, segLen)} ${circ}`}
              stroke-dashoffset={segOffset}
              class="cursor-pointer transition-[stroke-width,opacity] duration-200"
              style="opacity: {focusedSlice && !isFocused ? 0.58 : 1};"
              role="button"
              tabindex="0"
              aria-label={`${sl.name}: ${formatRupiah(sl.amount, dm.hideAmounts)} (${sl.displayPct}%)`}
              onclick={() => (activeId = sl.id)}
              onkeydown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  activeId = sl.id;
                }
              }}
              onmouseenter={() => (activeId = sl.id)}
              onfocus={() => (activeId = sl.id)}
            />
          {/each}
        </svg>

        {#if focusedSlice}
          <div class="pointer-events-none absolute inset-0 flex flex-col items-center justify-center text-center px-9">
            <span class="text-[10px] font-semibold text-[var(--text-muted)] leading-tight line-clamp-2 max-w-[96px]">
              {focusedSlice.name}
            </span>
            <span class="text-lg font-bold num text-[var(--text-primary)] leading-tight mt-0.5">
              {focusedSlice.displayPct}%
            </span>
            <span class="text-[10px] font-semibold num text-[var(--text-secondary)] max-w-[98px] truncate">
              {formatRupiah(focusedSlice.amount, dm.hideAmounts)}
            </span>
          </div>
        {/if}
      </div>

      <!-- Legend with Nominal, Percentage, Top Highlight & Optional Budget Comparison -->
      <div class="w-full min-w-0 space-y-1.5 flex-1">
        {#each slices as sl (sl.id)}
          {@const isFocused = focusedSlice?.id === sl.id}
          {@const budgetPct = sl.budget > 0 ? Math.min(100, Math.round((sl.amount / sl.budget) * 100)) : 0}
          {@const overBudget = sl.budget > 0 && sl.amount > sl.budget}
          <button
            type="button"
            onclick={() => (activeId = sl.id)}
            aria-pressed={isFocused}
            class="w-full text-left px-3 py-2 rounded-xl border transition-colors min-h-[44px]
              {isFocused
                ? 'bg-[var(--bg-low)] border-[var(--border-strong)]'
                : 'bg-transparent border-transparent hover:bg-[var(--bg-low)]'}"
          >
            <div class="flex items-center justify-between gap-2 min-w-0">
              <div class="flex items-center gap-2 min-w-0">
                <span
                  class="w-3 h-3 rounded-full shrink-0"
                  style="background-color: {sl.color};"
                  aria-hidden="true"
                ></span>
                <span class="text-xs font-bold text-[var(--text-primary)] break-words">
                  {sl.name}
                </span>
                {#if sl.isTop}
                  <span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-[var(--zest)] text-[var(--on-zest)] shrink-0">
                    Terbesar
                  </span>
                {/if}
              </div>
              <div class="text-right shrink-0 num">
                <span class="text-xs font-bold text-[var(--text-primary)]">{sl.displayPct}%</span>
              </div>
            </div>

            <div class="flex items-center justify-between gap-2 mt-0.5 pl-5 text-[11px] num text-[var(--text-secondary)]">
              <span class="truncate">{formatRupiah(sl.amount, dm.hideAmounts)}</span>
              {#if showBudgetComparison && sl.budget > 0}
                <span class="shrink-0 font-semibold {overBudget ? 'text-[var(--secondary)]' : 'text-[var(--primary)]'}">
                  {overBudget ? 'Melebihi' : `${budgetPct}% dari`} {formatRupiah(sl.budget, dm.hideAmounts)}
                </span>
              {/if}
            </div>

            {#if showBudgetComparison && sl.budget > 0}
              <div class="mt-1.5 ml-5 h-1.5 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                <div
                  class="h-full rounded-full transition-all duration-300"
                  style="width: {budgetPct}%; background-color: {overBudget ? 'var(--secondary)' : sl.color};"
                ></div>
              </div>
            {/if}
          </button>
        {/each}
      </div>
    </div>
  {/if}
</section>
