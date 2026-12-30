<script>
  import { dm, startLocalMode, connectToServerSuccess, toggleTheme, toast } from '../lib/store.svelte.js';
  import { serverApi } from '../lib/api.js';
  import MascotAvatar from './MascotAvatar.svelte';
  import RupiahInput from './RupiahInput.svelte';
  import Icon from './Icon.svelte';

  let tab = $state(dm.serverReachable ? 'server' : 'local'); // 'server' | 'local'
  let localTitle = $state('DompetMungil');
  let localMode = $state('family');
  let openingBalance = $state(0);
  let busy = $state(false);
  let errMsg = $state('');

  // Server auth state
  let authMode = $state(dm.serverInitialized ? 'login' : 'init');
  let username = $state('');
  let password = $state('');
  let serverAccountMode = $state('family');
  let serverRole = $state('suami');

  async function handleStartLocal(targetRoute = 'dashboard') {
    busy = true;
    errMsg = '';
    try {
      await startLocalMode({
        title: localTitle.trim() || 'DompetMungil',
        account_mode: localMode,
        openingBalance: Number(openingBalance) || 0,
        route: targetRoute,
        isFreshSetup: true,
      });
    } catch (err) {
      errMsg = err.message || 'Gagal menyiapkan penyimpanan lokal.';
    } finally {
      busy = false;
    }
  }

  async function handleServerAuth(e) {
    e.preventDefault();
    busy = true;
    errMsg = '';
    try {
      const res = authMode === 'init'
        ? await serverApi.initAdmin({
            username: username.trim(),
            password,
            account_mode: serverAccountMode,
            role: serverAccountMode === 'personal' ? 'personal' : serverRole,
          })
        : await serverApi.login({ username: username.trim(), password });

      await connectToServerSuccess(res, { isFreshSetup: authMode === 'init' });
      toast(authMode === 'init' ? 'Akun berhasil dibuat & masuk ke server.' : 'Berhasil masuk ke server DompetMungil.', 'success');
    } catch (err) {
      errMsg = err.message || 'Gagal masuk ke server.';
    } finally {
      busy = false;
    }
  }
</script>

