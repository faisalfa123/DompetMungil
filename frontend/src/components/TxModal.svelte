<script>
  import { onMount, untrack } from 'svelte';
  import {
    dm,
    activeApi,
    closeTxModal,
    refreshAll,
    learnTxCorrection,
    triggerMascotReaction,
    toast,
  } from '../lib/store.svelte.js';
  import { classifyTransaction } from '../lib/smart-classifier.js';
  import { findGhostCompletion } from '../lib/format.js';
  import RupiahInput from './RupiahInput.svelte';
  import Icon from './Icon.svelte';

  const existing = $derived(dm.txModal.tx);

  let txType = $state('expense');
  let amount = $state(0);
  let date = $state(new Date().toISOString().slice(0, 10));
  let accountId = $state('');
  let toAccountId = $state('');
  let categoryId = $state('');
  let note = $state('');
  let saving = $state(false);
  let errMsg = $state('');
  let userPickedCategory = $state(false);

  const learnedNames = $derived(
    Object.values(dm.classifierMemory?.merchants || {})
      .flatMap((typesObj) => Object.values(typesObj || {}))
      .map((entry) => entry?.cleanMerchant)
      .filter(Boolean)
  );

  const noteGhost = $derived(findGhostCompletion(note, learnedNames));

  $effect(() => {
    const isOpen = dm.txModal.open;
    const currentTx = dm.txModal.tx;
    const presetType = dm.txModal.presetType || 'expense';
    const presetDate = dm.txModal.presetDate || '';
    if (!isOpen) return;

    untrack(() => {
      if (currentTx) {
        txType = currentTx.type || 'expense';
        amount = Math.round(Number(currentTx.amount) || 0);
        date = currentTx.date || new Date().toISOString().slice(0, 10);
        accountId = currentTx.account_id || dm.accounts[0]?.id || '';
        toAccountId = currentTx.to_account_id || '';
        categoryId = currentTx.category_id || '';
        note = currentTx.note || '';
        userPickedCategory = true;
      } else {
        txType = presetType;
        amount = 0;
        date = presetDate || new Date().toISOString().slice(0, 10);
        accountId = dm.accounts[0]?.id || '';
        toAccountId = dm.accounts[1]?.id || dm.accounts[0]?.id || '';
        const catType = presetType === 'income' ? 'income' : 'expense';
        const firstCat = dm.categories.find((c) => c.type === catType);
        categoryId = firstCat?.id || '';
        note = '';
        userPickedCategory = false;
      }
      errMsg = '';
    });
  });

  const filteredCategories = $derived(
    dm.categories.filter((c) => c.type === (txType === 'income' ? 'income' : 'expense'))
  );

  const smartSuggestion = $derived.by(() => {
    if (txType === 'transfer' || note.trim().length < 3) return null;
    const res = classifyTransaction(
      { date, type: txType, amount: Number(amount) || 0, note },
      {
        rules: dm.rules,
        categories: dm.categories,
        memory: dm.classifierMemory,
        accounts: dm.accounts,
        bills: dm.bills,
        settings: dm.settings,
        sourceAccountId: accountId,
      }
    );
    return res.tier !== 'low' ? res : null;
  });

  $effect(() => {
    if (!userPickedCategory && smartSuggestion && smartSuggestion.category_id) {
      categoryId = smartSuggestion.category_id;
    }
  });

  function switchType(nextType) {
    txType = nextType;
    userPickedCategory = false;
    if (nextType !== 'transfer') {
      const match = dm.categories.find((c) => c.type === nextType);
      if (match) categoryId = match.id;
    }
  }

  function acceptNoteGhost() {
    if (!noteGhost) return;
    note = noteGhost.fullMatch;
  }

  function handleNoteKeyDown(e) {
    if (e.key === 'Tab' && noteGhost) {
      e.preventDefault();
      acceptNoteGhost();
    } else if (e.key === 'ArrowRight' && noteGhost && e.currentTarget.selectionStart === note.length) {
      e.preventDefault();
      acceptNoteGhost();
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    const numAmt = Number(amount);
    if (!numAmt || numAmt <= 0) {
      errMsg = 'Masukkan nominal lebih dari Rp 0.';
      return;
    }
    if (txType === 'transfer' && accountId === toAccountId) {
      errMsg = 'Dompet asal dan tujuan transfer harus berbeda.';
      return;
    }
    saving = true;
    errMsg = '';
    try {
      const payload = {
        type: txType,
        amount: numAmt,
        date,
        account_id: accountId,
        to_account_id: txType === 'transfer' ? toAccountId : '',
        category_id: txType === 'transfer' ? '' : categoryId,
        note: note.trim(),
      };
      if (existing) {
        await activeApi().updateTransaction({ ...payload, id: existing.id, client_tx_id: existing.client_tx_id });
        if (existing.category_id !== categoryId && txType !== 'transfer' && note.trim()) {
          await learnTxCorrection(note, existing.category_id, categoryId, txType, numAmt);
        }
        toast('Transaksi diperbarui.', 'success');
      } else {
        await activeApi().createTransaction(payload);
        if (txType !== 'transfer' && note.trim() && categoryId) {
          await learnTxCorrection(note, '', categoryId, txType, numAmt);
        }
        toast('Transaksi dicatat.', 'success');
      }
      await refreshAll();
      triggerMascotReaction();
      closeTxModal();
    } catch (err) {
      errMsg = err.message || 'Gagal menyimpan transaksi.';
    } finally {
      saving = false;
    }
  }

  onMount(() => {
    const onKey = (e) => {
      if (e.key === 'Escape' && dm.txModal.open) closeTxModal();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  });
</script>

{#if dm.txModal.open}
  <div
    class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-0 sm:p-4 bg-black/50"
    role="presentation"
    onclick={(e) => { if (e.target === e.currentTarget) closeTxModal(); }}
  >
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="tx-modal-title"
      class="w-full sm:max-w-lg rounded-t-3xl sm:rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] p-5 sm:p-6 max-h-[92vh] overflow-y-auto"
      style="box-shadow: var(--shadow-modal);"
    >
      <div class="flex items-center justify-between gap-3 mb-4">
        <h2 id="tx-modal-title" class="text-lg font-bold">
          {existing ? 'Ubah Transaksi' : 'Catat Transaksi Baru'}
        </h2>
        <button
          type="button"
          onclick={closeTxModal}
          aria-label="Tutup dialog transaksi"
          class="w-11 h-11 rounded-xl flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--bg-low)]"
        >
          <Icon name="close" size={20} />
        </button>
      </div>

      <!-- Transaction Type Switcher -->
      <div class="relative z-10 grid grid-cols-3 gap-1.5 p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] mb-5" role="tablist" aria-label="Jenis transaksi">
        <button
          type="button"
          role="tab"
          aria-selected={txType === 'expense'}
          onclick={() => switchType('expense')}
          class="min-h-[44px] rounded-lg text-xs sm:text-sm font-bold transition-colors active:scale-[0.98]
            {txType === 'expense' ? 'bg-[var(--secondary)] text-[var(--on-secondary)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'}"
        >
          Pengeluaran
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={txType === 'income'}
          onclick={() => switchType('income')}
          class="min-h-[44px] rounded-lg text-xs sm:text-sm font-bold transition-colors active:scale-[0.98]
            {txType === 'income' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'}"
        >
          Pemasukan
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={txType === 'transfer'}
          onclick={() => switchType('transfer')}
          class="min-h-[44px] rounded-lg text-xs sm:text-sm font-bold transition-colors active:scale-[0.98]
            {txType === 'transfer' ? 'bg-[var(--zest)] text-[var(--on-zest)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'}"
        >
          Transfer
        </button>
      </div>

      <form onsubmit={handleSubmit} class="space-y-4">
        <!-- Ghost Numeric Input with live 1.000 formatting -->
        <div>
          <label for="tx-amount" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Nominal (Otomatis 1.000)</label>
          <RupiahInput id="tx-amount" variant="ghost" bind:value={amount} required showQuickChips />
        </div>

        <div class="grid sm:grid-cols-2 gap-3">
          <div>
            <label for="tx-date" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Tanggal</label>
            <input id="tx-date" type="date" required class="input-control w-full" bind:value={date} />
          </div>
          <div>
            <label for="tx-acc" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
              {txType === 'transfer' ? 'Dari Dompet' : 'Dompet / Rekening'}
            </label>
            <select id="tx-acc" class="input-control w-full" bind:value={accountId}>
              {#each dm.accounts as acc}
                <option value={acc.id}>{acc.name}</option>
              {/each}
            </select>
          </div>
        </div>

        <div>
          <label for="tx-note" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Catatan / Nama Merchant</label>
          <div class="relative">
            <div
              aria-hidden="true"
              class="pointer-events-none absolute inset-0 flex items-center px-3 text-[0.9375rem] whitespace-pre overflow-hidden"
            >
              <span class="text-transparent">{note}</span>{#if noteGhost}<span class="text-[var(--text-muted)] opacity-55">{noteGhost.suffix}</span>{/if}
            </div>
            <input
              id="tx-note"
              type="text"
              autocomplete="off"
              class="input-control w-full !bg-transparent relative z-10"
              bind:value={note}
              onkeydown={handleNoteKeyDown}
              placeholder="Contoh: Kopi Kenangan, Token PLN, Warung Soto"
            />
          </div>
          <div class="flex flex-wrap items-center gap-2 mt-1.5">
            {#if noteGhost}
              <button
                type="button"
                onclick={acceptNoteGhost}
                class="text-[11px] font-semibold px-2 py-0.5 rounded-md bg-[var(--bg-low)] border border-[var(--border-subtle)]"
              >
                Tekan Tab: {noteGhost.fullMatch}
              </button>
            {/if}
            {#if smartSuggestion}
              {@const sugCat = dm.categories.find((c) => c.id === smartSuggestion.category_id)}
              {#if sugCat}
                <p class="text-xs text-[var(--primary)] font-semibold">
                  Saran Pemilah: <strong>{sugCat.name}</strong> ({smartSuggestion.reason})
                </p>
              {/if}
            {/if}
          </div>
        </div>

        {#if txType === 'transfer'}
          <div>
            <label for="tx-to-acc" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Ke Dompet</label>
            <select id="tx-to-acc" class="input-control w-full" bind:value={toAccountId}>
              {#each dm.accounts as acc}
                <option value={acc.id}>{acc.name}</option>
              {/each}
            </select>
          </div>
        {:else}
          <div>
            <label for="tx-cat" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Kategori</label>
            <select
              id="tx-cat"
              class="input-control w-full"
              bind:value={categoryId}
              onchange={() => (userPickedCategory = true)}
            >
              {#each filteredCategories as cat}
                <option value={cat.id}>{cat.name}</option>
              {/each}
            </select>
          </div>
        {/if}

        {#if errMsg}
          <p class="text-sm font-semibold text-[var(--secondary)]" role="alert">{errMsg}</p>
        {/if}

        <div class="flex justify-end gap-2.5 pt-2">
          <button type="button" onclick={closeTxModal} class="btn-secondary">Batal</button>
          <button type="submit" disabled={saving} class="btn-primary">
            {saving ? 'Menyimpan...' : (existing ? 'Simpan Perubahan' : 'Simpan Transaksi')}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}
