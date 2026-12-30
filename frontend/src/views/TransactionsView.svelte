<script>
  import {
    dm,
    activeApi,
    recentMonths,
    formatRupiah,
    formatShortDate,
    openTxModal,
    refreshAll,
    learnTxCorrection,
    toast,
  } from '../lib/store.svelte.js';
  import Icon from '../components/Icon.svelte';
  import MascotCompanion from '../components/MascotCompanion.svelte';
  import WeeklyTxChart from '../components/WeeklyTxChart.svelte';

  const months = recentMonths(12);

  let filterMonth = $state(dm.month);
  let search = $state('');
  let filterType = $state('');
  let filterCat = $state('');
  let filterAcc = $state('');
  let filterWeek = $state(0); // 0 = all weeks, 1..5 = M1..M5
  let filterDate = $state(''); // '' or YYYY-MM-DD for single-day filter
  let showWeeklyChart = $state(false);
  let selectedIds = $state(new Set());
  let busy = $state(false);

  const WEEK_LABELS = {
    1: 'Minggu 1 (Tgl 1-7)',
    2: 'Minggu 2 (Tgl 8-14)',
    3: 'Minggu 3 (Tgl 15-21)',
    4: 'Minggu 4 (Tgl 22-28)',
    5: 'Minggu 5 (Tgl 29-31)',
  };

  const filtered = $derived.by(() => {
    const q = search.trim().toLowerCase();
    return dm.transactions.filter((tx) => {
      if (filterMonth && !String(tx.date || '').startsWith(filterMonth)) return false;
      if (filterDate && String(tx.date || '') !== filterDate) return false;
      if (!filterDate && filterWeek > 0) {
        const day = parseInt(String(tx.date || '').slice(8, 10), 10) || 1;
        const wk = Math.min(5, Math.floor((day - 1) / 7) + 1);
        if (wk !== filterWeek) return false;
      }
      if (filterType && tx.type !== filterType) return false;
      if (filterCat && tx.category_id !== filterCat) return false;
      if (filterAcc && tx.account_id !== filterAcc && tx.to_account_id !== filterAcc) return false;
      if (q) {
        const hay = `${tx.note || ''} ${tx.category_name || ''} ${tx.account_name || ''}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  });

  const summary = $derived.by(() => {
    let inc = 0;
    let exp = 0;
    for (const tx of filtered) {
      if (tx.type === 'income') inc += Number(tx.amount) || 0;
      else if (tx.type === 'expense') exp += Number(tx.amount) || 0;
    }
    return { inc, exp };
  });

  const hasActiveFilter = $derived(
    Boolean(search.trim() || filterType || filterCat || filterAcc || filterWeek > 0 || filterDate || filterMonth !== '')
  );

  function resetFilters() {
    filterMonth = '';
    search = '';
    filterType = '';
    filterCat = '';
    filterAcc = '';
    filterWeek = 0;
    filterDate = '';
  }

  function toggleRowSelect(id) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }

  async function quickChangeCategory(tx, newCatId) {
    if (!newCatId || newCatId === tx.category_id) return;
    const oldCat = tx.category_id;
    try {
      await activeApi().updateTransaction({
        id: tx.id,
        client_tx_id: tx.client_tx_id,
        type: tx.type,
        account_id: tx.account_id,
        to_account_id: tx.to_account_id || '',
        category_id: newCatId,
        date: tx.date,
        note: tx.note,
        amount: tx.amount,
      });
      await learnTxCorrection(tx.note || '', oldCat, newCatId, tx.type, tx.amount);
      await refreshAll();
      toast('Kategori diperbarui & dipelajari oleh otak pemilah.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal mengubah kategori.', 'error');
    }
  }

  async function deleteOne(tx) {
    busy = true;
    try {
      await activeApi().deleteTransaction({ id: tx.id });
      const next = new Set(selectedIds);
      next.delete(tx.id);
      selectedIds = next;
      await refreshAll();
      toast('Transaksi dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus transaksi.', 'error');
    } finally {
      busy = false;
    }
  }

  async function deleteSelected() {
    if (selectedIds.size === 0) return;
    busy = true;
    try {
      await activeApi().deleteTransaction({ ids: [...selectedIds].join(',') });
      const count = selectedIds.size;
      selectedIds = new Set();
      await refreshAll();
      toast(`${count} transaksi dihapus.`, 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus transaksi terpilih.', 'error');
    } finally {
      busy = false;
    }
  }
</script>

<div class="space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Riwayat Transaksi</h1>
      <p class="text-sm text-[var(--text-muted)]">Cari, saring, dan koreksi kategori langsung agar pemilah makin cerdas.</p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <button
        type="button"
        data-tour="tx-weekly-btn"
        onclick={() => (showWeeklyChart = !showWeeklyChart)}
        aria-expanded={showWeeklyChart}
        class="btn-secondary !min-h-[42px] text-xs sm:text-sm"
      >
        <Icon name="trendUp" size={16} />
        <span>{showWeeklyChart ? 'Sembunyikan Grafik Mingguan' : 'Tampilkan Grafik Mingguan'}</span>
      </button>
      {#if selectedIds.size > 0}
        <button type="button" disabled={busy} onclick={deleteSelected} class="btn-danger !min-h-[42px] text-xs">
          <Icon name="trash" size={16} />
          <span>Hapus {selectedIds.size} Terpilih</span>
        </button>
      {/if}
      <button type="button" onclick={() => openTxModal(null, 'expense')} class="btn-primary !min-h-[42px] text-sm">
        <Icon name="plus" size={16} />
        <span>Catat Baru</span>
      </button>
    </div>
  </div>

  <MascotCompanion mascotId={dm.mascot} activeTab="transactions" variant="strip" />

  {#if showWeeklyChart}
    <WeeklyTxChart
      month={filterMonth}
      transactions={dm.transactions}
      selectedWeek={filterWeek}
      selectedDate={filterDate}
      onSelectWeek={(wk) => { filterWeek = wk; filterDate = ''; }}
      onSelectDate={(d) => { filterDate = d; if (d) filterWeek = 0; }}
    />
  {/if}

  <!-- Filter Bar -->
  <section data-tour="tx-filters" class="card-surface p-4 sm:p-5 space-y-3" aria-label="Saringan transaksi">
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-3">
      <div>
        <label for="txf-search" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Pencarian</label>
        <input
          id="txf-search"
          type="search"
          class="input-control w-full"
          bind:value={search}
          placeholder="Cari merchant, catatan..."
        />
      </div>

      <div>
        <label for="txf-month" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Bulan</label>
        <select
          id="txf-month"
          class="input-control w-full"
          bind:value={filterMonth}
          onchange={() => { filterDate = ''; filterWeek = 0; }}
        >
          <option value="">Semua Bulan</option>
          {#each months as m}
            <option value={m.value}>{m.label}</option>
          {/each}
        </select>
      </div>

      <div>
        <label for="txf-type" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Jenis</label>
        <select id="txf-type" class="input-control w-full" bind:value={filterType}>
          <option value="">Semua Jenis</option>
          <option value="expense">Pengeluaran</option>
          <option value="income">Pemasukan</option>
          <option value="transfer">Transfer Dompet</option>
        </select>
      </div>

      <div>
        <label for="txf-cat" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Kategori</label>
        <select id="txf-cat" class="input-control w-full" bind:value={filterCat}>
          <option value="">Semua Kategori</option>
          {#each dm.categories as cat}
            <option value={cat.id}>{cat.name}</option>
          {/each}
        </select>
      </div>

      <div>
        <label for="txf-acc" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Dompet</label>
        <select id="txf-acc" class="input-control w-full" bind:value={filterAcc}>
          <option value="">Semua Dompet</option>
          {#each dm.accounts as acc}
            <option value={acc.id}>{acc.name}</option>
          {/each}
        </select>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-[var(--border-subtle)] text-xs sm:text-sm">
      <div class="flex flex-wrap items-center gap-3 sm:gap-4">
        <span>Menampilkan <strong class="num">{filtered.length}</strong> transaksi</span>
        {#if filterDate}
          <button
            type="button"
            onclick={() => (filterDate = '')}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-[var(--zest)] text-[var(--on-zest)]"
          >
            <span>{formatShortDate(filterDate)}</span>
            <Icon name="close" size={12} />
          </button>
        {:else if filterWeek > 0}
          <button
            type="button"
            onclick={() => (filterWeek = 0)}
            class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-[var(--zest)] text-[var(--on-zest)]"
          >
            <span>{WEEK_LABELS[filterWeek]}</span>
            <Icon name="close" size={12} />
          </button>
        {/if}
        <span class="text-[var(--primary)] font-semibold">
          Masuk: <span class="num">+{formatRupiah(summary.inc, dm.hideAmounts)}</span>
        </span>
        <span class="text-[var(--secondary)] font-semibold">
          Keluar: <span class="num">-{formatRupiah(summary.exp, dm.hideAmounts)}</span>
        </span>
      </div>
      {#if hasActiveFilter}
        <button type="button" onclick={resetFilters} class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px]">
          Reset Saringan
        </button>
      {/if}
    </div>
  </section>

  <!-- List & States -->
  <section class="card-surface overflow-hidden" aria-label="Daftar transaksi">
    {#if dm.loading}
      <p class="p-8 text-center text-sm text-[var(--text-muted)]">Memuat riwayat transaksi...</p>
    {:else if dm.transactions.length === 0}
      <div class="p-8 text-center space-y-3">
        <p class="text-base font-bold">Belum ada transaksi tercatat</p>
        <p class="text-sm text-[var(--text-muted)] max-w-md mx-auto">
          Gunakan tombol Catat Baru atau impor file mutasi bank untuk mulai melacak pemasukan dan pengeluaran Anda.
        </p>
        <button type="button" onclick={() => openTxModal(null, 'expense')} class="btn-primary !min-h-[42px]">
          Catat Transaksi Pertama
        </button>
      </div>
    {:else if filtered.length === 0}
      <div class="p-8 text-center space-y-3">
        <p class="text-base font-bold">Tidak ada transaksi yang cocok</p>
        <p class="text-sm text-[var(--text-muted)]">Coba ubah kata kunci pencarian atau setel ulang pilihan saringan di atas.</p>
        <button type="button" onclick={resetFilters} class="btn-secondary !min-h-[42px]">Reset Filter</button>
      </div>
    {:else}
      <div class="divide-y divide-[var(--border-subtle)]">
        {#each filtered as tx (tx.id)}
          {@const matchingCats = dm.categories.filter((c) => c.type === tx.type)}
          <div class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 hover:bg-[var(--bg-low)] transition-colors">
            <div class="flex items-start sm:items-center gap-3 min-w-0">
              <input
                type="checkbox"
                checked={selectedIds.has(tx.id)}
                onchange={() => toggleRowSelect(tx.id)}
                aria-label={`Pilih ${tx.note || tx.category_name}`}
                class="mt-1 sm:mt-0 w-5 h-5 accent-[var(--primary)] shrink-0"
              />
              <span
                class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0
                  {tx.type === 'income'
                    ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'
                    : tx.type === 'transfer'
                      ? 'bg-[var(--accent-soft)] text-[var(--on-accent-soft)]'
                      : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}"
              >
                <Icon name={tx.type === 'transfer' ? 'transfer' : (tx.icon || 'tag')} size={18} />
              </span>
              <div class="min-w-0">
                <p class="text-sm font-semibold text-[var(--text-primary)] truncate">
                  {tx.note || tx.category_name}
                </p>
                <p class="text-xs text-[var(--text-muted)]">
                  {formatShortDate(tx.date)} · {tx.account_name}{tx.to_account_name ? ` ke ${tx.to_account_name}` : ''}
                </p>
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between sm:justify-end gap-2 sm:gap-3">
              {#if tx.type !== 'transfer' && matchingCats.length > 0}
                <label for={`cat-${tx.id}`} class="sr-only">Ubah kategori {tx.note}</label>
                <select
                  id={`cat-${tx.id}`}
                  value={tx.category_id}
                  onchange={(e) => quickChangeCategory(tx, e.currentTarget.value)}
                  class="input-control !min-h-[38px] !py-1 !px-2.5 text-xs font-medium max-w-[180px]"
                  title="Ubah kategori (otomatis dipelajari pemilah)"
                >
                  {#each matchingCats as cat}
                    <option value={cat.id}>{cat.name}</option>
                  {/each}
                </select>
              {:else}
                <span class="px-2.5 py-1 rounded-full text-xs font-semibold bg-[var(--accent-soft)] text-[var(--on-accent-soft)]">
                  Transfer Dompet
                </span>
              {/if}

              <span
                class="text-sm font-bold num min-w-[115px] text-right
                  {tx.type === 'income'
                    ? 'text-[var(--primary)]'
                    : tx.type === 'transfer'
                      ? 'text-[var(--accent)]'
                      : 'text-[var(--secondary)]'}"
              >
                {tx.type === 'income' ? '+' : tx.type === 'transfer' ? '' : '-'}{formatRupiah(tx.amount, dm.hideAmounts)}
              </span>

              <div class="flex items-center gap-1">
                <button
                  type="button"
                  onclick={() => openTxModal(tx)}
                  aria-label={`Ubah ${tx.note || tx.category_name}`}
                  class="w-10 h-10 rounded-xl flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--bg-subtle)]"
                >
                  <Icon name="edit" size={16} />
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onclick={() => deleteOne(tx)}
                  aria-label={`Hapus ${tx.note || tx.category_name}`}
                  class="w-10 h-10 rounded-xl flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)]"
                >
                  <Icon name="trash" size={16} />
                </button>
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </section>
</div>
