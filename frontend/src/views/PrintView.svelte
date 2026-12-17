<script>
  import { dm, activeApi, formatRupiah, formatShortDate } from '../lib/store.svelte.js';
  import Icon from '../components/Icon.svelte';

  const now = new Date();
  let startDate = $state(`${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-01`);
  let endDate = $state(now.toISOString().slice(0, 10));
  let accFilter = $state('');
  let catFilter = $state('');
  let reportTitle = $state(dm.settings.family_title ? `Laporan Keuangan ${dm.settings.family_title}` : 'Laporan Keuangan DompetMungil');
  let inkSaver = $state(false);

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
</script>

<div class="space-y-6">
  <div class="no-print flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Studio Cetak Laporan A4</h1>
      <p class="text-sm text-[var(--text-muted)]">Saring rentang tanggal, pratinjau laporan rapi, lalu cetak ke PDF atau ekspor CSV.</p>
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

  <!-- Filter Controls -->
  <section class="no-print card-surface p-5 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3" aria-label="Pengaturan cetak">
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
    <div class="flex flex-col justify-end">
      <label class="inline-flex items-center gap-2 min-h-[44px] px-3 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs font-semibold">
        <input type="checkbox" bind:checked={inkSaver} class="w-4 h-4 accent-[var(--primary)]" />
        <span>Mode Hemat Tinta</span>
      </label>
    </div>
  </section>

  <!-- Printable A4 Sheet -->
  <article
    class="print-sheet rounded-2xl border border-[var(--border-subtle)] p-6 sm:p-8 space-y-6
      {inkSaver ? 'bg-white text-neutral-900' : 'bg-[var(--bg-surface)] text-[var(--text-primary)]'}"
  >
    <header class="flex flex-wrap items-start justify-between gap-4 border-b border-[var(--border-subtle)] pb-4">
      <div>
        <h2 class="text-xl font-bold">{reportTitle}</h2>
        <p class="text-xs text-[var(--text-muted)]">Periode: {formatShortDate(startDate)} s.d. {formatShortDate(endDate)}</p>
      </div>
      <div class="text-right text-xs text-[var(--text-muted)]">
        <p>Dicetak pada {formatShortDate(new Date().toISOString().slice(0, 10))}</p>
        <p>{reportRows.length} transaksi</p>
      </div>
    </header>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
      <div class="p-4 rounded-xl border border-[var(--border-subtle)]">
        <span class="block text-xs text-[var(--text-muted)]">Total Pemasukan</span>
        <span class="block text-lg font-bold num text-[var(--primary)]">+{formatRupiah(totals.inc, dm.hideAmounts)}</span>
      </div>
      <div class="p-4 rounded-xl border border-[var(--border-subtle)]">
        <span class="block text-xs text-[var(--text-muted)]">Total Pengeluaran</span>
        <span class="block text-lg font-bold num text-[var(--secondary)]">-{formatRupiah(totals.exp, dm.hideAmounts)}</span>
      </div>
      <div class="p-4 rounded-xl border border-[var(--border-subtle)]">
        <span class="block text-xs text-[var(--text-muted)]">Surplus / Defisit Bersih</span>
        <span class="block text-lg font-bold num">{formatRupiah(totals.net, dm.hideAmounts)}</span>
      </div>
    </div>

    {#if reportRows.length === 0}
      <p class="py-10 text-center text-sm text-[var(--text-muted)]">
        Belum ada transaksi pada rentang tanggal atau saringan yang dipilih.
      </p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-xs sm:text-sm">
          <thead>
            <tr class="border-b-2 border-[var(--border-strong)] text-xs uppercase text-[var(--text-muted)]">
              <th class="py-2 pr-3">Tanggal</th>
              <th class="py-2 pr-3">Keterangan</th>
              <th class="py-2 pr-3">Kategori</th>
              <th class="py-2 pr-3">Dompet</th>
              <th class="py-2 text-right">Nominal</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--border-subtle)]">
            {#each reportRows as row (row.id)}
              <tr>
                <td class="py-2.5 pr-3 whitespace-nowrap">{formatShortDate(row.date)}</td>
                <td class="py-2.5 pr-3 font-medium">{row.note || row.category_name}</td>
                <td class="py-2.5 pr-3">{row.category_name}</td>
                <td class="py-2.5 pr-3">{row.account_name}</td>
                <td class="py-2.5 text-right num font-semibold whitespace-nowrap">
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
