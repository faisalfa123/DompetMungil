<script>
  import { onDestroy } from 'svelte';
  import { dm, activeApi, formatRupiah, formatShortDate } from '../lib/store.svelte.js';
  import Icon from '../components/Icon.svelte';
  import MascotCompanion from '../components/MascotCompanion.svelte';

  const now = new Date();
  let startDate = $state(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-01`);
  let endDate = $state(now.toISOString().slice(0, 10));
  let accFilter = $state('');
  let catFilter = $state('');
  let reportTitle = $state(dm.settings.family_title ? `Laporan Keuangan ${dm.settings.family_title}` : 'Laporan Keuangan DompetMungil');
  let inkSaver = $state(false);
  let orientation = $state('portrait'); // 'portrait' | 'landscape'

  $effect(() => {
    if (typeof document === 'undefined') return;
    let styleEl = document.getElementById('dm-print-page-style');
    if (!styleEl) {
      styleEl = document.createElement('style');
      styleEl.id = 'dm-print-page-style';
      document.head.appendChild(styleEl);
    }
    styleEl.textContent = `@media print { @page { size: A4 ${orientation}; margin: 10mm; } }`;
  });

  onDestroy(() => {
    if (typeof document !== 'undefined') {
      const styleEl = document.getElementById('dm-print-page-style');
      if (styleEl) styleEl.remove();
    }
  });

  const reportRows = $derived.by(() => {
    return dm.transactions.filter((tx) => {
      if (startDate && tx.date < startDate) return false;
      if (endDate && tx.date > endDate) return false;
      if (accFilter && tx.account_id !== accFilter) return false;
      if (catFilter && tx.category_id !== catFilter) return false;
      return true;
    });
  });

  const totals = $derived.by(() => {
    let inc = 0;
    let exp = 0;
    for (const tx of reportRows) {
      if (tx.type === 'income') inc += Number(tx.amount) || 0;
      else if (tx.type === 'expense') exp += Number(tx.amount) || 0;
    }
    return { inc, exp, net: inc - exp };
  });

  const categorySummary = $derived.by(() => {
    const map = {};
    let total = 0;
    for (const tx of reportRows) {
      if (tx.type !== 'expense') continue;
      const amt = Number(tx.amount) || 0;
      const name = tx.category_name || 'Lainnya';
      map[name] = (map[name] || 0) + amt;
      total += amt;
    }
    return Object.entries(map)
      .map(([name, amount]) => ({
        name,
        amount,
        pct: total > 0 ? Math.round((amount / total) * 1000) / 10 : 0,
      }))
      .sort((a, b) => b.amount - a.amount)
      .slice(0, 6);
  });

  function categoryLabel(row) {
    if (row.type === 'transfer') return 'Transfer Dompet';
    return row.category_name || 'Lainnya';
  }
</script>

<div class="space-y-6">
  <div class="no-print flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Studio Cetak Laporan A4</h1>
      <p class="text-sm text-[var(--text-muted)]">Saring rentang tanggal, pilih orientasi Potret atau Lanskap, lalu cetak rapi ke PDF atau CSV.</p>
    </div>

    <div class="flex flex-wrap gap-2">
      <button type="button" onclick={() => activeApi().downloadCsv()} class="btn-secondary !min-h-[42px]">
        <Icon name="download" size={16} />
        <span>Ekspor CSV</span>
      </button>
      <button type="button" onclick={() => window.print()} class="btn-primary !min-h-[42px]">
        <Icon name="printer" size={16} />
        <span>Cetak / Simpan PDF</span>
      </button>
    </div>
  </div>

  <MascotCompanion mascotId={dm.mascot} activeTab="print" variant="strip" />

  <!-- Filter Controls -->
  <section data-tour="print-controls" class="no-print card-surface p-5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3" aria-label="Pengaturan cetak">
    <div>
      <label for="pr-title" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Judul Laporan</label>
      <input id="pr-title" type="text" class="input-control w-full" bind:value={reportTitle} />
    </div>
    <div>
      <label for="pr-start" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Dari Tanggal</label>
      <input id="pr-start" type="date" class="input-control w-full" bind:value={startDate} />
    </div>
    <div>
      <label for="pr-end" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Sampai Tanggal</label>
      <input id="pr-end" type="date" class="input-control w-full" bind:value={endDate} />
    </div>
    <div>
      <label for="pr-acc" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Dompet</label>
      <select id="pr-acc" class="input-control w-full" bind:value={accFilter}>
        <option value="">Semua Dompet</option>
        {#each dm.accounts as acc}
          <option value={acc.id}>{acc.name}</option>
        {/each}
      </select>
    </div>
    <div>
      <label for="pr-cat" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Kategori</label>
      <select id="pr-cat" class="input-control w-full" bind:value={catFilter}>
        <option value="">Semua Kategori</option>
        {#each dm.categories as cat}
          <option value={cat.id}>{cat.name}</option>
        {/each}
      </select>
    </div>
    <div class="flex flex-wrap items-end gap-2">
      <div class="inline-flex p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] min-h-[44px]" role="radiogroup" aria-label="Orientasi kertas">
        <button
          type="button"
          role="radio"
          aria-checked={orientation === 'portrait'}
          onclick={() => (orientation = 'portrait')}
          class="px-3 min-h-[34px] rounded-lg text-xs font-semibold transition-colors
            {orientation === 'portrait' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
        >
          Potret
        </button>
        <button
          type="button"
          role="radio"
          aria-checked={orientation === 'landscape'}
          onclick={() => (orientation = 'landscape')}
          class="px-3 min-h-[34px] rounded-lg text-xs font-semibold transition-colors
            {orientation === 'landscape' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
        >
          Lanskap
        </button>
      </div>
      <label class="inline-flex items-center gap-2 min-h-[44px] px-3 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs font-semibold">
        <input type="checkbox" bind:checked={inkSaver} class="w-4 h-4 accent-[var(--primary)]" />
        <span>Hemat Tinta</span>
      </label>
    </div>
  </section>

  <!-- Printable A4 Sheet -->
  <article
    class="print-sheet rounded-2xl border border-[var(--border-subtle)] p-5 sm:p-8 space-y-5
      {inkSaver ? 'print-ink-saver bg-white text-neutral-900' : 'bg-[var(--bg-surface)] text-[var(--text-primary)]'}"
  >
    <header class="flex flex-wrap items-start justify-between gap-4 border-b border-[var(--border-subtle)] pb-4">
      <div class="min-w-0">
        <h2 class="text-xl font-bold break-words">{reportTitle}</h2>
        <p class="text-xs text-[var(--text-muted)]">
          Periode: {formatShortDate(startDate)} s.d. {formatShortDate(endDate)} · A4 {orientation === 'landscape' ? 'Lanskap' : 'Potret'}
        </p>
      </div>
      <div class="text-right text-xs text-[var(--text-muted)] shrink-0">
        <p>Dicetak pada {formatShortDate(new Date().toISOString().slice(0, 10))}</p>
        <p>{reportRows.length} transaksi</p>
      </div>
    </header>

    <div class="print-kpi-grid grid grid-cols-1 sm:grid-cols-3 gap-3">
      <div class="p-3.5 rounded-xl border border-[var(--border-subtle)] min-w-0">
        <span class="block text-xs text-[var(--text-muted)]">Total Pemasukan</span>
        <span class="block text-base sm:text-lg font-bold num text-[var(--primary)] break-words">+{formatRupiah(totals.inc, dm.hideAmounts)}</span>
      </div>
      <div class="p-3.5 rounded-xl border border-[var(--border-subtle)] min-w-0">
        <span class="block text-xs text-[var(--text-muted)]">Total Pengeluaran</span>
        <span class="block text-base sm:text-lg font-bold num text-[var(--secondary)] break-words">-{formatRupiah(totals.exp, dm.hideAmounts)}</span>
      </div>
      <div class="p-3.5 rounded-xl border border-[var(--border-subtle)] min-w-0">
        <span class="block text-xs text-[var(--text-muted)]">Surplus / Defisit Bersih</span>
        <span class="block text-base sm:text-lg font-bold num break-words">{formatRupiah(totals.net, dm.hideAmounts)}</span>
      </div>
    </div>

    {#if categorySummary.length > 0}
      <div class="print-chart-block rounded-xl border border-[var(--border-subtle)] p-3.5 space-y-2">
        <h3 class="text-xs font-bold uppercase tracking-wide text-[var(--text-secondary)]">Ringkasan Pos Pengeluaran Terbesar</h3>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-1.5">
          {#each categorySummary as cat}
            <div class="space-y-0.5 min-w-0">
              <div class="flex items-center justify-between gap-2 text-xs">
                <span class="font-semibold truncate">{cat.name}</span>
                <span class="num shrink-0">{formatRupiah(cat.amount, dm.hideAmounts)} ({cat.pct}%)</span>
              </div>
              <div class="h-1.5 rounded-full bg-[var(--bg-low)] overflow-hidden">
                <div class="h-full rounded-full bg-[var(--secondary)]" style="width: {Math.min(100, cat.pct)}%;"></div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}

    {#if reportRows.length === 0}
      <p class="py-10 text-center text-sm text-[var(--text-muted)]">
        Belum ada transaksi pada rentang tanggal atau saringan yang dipilih.
      </p>
    {:else}
      <div class="print-table-wrap overflow-x-auto">
        <table class="print-table w-full text-left border-collapse text-xs sm:text-sm table-fixed">
          <thead>
            <tr class="border-b-2 border-[var(--border-strong)] text-[11px] uppercase text-[var(--text-muted)]">
              <th class="col-date py-2 pr-2 w-[15%]">Tanggal</th>
              <th class="col-note py-2 pr-2 w-[34%]">Keterangan</th>
              <th class="col-cat py-2 pr-2 w-[17%]">Kategori</th>
              <th class="col-acc py-2 pr-2 w-[15%]">Dompet</th>
              <th class="col-amt py-2 text-right w-[19%]">Nominal</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)]">
            {#each reportRows as row (row.id)}
              <tr>
                <td class="col-date py-2 pr-2 align-top">{formatShortDate(row.date)}</td>
                <td class="col-note py-2 pr-2 align-top font-medium break-words [overflow-wrap:anywhere]">{row.note || categoryLabel(row)}</td>
                <td class="col-cat py-2 pr-2 align-top break-words">{categoryLabel(row)}</td>
                <td class="col-acc py-2 pr-2 align-top break-words">{row.account_name}</td>
                <td class="col-amt py-2 align-top text-right num font-semibold whitespace-nowrap">
                  {row.type === 'income' ? '+' : row.type === 'transfer' ? '' : '-'}{formatRupiah(row.amount, dm.hideAmounts)}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </article>
</div>
