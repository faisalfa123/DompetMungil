<script>
  import { dm, formatRupiah, formatMonthLabel, navigate } from '../lib/store.svelte.js';
  import Icon from './Icon.svelte';

  const MONTH_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

  let scope = $state('month'); // 'month' (weekly M1..M5 in dm.month) | '6m' (6 months)
  let selectedIdx = $state(0);

  function prevMonthOf(ym) {
    const [y, m] = String(ym || '').split('-').map(Number);
    if (!y || !m) return '';
    const d = new Date(y, m - 2, 1);
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`;
  }

  function compactRp(val) {
    if (dm.hideAmounts) return '•••';
    const v = Math.round(Math.abs(Number(val) || 0));
    if (v === 0) return '0';
    if (v >= 1000000) return `${(v / 1000000).toFixed(1).replace(/\.0$/, '')}jt`;
    if (v >= 1000) return `${Math.round(v / 1000)}rb`;
    return String(v);
  }

  const prevYm = $derived(prevMonthOf(dm.month));

  const monthDelta = $derived.by(() => {
    let curInc = 0, curExp = 0, prevInc = 0, prevExp = 0;
    for (const tx of dm.transactions) {
      const ym = String(tx.date || '').slice(0, 7);
      const amt = Number(tx.amount) || 0;
      if (ym === dm.month) {
        if (tx.type === 'income') curInc += amt;
        else if (tx.type === 'expense') curExp += amt;
      } else if (ym === prevYm) {
        if (tx.type === 'income') prevInc += amt;
        else if (tx.type === 'expense') prevExp += amt;
      }
    }
    const calcPct = (cur, prev) => {
      if (prev <= 0) return cur > 0 ? { hasPct: false, label: 'Aktif bulan ini', dir: 'up' } : { hasPct: false, label: 'Belum ada data', dir: 'flat' };
      const pct = Math.round(((cur - prev) / prev) * 100);
      if (pct > 0) return { hasPct: true, label: `Naik ${pct}% vs bln lalu`, dir: 'up' };
      if (pct < 0) return { hasPct: true, label: `Turun ${Math.abs(pct)}% vs bln lalu`, dir: 'down' };
      return { hasPct: true, label: 'Stabil 0% vs bln lalu', dir: 'flat' };
    };
    return {
      curInc,
      curExp,
      inc: calcPct(curInc, prevInc),
      exp: calcPct(curExp, prevExp),
    };
  });

  const series = $derived.by(() => {
    if (scope === 'month') {
      const buckets = [
        { label: 'M1', range: 'Tgl 1-7', income: 0, expense: 0 },
        { label: 'M2', range: 'Tgl 8-14', income: 0, expense: 0 },
        { label: 'M3', range: 'Tgl 15-21', income: 0, expense: 0 },
        { label: 'M4', range: 'Tgl 22-28', income: 0, expense: 0 },
        { label: 'M5', range: 'Tgl 29-31', income: 0, expense: 0 },
      ];
      for (const tx of dm.transactions) {
        if (!String(tx.date || '').startsWith(dm.month)) continue;
        const day = parseInt(String(tx.date).slice(8, 10), 10) || 1;
        const bIdx = Math.min(4, Math.floor((day - 1) / 7));
        const amt = Number(tx.amount) || 0;
        if (tx.type === 'income') buckets[bIdx].income += amt;
        else if (tx.type === 'expense') buckets[bIdx].expense += amt;
      }
      return buckets.map((b) => ({ ...b, net: b.income - b.expense }));
    }

    // 6-month comparison
    const out = [];
    const base = new Date();
    base.setDate(1);
    for (let i = 5; i >= 0; i--) {
      const dt = new Date(base.getFullYear(), base.getMonth() - i, 1);
      const ym = `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}`;
      let inc = 0;
      let exp = 0;
      for (const tx of dm.transactions) {
        if (!String(tx.date || '').startsWith(ym)) continue;
        if (tx.type === 'income') inc += Number(tx.amount) || 0;
        else if (tx.type === 'expense') exp += Number(tx.amount) || 0;
      }
      out.push({
        label: MONTH_SHORT[dt.getMonth()],
        range: formatMonthLabel(ym),
        income: inc,
        expense: exp,
        net: inc - exp,
      });
    }
    return out;
  });

  $effect(() => {
    void scope;
    selectedIdx = Math.max(0, series.length - 1);
  });

  const hasAnyData = $derived(series.some((p) => p.income > 0 || p.expense > 0));
  const activePoint = $derived(series[selectedIdx] || series[series.length - 1]);

  function smoothPath(points) {
    if (points.length === 0) return '';
    let d = `M ${points[0].x} ${points[0].y}`;
    for (let i = 1; i < points.length; i++) {
      const prev = points[i - 1];
      const curr = points[i];
      const cx = (prev.x + curr.x) / 2;
      d += ` C ${cx} ${prev.y}, ${cx} ${curr.y}, ${curr.x} ${curr.y}`;
    }
    return d;
  }

  const chartGeom = $derived.by(() => {
    const w = 560;
    const h = 172;
    const padX = 34;
    const padTop = 18;
    const padBottom = 18;
    const maxVal = Math.max(100000, ...series.flatMap((s) => [s.income, s.expense]));
    const plotH = h - padTop - padBottom;

    const pts = series.map((p, idx) => {
      const x = padX + (idx * (w - padX * 2)) / Math.max(1, series.length - 1);
      const yInc = padTop + (1 - p.income / maxVal) * plotH;
      const yExp = padTop + (1 - p.expense / maxVal) * plotH;
      return { ...p, x, yInc, yExp };
    });

    const incLine = smoothPath(pts.map((p) => ({ x: p.x, y: p.yInc })));
    const expLine = smoothPath(pts.map((p) => ({ x: p.x, y: p.yExp })));
    const baseLineY = h - padBottom;
    const incArea = pts.length > 0 ? `${incLine} L ${pts[pts.length - 1].x} ${baseLineY} L ${pts[0].x} ${baseLineY} Z` : '';

    return { w, h, pts, baseLineY, incLine, expLine, incArea };
  });
</script>

<section class="card-surface p-5 sm:p-6 flex flex-col justify-between gap-4" aria-label="Grafik naik turun pemasukan dan pengeluaran">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div>
      <h2 class="text-base sm:text-lg font-bold tracking-tight">Grafik Pemasukan &amp; Pengeluaran</h2>
      <p class="text-xs sm:text-sm text-[var(--text-muted)]">
        {scope === 'month' ? `Pergerakan mingguan di ${formatMonthLabel(dm.month)}` : 'Perbandingan 6 bulan terakhir'}
      </p>
    </div>

    <div class="inline-flex p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)]" role="tablist" aria-label="Rentang grafik">
      <button
        type="button"
        role="tab"
        aria-selected={scope === 'month'}
        onclick={() => (scope = 'month')}
        class="px-3 min-h-[34px] rounded-lg text-xs font-bold transition-colors
          {scope === 'month' ? 'bg-[var(--zest)] text-[var(--on-zest)]' : 'text-[var(--text-secondary)]'}"
      >
        Bulan Ini
      </button>
      <button
        type="button"
        role="tab"
        aria-selected={scope === '6m'}
        onclick={() => (scope = '6m')}
        class="px-3 min-h-[34px] rounded-lg text-xs font-bold transition-colors
          {scope === '6m' ? 'bg-[var(--zest)] text-[var(--on-zest)]' : 'text-[var(--text-secondary)]'}"
      >
        6 Bulan
      </button>
    </div>
  </div>

  <!-- Real Naik / Turun Month Badges -->
  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
    <div class="px-3.5 py-2.5 rounded-2xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <span class="w-2.5 h-2.5 rounded-full bg-[var(--primary)] shrink-0"></span>
        <span class="text-xs font-bold">Pemasukan</span>
      </div>
      <span class="inline-flex items-center gap-1 text-xs font-semibold">
        <Icon name={monthDelta.inc.dir === 'down' ? 'trendDown' : 'trendUp'} size={14} />
        <span>{monthDelta.inc.label}</span>
      </span>
    </div>

    <div class="px-3.5 py-2.5 rounded-2xl bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)] flex items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <span class="w-2.5 h-2.5 rounded-full bg-[var(--secondary)] shrink-0"></span>
        <span class="text-xs font-bold">Pengeluaran</span>
      </div>
      <span class="inline-flex items-center gap-1 text-xs font-semibold">
        <Icon name={monthDelta.exp.dir === 'down' ? 'trendDown' : 'trendUp'} size={14} />
        <span>{monthDelta.exp.label}</span>
      </span>
    </div>
  </div>

  {#if !hasAnyData}
    <div class="rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] p-6 text-center">
      <p class="text-sm font-semibold text-[var(--text-primary)] mb-1">Belum ada data pemasukan atau pengeluaran di periode ini</p>
      <p class="text-xs text-[var(--text-muted)] mb-4">Catat transaksi lewat baris cepat di atas atau impor mutasi bank untuk melihat tren naik-turunnya.</p>
      <button type="button" onclick={() => navigate('import')} class="btn-secondary !min-h-[40px] text-xs">
        Impor Mutasi Bank
      </button>
    </div>
  {:else}
    <div class="w-full overflow-hidden">
      <svg
        viewBox="0 0 {chartGeom.w} {chartGeom.h}"
        class="w-full h-44 overflow-visible"
        role="img"
        aria-label="Grafik garis naik turun pemasukan dan pengeluaran"
      >
        <defs>
          <linearGradient id="dmZestIncGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="var(--primary)" stop-opacity="0.18" />
            <stop offset="100%" stop-color="var(--primary)" stop-opacity="0.01" />
          </linearGradient>
        </defs>

        <!-- Baseline -->
        <line
          x1="20"
          x2={chartGeom.w - 20}
          y1={chartGeom.baseLineY}
          y2={chartGeom.baseLineY}
          stroke="var(--border-subtle)"
          stroke-width="1.2"
        />

        <!-- Selected Vertical Guide -->
        {#if chartGeom.pts[selectedIdx]}
          <line
            x1={chartGeom.pts[selectedIdx].x}
            x2={chartGeom.pts[selectedIdx].x}
            y1="10"
            y2={chartGeom.baseLineY}
            stroke="var(--border-strong)"
            stroke-width="1.2"
            stroke-dasharray="3 3"
          />
        {/if}

        <!-- Subtle Paired Bars behind curves for instant comparison -->
        {#each chartGeom.pts as pt}
          <rect
            x={pt.x - 10}
            y={pt.yInc}
            width="8"
            height={Math.max(2, chartGeom.baseLineY - pt.yInc)}
            rx="4"
            fill="var(--primary)"
            opacity="0.22"
          />
          <rect
            x={pt.x + 2}
            y={pt.yExp}
            width="8"
            height={Math.max(2, chartGeom.baseLineY - pt.yExp)}
            rx="4"
            fill="var(--secondary)"
            opacity="0.22"
          />
        {/each}

        <!-- Area + Dual Curves -->
        <path d={chartGeom.incArea} fill="url(#dmZestIncGrad)" />
        <path d={chartGeom.incLine} fill="none" stroke="var(--primary)" stroke-width="2.8" stroke-linecap="round" />
        <path d={chartGeom.expLine} fill="none" stroke="var(--secondary)" stroke-width="2.8" stroke-linecap="round" />

        <!-- Interactive Points -->
        {#each chartGeom.pts as pt, i}
          {@const active = i === selectedIdx}
          <circle
            cx={pt.x}
            cy={pt.yInc}
            r={active ? 6 : 3.8}
            fill="var(--primary)"
            stroke="var(--bg-surface)"
            stroke-width="2"
          />
          <circle
            cx={pt.x}
            cy={pt.yExp}
            r={active ? 6 : 3.8}
            fill="var(--secondary)"
            stroke="var(--bg-surface)"
            stroke-width="2"
          />
        {/each}
      </svg>
    </div>

    <!-- Active Point Detail Readout -->
    {#if activePoint}
      <div class="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs">
        <span class="font-bold text-[var(--text-primary)]">{activePoint.range}</span>
        <div class="flex flex-wrap items-center gap-3 num">
          <span class="text-[var(--primary)] font-semibold">Masuk: +{formatRupiah(activePoint.income, dm.hideAmounts)}</span>
          <span class="text-[var(--secondary)] font-semibold">Keluar: -{formatRupiah(activePoint.expense, dm.hideAmounts)}</span>
        </div>
      </div>
    {/if}

    <!-- Clickable Segment Strip -->
    <div class="grid gap-1.5" style="grid-template-columns: repeat({series.length}, minmax(0, 1fr));">
      {#each series as pt, i}
        {@const active = i === selectedIdx}
        <button
          type="button"
          onclick={() => (selectedIdx = i)}
          aria-pressed={active}
          class="min-h-[44px] rounded-xl px-1 py-1.5 text-center transition-colors border
            {active
              ? 'bg-[var(--zest)] text-[var(--on-zest)] border-[var(--on-zest)] font-bold'
              : 'bg-[var(--bg-low)] text-[var(--text-secondary)] border-transparent hover:border-[var(--border-subtle)] font-medium'}"
        >
          <span class="block text-xs">{pt.label}</span>
          {#if pt.income > 0 || pt.expense > 0}
            <span class="block text-[9px] sm:text-[10px] leading-tight num opacity-90 whitespace-nowrap">+{compactRp(pt.income)}</span>
            <span class="block text-[9px] sm:text-[10px] leading-tight num opacity-80 whitespace-nowrap">-{compactRp(pt.expense)}</span>
          {:else}
            <span class="block text-[10px] num opacity-70">0</span>
          {/if}
        </button>
      {/each}
    </div>
  {/if}
</section>
