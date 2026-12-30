<script>
  import { slide } from 'svelte/transition';
  import {
    dm,
    formatRupiah,
    formatShortDate,
    formatMonthLabel,
    openTxModal,
  } from '../lib/store.svelte.js';
  import Icon from './Icon.svelte';

  const DAY_NAMES = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

  const todayIso = new Date().toISOString().slice(0, 10);

  let expanded = $state(false);
  let selectedDate = $state(todayIso);
  let viewMonth = $state(dm.month || todayIso.slice(0, 7));

  $effect(() => {
    // Sync calendar view when user switches dashboard month
    if (dm.month) {
      viewMonth = dm.month;
    }
  });

  function isoOf(dt) {
    const y = dt.getFullYear();
    const m = String(dt.getMonth() + 1).padStart(2, '0');
    const d = String(dt.getDate()).padStart(2, '0');
    return `${y}-${m}-${d}`;
  }

  function compactAmount(val) {
    if (dm.hideAmounts) return '••';
    const v = Math.round(Math.abs(Number(val) || 0));
    if (v === 0) return '';
    if (v >= 1000000) return `${(v / 1000000).toFixed(1).replace(/\.0$/, '')}jt`;
    if (v >= 1000) return `${Math.round(v / 1000)}rb`;
    return String(v);
  }

  // Index all transactions by YYYY-MM-DD
  const byDate = $derived.by(() => {
    const map = {};
    for (const tx of dm.transactions) {
      const d = String(tx.date || '').slice(0, 10);
      if (!d) continue;
      if (!map[d]) map[d] = { income: 0, expense: 0, items: [] };
      const amt = Number(tx.amount) || 0;
      if (tx.type === 'income') map[d].income += amt;
      else if (tx.type === 'expense') map[d].expense += amt;
      map[d].items.push(tx);
    }
    return map;
  });

  // Compute Monday-Sunday 7-day strip containing selectedDate
  const weekDays = $derived.by(() => {
    const [y, m, d] = selectedDate.split('-').map(Number);
    const anchor = new Date(y, (m || 1) - 1, d || 1);
    const jsDay = anchor.getDay(); // 0=Sun..6=Sat
    const mondayOffset = jsDay === 0 ? -6 : 1 - jsDay;
    const monday = new Date(anchor.getFullYear(), anchor.getMonth(), anchor.getDate() + mondayOffset);

    const out = [];
    for (let i = 0; i < 7; i++) {
      const dt = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i);
      const iso = isoOf(dt);
      const data = byDate[iso] || { income: 0, expense: 0, items: [] };
      out.push({
        iso,
        dayNum: dt.getDate(),
        dayLabel: DAY_NAMES[i],
        inViewMonth: iso.startsWith(viewMonth),
        isToday: iso === todayIso,
        income: data.income,
        expense: data.expense,
        count: data.items.length,
      });
    }
    return out;
  });

  const weekSummary = $derived.by(() => {
    let inc = 0;
    let exp = 0;
    for (const d of weekDays) {
      inc += d.income;
      exp += d.expense;
    }
    return { inc, exp };
  });

  // Compute full Monday-first calendar grid for viewMonth
  const monthGrid = $derived.by(() => {
    const [y, m] = viewMonth.split('-').map(Number);
    const first = new Date(y, m - 1, 1);
    const jsDay = first.getDay();
    const leadBlanks = jsDay === 0 ? 6 : jsDay - 1;
    const gridStart = new Date(y, m - 1, 1 - leadBlanks);

    const daysInMonth = new Date(y, m, 0).getDate();
    const totalCells = Math.ceil((leadBlanks + daysInMonth) / 7) * 7;

    const cells = [];
    for (let i = 0; i < totalCells; i++) {
      const dt = new Date(gridStart.getFullYear(), gridStart.getMonth(), gridStart.getDate() + i);
      const iso = isoOf(dt);
      const data = byDate[iso] || { income: 0, expense: 0, items: [] };
      cells.push({
        iso,
        dayNum: dt.getDate(),
        inViewMonth: iso.startsWith(viewMonth),
        isToday: iso === todayIso,
        income: data.income,
        expense: data.expense,
        count: data.items.length,
      });
    }
    return cells;
  });

  const monthSummary = $derived.by(() => {
    let inc = 0;
    let exp = 0;
    for (const c of monthGrid) {
      if (!c.inViewMonth) continue;
      inc += c.income;
      exp += c.expense;
    }
    return { inc, exp };
  });

  const activeDayDetail = $derived(byDate[selectedDate] || { income: 0, expense: 0, items: [] });

  function shiftWeek(deltaWeeks) {
    const [y, m, d] = selectedDate.split('-').map(Number);
    const next = new Date(y, (m || 1) - 1, (d || 1) + deltaWeeks * 7);
    const iso = isoOf(next);
    selectedDate = iso;
    viewMonth = iso.slice(0, 7);
  }

  function shiftMonth(deltaMonths) {
    const [y, m] = viewMonth.split('-').map(Number);
    const next = new Date(y, (m || 1) - 1 + deltaMonths, 1);
    const nextYm = isoOf(next).slice(0, 7);
    viewMonth = nextYm;
    if (!selectedDate.startsWith(nextYm)) {
      selectedDate = nextYm === todayIso.slice(0, 7) ? todayIso : `${nextYm}-01`;
    }
  }

  function jumpToday() {
    selectedDate = todayIso;
    viewMonth = todayIso.slice(0, 7);
  }

  function selectDate(iso) {
    selectedDate = iso;
    viewMonth = iso.slice(0, 7);
  }
