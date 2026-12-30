<script>
  import { slide } from 'svelte/transition';
  import {
    dm,
    activeApi,
    formatRupiah,
    formatShortDate,
    refreshAll,
    learnTxCorrection,
    triggerMascotReaction,
    navigate,
    toast,
  } from '../lib/store.svelte.js';
  import {
    INDONESIAN_BANKS,
    parseUploadedFile,
    detectHeaderAndColumns,
    extractTransactionsFromTable,
    parseRawTextMutasi,
  } from '../lib/bank-parser.js';
  import { SAMPLE_STATEMENT_TEXT } from '../lib/smart-classifier.js';
  import Icon from '../components/Icon.svelte';
  import MascotCompanion from '../components/MascotCompanion.svelte';

  let sourceTab = $state('file'); // 'file' | 'paste'
  let bankId = $state('auto');
  let targetAccountId = $state('');
  let pasteText = $state('');
  let fileName = $state('');
  let rawRows = $state(null);
  let mapping = $state(null);
  let showMapper = $state(false);
  let needsPdfPassword = $state(false);
  let pendingFile = $state(null);
  let pdfPassword = $state('');
  let busy = $state(false);
  let errorMsg = $state('');
  let statusMsg = $state('');
  let lastImportResult = $state(null);

  let parsedItems = $state([]);
  let reviewTab = $state('all'); // 'all' | 'review' | 'high' | 'transfer' | 'duplicate'
  let batchPropagateHint = $state(null); // { merchantKey, cleanMerchant, txType, categoryId, count }

  $effect(() => {
    if (!targetAccountId && dm.accounts.length > 0) {
      const bank = dm.accounts.find((a) => a.type === 'bank') || dm.accounts[0];
      targetAccountId = bank.id;
    }
  });

  function buildContext() {
    return {
      existingIds: new Set(dm.transactions.map((t) => t.client_tx_id).filter(Boolean)),
      rules: dm.rules,
      categories: dm.categories,
      memory: dm.classifierMemory,
      accounts: dm.accounts,
      bills: dm.bills,
      settings: dm.settings,
      sourceAccountId: targetAccountId,
      existingTxs: dm.transactions,
    };
  }

  async function processFile(file, password = '') {
    if (!file) return;
    busy = true;
    errorMsg = '';
    statusMsg = '';
    needsPdfPassword = false;
    batchPropagateHint = null;
    lastImportResult = null;
    fileName = file.name;

    try {
      const parsed = await parseUploadedFile(file, password);
      if (parsed.detectedBank && parsed.detectedBank !== 'auto') {
        bankId = parsed.detectedBank;
      }

      const ctx = buildContext();
      if (parsed.fallbackYear) ctx.fallbackYear = parsed.fallbackYear;

      if (parsed.kind === 'table') {
        rawRows = parsed.rows;
        mapping = detectHeaderAndColumns(parsed.rows, bankId);
        parsedItems = await extractTransactionsFromTable(parsed.rows, mapping, ctx);
      } else {
        rawRows = null;
        mapping = null;
        parsedItems = await parseRawTextMutasi(parsed.text, ctx);
      }

      if (parsedItems.length === 0) {
        errorMsg = 'Tidak ada baris mutasi valid yang terbaca. Coba periksa pemetaan kolom atau tempel teks mutasi secara langsung.';
        if (rawRows) showMapper = true;
      } else {
        statusMsg = `Berhasil membaca ${parsedItems.length} baris mutasi dari ${file.name}.`;
        const needsCheck = parsedItems.filter((x) => !x.duplicate && x.tier !== 'high').length;
        reviewTab = needsCheck > 0 ? 'review' : 'all';
      }
    } catch (err) {
      if (err?.name === 'PasswordException' || String(err?.message || '').toLowerCase().includes('password')) {
        needsPdfPassword = true;
        pendingFile = file;
        errorMsg = 'File PDF ini dilindungi kata sandi. Masukkan sandi PDF e-Statement Anda (umumnya tanggal lahir DDMMYYYY).';
      } else {
        errorMsg = err.message || 'Gagal memproses file mutasi.';
      }
    } finally {
      busy = false;
    }
  }

  async function reExtractWithManualMapping() {
    if (!rawRows || !mapping) return;
    busy = true;
    errorMsg = '';
    try {
      parsedItems = await extractTransactionsFromTable(rawRows, mapping, buildContext());
      statusMsg = `Pemetaan kolom diterapkan (${parsedItems.length} transaksi).`;
    } catch (err) {
      errorMsg = err.message || 'Gagal memetakan ulang kolom.';
    } finally {
      busy = false;
    }
  }

  async function parsePaste(textOverride = '') {
    const src = (textOverride || pasteText).trim();
    if (!src) {
      errorMsg = 'Tempel teks mutasi terlebih dahulu.';
      return;
    }
    busy = true;
    errorMsg = '';
    statusMsg = '';
    batchPropagateHint = null;
    lastImportResult = null;
    try {
      parsedItems = await parseRawTextMutasi(src, buildContext());
      if (parsedItems.length === 0) {
        errorMsg = 'Format teks tidak mengenali tanggal dan nominal mutasi. Pastikan tiap baris memiliki tanggal, keterangan, dan nominal.';
      } else {
        statusMsg = `Berhasil memilah ${parsedItems.length} transaksi dari teks mutasi.`;
        const needsCheck = parsedItems.filter((x) => !x.duplicate && x.tier !== 'high').length;
        reviewTab = needsCheck > 0 ? 'review' : 'all';
      }
    } catch (err) {
      errorMsg = err.message || 'Gagal membaca teks mutasi.';
    } finally {
      busy = false;
    }
  }

  async function loadSampleMutasi() {
    sourceTab = 'paste';
    pasteText = SAMPLE_STATEMENT_TEXT;
    fileName = 'contoh_mutasi_des_2026.txt';
    await parsePaste(SAMPLE_STATEMENT_TEXT);
  }

  async function handleRowCategoryChange(idx, newCatId) {
    const row = parsedItems[idx];
    if (!row || !newCatId) return;
    const oldCatId = row.category_id;
    row.category_id = newCatId;
    row.tier = 'high';
    row.confidence = 0.99;
    row.reason = 'Dikonfirmasi oleh Anda & dipelajari otomatis';
    parsedItems = [...parsedItems];

    await learnTxCorrection(row.note, oldCatId, newCatId, row.type, row.amount);

    const sameMerchantCount = parsedItems.filter(
      (x, i) => i !== idx && !x.duplicate && x.type === row.type && x.merchantKey === row.merchantKey && x.category_id !== newCatId
    ).length;

    if (sameMerchantCount > 0) {
      batchPropagateHint = {
        merchantKey: row.merchantKey,
        cleanMerchant: row.cleanMerchant,
        txType: row.type,
        categoryId: newCatId,
        count: sameMerchantCount,
      };
    } else {
      batchPropagateHint = null;
    }
  }

  function applyBatchPropagation() {
    if (!batchPropagateHint) return;
    const { merchantKey, txType, categoryId, cleanMerchant } = batchPropagateHint;
    let applied = 0;
    parsedItems = parsedItems.map((row) => {
      if (!row.duplicate && row.type === txType && row.merchantKey === merchantKey && row.category_id !== categoryId) {
        applied++;
        return {
          ...row,
          category_id: categoryId,
          tier: 'high',
          confidence: 0.99,
          reason: `Diseragamkan ke kategori "${cleanMerchant}"`,
        };
      }
      return row;
    });
    batchPropagateHint = null;
    toast(`${applied} transaksi "${cleanMerchant}" ikut diperbarui.`, 'success');
  }

  function toggleRowType(idx, nextType) {
    const row = parsedItems[idx];
    if (!row) return;
    row.type = nextType;
    if (nextType === 'transfer') {
      if (!row.to_account_id) {
        const otherAcc = dm.accounts.find((a) => a.id !== targetAccountId);
        row.to_account_id = otherAcc?.id || '';
      }
      row.reason = 'Pindah dana antar-dompet sendiri (tidak dihitung sebagai pengeluaran)';
    } else {
      const cat = dm.categories.find((c) => c.type === nextType);
      if (cat) row.category_id = cat.id;
    }
    parsedItems = [...parsedItems];
  }

  async function confirmImport() {
    const chosen = parsedItems.filter((x) => x.selected);
    if (chosen.length === 0) {
      toast('Pilih minimal satu transaksi untuk disimpan.', 'error');
      return;
    }
    busy = true;
    errorMsg = '';
    try {
      const batch = chosen.map((x) => ({
        client_tx_id: x.client_tx_id,
        account_id: targetAccountId,
        to_account_id: x.type === 'transfer' ? (x.to_account_id || '') : '',
        category_id: x.type === 'transfer' ? '' : x.category_id,
        type: x.type,
        amount: x.amount,
        date: x.date,
        note: x.cleanMerchant && x.cleanMerchant !== 'Transaksi Bank' ? x.cleanMerchant : x.note,
      }));
      const res = await activeApi().syncBatch(batch);
      await refreshAll();
      triggerMascotReaction();
      const dupesSkipped = parsedItems.filter((x) => x.duplicate).length;
      lastImportResult = {
        savedCount: Number(res?.synced_count ?? res?.inserted ?? chosen.length),
        skippedCount: Number(res?.skipped_count ?? res?.skipped ?? dupesSkipped),
        walletName: selectedWalletName,
        fileName: fileName || 'Teks mutasi',
      };
      toast(res.message || `${chosen.length} transaksi berhasil diimpor.`, 'success');
      parsedItems = [];
      statusMsg = res.message || `${chosen.length} transaksi disimpan.`;
    } catch (err) {
      errorMsg = err.message || 'Gagal menyimpan hasil impor.';
    } finally {
      busy = false;
    }
  }

  const counts = $derived.by(() => {
    let ready = 0;
    let needsReview = 0;
    let transfers = 0;
    let dupes = 0;
    for (const x of parsedItems) {
      if (x.duplicate) dupes++;
      else {
        if (x.selected) ready++;
        if (x.tier !== 'high') needsReview++;
        if (x.type === 'transfer') transfers++;
      }
    }
    return { ready, needsReview, transfers, dupes };
  });

  const visibleItems = $derived.by(() => {
    return parsedItems
      .map((item, idx) => ({ item, idx }))
      .filter(({ item }) => {
        if (reviewTab === 'review') return !item.duplicate && item.tier !== 'high';
        if (reviewTab === 'high') return !item.duplicate && item.tier === 'high';
        if (reviewTab === 'transfer') return !item.duplicate && item.type === 'transfer';
        if (reviewTab === 'duplicate') return item.duplicate;
        return true;
      });
  });

  const selectedWalletName = $derived(dm.accounts.find((a) => a.id === targetAccountId)?.name || 'Dompet');
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Impor Mutasi Bank Cerdas</h1>
      <p class="text-sm text-[var(--text-muted)]">
        Unggah mutasi CSV, Excel, atau PDF e-Statement. Pemilah lokal otomatis mengenali merchant, tagihan, dan transfer antar-dompet sendiri.
      </p>
    </div>
    <span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-xs font-semibold bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
      <Icon name="lock" size={14} />
      <span>100% Lokal &amp; Privat</span>
    </span>
  </div>

  <MascotCompanion mascotId={dm.mascot} activeTab="import" variant="strip" />

  <!-- Top Workbench: Source + Preview Summary -->
  <div class="grid lg:grid-cols-5 gap-5 items-start">
    <!-- Panel 1: Bank Profile + File/Paste Source -->
    <section data-tour="import-panel" class="lg:col-span-3 min-w-0 card-surface p-4 sm:p-6 space-y-4 overflow-hidden" aria-label="Pilih bank dan unggah mutasi">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-base sm:text-lg font-bold">1. Sumber Bank &amp; File Mutasi</h2>
        <button type="button" onclick={loadSampleMutasi} class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px]">
          Muat Contoh Mutasi Bank
        </button>
      </div>

      <!-- Quick Bank Chips -->
      <div class="flex flex-wrap gap-1.5" role="group" aria-label="Pilihan bank Indonesia">
        {#each INDONESIAN_BANKS as b}
          <button
            type="button"
            onclick={() => (bankId = b.id)}
            aria-pressed={bankId === b.id}
            class="px-3 min-h-[36px] rounded-full text-xs font-semibold border transition-colors
              {bankId === b.id
                ? 'bg-[var(--primary)] text-[var(--on-primary)] border-[var(--primary)]'
                : 'bg-[var(--bg-low)] text-[var(--text-secondary)] border-[var(--border-subtle)] hover:border-[var(--border-strong)]'}"
          >
            {b.short}
          </button>
        {/each}
      </div>

      <div class="grid sm:grid-cols-2 gap-3 min-w-0">
        <div class="min-w-0">
          <label for="imp-wallet" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Masukkan ke Dompet / Rekening</label>
          <select id="imp-wallet" class="input-control w-full" bind:value={targetAccountId}>
            {#each dm.accounts as acc}
              <option value={acc.id}>{acc.name}</option>
            {/each}
          </select>
        </div>

        <div class="flex items-end min-w-0">
          <div class="grid grid-cols-2 w-full p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)]" role="tablist">
            <button
              type="button"
              role="tab"
              aria-selected={sourceTab === 'file'}
              onclick={() => (sourceTab = 'file')}
              class="min-h-[38px] rounded-lg text-xs font-semibold transition-colors
                {sourceTab === 'file' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] shadow-xs' : 'text-[var(--text-muted)]'}"
            >
              Unggah File
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={sourceTab === 'paste'}
              onclick={() => (sourceTab = 'paste')}
              class="min-h-[38px] rounded-lg text-xs font-semibold transition-colors
                {sourceTab === 'paste' ? 'bg-[var(--bg-surface)] text-[var(--text-primary)] shadow-xs' : 'text-[var(--text-muted)]'}"
            >
              Tempel Teks
            </button>
          </div>
        </div>
      </div>

      {#if sourceTab === 'file'}
        <div
          role="region"
          aria-label="Zona seret dan lepas file mutasi"
          ondragover={(e) => e.preventDefault()}
          ondrop={(e) => { e.preventDefault(); const f = e.dataTransfer?.files?.[0]; if (f) processFile(f); }}
          class="min-w-0 rounded-2xl border-2 border-dashed border-[var(--border-strong)] bg-[var(--bg-low)] p-4 sm:p-6 text-center space-y-3 overflow-hidden"
        >
          <div class="mx-auto w-12 h-12 rounded-2xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex items-center justify-center">
            <Icon name="upload" size={24} />
          </div>
          <div class="min-w-0">
            <p class="text-sm font-bold leading-snug">Seret file mutasi (.csv, .xlsx, .xls, .pdf) ke sini</p>
            <p class="text-xs text-[var(--text-muted)] mt-1 break-all [overflow-wrap:anywhere]">
              {fileName ? `File terakhir: ${fileName}` : 'Mendukung e-Statement PDF ber-password dan tetap jalan saat offline'}
            </p>
          </div>
          <div>
            <label for="imp-file" class="btn-primary !min-h-[42px] inline-flex max-w-full text-center">
              <Icon name="file" size={16} />
              <span>Pilih File dari Perangkat</span>
            </label>
            <input
              id="imp-file"
              type="file"
              accept=".csv,.tsv,.txt,.xlsx,.xls,.pdf"
              class="sr-only"
              onchange={(e) => { const f = e.currentTarget.files?.[0]; if (f) processFile(f); }}
            />
          </div>
        </div>

        {#if needsPdfPassword}
          <form
            onsubmit={(e) => { e.preventDefault(); if (pendingFile) processFile(pendingFile, pdfPassword); }}
            class="p-4 rounded-2xl bg-[var(--accent-soft)] border border-[var(--accent)] space-y-2.5"
          >
            <label for="imp-pdf-pw" class="block text-xs font-bold text-[var(--on-accent-soft)]">
              Masukkan Kata Sandi PDF e-Statement
            </label>
            <div class="flex flex-wrap gap-2">
              <input id="imp-pdf-pw" type="password" required class="input-control flex-1 min-w-[160px]" bind:value={pdfPassword} placeholder="Misal: DDMMYYYY" />
              <button type="submit" disabled={busy} class="btn-primary">Buka PDF</button>
            </div>
          </form>
        {/if}
      {:else}
        <div class="space-y-3 min-w-0">
          <label for="imp-paste" class="block text-xs font-semibold text-[var(--text-secondary)]">
            Tempel baris mutasi dari aplikasi m-banking atau e-wallet
          </label>
          <textarea
            id="imp-paste"
            rows="6"
            class="input-control w-full num text-xs sm:text-sm"
            bind:value={pasteText}
            placeholder="Contoh:&#10;04/12/2026 QRIS WARUNG BU SITI 38.000 DB&#10;06/12/2026 TARIK TUNAI ATM SPBU 500.000 DB"
          ></textarea>
          <button type="button" disabled={busy} onclick={() => parsePaste()} class="btn-primary w-full sm:w-auto">
            <Icon name="brain" size={16} />
            <span>{busy ? 'Menganalisis...' : 'Analisis & Pilah Teks Mutasi'}</span>
          </button>
        </div>
      {/if}

      {#if busy}
        <p class="text-sm font-medium text-[var(--text-secondary)]" aria-live="polite">Sedang membaca dan memilah setiap baris mutasi...</p>
      {/if}
      {#if statusMsg}
        <p class="text-sm font-semibold text-[var(--primary)] break-words" aria-live="polite">{statusMsg}</p>
      {/if}
      {#if errorMsg}
        <p class="text-sm font-semibold text-[var(--secondary)] break-words" role="alert">{errorMsg}</p>
      {/if}
    </section>

    <!-- Panel 2: Summary & Action (or Post-Import Success Card) -->
    <section class="lg:col-span-2 min-w-0 card-tonal p-4 sm:p-6 space-y-4 overflow-hidden" aria-label="Ringkasan hasil pemilahan">
      {#if lastImportResult && parsedItems.length === 0}
        <div class="rounded-2xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] p-4 sm:p-5 space-y-3 border border-[var(--primary)]/30">
          <div class="flex items-start gap-3">
            <span class="w-9 h-9 rounded-xl bg-[var(--primary)] text-[var(--on-primary)] flex items-center justify-center shrink-0">
              <Icon name="check" size={18} />
            </span>
            <div class="min-w-0">
              <h2 class="text-base font-bold leading-snug">{lastImportResult.savedCount} Transaksi Tersimpan</h2>
              <p class="text-xs opacity-90 break-words mt-0.5">
                Disimpan ke <strong>{lastImportResult.walletName}</strong> ({lastImportResult.skippedCount} duplikat dilewati).
              </p>
            </div>
          </div>
          <p class="text-[11px] opacity-85 break-all [overflow-wrap:anywhere]">Sumber: {lastImportResult.fileName}</p>
          <div class="flex flex-wrap gap-2 pt-1">
            <button type="button" onclick={() => navigate('transactions')} class="btn-primary flex-1 min-w-[140px] !min-h-[42px] text-xs sm:text-sm">
              Lihat Transaksi
            </button>
            <button type="button" onclick={() => { lastImportResult = null; fileName = ''; statusMsg = ''; }} class="btn-secondary !min-h-[42px] text-xs sm:text-sm">
              Impor Lagi
            </button>
          </div>
        </div>
      {:else}
        <div>
          <h2 class="text-base sm:text-lg font-bold">2. Ringkasan Hasil Pemilahan</h2>
          <p class="text-xs text-[var(--text-muted)] break-words">
            Mesin lokal membersihkan kode bank, mendeteksi transfer sendiri, dan menandai duplikat.
          </p>
        </div>

        <div class="grid grid-cols-2 gap-2.5">
          <div class="min-w-0 p-3.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <span class="block text-xs text-[var(--text-muted)]">Siap Diimpor</span>
            <span class="block text-xl font-bold num text-[var(--primary)]">{counts.ready}</span>
          </div>
          <div class="min-w-0 p-3.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <span class="block text-xs text-[var(--text-muted)]">Perlu Dicek</span>
            <span class="block text-xl font-bold num text-[var(--accent)]">{counts.needsReview}</span>
          </div>
          <div class="min-w-0 p-3.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <span class="block text-xs text-[var(--text-muted)]">Transfer Sendiri</span>
            <span class="block text-xl font-bold num text-[var(--text-primary)]">{counts.transfers}</span>
          </div>
          <div class="min-w-0 p-3.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)]">
            <span class="block text-xs text-[var(--text-muted)]">Duplikat Dilewati</span>
            <span class="block text-xl font-bold num text-[var(--text-muted)]">{counts.dupes}</span>
          </div>
        </div>

        {#if rawRows && mapping}
          <button
            type="button"
            onclick={() => (showMapper = !showMapper)}
            class="btn-secondary w-full !min-h-[40px] text-xs"
            aria-expanded={showMapper}
          >
            {showMapper ? 'Tutup Pemetaan Kolom Manual' : 'Sesuaikan Kolom Tabel Manual'}
          </button>

          {#if showMapper}
            <div class="p-3.5 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] space-y-2.5 text-xs">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <label class="block min-w-0">
                  <span class="font-semibold block mb-1">Kolom Tanggal</span>
                  <select class="input-control w-full !min-h-[36px] text-xs" bind:value={mapping.dateCol}>
                    {#each rawRows[mapping.headerIdx >= 0 ? mapping.headerIdx : 0] || [] as col, cIdx}
                      <option value={cIdx}>Kolom {cIdx + 1}: {String(col).slice(0, 18)}</option>
                    {/each}
                  </select>
                </label>
                <label class="block min-w-0">
                  <span class="font-semibold block mb-1">Kolom Keterangan</span>
                  <select class="input-control w-full !min-h-[36px] text-xs" bind:value={mapping.noteCol}>
                    {#each rawRows[mapping.headerIdx >= 0 ? mapping.headerIdx : 0] || [] as col, cIdx}
                      <option value={cIdx}>Kolom {cIdx + 1}: {String(col).slice(0, 18)}</option>
                    {/each}
                  </select>
                </label>
                <label class="block min-w-0">
                  <span class="font-semibold block mb-1">Kolom Debit</span>
                  <select class="input-control w-full !min-h-[36px] text-xs" bind:value={mapping.debitCol}>
                    <option value={-1}>Tidak Ada</option>
                    {#each rawRows[mapping.headerIdx >= 0 ? mapping.headerIdx : 0] || [] as col, cIdx}
                      <option value={cIdx}>Kolom {cIdx + 1}: {String(col).slice(0, 18)}</option>
                    {/each}
                  </select>
                </label>
                <label class="block min-w-0">
                  <span class="font-semibold block mb-1">Kolom Kredit</span>
                  <select class="input-control w-full !min-h-[36px] text-xs" bind:value={mapping.creditCol}>
                    <option value={-1}>Tidak Ada</option>
                    {#each rawRows[mapping.headerIdx >= 0 ? mapping.headerIdx : 0] || [] as col, cIdx}
                      <option value={cIdx}>Kolom {cIdx + 1}: {String(col).slice(0, 18)}</option>
                    {/each}
                  </select>
                </label>
              </div>
              <button type="button" onclick={reExtractWithManualMapping} class="btn-secondary w-full !min-h-[38px] text-xs">
                Terapkan Pemetaan Kolom
              </button>
            </div>
          {/if}
        {/if}

        <button
          type="button"
          disabled={busy || counts.ready === 0}
          onclick={confirmImport}
          class="btn-primary w-full text-center leading-snug"
        >
          <Icon name="check" size={18} />
          <span class="min-w-0 break-words">Simpan {counts.ready} Transaksi ke {selectedWalletName}</span>
        </button>
      {/if}
    </section>
  </div>

  <!-- Review Workbench -->
  {#if parsedItems.length > 0}
    <section class="card-surface overflow-hidden" aria-label="Pratinjau dan tinjauan cerdas">
      <div class="p-4 sm:p-5 border-b border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-base sm:text-lg font-bold">Pratinjau Cerdas ({parsedItems.length} Baris)</h2>
          <p class="text-xs text-[var(--text-muted)]">Ubah kategori pada baris yang kurang yakin; pemilah akan mengingatnya otomatis untuk masa depan.</p>
        </div>

        <div class="flex flex-wrap gap-1.5" role="tablist">
          {#each [
            { id: 'all', label: `Semua (${parsedItems.length})` },
            { id: 'review', label: `Perlu Dicek (${counts.needsReview})` },
            { id: 'high', label: 'Yakin' },
            { id: 'transfer', label: `Transfer (${counts.transfers})` },
            { id: 'duplicate', label: `Duplikat (${counts.dupes})` },
          ] as tabItem}
            <button
              type="button"
              role="tab"
              aria-selected={reviewTab === tabItem.id}
              onclick={() => (reviewTab = tabItem.id)}
              class="px-3 min-h-[36px] rounded-full text-xs font-semibold border transition-colors
                {reviewTab === tabItem.id
                  ? 'bg-[var(--primary)] text-[var(--on-primary)] border-[var(--primary)]'
                  : 'bg-[var(--bg-low)] text-[var(--text-secondary)] border-[var(--border-subtle)]'}"
            >
              {tabItem.label}
            </button>
          {/each}
        </div>
      </div>

      <!-- One-Click Batch Learning Propagation Banner -->
      {#if batchPropagateHint}
        <div
          transition:slide={{ duration: 200 }}
          class="px-4 sm:px-5 py-3 bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-subtle)]"
        >
          <p class="text-xs sm:text-sm font-semibold">
            Terdapat {batchPropagateHint.count} baris lain untuk "{batchPropagateHint.cleanMerchant}". Terapkan kategori yang sama?
          </p>
          <div class="flex items-center gap-2">
            <button type="button" onclick={applyBatchPropagation} class="btn-primary !min-h-[36px] !px-3.5 text-xs">
              Terapkan ke Semua
            </button>
            <button type="button" onclick={() => (batchPropagateHint = null)} class="text-xs font-semibold underline px-2 min-h-[36px]">
              Tutup
            </button>
          </div>
        </div>
      {/if}

      {#if visibleItems.length === 0}
        <div class="p-8 text-center text-sm text-[var(--text-muted)]">
          Tidak ada baris pada tab saringan ini.
        </div>
      {:else}
        <div class="divide-y divide-[var(--border-subtle)]">
          {#each visibleItems as { item, idx } (item.client_tx_id)}
            {@const catChoices = dm.categories.filter((c) => c.type === (item.type === 'income' ? 'income' : 'expense'))}
            <div class="p-4 sm:px-5 flex flex-col lg:flex-row lg:items-center justify-between gap-3 {item.duplicate ? 'opacity-65 bg-[var(--bg-low)]' : ''}">
              <div class="flex items-start gap-3 min-w-0 flex-1">
                <input
                  type="checkbox"
                  bind:checked={item.selected}
                  aria-label={`Impor ${item.cleanMerchant}`}
                  class="mt-1 w-5 h-5 accent-[var(--primary)] shrink-0"
                />
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-sm font-bold text-[var(--text-primary)]">{item.cleanMerchant}</span>
                    {#if item.channel && item.channel !== 'other'}
                      <span class="px-2 py-0.5 rounded-md text-[10px] font-bold uppercase bg-[var(--bg-low)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
                        {item.channel.replace('_', ' ')}
                      </span>
                    {/if}
                    {#if item.duplicate}
                      <span class="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--bg-subtle)] text-[var(--text-muted)]">
                        Duplikat Dilewati
                      </span>
                    {:else if item.possibleDuplicate}
                      <span class="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-[var(--accent-soft)] text-[var(--on-accent-soft)]">
                        Mirip di Tgl Sama
                      </span>
                    {:else}
                      <span
                        class="px-2 py-0.5 rounded-full text-[11px] font-semibold
                          {item.tier === 'high'
                            ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'
                            : item.tier === 'medium'
                              ? 'bg-[var(--accent-soft)] text-[var(--on-accent-soft)]'
                              : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}"
                      >
                        {item.tier === 'high' ? `Yakin ${Math.round(item.confidence * 100)}%` : item.tier === 'medium' ? 'Perlu Cek' : 'Belum Dikenal'}
                      </span>
                    {/if}
                  </div>

                  <p class="text-xs text-[var(--text-secondary)]">{item.reason}</p>
                  <p class="text-[11px] text-[var(--text-muted)] num truncate" title={item.note}>
                    {formatShortDate(item.date)} · Asli: {item.note}
                  </p>

                  <!-- Top-2 alternative quick pills on ambiguous rows -->
                  {#if !item.duplicate && item.type !== 'transfer' && item.tier !== 'high' && item.alternatives?.length > 0}
                    <div class="flex flex-wrap items-center gap-1.5 pt-1">
                      <span class="text-[11px] text-[var(--text-muted)]">Alternatif cepat:</span>
                      {#each item.alternatives as alt}
                        {@const altCat = dm.categories.find((c) => c.id === alt.category_id)}
                        {#if altCat}
                          <button
                            type="button"
                            onclick={() => handleRowCategoryChange(idx, altCat.id)}
                            class="px-2.5 min-h-[28px] rounded-full text-[11px] font-semibold bg-[var(--bg-low)] hover:bg-[var(--primary-soft)] text-[var(--text-primary)] border border-[var(--border-subtle)]"
                          >
                            {altCat.name}
                          </button>
                        {/if}
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>

              <div class="flex flex-wrap items-center justify-between lg:justify-end gap-2.5 pl-8 lg:pl-0 shrink-0">
                <select
                  aria-label={`Jenis transaksi ${item.cleanMerchant}`}
                  value={item.type}
                  onchange={(e) => toggleRowType(idx, e.currentTarget.value)}
                  class="input-control !min-h-[38px] !py-1 !px-2 text-xs font-semibold"
                >
                  <option value="expense">Pengeluaran</option>
                  <option value="income">Pemasukan</option>
                  <option value="transfer">Transfer Sendiri</option>
                </select>

                {#if item.type === 'transfer'}
                  <select
                    aria-label={`Dompet tujuan ${item.cleanMerchant}`}
                    bind:value={item.to_account_id}
                    class="input-control !min-h-[38px] !py-1 !px-2 text-xs font-medium max-w-[170px]"
                  >
                    {#each dm.accounts.filter((a) => a.id !== targetAccountId) as acc}
                      <option value={acc.id}>Ke: {acc.name}</option>
                    {/each}
                  </select>
                {:else}
                  <select
                    aria-label={`Kategori ${item.cleanMerchant}`}
                    value={item.category_id}
                    onchange={(e) => handleRowCategoryChange(idx, e.currentTarget.value)}
                    class="input-control !min-h-[38px] !py-1 !px-2.5 text-xs font-semibold max-w-[190px]"
                  >
                    {#each catChoices as cat}
                      <option value={cat.id}>{cat.name}</option>
                    {/each}
                  </select>
                {/if}

                <span
                  class="text-sm font-bold num min-w-[115px] text-right
                    {item.type === 'income'
                      ? 'text-[var(--primary)]'
                      : item.type === 'transfer'
                        ? 'text-[var(--accent)]'
                        : 'text-[var(--secondary)]'}"
                >
                  {item.type === 'income' ? '+' : item.type === 'transfer' ? '' : '-'}{formatRupiah(item.amount, dm.hideAmounts)}
                </span>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </section>
  {/if}
</div>
