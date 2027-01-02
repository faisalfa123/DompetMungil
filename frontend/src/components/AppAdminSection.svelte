<script>
  import { dm, toast } from '../lib/store.svelte.js';
  import { serverApi, setAppAdminSession, clearAppAdminSession } from '../lib/api.js';
  import Icon from './Icon.svelte';

  let configured = $state(false);
  let maxAdmins = $state(3);
  let usedSlots = $state(0);
  let grants = $state([]);
  let loading = $state(false);

  let admUser = $state('');
  let admPass = $state('');
  let linkUser = $state('');
  let linkPass = $state('');
  let busy = $state(false);
  let errMsg = $state('');

  const isPrivileged = $derived(Boolean(dm.user?.is_app_admin || dm.appAdmin));

  $effect(() => {
    if (dm.mode === 'server' || dm.serverReachable) {
      loadStatus();
    }
  });

  async function loadStatus() {
    if (dm.mode !== 'server' && !dm.serverReachable) return;
    loading = true;
    try {
      const res = await serverApi.appAdminStatus();
      configured = Boolean(res?.configured);
      maxAdmins = Number(res?.max_app_admins || 3);
      usedSlots = Number(res?.used_slots || 0);
      grants = Array.isArray(res?.grants) ? res.grants : [];
      if (dm.user && typeof res?.user_is_app_admin === 'boolean') {
        dm.user = { ...dm.user, is_app_admin: res.user_is_app_admin };
      }
      if (res?.standalone_admin?.admin_id) {
        dm.appAdmin = res.standalone_admin;
      } else if (dm.appAdmin && !res?.standalone_admin) {
        clearAppAdminSession();
        dm.appAdmin = null;
      }
    } catch {
      // ignore offline status errors
    } finally {
      loading = false;
    }
  }

  async function handleStandaloneLogin(e) {
    e.preventDefault();
    errMsg = '';
    busy = true;
    try {
      const res = await serverApi.appAdminLogin({ username: admUser.trim(), password: admPass });
      setAppAdminSession(res);
      dm.appAdmin = {
        admin_id: res.admin_id,
        username: res.username,
        display_name: res.display_name || 'Admin Aplikasi',
      };
      admUser = '';
      admPass = '';
      await loadStatus();
      toast('Login Admin Aplikasi berhasil.', 'success');
    } catch (err) {
      errMsg = err?.message || 'Gagal masuk sebagai Admin Aplikasi.';
    } finally {
      busy = false;
    }
  }

  async function handleLinkBadge(e) {
    e.preventDefault();
    errMsg = '';
    busy = true;
    try {
      const res = await serverApi.appAdminLink({ username: linkUser.trim(), password: linkPass });
      if (dm.user) {
        dm.user = { ...dm.user, is_app_admin: true };
      }
      linkUser = '';
      linkPass = '';
      await loadStatus();
      toast(res?.message || 'Lencana Admin ditautkan.', 'success');
    } catch (err) {
      errMsg = err?.message || 'Gagal menautkan lencana Admin.';
    } finally {
      busy = false;
    }
  }

  async function handleRevokeGrant(userId) {
    errMsg = '';
    busy = true;
    try {
      await serverApi.appAdminRevokeGrant(userId);
      if (dm.user?.user_id === userId) {
        dm.user = { ...dm.user, is_app_admin: false };
      }
      await loadStatus();
      toast('Lencana Admin berhasil dilepas.', 'info');
    } catch (err) {
      errMsg = err?.message || 'Gagal melepas lencana Admin.';
    } finally {
      busy = false;
    }
  }

  async function handleAdminLogout() {
    busy = true;
    try {
      await serverApi.appAdminLogout();
    } catch {
      // ignore network error
    } finally {
      clearAppAdminSession();
      dm.appAdmin = null;
      busy = false;
      await loadStatus();
      toast('Sesi Admin Aplikasi ditutup.', 'info');
    }
  }
</script>

