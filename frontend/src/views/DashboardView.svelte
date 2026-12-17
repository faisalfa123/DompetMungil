<script>
  import {
    dm,
    recentMonths,
    switchMonth,
    formatRupiah,
    formatSignedRupiah,
    formatShortDate,
    getCompanionInsight,
    navigate,
    openTxModal,
    triggerMascotReaction,
    refreshAll,
  } from '../lib/store.svelte.js';
  import AnimatedNumber from '../components/AnimatedNumber.svelte';
  import MascotAvatar from '../components/MascotAvatar.svelte';
  import GhostQuickEntry from '../components/GhostQuickEntry.svelte';
  import CashflowCalendar from '../components/CashflowCalendar.svelte';
  import CashflowChart from '../components/CashflowChart.svelte';
  import Icon from '../components/Icon.svelte';

  const months = recentMonths(6);
  const insight = $derived(getCompanionInsight());

  const monthExpenseCats = $derived.by(() => {
    const sums = {};
    let total = 0;
    for (const tx of dm.transactions) {
      if (tx.type !== 'expense' || !String(tx.date || '').startsWith(dm.month)) continue;
      const amt = Number(tx.amount) || 0;
      total += amt;
      sums[tx.category_id] = (sums[tx.category_id] || 0) + amt;
    }
    return Object.entries(sums)
      .map(([catId, amount]) => {
        const cat = dm.categories.find((c) => c.id === catId);
        return {
          id: catId,
          name: cat?.name || 'Lainnya',
          amount,
          pct: total > 0 ? Math.round((amount / total) * 100) : 0,
        };
      })
      .sort((a, b) => b.amount - a.amount)
      .slice(0, 5);
  });

  const latestTransactions = $derived(dm.transactions.slice(0, 5));

  const healthRatio = $derived.by(() => {
    const inc = Number(dm.overview.month_income) || 0;
    const exp = Number(dm.overview.month_expense) || 0;
    if (inc <= 0) return exp > 0 ? 100 : 0;
    return Math.min(100, Math.round((exp / inc) * 100));
  });
</script>

