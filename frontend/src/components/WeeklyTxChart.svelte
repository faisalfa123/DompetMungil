<script module>
  let weeklyChartUidCounter = 0;
</script>

<script>
  import { slide } from 'svelte/transition';
  import { dm, formatRupiah, formatShortDate, formatMonthLabel } from '../lib/store.svelte.js';

  const uid = `dm_wk_${++weeklyChartUidCounter}`;

  let {
    month = '',
    transactions = [],
    selectedWeek = 0, // 0 = all weeks, 1..5 = M1..M5
    selectedDate = '', // '' or YYYY-MM-DD for single-day filter
    onSelectWeek = () => {},
    onSelectDate = () => {},
  } = $props();

  let hoverDay = $state(null); // { date, day, weekLabel, income, expense, count }

  function compactRp(val) {
    if (dm.hideAmounts) return '•••';
    const v = Math.round(Math.abs(Number(val) || 0));
    if (v === 0) return '0';
    if (v >= 1000000) return `${(v / 1000000).toFixed(1).replace(/\.0$/, '')}jt`;
    if (v >= 1000) return `${Math.round(v / 1000)}rb`;
    return String(v);
  }

  function daysInMonth(ym) {
    if (!ym || !/^\d{4}-\d{2}$/.test(ym)) return 31;
    const [y, m] = ym.split('-').map(Number);
    return new Date(y, m, 0).getDate();
  }

  function smoothPath(points) {
    if (points.length === 0) return '';
    if (points.length === 1) return `M ${points[0].x} ${points[0].y}`;
    let d = `M ${points[0].x.toFixed(1)} ${points[0].y.toFixed(1)}`;
    for (let i = 1; i < points.length; i++) {
      const prev = points[i - 1];
      const curr = points[i];
      const cx = (prev.x + curr.x) / 2;
      d += ` C ${cx.toFixed(1)} ${prev.y.toFixed(1)}, ${cx.toFixed(1)} ${curr.y.toFixed(1)}, ${curr.x.toFixed(1)} ${curr.y.toFixed(1)}`;
    }
    return d;
  }

  const weeks = $derived.by(() => {
    const lastDay = daysInMonth(month);
    const defs = [
      { week: 1, label: 'Minggu 1', short: 'M1', start: 1, end: 7 },
      { week: 2, label: 'Minggu 2', short: 'M2', start: 8, end: 14 },
      { week: 3, label: 'Minggu 3', short: 'M3', start: 15, end: 21 },
      { week: 4, label: 'Minggu 4', short: 'M4', start: 22, end: 28 },
      { week: 5, label: 'Minggu 5', short: 'M5', start: 29, end: Math.max(29, lastDay) },
    ];

    const buckets = defs.map((def) => {
      const days = [];
      for (let d = def.start; d <= def.end; d++) {
        const dayStr = String(d).padStart(2, '0');
        const dateKey = month ? `${month}-${dayStr}` : '';
        days.push({
          day: d,
          date: dateKey,
          week: def.week,
          weekLabel: def.label,
          income: 0,
          expense: 0,
          count: 0,
        });
      }
      return {
        ...def,
        range: def.start === def.end ? `Tgl ${def.start}` : `Tgl ${def.start}-${def.end}`,
        income: 0,
        expense: 0,
        count: 0,
        days,
      };
    });

    for (const tx of transactions) {
      const txDate = String(tx.date || '');
      if (month && !txDate.startsWith(month)) continue;
      const dayNum = parseInt(txDate.slice(8, 10), 10) || 1;
      const wIdx = Math.min(4, Math.floor((dayNum - 1) / 7));
      const wk = buckets[wIdx];
      const amt = Number(tx.amount) || 0;
      wk.count += 1;
      if (tx.type === 'income') wk.income += amt;
      else if (tx.type === 'expense') wk.expense += amt;

      const dObj = wk.days.find((x) => x.day === dayNum);
      if (dObj) {
        dObj.count += 1;
        if (tx.type === 'income') dObj.income += amt;
        else if (tx.type === 'expense') dObj.expense += amt;
      }
    }

    // Build per-week normalized SVG geometry so smaller weeks stay crisp & readable
    const svgW = 160;
    const svgH = 74;
    const padX = 10;
    const padTop = 10;
    const padBottom = 10;
    const baseLineY = svgH - padBottom;
    const plotH = baseLineY - padTop;

    return buckets.map((wk) => {
      const maxVal = Math.max(1, ...wk.days.flatMap((d) => [d.income, d.expense]));
      const hasAny = wk.income > 0 || wk.expense > 0;
      const pts = wk.days.map((d, i) => {
        const x =
          wk.days.length === 1
            ? svgW / 2
            : padX + (i * (svgW - padX * 2)) / (wk.days.length - 1);
        const yInc = hasAny ? baseLineY - (d.income / maxVal) * plotH : baseLineY;
        const yExp = hasAny ? baseLineY - (d.expense / maxVal) * plotH : baseLineY;
        return { ...d, x, yInc, yExp };
      });
      const incLine = smoothPath(pts.map((p) => ({ x: p.x, y: p.yInc })));
      const expLine = smoothPath(pts.map((p) => ({ x: p.x, y: p.yExp })));
      const incArea =
        pts.length > 0
          ? `${incLine} L ${pts[pts.length - 1].x.toFixed(1)} ${baseLineY} L ${pts[0].x.toFixed(1)} ${baseLineY} Z`
          : '';
      const expArea =
        pts.length > 0
          ? `${expLine} L ${pts[pts.length - 1].x.toFixed(1)} ${baseLineY} L ${pts[0].x.toFixed(1)} ${baseLineY} Z`
          : '';

      return {
        ...wk,
        maxVal,
        hasAny,
        svgW,
        svgH,
        baseLineY,
        pts,
        incLine,
        expLine,
        incArea,
        expArea,
      };
    });
  });

  const hasData = $derived(weeks.some((w) => w.count > 0));
  const headingLabel = $derived(
    month ? `Grafik Harian per Minggu (${formatMonthLabel(month)})` : 'Grafik Harian per Minggu (Semua Bulan)'
  );

  const activeDayDetail = $derived.by(() => {
    if (hoverDay) return hoverDay;
    if (selectedDate) {
      for (const wk of weeks) {
        const found = wk.days.find((d) => d.date === selectedDate);
        if (found) return found;
      }
    }
    return null;
  });

  function formatDayTitle(dayInfo) {
    if (dayInfo.date) return formatShortDate(dayInfo.date);
    return `Tanggal ${dayInfo.day} (${dayInfo.weekLabel})`;
  }

  function handleDayPick(dayInfo) {
    hoverDay = dayInfo;
    if (!dayInfo.date) {
      onSelectWeek(dayInfo.week);
      return;
    }
    if (selectedDate === dayInfo.date) {
      onSelectDate('');
    } else {
      onSelectDate(dayInfo.date);
    }
  }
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
        Klik nama minggu untuk filter 1 minggu, atau klik titik tanggal untuk filter 1 hari penuh.
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-3 text-xs font-semibold">
      <span class="inline-flex items-center gap-1.5 text-[var(--primary)]">
        <span class="w-2.5 h-2.5 rounded-full bg-[var(--primary)]" aria-hidden="true"></span>
        <span>Masuk</span>
      </span>
      <span class="inline-flex items-center gap-1.5 text-[var(--secondary)]">
        <span class="w-2.5 h-2.5 rounded-full bg-[var(--secondary)]" aria-hidden="true"></span>
        <span>Keluar</span>
      </span>
      {#if selectedWeek > 0 || selectedDate}
        <button
          type="button"
          onclick={() => { onSelectWeek(0); onSelectDate(''); }}
          class="px-2.5 min-h-[32px] rounded-full bg-[var(--zest)] text-[var(--on-zest)] text-xs font-bold"
        >
          Tampilkan Semua
        </button>
      {/if}
    </div>
  </div>

  {#if !hasData}
    <p class="text-xs text-[var(--text-muted)] py-4 text-center rounded-xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)]">
      Belum ada transaksi pada periode ini untuk digambarkan per hari.
    </p>
  {:else}
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-2.5">
      {#each weeks as wk (wk.week)}
        {@const weekActive = selectedWeek === wk.week && !selectedDate}
        {@const hasSelectedDay = Boolean(selectedDate && wk.days.some((d) => d.date === selectedDate))}
        {@const cardActive = weekActive || hasSelectedDay}
        <div
          role="group"
          aria-label={`${wk.label} (${wk.range})`}
          class="min-w-0 rounded-2xl p-3 border transition-all flex flex-col gap-2
            {cardActive
              ? 'bg-[var(--zest)]/12 border-[var(--zest)] ring-2 ring-[var(--zest)]'
              : 'bg-[var(--bg-low)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'}"
        >
          <!-- Clickable Week Header Button -->
          <button
            type="button"
            onclick={() => { onSelectDate(''); onSelectWeek(weekActive ? 0 : wk.week); }}
            aria-pressed={weekActive}
            class="w-full text-left flex items-start justify-between gap-1 rounded-lg px-0.5 py-0.5 transition-opacity hover:opacity-90"
          >
            <div class="min-w-0">
              <span class="block text-xs font-bold text-[var(--text-primary)] truncate">{wk.label}</span>
              <span class="block text-[10px] font-medium text-[var(--text-muted)]">{wk.range}</span>
            </div>
            {#if weekActive}
              <span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-[var(--zest)] text-[var(--on-zest)] shrink-0">
                Aktif
              </span>
            {:else if hasSelectedDay}
              <span class="px-1.5 py-0.5 rounded-md text-[10px] font-bold bg-[var(--primary)] text-[var(--on-primary)] shrink-0">
                1 Hari
              </span>
            {:else}
              <span class="text-[10px] font-semibold num text-[var(--text-muted)] shrink-0">{wk.count} tx</span>
            {/if}
          </button>

          <!-- Daily Dual Line Chart SVG (per-week normalized scale) -->
          <div class="rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] px-1 pt-1.5 pb-1">
            <svg
              viewBox="0 0 {wk.svgW} {wk.svgH}"
              class="w-full h-[74px] overflow-visible"
              role="img"
              aria-label={`Grafik garis harian ${wk.label}`}
            >
              <defs>
                <linearGradient id="{uid}_inc_{wk.week}" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="var(--primary)" stop-opacity="0.22" />
                  <stop offset="100%" stop-color="var(--primary)" stop-opacity="0.01" />
                </linearGradient>
                <linearGradient id="{uid}_exp_{wk.week}" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="var(--secondary)" stop-opacity="0.20" />
                  <stop offset="100%" stop-color="var(--secondary)" stop-opacity="0.01" />
                </linearGradient>
              </defs>

              <!-- Baseline -->
              <line
                x1="6"
                x2={wk.svgW - 6}
                y1={wk.baseLineY}
                y2={wk.baseLineY}
                stroke="var(--border-subtle)"
                stroke-width="1"
              />

              <!-- Active/Hover vertical guide -->
              {#each wk.pts as pt (pt.day)}
                {#if (selectedDate && pt.date === selectedDate) || (hoverDay && hoverDay.week === wk.week && hoverDay.day === pt.day)}
                  <line
                    x1={pt.x}
                    x2={pt.x}
                    y1="4"
                    y2={wk.baseLineY}
                    stroke="var(--border-strong)"
                    stroke-width="1"
                    stroke-dasharray="2 2"
                  />
                {/if}
              {/each}

              <!-- Area fills & smooth curves -->
              {#if wk.hasAny}
                <path d={wk.incArea} fill="url(#{uid}_inc_{wk.week})" />
                <path d={wk.expArea} fill="url(#{uid}_exp_{wk.week})" />
                <path d={wk.incLine} fill="none" stroke="var(--primary)" stroke-width="2" stroke-linecap="round" />
                <path d={wk.expLine} fill="none" stroke="var(--secondary)" stroke-width="2" stroke-linecap="round" />
              {/if}

              <!-- Day dots + generous clickable hitboxes -->
              {#each wk.pts as pt (pt.day)}
                {@const isActiveDay = Boolean(
                  (selectedDate && pt.date === selectedDate) ||
                  (hoverDay && hoverDay.week === wk.week && hoverDay.day === pt.day)
                )}
                {@const hasTx = pt.count > 0}
                {#if hasTx || isActiveDay}
                  <circle
                    cx={pt.x}
                    cy={pt.yInc}
                    r={isActiveDay ? 3.8 : 2.5}
                    fill="var(--primary)"
                    stroke="var(--bg-surface)"
                    stroke-width="1.2"
                  />
                  <circle
                    cx={pt.x}
                    cy={pt.yExp}
                    r={isActiveDay ? 3.8 : 2.5}
                    fill="var(--secondary)"
                    stroke="var(--bg-surface)"
                    stroke-width="1.2"
                  />
                {/if}
                <rect
                  x={pt.x - (wk.days.length === 1 ? 30 : Math.min(13, (wk.svgW - 16) / (wk.days.length * 2)))}
                  y="0"
                  width={wk.days.length === 1 ? 60 : Math.min(26, (wk.svgW - 16) / wk.days.length)}
                  height={wk.svgH}
                  fill="transparent"
                  class="cursor-pointer focus:outline-none"
                  role="button"
                  tabindex="0"
                  aria-label={`${formatDayTitle(pt)}: Masuk ${formatRupiah(pt.income, dm.hideAmounts)}, Keluar ${formatRupiah(pt.expense, dm.hideAmounts)}`}
                  onmouseenter={() => (hoverDay = pt)}
                  onmouseleave={() => { if (hoverDay?.day === pt.day && hoverDay?.week === pt.week) hoverDay = null; }}
                  onfocus={() => (hoverDay = pt)}
                  onblur={() => { if (hoverDay?.day === pt.day && hoverDay?.week === pt.week) hoverDay = null; }}
                  onclick={() => handleDayPick(pt)}
                  onkeydown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      handleDayPick(pt);
                    }
                  }}
                />
              {/each}
            </svg>

            <!-- Mini Day Numbers X-Axis -->
            <div class="flex items-center justify-between px-1.5 mt-0.5 text-[9px] num text-[var(--text-muted)]">
              {#each wk.days as d (d.day)}
                {@const isPicked = Boolean(
                  (selectedDate && d.date === selectedDate) ||
                  (hoverDay && hoverDay.week === wk.week && hoverDay.day === d.day)
                )}
                <button
                  type="button"
                  onclick={() => handleDayPick(d)}
                  onmouseenter={() => (hoverDay = d)}
                  onfocus={() => (hoverDay = d)}
                  class="min-w-[14px] rounded px-0.5 leading-tight transition-colors
                    {isPicked
                      ? 'bg-[var(--zest)] text-[var(--on-zest)] font-bold'
                      : d.count > 0
                        ? 'text-[var(--text-primary)] font-semibold hover:bg-[var(--bg-low)]'
                        : 'opacity-65 hover:bg-[var(--bg-low)]'}"
                >
                  {d.day}
                </button>
              {/each}
            </div>
          </div>

          <!-- Week Total Readout -->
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
        </div>
      {/each}
    </div>

    <!-- Live Daily Detail Readout Bar -->
    <div
      class="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs min-h-[42px]"
      aria-live="polite"
    >
      {#if activeDayDetail}
        <div class="flex flex-wrap items-center gap-2 min-w-0">
          <span class="font-bold text-[var(--text-primary)]">{formatDayTitle(activeDayDetail)}</span>
          <span class="text-[var(--text-muted)] num">({activeDayDetail.count} transaksi)</span>
        </div>
        <div class="flex flex-wrap items-center gap-3 num">
          <span class="text-[var(--primary)] font-semibold">
            Masuk: +{formatRupiah(activeDayDetail.income, dm.hideAmounts)}
          </span>
          <span class="text-[var(--secondary)] font-semibold">
            Keluar: -{formatRupiah(activeDayDetail.expense, dm.hideAmounts)}
          </span>
        </div>
      {:else}
        <span class="text-[var(--text-muted)]">
          Arahkan atau ketuk angka tanggal di dalam kotak minggu untuk melihat nominal harian. Skala setiap kotak menyesuaikan puncak minggunya agar pola naik-turun tetap jelas.
        </span>
      {/if}
    </div>
  {/if}
</section>
