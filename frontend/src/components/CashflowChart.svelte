<script>
  import { dm, formatSignedRupiah, navigate } from '../lib/store.svelte.js';

  const MONTH_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

  const series = $derived.by(() => {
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
        ym,
        label: MONTH_SHORT[dt.getMonth()],
        income: inc,
        expense: exp,
        net: inc - exp,
      });
    }
    return out;
  });

  const hasAnyData = $derived(series.some((p) => p.income > 0 || p.expense > 0));

  let selectedIdx = $state(5);

  const selectedPoint = $derived(series[selectedIdx] || series[series.length - 1]);

  // SVG Coordinate projection (560 x 168 viewBox)
  const chartGeom = $derived.by(() => {
    const w = 560;
    const h = 160;
    const padX = 28;
    const padY = 22;
    const vals = series.map((p) => p.net);
    const minVal = Math.min(0, ...vals);
    const maxVal = Math.max(100000, ...vals);
    const span = Math.max(1, maxVal - minVal);

    const pts = series.map((p, idx) => {
      const x = padX + (idx * (w - padX * 2)) / Math.max(1, series.length - 1);
      const y = padY + (1 - (p.net - minVal) / span) * (h - padY * 2);
      return { ...p, x, y };
    });

    const zeroY = padY + (1 - (0 - minVal) / span) * (h - padY * 2);

    // Smooth cubic path
    let linePath = '';
    if (pts.length > 0) {
      linePath = `M ${pts[0].x} ${pts[0].y}`;
      for (let i = 1; i < pts.length; i++) {
        const prev = pts[i - 1];
        const curr = pts[i];
        const cx = (prev.x + curr.x) / 2;
        linePath += ` C ${cx} ${prev.y}, ${cx} ${curr.y}, ${curr.x} ${curr.y}`;
      }
    }
    const areaPath = pts.length > 0
      ? `${linePath} L ${pts[pts.length - 1].x} ${h - 6} L ${pts[0].x} ${h - 6} Z`
      : '';

    return { w, h, pts, zeroY, linePath, areaPath };
  });
</script>

<section class="card-surface p-5 sm:p-6 flex flex-col justify-between gap-4" aria-label="Kurva surplus bersih 6 bulan">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div>
      <h2 class="text-base sm:text-lg font-bold tracking-tight">Surplus Bersih 6 Bulan Terakhir</h2>
      <p class="text-xs sm:text-sm text-[var(--text-muted)]">Pilih bulan untuk melihat rincian arus masuk dan keluar.</p>
    </div>

    {#if hasAnyData && selectedPoint}
      <div
        class="px-3 py-1.5 rounded-full text-xs sm:text-sm font-semibold num shrink-0
          {selectedPoint.net < 0
            ? 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'
            : 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'}"
      >
        {selectedPoint.label}: {formatSignedRupiah(selectedPoint.net, dm.hideAmounts)}
      </div>
    {/if}
  </div>

  {#if !hasAnyData}
    <div class="rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] p-6 text-center">
      <p class="text-sm font-semibold text-[var(--text-primary)] mb-1">Belum ada seri transaksi untuk kurva 6 bulan</p>
      <p class="text-xs text-[var(--text-muted)] mb-4">Catat transaksi atau impor mutasi bank agar tren surplus dan defisit bulanan langsung terbentuk.</p>
      <button type="button" onclick={() => navigate('import')} class="btn-secondary !min-h-[40px] text-xs">
        Impor Mutasi Pertama
      </button>
    </div>
  {:else}
    <div class="w-full overflow-hidden">
      <svg
        viewBox="0 0 {chartGeom.w} {chartGeom.h}"
        class="w-full h-40 overflow-visible"
        role="img"
        aria-label="Grafik tren surplus bersih bulanan"
      >
        <defs>
          <linearGradient id="dmAreaGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="var(--primary)" stop-opacity="0.22" />
            <stop offset="100%" stop-color="var(--primary)" stop-opacity="0.01" />
          </linearGradient>
        </defs>

        <!-- Zero baseline -->
        <line
          x1="18"
          x2={chartGeom.w - 18}
          y1={chartGeom.zeroY}
          y2={chartGeom.zeroY}
          stroke="var(--border-subtle)"
          stroke-dasharray="4 4"
          stroke-width="1.2"
        />

        <!-- Selected vertical guide -->
        {#if chartGeom.pts[selectedIdx]}
          <line
            x1={chartGeom.pts[selectedIdx].x}
            x2={chartGeom.pts[selectedIdx].x}
            y1="10"
            y2={chartGeom.h - 6}
            stroke="var(--border-strong)"
            stroke-width="1.2"
            stroke-dasharray="3 3"
          />
        {/if}

        <!-- Area fill -->
        <path d={chartGeom.areaPath} fill="url(#dmAreaGrad)" />

        <!-- Curve stroke -->
        <path
          d={chartGeom.linePath}
          fill="none"
          stroke="var(--primary)"
          stroke-width="2.8"
          stroke-linecap="round"
        />

        <!-- Interactive nodes -->
        {#each chartGeom.pts as pt, i}
          {@const active = i === selectedIdx}
          {@const isDeficit = pt.net < 0}
          <circle
            cx={pt.x}
            cy={pt.y}
            r={active ? 6.5 : 4}
            fill={isDeficit ? 'var(--secondary)' : 'var(--primary)'}
            stroke="var(--bg-surface)"
            stroke-width="2.5"
          />
        {/each}
      </svg>
    </div>

    <!-- Accessible month selector strip -->
    <div class="grid grid-cols-6 gap-1.5">
      {#each series as pt, i}
        {@const active = i === selectedIdx}
        <button
          type="button"
          onclick={() => (selectedIdx = i)}
          aria-pressed={active}
          class="min-h-[44px] rounded-xl px-1.5 py-1.5 text-center transition-colors border
            {active
              ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)] border-[var(--primary)] font-bold'
              : 'bg-[var(--bg-low)] text-[var(--text-secondary)] border-transparent hover:border-[var(--border-subtle)] font-medium'}"
        >
          <span class="block text-xs">{pt.label}</span>
          <span class="block text-[10px] num truncate {pt.net < 0 ? 'text-[var(--secondary)]' : ''}">
            {dm.hideAmounts ? '•••' : (pt.net === 0 ? '0' : `${pt.net > 0 ? '+' : '-'}${Math.round(Math.abs(pt.net) / 1000)}rb`)}
          </span>
        </button>
      {/each}
    </div>
  {/if}
</section>
