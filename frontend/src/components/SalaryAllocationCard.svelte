<script>
  import { slide } from 'svelte/transition';
  import {
    dm,
    activeApi,
    formatRupiah,
    formatMonthLabel,
    refreshAll,
    triggerMascotReaction,
    toast,
  } from '../lib/store.svelte.js';
  import {
    DEFAULT_SALARY_ALLOCATIONS,
    computeSalaryAllocations,
    computeBudgetDistribution,
    formatCategoryTitle,
  } from '../lib/salary-allocation.js';
  import RupiahInput from './RupiahInput.svelte';
  import Icon from './Icon.svelte';

  let draftBaseSalary = $state(0);
  let draftBaseSource = $state('auto_gaji');
  let draftAllocations = $state(DEFAULT_SALARY_ALLOCATIONS.map((a) => ({ ...a, category_ids: [...a.category_ids] })));
  let hydratedKey = $state('');
  let showMapping = $state(false);
  let showApplyConfirm = $state(false);
  let saving = $state(false);
  let applying = $state(false);

  // Sync draft state only when switching month or receiving fresh server/local snapshot
  $effect(() => {
    const src = dm.salaryAllocation;
    const key = `${dm.month}|${src?.has_snapshot ? '1' : '0'}|${src?.base_salary ?? 0}|${JSON.stringify(src?.allocations || [])}`;
    if (key === hydratedKey) return;
    hydratedKey = key;
    draftBaseSalary = Math.round(Number(src?.base_salary) || 0);
    draftBaseSource = src?.base_source || 'auto_gaji';
    draftAllocations = (src?.allocations?.length ? src.allocations : DEFAULT_SALARY_ALLOCATIONS).map((a) => ({
      ...a,
      pct: Number(a.pct) || 0,
      category_ids: Array.isArray(a.category_ids) ? [...a.category_ids] : [],
    }));
  });

  const computed = $derived(
    computeSalaryAllocations({
      allocations: draftAllocations,
      baseSalary: draftBaseSalary,
      month: dm.month,
      transactions: dm.transactions,
      categories: dm.categories,
      goalDepositsTotal: dm.salaryAllocation?.goal_deposits_total || 0,
    })
  );

  const autoGajiTotal = $derived(Math.round(Number(dm.salaryAllocation?.auto_gaji_total) || 0));
  const distributionPreview = $derived(computeBudgetDistribution(computed.items, dm.budgets));

  function toneClasses(tone) {
    if (tone === 'ok') return { bar: 'var(--primary)', chip: 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' };
    if (tone === 'warn') return { bar: 'var(--accent)', chip: 'bg-[var(--accent-soft)] text-[var(--on-accent-soft)]' };
    if (tone === 'danger') return { bar: 'var(--secondary)', chip: 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]' };
    return { bar: 'var(--border-strong)', chip: 'bg-[var(--bg-subtle)] text-[var(--text-muted)]' };
  }

  function updatePct(idx, rawVal) {
    const num = Math.max(0, Math.min(100, parseFloat(rawVal) || 0));
    draftAllocations = draftAllocations.map((a, i) => (i === idx ? { ...a, pct: num } : a));
  }

  function assignCategoryToBucket(catId, targetAllocId) {
    draftAllocations = draftAllocations.map((a) => {
      const cleaned = a.category_ids.filter((id) => id !== catId);
      if (a.id === targetAllocId) {
        return { ...a, category_ids: [...cleaned, catId] };
      }
      return { ...a, category_ids: cleaned };
    });
  }

  function removeCategoryFromBucket(catId) {
    draftAllocations = draftAllocations.map((a) => ({
      ...a,
      category_ids: a.category_ids.filter((id) => id !== catId),
    }));
  }

  function useAutoSalary() {
    draftBaseSalary = autoGajiTotal;
    draftBaseSource = 'auto_gaji';
    toast(
      autoGajiTotal > 0
        ? `Dasar gaji diisi dari pemasukan kategori Gaji (${formatRupiah(autoGajiTotal, dm.hideAmounts)}).`
        : 'Belum ada pemasukan kategori Gaji pada bulan ini.',
      autoGajiTotal > 0 ? 'info' : 'error'
    );
  }

  function resetToDefaults() {
    draftAllocations = DEFAULT_SALARY_ALLOCATIONS.map((a) => ({ ...a, category_ids: [...a.category_ids] }));
    toast('Persentase dikembalikan ke default 50 / 20 / 20 / 10 (belum disimpan).', 'info');
  }

  async function saveAllocations() {
    if (!computed.isValidPct) {
      toast(`Total persentase harus tepat 100% (saat ini ${computed.totalPct}%).`, 'error');
      return;
    }
    saving = true;
    try {
      await activeApi().saveSalaryAllocations({
        month: dm.month,
        base_salary: Math.round(Number(draftBaseSalary) || 0),
        base_source: draftBaseSource,
        allocations: draftAllocations.map((a, idx) => ({
          id: a.id,
          name: a.name,
          short_name: a.short_name,
          pct: Number(a.pct) || 0,
          rule_type: a.rule_type === 'min' ? 'min' : 'max',
          category_ids: a.category_ids,
          sort_order: idx + 1,
        })),
      });
      await refreshAll();
      hydratedKey = '';
      triggerMascotReaction();
      toast(`Porsi Gaji bulan ${formatMonthLabel(dm.month)} disimpan.`, 'success');
    } catch (err) {
      toast(err.message || 'Gagal menyimpan Porsi Gaji.', 'error');
    } finally {
      saving = false;
    }
  }

  async function confirmApplyToBudgets() {
    if (distributionPreview.length === 0) {
      toast('Belum ada kategori terpetakan atau dasar gaji masih Rp 0.', 'error');
      showApplyConfirm = false;
      return;
    }
    applying = true;
    try {
      await activeApi().saveBudgetsBatch(
        distributionPreview.map((u) => ({ category_id: u.category_id, amount: u.new_budget }))
      );
      await refreshAll();
      showApplyConfirm = false;
      triggerMascotReaction();
      toast(`${distributionPreview.length} batas Anggaran Bulanan diperbarui dari Porsi Gaji.`, 'success');
    } catch (err) {
      toast(err.message || 'Gagal menerapkan ke Anggaran Bulanan.', 'error');
    } finally {
      applying = false;
    }
  }

  function catDisplayName(catId) {
    const c = dm.categories.find((x) => x.id === catId);
    return formatCategoryTitle(c?.name || catId);
  }
</script>

<section
  id="porsi-gaji"
  class="card-surface p-5 sm:p-6 space-y-5 scroll-mt-24"
  aria-label="Porsi Gaji persentase"
>
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-2">
        <h2 class="text-lg font-bold tracking-tight">Porsi Gaji (%)</h2>
        <span
          class="px-2.5 py-0.5 rounded-full text-[11px] font-bold
            {dm.salaryAllocation?.has_snapshot
              ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'
              : 'bg-[var(--bg-low)] text-[var(--text-muted)] border border-[var(--border-subtle)]'}"
        >
          {dm.salaryAllocation?.has_snapshot ? `Snapshot ${formatMonthLabel(dm.month)}` : 'Default 50/20/20/10'}
        </span>
      </div>
      <p class="text-xs text-[var(--text-muted)] mt-0.5">
        Add-on opsional pembagi penghasilan bulanan. Perubahan bulan ini tidak mengubah laporan bulan sebelumnya.
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <button type="button" onclick={resetToDefaults} class="btn-secondary !min-h-[38px] !px-3 text-xs">
        Reset 50/20/20/10
      </button>
      <button
        type="button"
        disabled={saving || !computed.isValidPct}
        onclick={saveAllocations}
        class="btn-primary !min-h-[38px] !px-4 text-xs"
      >
        {saving ? 'Menyimpan...' : 'Simpan Porsi Gaji'}
      </button>
    </div>
  </div>

  <!-- Base Salary Input + Auto-fetch from Gaji category -->
  <div class="rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] p-4 flex flex-col sm:flex-row sm:items-end justify-between gap-3">
    <div class="flex-1 min-w-0 max-w-sm">
      <label for="salary-base-input" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
        Dasar Gaji Bulan Ini ({formatMonthLabel(dm.month)})
      </label>
      {#if dm.hideAmounts}
        <div class="input-control w-full flex items-center justify-between text-sm num font-semibold text-[var(--text-muted)]">
          <span>Rp ••••••</span>
          <span class="text-[11px] font-normal">Mode Privasi</span>
        </div>
      {:else}
        <RupiahInput
          id="salary-base-input"
          variant="field"
          value={draftBaseSalary}
          onchange={(v) => {
            draftBaseSalary = v;
            draftBaseSource = 'manual';
          }}
          placeholder="6.000.000"
        />
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <button
        type="button"
        onclick={useAutoSalary}
        class="btn-secondary !min-h-[42px] !px-3.5 text-xs"
      >
        Ambil dari Gaji ({formatRupiah(autoGajiTotal, dm.hideAmounts)})
      </button>
      <span
        class="px-3 min-h-[42px] inline-flex items-center rounded-xl text-xs font-bold num border
          {computed.isValidPct
            ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)] border-[var(--primary)]/30'
            : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)] border-[var(--secondary)]'}"
        role="status"
        aria-live="polite"
      >
        Total: {computed.totalPct}%
      </span>
    </div>
  </div>

  {#if !computed.isValidPct}
    <p class="text-xs font-semibold text-[var(--secondary)] -mt-2" role="alert">
      Total persentase harus tepat 100% agar dapat disimpan (selisih {Math.round((100 - computed.totalPct) * 100) / 100}%).
    </p>
  {/if}

  <!-- 4 Allocation Buckets -->
  <div class="grid md:grid-cols-2 gap-3.5">
    {#each computed.items as item, idx (item.id)}
      {@const tone = toneClasses(item.status.tone)}
      {@const barFill = item.target > 0 ? Math.min(100, Math.round((item.realized / item.target) * 100)) : 0}
      <div class="min-w-0 p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-3">
        <div class="flex items-start justify-between gap-2">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-1.5">
              <h3 class="text-sm font-bold text-[var(--text-primary)]">{item.name}</h3>
              <span
                class="px-1.5 py-0.5 rounded-md text-[10px] font-bold uppercase tracking-wide
                  {item.rule_type === 'min'
                    ? 'bg-[var(--zest)] text-[var(--on-zest)]'
                    : 'bg-[var(--bg-surface)] text-[var(--text-muted)] border border-[var(--border-subtle)]'}"
              >
                {item.rule_type === 'min' ? 'Min' : 'Maks'}
              </span>
            </div>
            <p class="text-[11px] text-[var(--text-muted)] mt-0.5">
              Target: <strong class="num text-[var(--text-primary)]">{formatRupiah(item.target, dm.hideAmounts)}</strong>
            </p>
          </div>

          <div class="flex items-center gap-1 shrink-0">
            <label for={`alloc-pct-${item.id}`} class="sr-only">Persen {item.name}</label>
            <input
              id={`alloc-pct-${item.id}`}
              type="number"
              min="0"
              max="100"
              step="1"
              value={draftAllocations[idx]?.pct ?? item.pct}
              oninput={(e) => updatePct(idx, e.currentTarget.value)}
              class="input-control !min-h-[38px] !w-[68px] !px-2 text-right num text-sm font-bold"
            />
            <span class="text-xs font-bold text-[var(--text-muted)]">%</span>
          </div>
        </div>

        <!-- Progress bar & Status -->
        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2 text-xs">
            <span class="num font-semibold text-[var(--text-secondary)]">
              {formatRupiah(item.realized, dm.hideAmounts)}
              {#if item.rule_type === 'min'}
                disisihkan
              {:else}
                terpakai
              {/if}
            </span>
            <span class="px-2 py-0.5 rounded-full text-[10px] font-bold num {tone.chip}">
              {computed.baseSalary > 0 ? `${item.status.pct}%` : '0%'}
            </span>
          </div>

          <div
            class="h-2.5 rounded-full bg-[var(--bg-subtle)] overflow-hidden"
            role="progressbar"
            aria-valuenow={barFill}
            aria-valuemin="0"
            aria-valuemax="100"
            aria-label={`Realisasi ${item.name}`}
          >
            <div
              class="h-full rounded-full transition-all duration-300"
              style="width: {barFill}%; background-color: {tone.bar};"
            ></div>
          </div>

          <p class="text-[11px] text-[var(--text-muted)]">
            {item.status.label}
            {#if item.id === 'alloc_darurat' || item.rule_type === 'min'}
              · termasuk setoran Celengan Impian {formatRupiah(item.goal_deposits, dm.hideAmounts)}
            {/if}
          </p>
        </div>

        <!-- Mapped Category Chips -->
        <div class="flex flex-wrap gap-1.5 pt-1">
          {#if item.category_ids.length === 0 && item.rule_type === 'min'}
            <span class="px-2 py-0.5 rounded-md text-[10px] font-medium bg-[var(--bg-surface)] text-[var(--text-muted)] border border-dashed border-[var(--border-subtle)]">
              Otomatis dari Celengan Impian
            </span>
          {/if}
          {#each item.category_ids as cid (cid)}
            <button
              type="button"
              onclick={() => removeCategoryFromBucket(cid)}
              title="Keluarkan kategori dari pos ini"
              class="inline-flex items-center gap-1 px-2 py-0.5 rounded-md text-[11px] font-semibold bg-[var(--bg-surface)] border border-[var(--border-subtle)] hover:border-[var(--secondary)] text-[var(--text-secondary)]"
            >
              <span>{catDisplayName(cid)}</span>
              <span aria-hidden="true" class="text-[var(--text-muted)]">×</span>
            </button>
          {/each}
        </div>
      </div>
    {/each}
  </div>

  <!-- Unmapped Categories ("Belum masuk pos") + Toggle Bucket Mapper -->
  <div class="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2 min-w-0">
        <h3 class="text-xs font-bold uppercase tracking-wide text-[var(--text-secondary)]">Pemetaan Kategori</h3>
        {#if computed.unmappedCategories.length > 0}
          <span class="px-2 py-0.5 rounded-full text-[11px] font-bold bg-[var(--accent-soft)] text-[var(--on-accent-soft)]">
            {computed.unmappedCategories.length} Belum masuk pos
          </span>
        {:else}
          <span class="px-2 py-0.5 rounded-full text-[11px] font-bold bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
            Semua kategori terpetakan
          </span>
        {/if}
      </div>

      <button
        type="button"
        onclick={() => (showMapping = !showMapping)}
        aria-expanded={showMapping}
        class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[34px]"
      >
        {showMapping ? 'Ringkas Pemetaan' : 'Atur Semua Kategori'}
      </button>
    </div>

    {#if computed.unmappedCategories.length > 0}
      <div class="space-y-2">
        {#each computed.unmappedCategories as cat (cat.id)}
          <div class="flex flex-wrap items-center justify-between gap-2 px-3 py-2 rounded-xl bg-[var(--bg-low)] border border-dashed border-[var(--border-strong)]">
            <div class="min-w-0 flex flex-wrap items-center gap-2">
              <span class="text-xs font-bold text-[var(--text-primary)]">{cat.displayName}</span>
              <span class="px-1.5 py-0.5 rounded text-[10px] font-semibold bg-[var(--accent-soft)] text-[var(--on-accent-soft)]">
                Belum masuk pos
              </span>
              {#if cat.spent > 0}
                <span class="text-[11px] num text-[var(--text-muted)]">{formatRupiah(cat.spent, dm.hideAmounts)}</span>
              {/if}
            </div>
            <label for={`map-un-${cat.id}`} class="sr-only">Pilih pos untuk {cat.displayName}</label>
            <select
              id={`map-un-${cat.id}`}
              class="input-control !min-h-[36px] !py-1 !px-2.5 text-xs font-semibold"
              value=""
              onchange={(e) => {
                if (e.currentTarget.value) assignCategoryToBucket(cat.id, e.currentTarget.value);
              }}
            >
              <option value="">Masukkan ke pos...</option>
              {#each draftAllocations as a}
                <option value={a.id}>{a.name}</option>
              {/each}
            </select>
          </div>
        {/each}
      </div>
    {/if}

    {#if showMapping}
      <div transition:slide={{ duration: 180 }} class="grid sm:grid-cols-2 gap-2 pt-2 border-t border-[var(--border-subtle)]">
        {#each dm.categories.filter((c) => c.type === 'expense') as cat (cat.id)}
          {@const currentOwner = draftAllocations.find((a) => a.category_ids.includes(cat.id))?.id || ''}
          <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-[var(--bg-low)]">
            <span class="text-xs font-medium truncate">{formatCategoryTitle(cat.name)}</span>
            <label for={`map-all-${cat.id}`} class="sr-only">Pos untuk {cat.name}</label>
            <select
              id={`map-all-${cat.id}`}
              value={currentOwner}
              onchange={(e) => {
                const v = e.currentTarget.value;
                if (v) assignCategoryToBucket(cat.id, v);
                else removeCategoryFromBucket(cat.id);
              }}
              class="input-control !min-h-[34px] !py-0.5 !px-2 text-[11px] font-semibold max-w-[165px]"
            >
              <option value="">Belum masuk pos</option>
              {#each draftAllocations as a}
                <option value={a.id}>{a.short_name}</option>
              {/each}
            </select>
          </div>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Optional Apply to Anggaran Bulanan with Brief Confirmation -->
  <div class="flex flex-wrap items-center justify-between gap-3 pt-1">
    <p class="text-xs text-[var(--text-muted)]">
      Ingin menyinkronkan target pos ini langsung ke batas kategori di <strong>Anggaran Bulanan</strong>?
    </p>
    <button
      type="button"
      disabled={computed.baseSalary <= 0 || !computed.isValidPct || distributionPreview.length === 0}
      onclick={() => (showApplyConfirm = !showApplyConfirm)}
      class="btn-secondary !min-h-[40px] text-xs shrink-0"
    >
      <Icon name="check" size={15} />
      <span>Terapkan ke Anggaran Bulanan</span>
    </button>
  </div>

  {#if showApplyConfirm}
    <div
      transition:slide={{ duration: 180 }}
      class="rounded-2xl border border-[var(--primary)] bg-[var(--primary-soft)]/40 p-4 space-y-3"
      role="region"
      aria-label="Konfirmasi penerapan ke Anggaran Bulanan"
    >
      <p class="text-xs font-bold text-[var(--text-primary)]">
        Konfirmasi pembaruan {distributionPreview.length} batas anggaran kategori (dibagi proporsional terhadap anggaran lama atau merata bila masih Rp 0):
      </p>
      <div class="grid sm:grid-cols-2 gap-1.5 text-xs">
        {#each distributionPreview as u (u.category_id)}
          <div class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <span class="font-medium truncate">{u.name}</span>
            <span class="num font-bold text-[var(--primary)] shrink-0">{formatRupiah(u.new_budget, dm.hideAmounts)}</span>
          </div>
        {/each}
      </div>
      <div class="flex flex-wrap justify-end gap-2">
        <button type="button" onclick={() => (showApplyConfirm = false)} class="btn-secondary !min-h-[38px] text-xs">
          Batal
        </button>
        <button type="button" disabled={applying} onclick={confirmApplyToBudgets} class="btn-primary !min-h-[38px] text-xs">
          {applying ? 'Menerapkan...' : 'Ya, Terapkan Sekarang'}
        </button>
      </div>
    </div>
  {/if}
</section>
