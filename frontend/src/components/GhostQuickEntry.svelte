<script>
  import {
    dm,
    activeApi,
    refreshAll,
    learnTxCorrection,
    triggerMascotReaction,
    toast,
  } from '../lib/store.svelte.js';
  import { parseQuickEntryText, findGhostCompletion } from '../lib/format.js';
  import { classifyTransaction } from '../lib/smart-classifier.js';
  import Icon from './Icon.svelte';

  let rawText = $state('');
  let saving = $state(false);
  let inputEl = $state(null);

  const learnedNames = $derived(
    Object.values(dm.classifierMemory?.merchants || {})
      .flatMap((typesObj) => Object.values(typesObj || {}))
      .map((entry) => entry?.cleanMerchant)
      .filter(Boolean)
  );

  const ghost = $derived(findGhostCompletion(rawText, learnedNames));
  const parsed = $derived(parseQuickEntryText(rawText));

  const prediction = $derived.by(() => {
    if (!parsed.note || parsed.note.length < 2) return null;
    const res = classifyTransaction(
      {
        date: new Date().toISOString().slice(0, 10),
        type: parsed.type,
        amount: parsed.amount,
        note: parsed.note,
      },
      {
        rules: dm.rules,
        categories: dm.categories,
        memory: dm.classifierMemory,
        accounts: dm.accounts,
        bills: dm.bills,
        settings: dm.settings,
      }
    );
    const cat = dm.categories.find((c) => c.id === res.category_id);
    return cat ? { ...res, categoryName: cat.name } : null;
  });

  function acceptGhost() {
    if (!ghost) return false;
    const prefix = rawText.startsWith('+') ? '+' : rawText.startsWith('-') ? '-' : '';
    rawText = `${prefix}${ghost.fullMatch} `;
    return true;
  }

  function handleKeyDown(e) {
    if (e.key === 'Tab' && ghost) {
      e.preventDefault();
      acceptGhost();
    } else if (e.key === 'ArrowRight' && ghost && e.currentTarget.selectionStart === rawText.length) {
      e.preventDefault();
      acceptGhost();
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    if (!parsed.amount || parsed.amount <= 0) {
      toast('Tuliskan nominal angka di baris cepat, contoh: kopi 25000', 'error');
      return;
    }
    const acc = dm.accounts[0];
    if (!acc) return;

    saving = true;
    try {
      const catId = prediction?.category_id
        || dm.categories.find((c) => c.type === parsed.type)?.id
        || '';
      const cleanNote = parsed.note || (parsed.type === 'income' ? 'Pemasukan Cepat' : 'Catatan Cepat');

      await activeApi().createTransaction({
        type: parsed.type,
        amount: parsed.amount,
        date: new Date().toISOString().slice(0, 10),
        account_id: acc.id,
        to_account_id: '',
        category_id: catId,
        note: cleanNote,
      });
      if (cleanNote && catId) {
        await learnTxCorrection(cleanNote, '', catId, parsed.type, parsed.amount);
      }
      await refreshAll();
      triggerMascotReaction();
      toast(`Tercatat: ${cleanNote} (Rp ${parsed.formattedAmount})`, 'success');
      rawText = '';
    } catch (err) {
      toast(err.message || 'Gagal mencatat transaksi cepat.', 'error');
    } finally {
      saving = false;
    }
  }
</script>

<section data-tour="quick-entry" class="card-surface p-4 sm:p-5 space-y-2.5" aria-label="Catat cepat dengan ghost input">
  <form onsubmit={handleSubmit} class="flex flex-col sm:flex-row items-stretch sm:items-center gap-2.5">
    <div class="relative flex-1 min-w-0">
      <label for="ghost-quick-input" class="sr-only">Catat transaksi cepat dengan ghost auto-complete</label>

      <!-- Synchronized transparent ghost suggestion layer behind caret -->
      <div
        aria-hidden="true"
        class="pointer-events-none absolute inset-0 flex items-center px-3.5 text-sm sm:text-base font-medium whitespace-pre overflow-hidden"
      >
        <span class="text-transparent">{rawText}</span>{#if ghost}<span class="text-[var(--text-muted)] opacity-55">{ghost.suffix}</span>{/if}
      </div>

      <input
        bind:this={inputEl}
        id="ghost-quick-input"
        type="text"
        autocomplete="off"
        bind:value={rawText}
        onkeydown={handleKeyDown}
        placeholder="Catat cepat (contoh: kopi 25000 atau +gaji 5000000)"
        class="input-control w-full !bg-transparent relative z-10 !px-3.5 text-sm sm:text-base font-medium"
      />
    </div>

    <button
      type="submit"
      disabled={saving || parsed.amount <= 0}
      class="btn-zest shrink-0 !min-h-[44px]"
    >
      <Icon name="plus" size={16} />
      <span>{saving ? 'Menyimpan...' : 'Catat Cepat'}</span>
    </button>
  </form>

  <!-- Live Ghost Preview Strip (formatted 1.000 + smart category + Tab hint) -->
  <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-[var(--text-muted)] px-1">
    <div class="flex flex-wrap items-center gap-2">
      {#if ghost}
        <button
          type="button"
          onclick={acceptGhost}
          class="px-2 py-0.5 rounded-md bg-[var(--bg-low)] border border-[var(--border-subtle)] text-[var(--text-primary)] font-semibold"
        >
          Tekan Tab: {ghost.fullMatch}
        </button>
      {/if}
      {#if parsed.amount > 0}
        <span class="px-2.5 py-0.5 rounded-full font-bold num {parsed.type === 'income' ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}">
          {parsed.type === 'income' ? '+' : '-'}Rp {parsed.formattedAmount}
        </span>
      {/if}
      {#if prediction}
        <span class="px-2.5 py-0.5 rounded-full font-semibold bg-[var(--zest-soft)] text-[var(--on-zest-soft)]">
          Kategori: {prediction.categoryName}
        </span>
      {/if}
      {#if !ghost && parsed.amount === 0 && !prediction}
        <span>Ketik nama &amp; angka (otomatis terformat 1.000). Awali tanda + untuk pemasukan.</span>
      {/if}
    </div>
  </div>
</section>