<section class="card-surface p-5 sm:p-6 space-y-4 min-w-0" aria-label="Akses Admin Aplikasi">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="flex items-start gap-3 min-w-0">
      <span class="w-10 h-10 rounded-xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex items-center justify-center shrink-0">
        <Icon name="lock" size={18} />
      </span>
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-lg font-bold">Akses Admin Aplikasi</h2>
          {#if isPrivileged}
            <span class="px-2 py-0.5 rounded-md text-[11px] font-bold bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
              Admin
            </span>
          {/if}
        </div>
        <p class="text-xs sm:text-sm text-[var(--text-muted)]">
          Akun pengelola terpisah dari akun keuangan pribadi dan tidak memiliki hak root maupun kendali server. Batas slot pemegang lencana Admin hanya dapat diubah lewat terminal server (<code>-set-max-app-admins</code>).
        </p>
      </div>
    </div>
    {#if dm.mode === 'server' || dm.serverReachable}
      <span class="px-2.5 py-1 rounded-lg bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs font-bold num shrink-0">
        {usedSlots}/{maxAdmins} slot
      </span>
    {/if}
  </div>

  {#if errMsg}
    <div class="p-3 rounded-xl bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)] text-xs font-semibold" role="alert">
      {errMsg}
    </div>
  {/if}

  {#if dm.mode !== 'server' && !dm.serverReachable}
    <div class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs sm:text-sm text-[var(--text-secondary)]">
      Tersedia saat terhubung ke server Go DompetMungil. Buat akun Admin Aplikasi dari terminal server dengan <code>dompetmungil -setup-admin</code>.
    </div>
  {:else}
    {#if !loading && !configured}
      <div class="p-3.5 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs text-[var(--text-secondary)]">
        Belum ada akun Admin Aplikasi. Buat dari terminal server dengan perintah <code>dompetmungil -setup-admin</code>.
      </div>
    {/if}

    {#if dm.appAdmin}
      <div class="p-3.5 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-3">
        <div class="min-w-0">
          <p class="text-sm font-bold truncate">
            Sesi Admin Mandiri: {dm.appAdmin.display_name || 'Admin Aplikasi'} (@{dm.appAdmin.username})
          </p>
          <p class="text-xs text-[var(--text-muted)]">Dapat memantau atau mencabut Master Bridge Token dan lencana Admin.</p>
        </div>
        <button
          type="button"
          disabled={busy}
          onclick={handleAdminLogout}
          class="btn-danger !min-h-[44px] text-xs shrink-0"
        >
          Keluar Sesi Admin
        </button>
      </div>
    {/if}

    {#if dm.mode === 'server' && dm.user && !dm.user.is_app_admin && configured}
      <form onsubmit={handleLinkBadge} class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5 min-w-0">
        <p class="text-xs font-bold text-[var(--text-primary)]">Tautkan Lencana Admin ke @{dm.user.username}</p>
        <div class="grid sm:grid-cols-3 gap-2">
          <input type="text" required class="input-control !min-h-[44px] text-xs" bind:value={linkUser} placeholder="Username Admin Aplikasi" aria-label="Username Admin Aplikasi" />
          <input type="password" required class="input-control !min-h-[44px] text-xs" bind:value={linkPass} placeholder="Kata sandi Admin Aplikasi" aria-label="Kata sandi Admin Aplikasi" />
          <button type="submit" disabled={busy} class="btn-primary !min-h-[44px] text-xs">
            {busy ? 'Menautkan...' : 'Tautkan Lencana'}
          </button>
        </div>
      </form>
    {/if}

    {#if !dm.appAdmin && configured && dm.mode !== 'server'}
      <form onsubmit={handleStandaloneLogin} class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5 min-w-0">
        <p class="text-xs font-bold text-[var(--text-primary)]">Masuk Admin Aplikasi Mandiri</p>
        <div class="grid sm:grid-cols-3 gap-2">
          <input type="text" required class="input-control !min-h-[44px] text-xs" bind:value={admUser} placeholder="Username Admin" aria-label="Username Admin" />
          <input type="password" required class="input-control !min-h-[44px] text-xs" bind:value={admPass} placeholder="Kata sandi Admin" aria-label="Kata sandi Admin" />
          <button type="submit" disabled={busy} class="btn-secondary !min-h-[44px] text-xs">
            {busy ? 'Masuk...' : 'Masuk Admin'}
          </button>
        </div>
      </form>
    {/if}

    {#if grants.length > 0}
      <div class="space-y-2 pt-2 border-t border-[var(--border-subtle)]">
        <h3 class="text-xs font-bold text-[var(--text-secondary)]">Pemegang Lencana Admin ({grants.length}/{maxAdmins})</h3>
        <div class="divide-y divide-[var(--border-subtle)] rounded-xl border border-[var(--border-subtle)] overflow-hidden">
          {#each grants as g (g.user_id)}
            <div class="p-3 flex items-center justify-between gap-2 bg-[var(--bg-surface)]">
              <span class="text-sm font-semibold truncate">@{g.username}</span>
              {#if isPrivileged || dm.user?.user_id === g.user_id}
                <button
                  type="button"
                  disabled={busy}
                  onclick={() => handleRevokeGrant(g.user_id)}
                  class="btn-danger !min-h-[44px] !px-3.5 text-xs shrink-0"
                >
                  Lepas
                </button>
              {/if}
            </div>
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</section>
