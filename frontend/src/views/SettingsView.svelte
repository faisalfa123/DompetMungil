<script>
  import {
    dm,
    activeApi,
    applyThemeDom,
    refreshAll,
    forgetLearnedMerchant,
    retrainClassifierFromHistory,
    resetClassifierMemory,
    logoutToLocal,
    connectToServerSuccess,
    formatRupiah,
    setMascot,
    openChangelogModal,
    toast,
  } from '../lib/store.svelte.js';
  import { serverApi, triggerDownload } from '../lib/api.js';
  import { localApi } from '../lib/local-db.js';
  import { APP_VERSION } from '../lib/release-notes.js';
  import { AVAILABLE_ICONS } from '../lib/icons.js';
  import MascotAvatar from '../components/MascotAvatar.svelte';
  import MascotCompanion from '../components/MascotCompanion.svelte';
  import BridgeTokenSection from '../components/BridgeTokenSection.svelte';
  import AppAdminSection from '../components/AppAdminSection.svelte';
  import Icon from '../components/Icon.svelte';

  const COMPANIONS = [
    { id: 'mochi', name: 'Mochi Kucing' },
    { id: 'kibo', name: 'Kibo Shiba' },
    { id: 'yuzu', name: 'Yuzu Capybara' },
    { id: 'usagi', name: 'Usagi Kelinci' },
    { id: 'bambu', name: 'Bambu Panda' },
  ];

  // Profile form
  let title = $state(dm.settings.family_title || 'DompetMungil');
  let subtitle = $state(dm.settings.family_subtitle || 'Buku Catatan Keuangan Keluarga');
  let accountMode = $state(dm.settings.account_mode || 'personal');
  let paydayDay = $state(dm.settings.payday_day || '25');

  // New wallet form
  let newAccName = $state('');
  let newAccType = $state('bank');
  let newAccBal = $state('0');

  // New category form
  let newCatName = $state('');
  let newCatType = $state('expense');
  let newCatIcon = $state('tag');

  // New keyword rule form
  let newRuleKw = $state('');
  let newRuleCat = $state('cat_belanja');

  // Server connect form
  let srvUser = $state('');
  let srvPass = $state('');
  let confirmReset = $state(false);
  let busy = $state(false);

  const learnedList = $derived.by(() => {
    const out = [];
    for (const [key, typesObj] of Object.entries(dm.classifierMemory?.merchants || {})) {
      for (const [t, entry] of Object.entries(typesObj || {})) {
        const cat = dm.categories.find((c) => c.id === entry.category_id);
        out.push({
          key,
          txType: t,
          cleanMerchant: entry.cleanMerchant || key,
          categoryName: cat?.name || entry.category_id,
          count: entry.count || 1,
          manual: Boolean(entry.manual),
        });
      }
    }
    return out.sort((a, b) => Number(b.manual) - Number(a.manual) || b.count - a.count);
  });

  async function saveProfile(e) {
    e.preventDefault();
    busy = true;
    try {
      await activeApi().saveSettings({
        family_title: title.trim() || 'DompetMungil',
        family_subtitle: subtitle.trim(),
        account_mode: accountMode,
        payday_day: String(paydayDay || '25'),
      });
      await refreshAll();
      toast('Profil & siklus gajian disimpan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menyimpan profil.', 'error');
    } finally {
      busy = false;
    }
  }

  async function selectMascot(id) {
    await setMascot(id);
    toast('Pendamping diganti.', 'success');
  }

  async function setTheme(mode) {
    applyThemeDom(mode);
    try {
      await activeApi().saveSettings({ theme: mode });
    } catch {
      // ignore
    }
  }

  async function addAccount(e) {
    e.preventDefault();
    if (!newAccName.trim()) return;
    busy = true;
    try {
      await activeApi().createAccount({
        name: newAccName.trim(),
        type: newAccType,
        balance: Number(newAccBal) || 0,
        icon: newAccType === 'bank' ? 'landmark' : newAccType === 'ewallet' ? 'smartphone' : 'wallet',
        color: '#0A5234',
      });
      newAccName = '';
      newAccBal = '0';
      await refreshAll();
      toast('Dompet baru ditambahkan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menambah dompet.', 'error');
    } finally {
      busy = false;
    }
  }

  async function removeAccount(id) {
    busy = true;
    try {
      await activeApi().deleteAccount(id);
      await refreshAll();
      toast('Dompet dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus dompet.', 'error');
    } finally {
      busy = false;
    }
  }

  async function addCategory(e) {
    e.preventDefault();
    if (!newCatName.trim()) return;
    busy = true;
    try {
      await activeApi().createCategory({
        name: newCatName.trim(),
        type: newCatType,
        icon: newCatIcon,
        color: newCatType === 'income' ? '#0A5234' : '#A33D26',
      });
      newCatName = '';
      await refreshAll();
      toast('Kategori ditambahkan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menambah kategori.', 'error');
    } finally {
      busy = false;
    }
  }

  async function removeCategory(id) {
    busy = true;
    try {
      await activeApi().deleteCategory(id);
      await refreshAll();
      toast('Kategori dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus kategori.', 'error');
    } finally {
      busy = false;
    }
  }

  async function addRule(e) {
    e.preventDefault();
    if (!newRuleKw.trim()) return;
    busy = true;
    try {
      await activeApi().createRule({
        keyword: newRuleKw.trim().toLowerCase(),
        category_id: newRuleCat,
        tx_type: 'any',
        priority: 25,
      });
      newRuleKw = '';
      await refreshAll();
      toast('Aturan kata kunci disimpan.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal menambah aturan.', 'error');
    } finally {
      busy = false;
    }
  }

  async function removeRule(id) {
    busy = true;
    try {
      await activeApi().deleteRule(id);
      await refreshAll();
      toast('Aturan dihapus.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal menghapus aturan.', 'error');
    } finally {
      busy = false;
    }
  }

  async function exportBackup() {
    try {
      const payload = await activeApi().exportBackupJson();
      const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
      triggerDownload(blob, `dompetmungil_backup_${new Date().toISOString().slice(0, 10)}.json`);
      toast('Cadangan JSON diunduh.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal mengekspor cadangan.', 'error');
    }
  }

  async function restoreBackup(e) {
    const file = e.currentTarget.files?.[0];
    if (!file) return;
    busy = true;
    try {
      const text = await file.text();
      const json = JSON.parse(text);
      await activeApi().restoreBackupJson(json);
      await refreshAll();
      toast('Data dipulihkan dari file cadangan.', 'success');
    } catch (err) {
      toast(err.message || 'File cadangan JSON tidak valid.', 'error');
    } finally {
      busy = false;
    }
  }

  async function handleResetAll() {
    busy = true;
    try {
      if (dm.mode === 'server') {
        await serverApi.deleteTransaction({ scope: 'all' });
      } else {
        await localApi.resetAllData();
      }
      await resetClassifierMemory();
      await refreshAll();
      confirmReset = false;
      toast('Seluruh data berhasil diatur ulang.', 'info');
    } catch (err) {
      toast(err.message || 'Gagal mereset data.', 'error');
    } finally {
      busy = false;
    }
  }

  async function connectServerFromSettings(e) {
    e.preventDefault();
    busy = true;
    try {
      const res = dm.serverInitialized
        ? await serverApi.login({ username: srvUser.trim(), password: srvPass })
        : await serverApi.initAdmin({ username: srvUser.trim(), password: srvPass, account_mode: accountMode, role: 'personal' });
      await connectToServerSuccess(res);
      srvUser = '';
      srvPass = '';
      toast('Berhasil terhubung ke server DompetMungil.', 'success');
    } catch (err) {
      toast(err.message || 'Gagal masuk ke server.', 'error');
    } finally {
      busy = false;
    }
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="font-display text-2xl sm:text-3xl font-semibold tracking-tight">Pengaturan &amp; Otak Pemilah</h1>
    <p class="text-sm text-[var(--text-muted)]">Sesuaikan profil, tampilan, memori pemilah cerdas, dompet, serta pencadangan data.</p>
  </div>

  <MascotCompanion mascotId={dm.mascot} activeTab="settings" variant="strip" />

  <!-- Profile + Theme & Mascot -->
  <div class="grid lg:grid-cols-2 gap-5 items-start">
    <section class="card-surface p-5 sm:p-6 space-y-4" aria-label="Profil dan siklus gajian">
      <h2 class="text-lg font-bold">Profil &amp; Siklus Gajian</h2>
      <form onsubmit={saveProfile} class="space-y-3">
        <div>
          <label for="set-title" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Judul Buku Keuangan</label>
          <input id="set-title" type="text" class="input-control w-full" bind:value={title} />
        </div>
        <div>
          <label for="set-sub" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Subjudul</label>
          <input id="set-sub" type="text" class="input-control w-full" bind:value={subtitle} />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label for="set-mode" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Mode Pencatatan</label>
            <select id="set-mode" class="input-control w-full" bind:value={accountMode}>
              <option value="personal">Pribadi</option>
              <option value="family">Keluarga</option>
            </select>
          </div>
          <div>
            <label for="set-payday" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">Tanggal Gajian (1-31)</label>
            <input id="set-payday" type="number" min="1" max="31" class="input-control w-full num" bind:value={paydayDay} />
          </div>
        </div>
        <button type="submit" disabled={busy} class="btn-primary">Simpan Profil</button>
      </form>
    </section>

    <section data-tour="settings-appearance" class="card-surface p-5 sm:p-6 space-y-4" aria-label="Tampilan dan pendamping">
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-lg font-bold">Tampilan &amp; Pendamping</h2>
        <div class="inline-flex p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)]" role="group" aria-label="Pilih tema warna">
          <button
            type="button"
            onclick={() => setTheme('light')}
            class="px-3 min-h-[36px] rounded-lg text-xs font-semibold {dm.theme === 'light' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
          >
            Terang
          </button>
          <button
            type="button"
            onclick={() => setTheme('dark')}
            class="px-3 min-h-[36px] rounded-lg text-xs font-semibold {dm.theme === 'dark' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
          >
            Starlight
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
        {#each COMPANIONS as comp}
          {@const active = dm.mascot === comp.id}
          <button
            type="button"
            onclick={() => selectMascot(comp.id)}
            aria-pressed={active}
            class="p-3 rounded-2xl border flex flex-col items-center gap-1.5 text-center transition-colors
              {active
                ? 'bg-[var(--primary-soft)] border-[var(--primary)] text-[var(--on-primary-soft)]'
                : 'bg-[var(--bg-low)] border-[var(--border-subtle)] text-[var(--text-primary)] hover:border-[var(--border-strong)]'}"
          >
            <MascotAvatar mascot={comp.id} mood={active ? 'happy' : 'calm'} size={46} idle={true} />
            <span class="text-xs font-semibold">{comp.name}</span>
          </button>
        {/each}
      </div>
    </section>
  </div>

  <!-- Otak Pemilah Pintar Inspector -->
  <section class="card-surface p-5 sm:p-6 space-y-4" aria-label="Otak pemilah pintar">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-bold">Otak Pemilah Pengeluaran Lokal</h2>
        <p class="text-xs text-[var(--text-muted)]">
          Menggunakan pembersih kode bank, deteksi transfer sendiri, aturan pengguna, dan memori belajar dari koreksi Anda.
        </p>
      </div>
      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          onclick={async () => { await retrainClassifierFromHistory(); toast('Memori dilatih ulang dari riwayat transaksi.', 'success'); }}
          class="btn-secondary !min-h-[38px] text-xs"
        >
          Latih Ulang dari Riwayat
        </button>
        <button
          type="button"
          onclick={async () => { await resetClassifierMemory(); toast('Memori belajar dikosongkan.', 'info'); }}
          class="btn-danger !min-h-[38px] text-xs"
        >
          Reset Memori
        </button>
      </div>
    </div>

    <div class="grid lg:grid-cols-2 gap-5 min-w-0">
      <!-- Learned Merchants -->
      <div class="space-y-2.5 min-w-0">
        <h3 class="text-sm font-bold">Merchant yang Diingat ({learnedList.length})</h3>
        {#if learnedList.length === 0}
          <p class="p-4 rounded-xl bg-[var(--bg-low)] text-xs text-[var(--text-muted)]">
            Belum ada merchant yang dipelajari. Setiap kali Anda mengganti kategori saat impor mutasi atau di riwayat, merchant akan tersimpan di sini.
          </p>
        {:else}
          <div class="max-h-60 overflow-y-auto overflow-x-hidden divide-y divide-[var(--border-subtle)] rounded-xl border border-[var(--border-subtle)]">
            {#each learnedList as item}
              <div class="px-3.5 py-2.5 flex items-center justify-between gap-2 text-xs min-w-0">
                <div class="min-w-0">
                  <p class="font-semibold truncate">{item.cleanMerchant}</p>
                  <p class="text-[var(--text-muted)] truncate">{item.categoryName} · {item.manual ? 'Koreksi Anda' : `Riwayat ${item.count}x`}</p>
                </div>
                <button
                  type="button"
                  onclick={() => forgetLearnedMerchant(item.key)}
                  aria-label={`Lupakan ${item.cleanMerchant}`}
                  class="px-2.5 min-h-[32px] rounded-lg text-[var(--secondary)] hover:bg-[var(--secondary-soft)] font-semibold shrink-0"
                >
                  Lupakan
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Manual Rules -->
      <div class="space-y-2.5 min-w-0">
        <h3 class="text-sm font-bold">Aturan Kata Kunci Tambahan ({dm.rules.length})</h3>
        <form onsubmit={addRule} class="flex flex-wrap gap-2 min-w-0">
          <label for="rule-kw" class="sr-only">Kata kunci</label>
          <input id="rule-kw" type="text" required class="input-control flex-1 min-w-[140px] !min-h-[38px] text-xs" bind:value={newRuleKw} placeholder="Misal: kopi,warung" />
          <label for="rule-cat" class="sr-only">Kategori aturan</label>
          <select id="rule-cat" class="input-control !min-h-[38px] text-xs max-w-full" bind:value={newRuleCat}>
            {#each dm.categories as cat}
              <option value={cat.id}>{cat.name}</option>
            {/each}
          </select>
          <button type="submit" disabled={busy} class="btn-secondary !min-h-[38px] text-xs shrink-0">Tambah</button>
        </form>

        <div class="max-h-48 overflow-y-auto overflow-x-hidden divide-y divide-[var(--border-subtle)] rounded-xl border border-[var(--border-subtle)]">
          {#each dm.rules as r (r.id)}
            <div class="px-3.5 py-2 flex items-center justify-between gap-2 text-xs min-w-0">
              <div class="min-w-0 flex-1 overflow-hidden">
                <p class="font-medium break-all leading-snug">{r.keyword}</p>
                <p class="text-[var(--text-muted)] truncate">{r.category_name}</p>
              </div>
              <button
                type="button"
                onclick={() => removeRule(r.id)}
                aria-label={`Hapus aturan ${r.keyword}`}
                class="w-9 h-9 rounded-lg flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)] shrink-0"
              >
                <Icon name="trash" size={14} />
              </button>
            </div>
          {/each}
        </div>
      </div>
    </div>
  </section>

  <!-- Wallets + Categories -->
  <div class="grid lg:grid-cols-2 gap-5 items-start">
    <section class="card-surface p-5 sm:p-6 space-y-3.5" aria-label="Kelola dompet">
      <h2 class="text-lg font-bold">Dompet &amp; Rekening</h2>
      <form onsubmit={addAccount} class="grid grid-cols-1 sm:grid-cols-3 gap-2">
        <input type="text" required class="input-control !min-h-[38px] text-xs" bind:value={newAccName} placeholder="Nama dompet" aria-label="Nama dompet baru" />
        <select class="input-control !min-h-[38px] text-xs" bind:value={newAccType} aria-label="Jenis dompet">
          <option value="bank">Bank</option>
          <option value="ewallet">E-Wallet</option>
          <option value="cash">Tunai</option>
        </select>
        <button type="submit" disabled={busy} class="btn-secondary !min-h-[38px] text-xs">Tambah Dompet</button>
      </form>
      <div class="divide-y divide-[var(--border-subtle)]">
        {#each dm.accounts as acc (acc.id)}
          <div class="py-2.5 flex items-center justify-between gap-2 text-sm">
            <div>
              <span class="font-semibold">{acc.name}</span>
              <span class="text-xs text-[var(--text-muted)] ml-2 num">{formatRupiah(acc.balance, dm.hideAmounts)}</span>
            </div>
            {#if dm.accounts.length > 1}
              <button type="button" onclick={() => removeAccount(acc.id)} aria-label={`Hapus dompet ${acc.name}`} class="w-9 h-9 rounded-lg flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)]">
                <Icon name="trash" size={15} />
              </button>
            {/if}
          </div>
        {/each}
      </div>
    </section>

    <section class="card-surface p-5 sm:p-6 space-y-3.5" aria-label="Kelola kategori">
      <h2 class="text-lg font-bold">Kategori Pengeluaran &amp; Pemasukan</h2>
      <form onsubmit={addCategory} class="grid grid-cols-1 sm:grid-cols-4 gap-2">
        <input type="text" required class="sm:col-span-2 input-control !min-h-[38px] text-xs" bind:value={newCatName} placeholder="Nama kategori baru" aria-label="Nama kategori baru" />
        <select class="input-control !min-h-[38px] text-xs" bind:value={newCatType} aria-label="Jenis kategori">
          <option value="expense">Keluar</option>
          <option value="income">Masuk</option>
        </select>
        <button type="submit" disabled={busy} class="btn-secondary !min-h-[38px] text-xs">Tambah</button>
      </form>
      <div class="max-h-56 overflow-y-auto divide-y divide-[var(--border-subtle)]">
        {#each dm.categories as cat (cat.id)}
          <div class="py-2 flex items-center justify-between gap-2 text-sm">
            <div class="flex items-center gap-2">
              <span class="px-2 py-0.5 rounded text-[10px] font-bold {cat.type === 'income' ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}">
                {cat.type === 'income' ? 'Masuk' : 'Keluar'}
              </span>
              <span class="font-medium">{cat.name}</span>
            </div>
            <button type="button" onclick={() => removeCategory(cat.id)} aria-label={`Hapus kategori ${cat.name}`} class="w-8 h-8 rounded-lg flex items-center justify-center text-[var(--secondary)] hover:bg-[var(--secondary-soft)]">
              <Icon name="trash" size={14} />
            </button>
          </div>
        {/each}
      </div>
    </section>
  </div>

  <!-- Server Connection & Backup -->
  <div class="grid lg:grid-cols-2 gap-5 items-start">
    <section class="card-tonal p-5 sm:p-6 space-y-3" aria-label="Mode server dan sinkronisasi">
      <div class="flex flex-wrap items-center gap-2">
        <h2 class="text-lg font-bold">Mode Penyimpanan &amp; Server</h2>
        {#if dm.user?.is_app_admin || dm.appAdmin}
          <span class="px-2 py-0.5 rounded-md text-[11px] font-bold bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
            Admin
          </span>
        {/if}
      </div>
      {#if dm.mode === 'server'}
        <p class="text-sm text-[var(--text-secondary)]">
          Terhubung ke server DompetMungil sebagai <strong>{dm.user?.username || 'Pengguna'}</strong>. Semua catatan terenkripsi AES-256-GCM di SQLite.
        </p>
        <button type="button" onclick={logoutToLocal} class="btn-secondary">
          <Icon name="logout" size={16} />
          <span>Keluar &amp; Pindah ke Mode Lokal</span>
        </button>
      {:else if dm.serverReachable}
        <p class="text-sm text-[var(--text-secondary)]">
          Server Go DompetMungil terdeteksi aktif ({dm.serverVersion || 'aktif'}). Masuk untuk menyimpan data terenkripsi di server.
        </p>
        <form onsubmit={connectServerFromSettings} class="grid sm:grid-cols-3 gap-2">
          <input type="text" required minlength="3" class="input-control !min-h-[38px] text-xs" bind:value={srvUser} placeholder="Username" aria-label="Username server" />
          <input type="password" required minlength="6" class="input-control !min-h-[38px] text-xs" bind:value={srvPass} placeholder="Kata sandi" aria-label="Kata sandi server" />
          <button type="submit" disabled={busy} class="btn-primary !min-h-[38px] text-xs">
            {dm.serverInitialized ? 'Masuk Server' : 'Buat Admin Server'}
          </button>
        </form>
      {:else}
        <p class="text-sm text-[var(--text-secondary)]">
          Berjalan dalam <strong>Mode Lokal Perangkat (IndexedDB)</strong>. Seluruh data aman di browser ini dan dapat diekspor ke JSON/CSV kapan saja.
        </p>
      {/if}
    </section>

    <section class="card-surface p-5 sm:p-6 space-y-4" aria-label="Cadangan dan reset data">
      <h2 class="text-lg font-bold">Cadangan &amp; Pemulihan Data</h2>
      <div class="flex flex-wrap gap-2">
        <button type="button" onclick={exportBackup} class="btn-secondary !min-h-[40px] text-xs">
          <Icon name="download" size={16} />
          <span>Unduh Cadangan JSON</span>
        </button>
        <label for="restore-json" class="btn-secondary !min-h-[40px] text-xs inline-flex">
          <Icon name="upload" size={16} />
          <span>Pulihkan dari JSON</span>
        </label>
        <input id="restore-json" type="file" accept=".json" class="sr-only" onchange={restoreBackup} />
        <button type="button" onclick={() => activeApi().downloadCsv()} class="btn-secondary !min-h-[40px] text-xs">
          Ekspor CSV
        </button>
      </div>

      <div class="pt-3 border-t border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-3">
        <p class="text-xs text-[var(--text-muted)]">Hapus seluruh catatan transaksi dan kembalikan saldo dompet ke Rp 0.</p>
        {#if !confirmReset}
          <button type="button" onclick={() => (confirmReset = true)} class="btn-danger !min-h-[38px] text-xs">
            Reset Data Lokal
          </button>
        {:else}
          <div class="flex items-center gap-2">
            <button type="button" disabled={busy} onclick={handleResetAll} class="btn-danger !min-h-[38px] text-xs font-bold">
              Ya, Hapus Semua
            </button>
            <button type="button" onclick={() => (confirmReset = false)} class="btn-secondary !min-h-[38px] text-xs">
              Batal
            </button>
          </div>
        {/if}
      </div>
    </section>
  </div>

  <!-- Dedicated App Admin Management -->
  <AppAdminSection />

  <!-- Bridge API Token Management (Bumiayu Hall) -->
  <BridgeTokenSection />

  <!-- Compact Version & Release Notes Footer -->
  <footer class="card-tonal px-5 py-4 flex flex-wrap items-center justify-between gap-3 text-xs sm:text-sm">
    <div class="flex flex-wrap items-center gap-2 min-w-0">
      <span class="font-display font-semibold text-[var(--text-primary)]">DompetMungil</span>
      <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)] num">
        {APP_VERSION}
      </span>
      <span class="text-xs text-[var(--text-muted)]">Pengelola keuangan lokal &amp; keluarga</span>
    </div>
    <button
      type="button"
      onclick={() => openChangelogModal('latest')}
      class="btn-secondary !min-h-[38px] !px-3.5 text-xs shrink-0"
    >
      <Icon name="history" size={14} />
      <span>Catatan Rilis</span>
    </button>
  </footer>
</div>