</script>

<section data-tour="dashboard-calendar" class="card-surface p-5 sm:p-6 space-y-4" aria-label="Tanggalan arus kas mingguan dan bulanan">
  <!-- Header Row: Summary + Expand Toggle -->
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <div class="flex flex-wrap items-center gap-2">
        <h2 class="text-base sm:text-lg font-bold tracking-tight">
          {expanded ? `Kalender ${formatMonthLabel(viewMonth)}` : 'Ringkasan Minggu Ini'}
        </h2>
        <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold num bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
          +{formatRupiah(expanded ? monthSummary.inc : weekSummary.inc, dm.hideAmounts)}
        </span>
        <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold num bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]">
          -{formatRupiah(expanded ? monthSummary.exp : weekSummary.exp, dm.hideAmounts)}
        </span>
      </div>
      <p class="text-xs text-[var(--text-muted)] mt-0.5">
        {expanded
          ? 'Pilih tanggal untuk melihat detail pemasukan dan pengeluaran harian.'
          : `${formatShortDate(weekDays[0]?.iso)} s.d. ${formatShortDate(weekDays[6]?.iso)}`}
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-1.5">
      {#if !expanded}
        <button
          type="button"
          onclick={() => shiftWeek(-1)}
          aria-label="Minggu sebelumnya"
          class="w-10 h-10 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] flex items-center justify-center hover:bg-[var(--bg-subtle)]"
        >
          <Icon name="chevronLeft" size={16} />
        </button>
        <button
          type="button"
          onclick={() => shiftWeek(1)}
          aria-label="Minggu berikutnya"
          class="w-10 h-10 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] flex items-center justify-center hover:bg-[var(--bg-subtle)]"
        >
          <Icon name="chevronRight" size={16} />
        </button>
      {/if}

      <button
        type="button"
        aria-expanded={expanded}
        onclick={() => (expanded = !expanded)}
        class="btn-secondary !min-h-[40px] !px-3.5 text-xs"
      >
        <Icon name="calendar" size={15} />
        <span>{expanded ? 'Ringkas Mingguan' : 'Lihat 1 Bulan Penuh'}</span>
      </button>
    </div>
  </div>

  {#if !expanded}
    <!-- Weekly 7-Day Strip (Default) -->
    <div class="grid grid-cols-7 gap-1 sm:gap-2">
      {#each weekDays as cell (cell.iso)}
        {@const isSel = cell.iso === selectedDate}
        <button
          type="button"
          onclick={() => { selectedDate = cell.iso; }}
          aria-pressed={isSel}
          class="p-1.5 sm:p-2.5 min-h-[68px] rounded-2xl border flex flex-col items-center justify-between text-center transition-all
            {isSel
              ? 'bg-[var(--zest)] text-[var(--on-zest)] border-[var(--on-zest)] font-bold'
              : cell.isToday
                ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)] border-[var(--primary)]'
                : 'bg-[var(--bg-low)] text-[var(--text-primary)] border-transparent hover:border-[var(--border-subtle)]'}"
        >
          <span class="text-[10px] font-semibold uppercase opacity-80">{cell.dayLabel}</span>
          <span class="text-sm sm:text-base font-bold num">{cell.dayNum}</span>
          <span class="text-[9px] sm:text-[10px] num leading-tight truncate max-w-full">
            {#if cell.income > 0}
              <span class="{isSel ? 'text-[var(--on-zest)]' : 'text-[var(--primary)]'} font-semibold block">+{compactAmount(cell.income)}</span>
            {/if}
            {#if cell.expense > 0}
              <span class="{isSel ? 'text-[var(--on-zest)]' : 'text-[var(--secondary)]'} font-semibold block">-{compactAmount(cell.expense)}</span>
            {/if}
            {#if cell.income === 0 && cell.expense === 0}
              <span class="opacity-40">-</span>
            {/if}
          </span>
        </button>
      {/each}
    </div>
  {:else}
    <!-- Expanded Full Month View with Month Navigation -->
    <div transition:slide={{ duration: 220 }} class="space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2 p-2.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
        <button
          type="button"
          onclick={() => shiftMonth(-1)}
          class="btn-secondary !min-h-[38px] !px-3 text-xs"
        >
          <Icon name="chevronLeft" size={15} />
          <span>Bulan Lalu</span>
        </button>

        <div class="flex items-center gap-2">
          <span class="text-sm font-bold">{formatMonthLabel(viewMonth)}</span>
          <button
            type="button"
            onclick={jumpToday}
            class="px-2.5 min-h-[30px] rounded-full text-[11px] font-bold bg-[var(--zest)] text-[var(--on-zest)]"
          >
            Hari Ini
          </button>
        </div>

        <button
          type="button"
          onclick={() => shiftMonth(1)}
          class="btn-secondary !min-h-[38px] !px-3 text-xs"
        >
          <span>Bulan Depan</span>
          <Icon name="chevronRight" size={15} />
        </button>
      </div>

      <!-- Day-of-week header -->
      <div class="grid grid-cols-7 gap-1 text-center text-[11px] font-bold uppercase text-[var(--text-muted)]">
        {#each DAY_NAMES as dn}
          <div class="py-1">{dn}</div>
        {/each}
      </div>

      <!-- Full Month Cells -->
      <div class="grid grid-cols-7 gap-1 sm:gap-1.5">
        {#each monthGrid as cell (cell.iso)}
          {@const isSel = cell.iso === selectedDate}
          <button
            type="button"
            onclick={() => selectDate(cell.iso)}
            aria-pressed={isSel}
            class="p-1 sm:p-1.5 min-h-[54px] sm:min-h-[62px] rounded-xl border flex flex-col items-center justify-between text-center transition-colors
              {!cell.inViewMonth ? 'opacity-40' : ''}
              {isSel
                ? 'bg-[var(--zest)] text-[var(--on-zest)] border-[var(--on-zest)] font-bold'
                : cell.isToday
                  ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)] border-[var(--primary)]'
                  : 'bg-[var(--bg-low)] text-[var(--text-primary)] border-transparent hover:border-[var(--border-subtle)]'}"
          >
            <span class="text-xs sm:text-sm font-bold num">{cell.dayNum}</span>
            <span class="text-[9px] num leading-tight truncate max-w-full">
              {#if cell.income > 0}
                <span class="{isSel ? 'text-[var(--on-zest)]' : 'text-[var(--primary)]'} font-semibold block">+{compactAmount(cell.income)}</span>
              {/if}
              {#if cell.expense > 0}
                <span class="{isSel ? 'text-[var(--on-zest)]' : 'text-[var(--secondary)]'} font-semibold block">-{compactAmount(cell.expense)}</span>
              {/if}
            </span>
          </button>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Selected Date Detail Drawer -->
  <div class="p-3.5 sm:p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <span class="text-xs font-bold uppercase tracking-wider text-[var(--text-muted)]">
          Catatan {formatShortDate(selectedDate)}
        </span>
        <div class="flex flex-wrap items-center gap-3 text-xs num mt-0.5">
          <span class="font-bold text-[var(--primary)]">Masuk: +{formatRupiah(activeDayDetail.income, dm.hideAmounts)}</span>
          <span class="font-bold text-[var(--secondary)]">Keluar: -{formatRupiah(activeDayDetail.expense, dm.hideAmounts)}</span>
        </div>
      </div>

      <button
        type="button"
        onclick={() => openTxModal(null, 'expense', selectedDate)}
        class="btn-secondary !min-h-[36px] !px-3 text-xs"
      >
        <Icon name="plus" size={14} />
        <span>Catat di Tanggal Ini</span>
      </button>
    </div>

    {#if activeDayDetail.items.length === 0}
      <p class="text-xs text-[var(--text-muted)]">Belum ada pemasukan atau pengeluaran pada tanggal ini.</p>
    {:else}
      <div class="divide-y divide-[var(--border-subtle)]">
        {#each activeDayDetail.items.slice(0, 5) as item (item.id)}
          <div class="py-1.5 flex items-center justify-between gap-2 text-xs">
            <span class="font-semibold truncate">{item.note || item.category_name}</span>
            <span class="num font-bold shrink-0 {item.type === 'income' ? 'text-[var(--primary)]' : item.type === 'transfer' ? 'text-[var(--accent)]' : 'text-[var(--secondary)]'}">
              {item.type === 'income' ? '+' : item.type === 'transfer' ? '' : '-'}{formatRupiah(item.amount, dm.hideAmounts)}
            </span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</section>