<div class="min-h-screen flex flex-col justify-center px-4 py-10 max-w-4xl mx-auto">
  <div class="flex justify-end mb-4">
    <button
      type="button"
      onclick={toggleTheme}
      class="btn-secondary !min-h-[44px] text-xs"
      aria-label="Ganti tema terang atau malam"
    >
      <Icon name={dm.theme === 'dark' ? 'sun' : 'moon'} size={16} />
      <span>{dm.theme === 'dark' ? 'Mode Terang' : 'Mode Malam'}</span>
    </button>
  </div>

  <div class="grid md:grid-cols-5 gap-6 items-stretch">
    <!-- Identity & Purpose Column -->
    <section class="md:col-span-2 card-tonal p-6 flex flex-col justify-between gap-6">
      <div>
        <div class="flex items-center gap-3 mb-4">
          <MascotAvatar mascot="mochi" mood="happy" size={60} />
          <div>
            <h1 class="font-display text-2xl font-semibold tracking-tight">DompetMungil</h1>
            <p class="text-xs font-medium text-[var(--text-muted)]">Keuangan Keluarga &amp; Pribadi</p>
          </div>
        </div>
        <p class="text-sm text-[var(--text-secondary)] leading-relaxed">
          Catat arus kas harian dan pilah mutasi bank Indonesia secara cerdas langsung di perangkat Anda, tanpa mengirim data keuangan ke layanan luar.
        </p>
      </div>

      <ul class="space-y-3 text-xs sm:text-sm text-[var(--text-secondary)]">
        <li class="flex items-start gap-2.5">
          <span class="mt-0.5 text-[var(--primary)]"><Icon name="lock" size={16} /></span>
          <span>100% privat di browser atau server pribadi Anda sendiri.</span>
        </li>
        <li class="flex items-start gap-2.5">
          <span class="mt-0.5 text-[var(--primary)]"><Icon name="import" size={16} /></span>
          <span>Baca mutasi CSV, Excel, maupun PDF e-Statement bank Indonesia.</span>
        </li>
        <li class="flex items-start gap-2.5">
          <span class="mt-0.5 text-[var(--primary)]"><Icon name="brain" size={16} /></span>
          <span>Pemilah kategori pintar yang mengingat setiap koreksi Anda.</span>
        </li>
      </ul>
    </section>

    <!-- Action Choice Column -->
    <section class="md:col-span-3 card-surface p-6 sm:p-7 flex flex-col justify-between gap-5">
      <div>
        <div class="inline-flex flex-wrap p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] mb-5 gap-1" role="tablist">
          {#if dm.serverReachable}
            <button
              type="button"
              role="tab"
              aria-selected={tab === 'server'}
              onclick={() => { tab = 'server'; errMsg = ''; }}
              class="px-4 min-h-[40px] rounded-lg text-sm font-semibold transition-colors
                {tab === 'server' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
            >
              Akun Server ({authMode === 'init' ? 'Buat Akun' : 'Masuk'})
            </button>
          {/if}
          <button
            type="button"
            role="tab"
            aria-selected={tab === 'local'}
            onclick={() => { tab = 'local'; errMsg = ''; }}
            class="px-4 min-h-[40px] rounded-lg text-sm font-semibold transition-colors
              {tab === 'local' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)]'}"
          >
            Mode Lokal (Tanpa Akun)
          </button>
        </div>

        {#if tab === 'local'}
          <div class="space-y-4">
            <div>
              <h2 class="text-lg font-bold mb-1">Langsung Pakai di Perangkat Ini</h2>
              <p class="text-sm text-[var(--text-muted)]">Data tersimpan aman di browser (IndexedDB) tanpa perlu membuat akun server.</p>
            </div>

            <div>
              <label for="ob-title" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Nama Buku Catatan</label>
              <input id="ob-title" type="text" class="input-control w-full" bind:value={localTitle} placeholder="Misal: Keuangan Keluarga" />
            </div>

            <div class="grid sm:grid-cols-2 gap-3">
              <div>
                <label for="ob-mode" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Mode Pencatatan</label>
                <select id="ob-mode" class="input-control w-full" bind:value={localMode}>
                  <option value="family">Keluarga</option>
                  <option value="personal">Pribadi</option>
                </select>
              </div>
              <div>
                <label for="ob-bal" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Saldo Awal Rekening (Opsional)</label>
                <RupiahInput id="ob-bal" variant="field" bind:value={openingBalance} placeholder="0" />
              </div>
            </div>

            {#if errMsg}
              <p class="text-sm font-semibold text-[var(--secondary)]" role="alert">{errMsg}</p>
            {/if}

            <div class="flex flex-col sm:flex-row gap-2.5 pt-2">
              <button
                type="button"
                disabled={busy}
                onclick={() => handleStartLocal('dashboard')}
                class="btn-primary flex-1"
              >
                <span>{busy ? 'Menyiapkan...' : 'Buka Beranda Keuangan'}</span>
              </button>
              <button
                type="button"
                disabled={busy}
                onclick={() => handleStartLocal('import')}
                class="btn-secondary"
              >
                <Icon name="import" size={16} />
                <span>Langsung Impor Mutasi</span>
              </button>
            </div>
          </div>
        {:else}
          <form onsubmit={handleServerAuth} class="space-y-4">
            <div>
              <h2 class="text-lg font-bold mb-1">
                {authMode === 'init' ? 'Buat Akun Admin & Keluarga' : 'Masuk ke Server DompetMungil'}
              </h2>
              <p class="text-sm text-[var(--text-muted)]">
                {authMode === 'init'
                  ? 'Daftarkan akun Admin atau Orang Tua (Suami/Istri) untuk mengelola catatan keuangan terenkripsi di server.'
                  : 'Masuk dengan akun Admin atau anggota keluarga Anda untuk menyinkronkan catatan.'}
              </p>
            </div>

            <div>
              <label for="srv-user" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Nama Pengguna</label>
              <input id="srv-user" type="text" required minlength="3" class="input-control w-full" bind:value={username} placeholder="Minimal 3 karakter" />
            </div>

            <div>
              <label for="srv-pass" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Kata Sandi</label>
              <input id="srv-pass" type="password" required minlength="6" class="input-control w-full" bind:value={password} placeholder="Minimal 6 karakter" />
            </div>

            {#if authMode === 'init'}
              <div class="grid sm:grid-cols-2 gap-3">
                <div>
                  <label for="srv-mode" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Mode Buku</label>
                  <select id="srv-mode" class="input-control w-full" bind:value={serverAccountMode}>
                    <option value="family">Keluarga</option>
                    <option value="personal">Pribadi</option>
                  </select>
                </div>
                {#if serverAccountMode === 'family'}
                  <div>
                    <label for="srv-role" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1.5">Peran Akun</label>
                    <select id="srv-role" class="input-control w-full" bind:value={serverRole}>
                      <option value="suami">Suami / Ayah (Admin)</option>
                      <option value="istri">Istri / Ibu (Admin)</option>
                      <option value="orang_tua">Orang Tua / Wali</option>
                      <option value="anak">Anak / Anggota</option>
                    </select>
                  </div>
                {/if}
              </div>
            {/if}

            {#if errMsg}
              <p class="text-sm font-semibold text-[var(--secondary)]" role="alert">{errMsg}</p>
            {/if}

            <button type="submit" disabled={busy} class="btn-primary w-full">
              {busy ? 'Memproses...' : (authMode === 'init' ? 'Buat Akun & Masuk' : 'Masuk ke Server')}
            </button>

            <div class="text-center pt-1">
              <button
                type="button"
                onclick={() => { authMode = authMode === 'init' ? 'login' : 'init'; errMsg = ''; }}
                class="text-xs font-semibold text-[var(--primary)] hover:underline min-h-[36px] px-2"
              >
                {authMode === 'init' ? 'Sudah punya akun? Masuk di sini' : 'Belum punya akun? Buat akun Admin / Keluarga baru'}
              </button>
            </div>
          </form>
        {/if}
      </div>

      {#if !dm.serverReachable}
        <p class="text-xs text-[var(--text-muted)] border-t border-[var(--border-subtle)] pt-3">
          Berjalan sebagai web app lokal. Jika di-hosting bersama server Go DompetMungil, opsi buat akun Admin &amp; Orang Tua muncul otomatis.
        </p>
      {/if}
    </section>
  </div>
</div>
