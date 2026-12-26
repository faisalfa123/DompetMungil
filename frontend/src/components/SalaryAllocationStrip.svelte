<script>
  import { slide } from 'svelte/transition';
  import { dm, formatRupiah, navigate } from '../lib/store.svelte.js';
  import { computeSalaryAllocations } from '../lib/salary-allocation.js';
  import Icon from './Icon.svelte';

  let expanded = $state(false);

  const computed = $derived(
    computeSalaryAllocations({
      allocations: dm.salaryAllocation?.allocations,
      baseSalary: dm.salaryAllocation?.base_salary || 0,
      month: dm.month,
      transactions: dm.transactions,
      categories: dm.categories,
      goalDepositsTotal: dm.salaryAllocation?.goal_deposits_total || 0,
    })
  );

  function dotColor(tone) {
    if (tone === 'ok') return 'bg-[var(--primary)]';
    if (tone === 'warn') return 'bg-[var(--accent)]';
    if (tone === 'danger') return 'bg-[var(--secondary)]';
    return 'bg-[var(--border-strong)]';
  }

  function barColor(tone) {
    if (tone === 'ok') return 'var(--primary)';
    if (tone === 'warn') return 'var(--accent)';
    if (tone === 'danger') return 'var(--secondary)';
    return 'var(--border-strong)';
  }
</script>

<div class="pt-3 border-t border-[var(--border-subtle)] space-y-2.5">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <button
      type="button"
      onclick={() => (expanded = !expanded)}
      aria-expanded={expanded}
      class="flex-1 min-w-0 flex flex-wrap items-center gap-x-3 gap-y-1.5 text-left rounded-xl py-1 px-1 -ml-1 hover:bg-[var(--bg-low)] transition-colors"
    >
      <span class="inline-flex items-center gap-1 text-[11px] font-bold text-[var(--text-secondary)] shrink-0">
        <span>Porsi Gaji</span>
        <span class="transition-transform duration-200 {expanded ? 'rotate-180' : ''}">
          <Icon name="chevronDown" size={13} />
        </span>
      </span>

      <span class="flex flex-wrap items-center gap-x-3 gap-y-1 min-w-0">
        {#each computed.items as item (item.id)}
          <span
            class="inline-flex items-center gap-1.5 text-[11px] font-semibold text-[var(--text-primary)] whitespace-nowrap"
            title={`${item.name} (${item.pct}% · ${item.status.label})`}
          >
            <span class="w-2 h-2 rounded-full shrink-0 {dotColor(item.status.tone)}" aria-hidden="true"></span>
            <span>{item.short_name}</span>
            <span class="num text-[var(--text-muted)]">{item.pct}%</span>
          </span>
        {/each}
      </span>
    </button>

    <button
      type="button"
      onclick={() => navigate('planning', { scrollTo: 'porsi-gaji' })}
      class="px-2.5 min-h-[32px] rounded-lg text-xs font-bold text-[var(--primary)] bg-[var(--primary-soft)]/60 hover:bg-[var(--primary-soft)] transition-colors shrink-0"
    >
      Atur
    </button>
  </div>

  {#if expanded}
    <div transition:slide={{ duration: 180 }} class="rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] p-3 space-y-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-[var(--text-muted)]">
        <span>
          Dasar gaji: <strong class="num text-[var(--text-primary)]">{formatRupiah(computed.baseSalary, dm.hideAmounts)}</strong>
        </span>
        {#if computed.unmappedCategories.length > 0}
          <span class="px-2 py-0.5 rounded-full bg-[var(--accent-soft)] text-[var(--on-accent-soft)] font-semibold">
            {computed.unmappedCategories.length} belum masuk pos
          </span>
        {/if}
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        {#each computed.items as item (item.id)}
          {@const fillPct = item.target > 0 ? Math.min(100, Math.round((item.realized / item.target) * 100)) : 0}
          <div class="rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)] px-2.5 py-2 space-y-1 min-w-0">
            <div class="flex items-center justify-between gap-2 text-[11px]">
              <span class="font-bold truncate text-[var(--text-primary)]">
                {item.short_name}
                <span class="text-[10px] font-semibold text-[var(--text-muted)]">({item.rule_type === 'min' ? 'Min' : 'Maks'} {item.pct}%)</span>
              </span>
              <span class="num font-semibold text-[var(--text-secondary)] shrink-0">
                {computed.baseSalary > 0 ? `${item.status.pct}%` : '0%'}
              </span>
            </div>
            <div class="h-1.5 rounded-full bg-[var(--bg-low)] overflow-hidden">
              <div class="h-full rounded-full transition-all duration-300" style="width: {fillPct}%; background-color: {barColor(item.status.tone)};"></div>
            </div>
            <div class="flex items-center justify-between gap-1 text-[10px] num text-[var(--text-muted)]">
              <span class="truncate">{formatRupiah(item.realized, dm.hideAmounts)}</span>
              <span class="shrink-0">/ {formatRupiah(item.target, dm.hideAmounts)}</span>
            </div>
          </div>
        {/each}
      </div>
    </div>
  {/if}
</div>
