<script>
  import {
    dm,
    activeApi,
    recentMonths,
    switchMonth,
    formatRupiah,
    refreshAll,
    triggerMascotReaction,
    toast,
  } from '../lib/store.svelte.js';
  import RupiahInput from '../components/RupiahInput.svelte';
  import Icon from '../components/Icon.svelte';
  import MascotCompanion from '../components/MascotCompanion.svelte';
  import CategoryPieChart from '../components/CategoryPieChart.svelte';
  import SalaryAllocationCard from '../components/SalaryAllocationCard.svelte';
  import { computeBudgetTotals, formatCategoryTitle } from '../lib/salary-allocation.js';

  const months = recentMonths(6);

  let budgetInputs = $state({});
  let savingCat = $state('');
  let savingAll = $state(false);

  // Savings goal form
  let goalTitle = $state('');
  let goalTarget = $state(0);
  let goalCurrent = $state(0);
  let goalDepositAmount = $state({});
  let busyGoal = $state(false);

  // Recurring bill form
  let billTitle = $state('');
  let billAmount = $state(0);
  let billDueDay = $state('10');
  let billCategoryId = $state('cat_tagihan');
  let billAccountId = $state('');
  let busyBill = $state(false);

  $effect(() => {
    const next = {};
    for (const b of dm.budgets) {
      next[b.category_id] = Math.round(Number(b.budget) || 0);
    }
    budgetInputs = next;
  });

  $effect(() => {
    if (!billAccountId && dm.accounts.length > 0) {
      billAccountId = dm.accounts[0].id;
    }
  });

  const budgetTotals = $derived(computeBudgetTotals(dm.budgets));

  async function saveCategoryBudget(catId) {
    savingCat = catId;
    try {
      const val = Math.max(0, Number(budgetInputs[catId]) || 0);
      await activeApi().saveBudget(catId, val);
      await refreshAll();
      toast('Batas anggaran disimpan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menyimpan anggaran.', 'error');
    } finally {
      savingCat = '';
    }
  }

  async function saveAllBudgets() {
    savingAll = true;
    try {
      const items = dm.budgets.map((b) => ({
        category_id: b.category_id,
        amount: Math.max(0, Math.round(Number(budgetInputs[b.category_id] ?? b.budget) || 0)),
      }));
      if (typeof activeApi().saveBudgetsBatch === 'function') {
        await activeApi().saveBudgetsBatch(items);
      } else {
        for (const it of items) {
          await activeApi().saveBudget(it.category_id, it.amount);
        }
      }
      await refreshAll();
      toast(`Semua batas anggaran (${items.length} kategori) disimpan.`, 'success');
    } catch (err) {
      toast(err.message || 'Gagal menyimpan semua anggaran.', 'error');
    } finally {
      savingAll = false;
    }
  }

  async function handleAddGoal(e) {
    e.preventDefault();
    if (!goalTitle.trim() || Number(goalTarget) <= 0) {
      toast('Isi nama celengan dan target nominal.', 'error');
      return;
    }
    busyGoal = true;
    try {
      await activeApi().createGoal({
        title: goalTitle.trim(),
        target_amount: Number(goalTarget),
        current_amount: Number(goalCurrent) || 0,
        icon: 'sprout',
        color: '#0A5234',
        month: dm.month,
      });
      goalTitle = '';
      goalTarget = 0;
      goalCurrent = 0;
      await refreshAll();
      triggerMascotReaction();
      toast('Celengan impian ditambahkan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menambah celengan.', 'error');
    } finally {
      busyGoal = false;
    }
  }

  async function handleAddFunds(goalId) {
    const amt = Number(goalDepositAmount[goalId]);
    if (!amt || amt <= 0) return;
    busyGoal = true;
    try {
      await activeApi().addGoalFunds(goalId, amt, dm.month);
      goalDepositAmount = { ...goalDepositAmount, [goalId]: 0 };
      await refreshAll();
      triggerMascotReaction();
      toast('Saldo celengan bertambah & tercatat ke Dana Darurat.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menabung ke celengan.', 'error');
    } finally {
      busyGoal = false;
    }
  }

  async function handleDeleteGoal(id) {
    busyGoal = true;
    try {
      await activeApi().deleteGoal(id);
      await refreshAll();
      toast('Celengan dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus celengan.', 'error');
    } finally {
      busyGoal = false;
    }
  }

  async function handleAddBill(e) {
    e.preventDefault();
    if (!billTitle.trim() || Number(billAmount) <= 0) {
      toast('Lengkapi nama dan nominal tagihan.', 'error');
      return;
    }
    busyBill = true;
    try {
      await activeApi().createBill({
        title: billTitle.trim(),
        amount: Number(billAmount),
        due_day: parseInt(billDueDay, 10) || 10,
        category_id: billCategoryId,
        account_id: billAccountId,
        type: 'expense',
      });
      billTitle = '';
      billAmount = 0;
      await refreshAll();
      toast('Jadwal tagihan rutin ditambahkan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menambah tagihan.', 'error');
    } finally {
      busyBill = false;
    }
  }

  async function handlePayBill(id) {
    busyBill = true;
    try {
      await activeApi().payBill(id);
      await refreshAll();
      triggerMascotReaction();
      toast('Tagihan dicatat lunas & masuk riwayat transaksi.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal mencatat pembayaran tagihan.', 'error');
    } finally {
      busyBill = false;
    }
  }

  async function handleDeleteBill(id) {
    busyBill = true;
    try {
      await activeApi().deleteBill(id);
      await refreshAll();
      toast('Tagihan rutin dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus tagihan.', 'error');
    } finally {
      busyBill = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Anggaran, Celengan &amp; Tagihan</h1>
      <p class="text-sm text-[var(--text-muted)]">Atur batas belanja tiap pos, pantau target tabungan, dan catat tagihan bulanan dalam satu klik.</p>
    </div>
    <div>
      <label for="plan-month" class="sr-only">Bulan Anggaran</label>
      <select
        id="plan-month"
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

  <MascotCompanion mascotId={dm.mascot} activeTab="planning" variant="strip" />

  <CategoryPieChart
    title="Distribusi Pengeluaran &amp; Perbandingan Anggaran"
    showBudgetComparison={true}
    showActionLink={false}
  />

  <SalaryAllocationCard />

  <!-- Monthly Category Budgets -->
  <section data-tour="planning-budgets" class="card-surface p-5 sm:p-6 space-y-4" aria-label="Anggaran bulanan">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-bold">Anggaran Bulanan</h2>
        <p class="text-xs text-[var(--text-muted)]">
          {#if budgetTotals.totalBudget > 0}
            Terpakai <strong class="num">{formatRupiah(budgetTotals.totalSpentConfigured, dm.hideAmounts)}</strong>
            dari batas <strong class="num">{formatRupiah(budgetTotals.totalBudget, dm.hideAmounts)}</strong>
            (<strong class="num">{budgetTotals.pct}%</strong> · {budgetTotals.configuredCount} kategori diatur)
          {:else}
            Belum ada batas anggaran yang diatur bulan ini.
          {/if}
          {#if budgetTotals.unsetCount > 0}
            <span class="block mt-0.5">{budgetTotals.unsetCount} kategori masih <strong>Belum diatur</strong> (dikecualikan dari pembagi %).</span>
          {/if}
        </p>
      </div>
      <button
        type="button"
        disabled={savingAll || dm.hideAmounts || dm.budgets.length === 0}
        onclick={saveAllBudgets}
        class="btn-primary !min-h-[40px] !px-4 text-xs shrink-0"
      >
        {savingAll ? 'Menyimpan...' : 'Simpan Semua'}
      </button>
    </div>

    <div class="grid md:grid-cols-2 gap-3.5">
      {#each dm.budgets as b (b.category_id)}
        {@const isUnset = (Number(b.budget) || 0) <= 0}
        {@const pct = b.budget > 0 ? Math.min(100, Math.round((b.spent / b.budget) * 100)) : 0}
        {@const rawPct = b.budget > 0 ? Math.round((b.spent / b.budget) * 100) : 0}
        {@const over = b.budget > 0 && b.spent > b.budget}
        {@const warn = b.budget > 0 && rawPct >= 80}
        <div class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5">
          <div class="flex items-center justify-between gap-2 min-w-0">
            <div class="flex flex-wrap items-center gap-1.5 min-w-0">
              <span class="text-sm font-bold truncate">{formatCategoryTitle(b.name)}</span>
              {#if isUnset}
                <span class="px-1.5 py-0.5 rounded-md text-[10px] font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-muted)] shrink-0">
                  Belum diatur
                </span>
              {/if}
            </div>
            <span class="text-xs num font-semibold shrink-0 {over ? 'text-[var(--secondary)]' : 'text-[var(--text-secondary)]'}">
              {formatRupiah(b.spent, dm.hideAmounts)} terpakai
            </span>
          </div>

          {#if !isUnset}
            <div class="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden" role="progressbar" aria-valuenow={pct} aria-valuemin="0" aria-valuemax="100">
              <div
                class="h-full rounded-full transition-all duration-300"
                style="width: {pct}%; background-color: {over ? 'var(--secondary)' : warn ? 'var(--accent)' : 'var(--primary)'};"
              ></div>
            </div>
          {/if}

          <div class="flex items-center gap-2">
            <label for={`bud-${b.category_id}`} class="sr-only">Batas anggaran {formatCategoryTitle(b.name)}</label>
            <div class="flex-1 min-w-0">
              {#if dm.hideAmounts}
                <div class="input-control w-full flex items-center justify-between text-xs num font-semibold text-[var(--text-muted)]">
                  <span>Rp ••••••</span>
                  <span class="text-[10px] font-normal">Disamarkan</span>
                </div>
              {:else}
                <RupiahInput
                  id={`bud-${b.category_id}`}
                  variant="field"
                  value={budgetInputs[b.category_id] ?? Math.round(Number(b.budget) || 0)}
                  onchange={(v) => (budgetInputs = { ...budgetInputs, [b.category_id]: v })}
                  placeholder="0"
                />
              {/if}
            </div>
            <button
              type="button"
              disabled={savingCat === b.category_id || dm.hideAmounts}
              onclick={() => saveCategoryBudget(b.category_id)}
              class="btn-secondary !min-h-[44px] !px-3.5 text-xs shrink-0"
            >
              {savingCat === b.category_id ? '...' : 'Simpan'}
            </button>
          </div>
        </div>
      {/each}
    </div>
  </section>

  <!-- Savings Goals + Recurring Bills Split -->
  <div class="grid lg:grid-cols-2 gap-5 items-start">
    <!-- Celengan Impian -->
    <section class="card-surface p-5 sm:p-6 space-y-4" aria-label="Celengan impian">
      <div>
        <h2 class="text-lg font-bold">Celengan Impian</h2>
        <p class="text-xs text-[var(--text-muted)]">Target dana darurat, pendidikan, atau liburan keluarga.</p>
      </div>

      <form onsubmit={handleAddGoal} class="grid grid-cols-1 sm:grid-cols-3 gap-2.5 p-3.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
        <div class="sm:col-span-3">
          <label for="goal-name" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nama Celengan</label>
          <input id="goal-name" type="text" required class="input-control w-full" bind:value={goalTitle} placeholder="Misal: Dana Darurat" />
        </div>
        <div>
          <label for="goal-target" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Target</label>
          <RupiahInput id="goal-target" variant="field" required bind:value={goalTarget} placeholder="10.000.000" />
        </div>
        <div>
          <label for="goal-init" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Saldo Awal</label>
          <RupiahInput id="goal-init" variant="field" bind:value={goalCurrent} placeholder="0" />
        </div>
        <div class="flex items-end">
          <button type="submit" disabled={busyGoal} class="btn-primary w-full text-xs">Tambah</button>
        </div>
      </form>

      {#if dm.goals.length === 0}
        <div class="p-6 rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] text-center">
          <p class="text-sm font-semibold mb-1">Belum ada celengan impian</p>
          <p class="text-xs text-[var(--text-muted)]">Buat target tabungan pertama Anda lewat formulir di atas.</p>
        </div>
      {:else}
        <div class="space-y-3">
          {#each dm.goals as g (g.id)}
            {@const pct = g.target_amount > 0 ? Math.min(100, Math.round((g.current_amount / g.target_amount) * 100)) : 0}
            <div class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <h3 class="text-sm font-bold">{g.title}</h3>
                  <p class="text-xs text-[var(--text-muted)] num">
                    {formatRupiah(g.current_amount, dm.hideAmounts)} / {formatRupiah(g.target_amount, dm.hideAmounts)} ({pct}%)
                  </p>
                </div>
                <button
                  type="button"
                  disabled={busyGoal}
                  onclick={() => handleDeleteGoal(g.id)}
                  aria-label={`Hapus celengan ${g.title}`}
                  class="w-9 h-9 rounded-xl flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)]"
                >
                  <Icon name="trash" size={15} />
                </button>
              </div>
              <div class="h-2 rounded-full bg-[var(--bg-subtle)] overflow-hidden">
                <div class="h-full rounded-full bg-[var(--accent)]" style="width: {pct}%"></div>
              </div>
              <div class="flex items-center gap-2 pt-1">
                <label for={`dep-${g.id}`} class="sr-only">Tambah dana ke {g.title}</label>
                <div class="flex-1 min-w-0">
                  <RupiahInput
                    id={`dep-${g.id}`}
                    variant="field"
                    value={goalDepositAmount[g.id] ?? 0}
                    onchange={(v) => (goalDepositAmount = { ...goalDepositAmount, [g.id]: v })}
                    placeholder="Tambah tabungan"
                  />
                </div>
                <button type="button" disabled={busyGoal} onclick={() => handleAddFunds(g.id)} class="btn-secondary !min-h-[44px] !px-3.5 text-xs shrink-0">
                  Nabung
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </section>

    <!-- Pengingat Tagihan Rutin -->
    <section class="card-surface p-5 sm:p-6 space-y-4" aria-label="Tagihan rutin">
      <div>
        <h2 class="text-lg font-bold">Pengingat Tagihan Rutin</h2>
        <p class="text-xs text-[var(--text-muted)]">Tagihan listrik, internet, sekolah, atau cicilan yang bisa dibayar satu klik.</p>
      </div>

      <form onsubmit={handleAddBill} class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 p-3.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
        <div class="sm:col-span-2">
          <label for="bill-name" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nama Tagihan</label>
          <input id="bill-name" type="text" required class="input-control w-full" bind:value={billTitle} placeholder="Misal: Internet Biznet" />
        </div>
        <div>
          <label for="bill-amt" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nominal</label>
          <RupiahInput id="bill-amt" variant="field" required bind:value={billAmount} placeholder="375.000" />
        </div>
        <div>
          <label for="bill-due" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Jatuh Tempo (Tgl 1-31)</label>
          <input id="bill-due" type="number" min="1" max="31" required class="input-control w-full num" bind:value={billDueDay} />
        </div>
        <div>
          <label for="bill-cat" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Kategori</label>
          <select id="bill-cat" class="input-control w-full !min-h-[38px] text-xs" bind:value={billCategoryId}>
            {#each dm.categories.filter((c) => c.type === 'expense') as cat}
              <option value={cat.id}>{cat.name}</option>
            {/each}
          </select>
        </div>
        <div>
          <label for="bill-acc" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Dompet Pembayaran</label>
          <select id="bill-acc" class="input-control w-full !min-h-[38px] text-xs" bind:value={billAccountId}>
            {#each dm.accounts as acc}
              <option value={acc.id}>{acc.name}</option>
            {/each}
          </select>
        </div>
        <div class="sm:col-span-2">
          <button type="submit" disabled={busyBill} class="btn-primary w-full !min-h-[40px] text-xs">Tambah Jadwal Tagihan</button>
        </div>
      </form>

      {#if dm.bills.length === 0}
        <div class="p-6 rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] text-center">
          <p class="text-sm font-semibold mb-1">Belum ada jadwal tagihan rutin</p>
          <p class="text-xs text-[var(--text-muted)]">Tambahkan tagihan bulanan agar tidak terlewat dan membantu akurasi pemilah mutasi.</p>
        </div>
      {:else}
        <div class="space-y-2.5">
          {#each dm.bills as b (b.id)}
            {@const paid = b.last_paid_month === dm.month}
            <div class="p-3.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-2.5">
              <div>
                <div class="flex items-center gap-2">
                  <span class="text-sm font-bold">{b.title}</span>
                  <span class="px-2 py-0.5 rounded-full text-[10px] font-semibold {paid ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' : 'bg-[var(--accent-soft)] text-[var(--on-accent-soft)]'}">
                    {paid ? 'Lunas Bulan Ini' : `Tgl ${b.due_day}`}
                  </span>
                </div>
                <p class="text-xs text-[var(--text-muted)] num">{formatRupiah(b.amount, dm.hideAmounts)} · {b.account_name || 'Dompet'}</p>
              </div>
              <div class="flex items-center gap-1.5">
                {#if !paid}
                  <button type="button" disabled={busyBill} onclick={() => handlePayBill(b.id)} class="btn-secondary !min-h-[36px] !px-3 text-xs">
                    Catat Bayar
                  </button>
                {/if}
                <button
                  type="button"
                  disabled={busyBill}
                  onclick={() => handleDeleteBill(b.id)}
                  aria-label={`Hapus tagihan ${b.title}`}
                  class="w-9 h-9 rounded-xl flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)]"
                >
                  <Icon name="trash" size={15} />
                </button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </section>
  </div>
</div>