<div class="space-y-5">
  <!-- Header & Period Filter -->
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Beranda Keuangan</h1>
      <p class="text-sm text-[var(--text-muted)]">
        {dm.settings.family_subtitle || 'Ringkasan saldo, arus kas, kalender, dan pos pengeluaran Anda.'}
      </p>
    </div>

    <div class="flex items-center gap-2">
      <label for="dash-month" class="sr-only">Pilih Bulan</label>
      <select
        id="dash-month"
        class="input-control text-sm font-semibold"
        value={dm.month}
        onchange={(e) => switchMonth(e.currentTarget.value)}
      >
        {#each months as m}
          <option value={m.value}>{m.label}</option>
        {/each}
      </select>
    </div>
  </div>

  <!-- Error State (R-27) -->
  {#if dm.error}
    <div class="card-surface p-5 border-[var(--secondary)] bg-[var(--secondary-soft)] flex flex-wrap items-center justify-between gap-3" role="alert">
      <div>
        <p class="font-bold text-[var(--on-secondary-soft)]">Gagal memuat data keuangan</p>
        <p class="text-sm text-[var(--on-secondary-soft)] opacity-90">{dm.error}</p>
      </div>
      <button type="button" onclick={refreshAll} class="btn-secondary !min-h-[40px]">Muat Ulang</button>
    </div>
  {/if}

  <!-- Asymmetric 2:1 Zest Hero Split -->
  <div class="grid lg:grid-cols-3 gap-5 items-stretch">
    <section class="lg:col-span-2 min-w-0 card-zest-hero p-5 sm:p-6 flex flex-col justify-between gap-5" aria-label="Ringkasan saldo utama">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div>
          <span class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-[11px] font-bold uppercase tracking-wider bg-[var(--zest)] text-[var(--on-zest)]">
            Total Saldo Aktif
          </span>
          <div class="text-3xl sm:text-4xl font-bold tracking-tight mt-2 text-[var(--text-primary)]">
            <AnimatedNumber value={dm.overview.total_balance} />
          </div>
          <p class="text-xs sm:text-sm text-[var(--text-secondary)] mt-1.5">
            Surplus bersih bulan ini:
            <strong class="num {dm.overview.month_net < 0 ? 'text-[var(--secondary)]' : 'text-[var(--primary)]'}">
              {formatSignedRupiah(dm.overview.month_net, dm.hideAmounts)}
            </strong>
          </p>
        </div>

        <div class="flex flex-wrap gap-2">
          <button type="button" onclick={() => openTxModal(null, 'expense')} class="btn-primary !min-h-[42px]">
            <Icon name="plus" size={16} />
            <span>Catat Lengkap</span>
          </button>
          <button type="button" onclick={() => navigate('import')} class="btn-secondary !min-h-[42px]">
            <Icon name="import" size={16} />
            <span>Impor Mutasi</span>
          </button>
        </div>
      </div>

      <div class="rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] p-4 space-y-3">
        <div class="grid grid-cols-2 sm:grid-cols-3 gap-3">
          <div>
            <span class="block text-xs text-[var(--text-muted)]">Pemasukan Bulan Ini</span>
            <span class="block text-base sm:text-lg font-bold num text-[var(--primary)]">
              <AnimatedNumber value={dm.overview.month_income} signed />
            </span>
          </div>
          <div>
            <span class="block text-xs text-[var(--text-muted)]">Pengeluaran Bulan Ini</span>
            <span class="block text-base sm:text-lg font-bold num text-[var(--secondary)]">
              {dm.hideAmounts ? 'Rp ••••••' : `-Rp ${Math.round(dm.overview.month_expense || 0).toLocaleString('id-ID')}`}
            </span>
          </div>
          <div class="col-span-2 sm:col-span-1">
            <span class="block text-xs text-[var(--text-muted)]">Total Celengan Impian</span>
            <span class="block text-base sm:text-lg font-bold num text-[var(--accent)]">
              <AnimatedNumber value={dm.overview.goals_total} />
            </span>
          </div>
        </div>

        <div>
          <div class="flex items-center justify-between text-xs text-[var(--text-muted)] mb-1">
            <span>Porsi pengeluaran terhadap pemasukan bulan ini</span>
            <span class="num font-semibold">{healthRatio}%</span>
          </div>
          <div class="h-2.5 w-full rounded-full bg-[var(--bg-low)] overflow-hidden" role="progressbar" aria-valuenow={healthRatio} aria-valuemin="0" aria-valuemax="100">
            <div
              class="h-full rounded-full transition-all duration-500"
              style="width: {healthRatio}%; background-color: {healthRatio > 85 ? 'var(--secondary)' : 'var(--primary)'};"
            ></div>
          </div>
        </div>
      </div>
    </section>

    <!-- Studio Mascot Companion Card -->
    <section class="min-w-0 card-tonal p-5 sm:p-6 flex flex-col justify-between gap-4" aria-label="Pendamping keuangan">
      <div class="flex items-start gap-3.5">
        <button
          type="button"
          onclick={triggerMascotReaction}
          aria-label="Sapa pendamping DompetMungil"
          class="shrink-0 rounded-2xl p-1 hover:bg-[var(--bg-subtle)] transition-transform active:scale-95"
        >
          <MascotAvatar mascot={dm.mascot} mood={insight.mood} size={74} pulse={dm.mascotPulse} />
        </button>
        <div class="min-w-0">
          <span class="inline-block text-[11px] font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full mb-1.5
            {insight.mood === 'careful'
              ? 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'
              : 'bg-[var(--zest)] text-[var(--on-zest)]'}">
            {insight.mood === 'careful' ? 'Perlu Perhatian' : insight.mood === 'happy' ? 'Kondisi Sehat' : 'Siap Membantu'}
          </span>
          <h2 class="text-base font-bold leading-snug">{insight.title}</h2>
        </div>
      </div>

      <p class="text-sm text-[var(--text-secondary)] leading-relaxed">
        {insight.body}
      </p>

      <div class="flex items-center justify-between pt-2 border-t border-[var(--border-subtle)] gap-2">
        <span class="text-xs text-[var(--text-muted)]">
          Memori pemilah: <strong class="num">{Object.keys(dm.classifierMemory.merchants || {}).length}</strong> merchant
        </span>
        <button
          type="button"
          onclick={() => navigate(insight.ctaRoute)}
          class="btn-secondary !min-h-[38px] !px-3.5 text-xs shrink-0"
        >
          {insight.ctaLabel}
        </button>
      </div>
    </section>
  </div>

  <!-- Ghost Quick Entry Bar -->
  <GhostQuickEntry />

  <!-- Expandable Weekly -> Monthly Calendar -->
  <CashflowCalendar />

  <!-- Dual Income/Expense Trend Chart + Category Proportions -->
  <div class="grid lg:grid-cols-5 gap-5 items-stretch">
    <div class="lg:col-span-3 min-w-0">
      <CashflowChart />
    </div>

    <section class="lg:col-span-2 min-w-0 card-surface p-5 sm:p-6 flex flex-col justify-between gap-4" aria-label="Proporsi pengeluaran kategori">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base sm:text-lg font-bold tracking-tight">Pos Pengeluaran Terbesar</h2>
          <p class="text-xs text-[var(--text-muted)]">Berdasarkan catatan nyata bulan terpilih</p>
        </div>
        <button type="button" onclick={() => navigate('planning')} class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px]">
          Atur Batas
        </button>
      </div>

      {#if dm.loading}
        <p class="text-sm text-[var(--text-muted)] py-6 text-center">Menghitung rincian kategori...</p>
      {:else if monthExpenseCats.length === 0}
        <div class="rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] p-6 text-center my-auto">
          <p class="text-sm font-semibold mb-1">Belum ada pengeluaran bulan ini</p>
          <p class="text-xs text-[var(--text-muted)]">Catat pengeluaran atau impor mutasi agar distribusi kategori langsung terlihat.</p>
        </div>
      {:else}
        <div class="space-y-3 my-auto">
          {#each monthExpenseCats as item}
            <div class="space-y-1">
              <div class="flex items-center justify-between text-xs sm:text-sm">
                <span class="font-semibold text-[var(--text-primary)] truncate pr-2">{item.name}</span>
                <span class="num text-[var(--text-secondary)] shrink-0">
                  {formatRupiah(item.amount, dm.hideAmounts)} ({item.pct}%)
                </span>
              </div>
              <div class="h-2 rounded-full bg-[var(--bg-low)] overflow-hidden">
                <div class="h-full rounded-full bg-[var(--secondary)]" style="width: {item.pct}%"></div>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </section>
  </div>

  <!-- Wallets + Latest Transactions -->
  <div class="grid lg:grid-cols-3 gap-5 items-start">
    <section class="min-w-0 card-surface p-5 sm:p-6 space-y-3.5" aria-label="Daftar dompet">
      <div class="flex items-center justify-between">
        <h2 class="text-base sm:text-lg font-bold">Daftar Dompet</h2>
        <button type="button" onclick={() => navigate('settings')} class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px]">
          Kelola
        </button>
      </div>

      <div class="space-y-2.5">
        {#each dm.accounts as acc}
          <div class="flex items-center justify-between gap-2 p-3 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] min-w-0">
            <div class="flex items-center gap-2.5 min-w-0">
              <span class="w-9 h-9 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] flex items-center justify-center text-[var(--primary)] shrink-0">
                <Icon name={acc.icon || 'wallet'} size={18} />
              </span>
              <div class="min-w-0">
                <p class="text-sm font-semibold truncate">{acc.name}</p>
                <p class="text-[11px] uppercase text-[var(--text-muted)]">{acc.type}</p>
              </div>
            </div>
            <span class="text-sm font-bold num shrink-0">{formatRupiah(acc.balance, dm.hideAmounts)}</span>
          </div>
        {/each}
      </div>
    </section>

    <section class="lg:col-span-2 min-w-0 card-surface p-5 sm:p-6 space-y-3.5" aria-label="Aktivitas terbaru">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base sm:text-lg font-bold">Aktivitas Terbaru</h2>
          <p class="text-xs text-[var(--text-muted)]">5 transaksi terakhir lintas dompet</p>
        </div>
        <button type="button" onclick={() => navigate('transactions')} class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px]">
          Lihat Semua
        </button>
      </div>

      {#if dm.loading}
        <p class="text-sm text-[var(--text-muted)] py-8 text-center">Memuat transaksi terbaru...</p>
      {:else if latestTransactions.length === 0}
        <div class="rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] p-6 text-center space-y-3">
          <p class="text-sm font-semibold">Belum ada transaksi tercatat</p>
          <p class="text-xs text-[var(--text-muted)] max-w-md mx-auto">
            Gunakan baris catat cepat di atas atau unggah file mutasi bank untuk mulai memantau keuangan Anda.
          </p>
          <div class="flex flex-wrap justify-center gap-2">
            <button type="button" onclick={() => openTxModal(null, 'expense')} class="btn-primary !min-h-[40px] text-xs">
              Catat Transaksi
            </button>
            <button type="button" onclick={() => navigate('import')} class="btn-secondary !min-h-[40px] text-xs">
              Impor Mutasi Bank
            </button>
          </div>
        </div>
      {:else}
        <div class="divide-y divide-[var(--border-subtle)]">
          {#each latestTransactions as tx}
            <div class="py-3 flex items-center justify-between gap-3">
              <div class="flex items-center gap-3 min-w-0">
                <span
                  class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0
                    {tx.type === 'income'
                      ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'
                      : tx.type === 'transfer'
                        ? 'bg-[var(--zest-soft)] text-[var(--on-zest-soft)]'
                        : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}"
                >
                  <Icon name={tx.type === 'transfer' ? 'transfer' : (tx.icon || 'tag')} size={18} />
                </span>
                <div class="min-w-0">
                  <p class="text-sm font-semibold truncate">{tx.note || tx.category_name}</p>
                  <p class="text-xs text-[var(--text-muted)] truncate">
                    {tx.category_name} · {tx.account_name}{tx.to_account_name ? ` ke ${tx.to_account_name}` : ''} · {formatShortDate(tx.date)}
                  </p>
                </div>
              </div>
              <span
                class="text-sm font-bold num shrink-0
                  {tx.type === 'income'
                    ? 'text-[var(--primary)]'
                    : tx.type === 'transfer'
                      ? 'text-[var(--accent)]'
                      : 'text-[var(--secondary)]'}"
              >
                {tx.type === 'income' ? '+' : tx.type === 'transfer' ? '' : '-'}{formatRupiah(tx.amount, dm.hideAmounts)}
              </span>
            </div>
          {/each}
        </div>
      {/if}
    </section>
  </div>
</div>
