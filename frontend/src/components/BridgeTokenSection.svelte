<script>
  import { dm, toast } from '../lib/store.svelte.js';
  import { serverApi } from '../lib/api.js';
  import Icon from './Icon.svelte';

  let tokens = $state([]);
  let loading = $state(false);
  let loadError = $state('');
  let creating = $state(false);
  let revokingId = $state('');
  let confirmRevokeId = $state('');

  let label = $state('');
  let defaultAccountId = $state('');
  let scopeRead = $state(true);
  let scopeWrite = $state(true);
  let formError = $state('');

  let newlyCreated = $state(null);
  let copied = $state(false);

  function resolveAccountName(accId) {
    if (!accId) return '';
    const found = dm.accounts.find((a) => a.id === accId);
    return found?.name || accId;
  }

  $effect(() => {
    if (dm.mode === 'server') {
      loadTokens();
    } else {
      tokens = [];
      loadError = '';
      newlyCreated = null;
      confirmRevokeId = '';
    }
  });

  async function loadTokens() {
    if (dm.mode !== 'server') return;
    loading = true;
    loadError = '';
    try {
      const res = await serverApi.getBridgeTokens();
      tokens = Array.isArray(res?.tokens) ? res.tokens : [];
    } catch (err) {
      loadError = err?.message || 'Gagal memuat daftar token Bridge API.';
    } finally {
      loading = false;
    }
  }

  function formatUnixTime(sec) {
    if (!sec) return 'Belum pernah dipakai';
    try {
      return new Intl.DateTimeFormat('id-ID', {
        day: '2-digit',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      }).format(new Date(Number(sec) * 1000));
    } catch {
      return String(sec);
    }
  }

  async function handleCreate(e) {
    e.preventDefault();
    formError = '';
    const cleanLabel = label.trim();
    if (!cleanLabel) {
      formError = 'Isi label token terlebih dahulu.';
      return;
    }
    const scopes = [];
    if (scopeRead) scopes.push('read');
    if (scopeWrite) scopes.push('write');
    if (scopes.length === 0) {
      formError = 'Pilih minimal satu izin (read atau write).';
      return;
    }

    creating = true;
    copied = false;
    try {
      const payload = { label: cleanLabel, scopes };
      if (defaultAccountId) {
        payload.default_account_id = defaultAccountId;
      }
      const created = await serverApi.createBridgeToken(payload);
      newlyCreated = created;
      label = '';
      defaultAccountId = '';
      scopeRead = true;
      scopeWrite = true;
      await loadTokens();
      toast('Token Bridge API dibuat. Segera salin sebelum ditutup.', 'success');
    } catch (err) {
      formError = err?.message || 'Gagal membuat token Bridge API.';
    } finally {
      creating = false;
    }
  }

  async function copyToken() {
    const val = newlyCreated?.token || '';
    if (!val) return;
    try {
      if (navigator?.clipboard?.writeText) {
        await navigator.clipboard.writeText(val);
      } else {
        const ta = document.createElement('textarea');
        ta.value = val;
        ta.setAttribute('readonly', '');
        ta.style.position = 'fixed';
        ta.style.opacity = '0';
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        document.body.removeChild(ta);
      }
      copied = true;
      toast('Token disalin ke clipboard.', 'success');
    } catch {
      toast('Gagal menyalin otomatis. Pilih teks token lalu salin manual.', 'error');
    }
  }

  async function handleRevoke(id) {
    revokingId = id;
    try {
      await serverApi.revokeBridgeToken(id);
      confirmRevokeId = '';
      await loadTokens();
      toast('Token Bridge API berhasil dicabut.', 'info');
    } catch (err) {
      toast(err?.message || 'Gagal mencabut token.', 'error');
    } finally {
      revokingId = '';
    }
  }
</script>

<section class="card-surface p-5 sm:p-6 space-y-4 min-w-0" aria-label="Token Bridge API Bumiayu Hall">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div class="flex items-start gap-3 min-w-0">
      <span class="w-10 h-10 rounded-xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex items-center justify-center shrink-0">
        <Icon name="key" size={18} />
      </span>
      <div class="min-w-0">
        <h2 class="text-lg font-bold">Bridge API (Bumiayu Hall)</h2>
        <p class="text-xs sm:text-sm text-[var(--text-muted)]">
          Untuk multi-pengguna yang efisien, buat 1 <strong>Master Bridge Token</strong> lewat terminal server:
          <code>dompetmungil -bridge-master-create &quot;Bumiayu Hall&quot;</code>. Master Token tidak dapat dibuat lewat Web UI dan hanya dapat dicabut oleh Admin Aplikasi.
        </p>
      </div>
    </div>
    {#if dm.mode === 'server' || dm.appAdmin}
      <button
        type="button"
        disabled={loading}
        onclick={loadTokens}
        class="btn-secondary !min-h-[44px] !px-3.5 text-xs shrink-0"
      >
        Muat Ulang
      </button>
    {/if}
  </div>

  {#if dm.mode !== 'server' && !dm.appAdmin}
    <div class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] text-xs sm:text-sm text-[var(--text-secondary)] space-y-1">
      <p class="font-semibold text-[var(--text-primary)]">Tersedia saat terhubung ke Mode Server atau Sesi Admin Aplikasi</p>
      <p>
        Bridge API berjalan di server Go DompetMungil. Masuk ke Mode Server pada kartu <strong>Mode Penyimpanan &amp; Server</strong> di atas atau gunakan flag CLI <code>-bridge-master-create</code> di perangkat server.
      </p>
    </div>
  {:else}
    <!-- Create Per-Account Token Form (Backward-Compatible) -->
    <form onsubmit={handleCreate} class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-3 min-w-0">
      <div class="grid sm:grid-cols-2 gap-3 min-w-0">
        <div class="min-w-0">
          <label for="bridge-token-label" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
            Label Integrasi (Per Akun, Opsional)
          </label>
          <input
            id="bridge-token-label"
            type="text"
            maxlength="80"
            class="input-control w-full"
            bind:value={label}
            placeholder="Bumiayu Hall"
          />
        </div>
        <div class="min-w-0">
          <label for="bridge-default-account" class="block text-xs font-semibold text-[var(--text-secondary)] mb-1">
            Dompet Default (Opsional)
          </label>
          <select
            id="bridge-default-account"
            class="input-control w-full"
            bind:value={defaultAccountId}
          >
            <option value="">Otomatis (dompet tunai pertama)</option>
            {#each dm.accounts as acc (acc.id)}
              <option value={acc.id}>{acc.name} ({acc.type})</option>
            {/each}
          </select>
        </div>
      </div>

      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pt-1">
        <fieldset class="flex flex-wrap items-center gap-4 min-w-0">
          <legend class="sr-only">Izin scope token</legend>
          <label class="inline-flex items-center gap-2 min-h-[36px] text-xs sm:text-sm font-medium text-[var(--text-primary)]">
            <input type="checkbox" class="w-4 h-4 rounded" bind:checked={scopeRead} />
            <span>Baca ringkasan &amp; akun (<code>read</code>)</span>
          </label>
          <label class="inline-flex items-center gap-2 min-h-[36px] text-xs sm:text-sm font-medium text-[var(--text-primary)]">
            <input type="checkbox" class="w-4 h-4 rounded" bind:checked={scopeWrite} />
            <span>Simpan transaksi (<code>write</code>)</span>
          </label>
        </fieldset>

        <button
          type="submit"
          disabled={creating}
          class="btn-primary !min-h-[44px] w-full sm:w-auto sm:px-6 text-sm shrink-0"
        >
          {creating ? 'Membuat...' : 'Buat Token'}
        </button>
      </div>

      {#if formError}
        <p class="text-xs font-semibold text-[var(--secondary)]" role="alert">{formError}</p>
      {/if}
    </form>

    <!-- One-time Secret Reveal Panel -->
    {#if newlyCreated}
      <div
        class="p-4 rounded-2xl bg-[var(--zest-soft)] border border-[var(--border-strong)] space-y-3 min-w-0"
        role="region"
        aria-label="Token bridge baru yang hanya ditampilkan sekali"
      >
        <div class="space-y-1">
          <p class="text-sm font-bold text-[var(--on-zest-soft)] break-words">
            Token "{newlyCreated.label}" siap digunakan
          </p>
          <p class="text-xs text-[var(--on-zest-soft)]">
            Salin dan simpan token ini sekarang di konfigurasi Bumiayu Hall. Setelah kotak ini ditutup, nilai token tidak dapat dilihat kembali.
          </p>
          {#if newlyCreated.owner_username || newlyCreated.default_account_id}
            <p class="text-xs font-semibold text-[var(--on-zest-soft)] break-words">
              {#if newlyCreated.owner_username}
                Pemilik: {newlyCreated.owner_username}{newlyCreated.owner_role ? ` (${newlyCreated.owner_role})` : ''}
              {/if}
              {#if newlyCreated.owner_username && newlyCreated.default_account_id}
                {' · '}
              {/if}
              {#if newlyCreated.default_account_id}
                Dompet default: {resolveAccountName(newlyCreated.default_account_id)}
              {/if}
            </p>
          {/if}
        </div>

        <div class="p-3 rounded-xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-xs sm:text-sm num text-[var(--text-primary)] break-all select-all">
          {newlyCreated.token}
        </div>

        <div class="flex flex-wrap gap-2">
          <button
            type="button"
            onclick={copyToken}
            class="btn-primary !min-h-[44px] text-xs sm:text-sm"
          >
            <Icon name={copied ? 'check' : 'copy'} size={16} />
            <span>{copied ? 'Tersalin' : 'Salin Token'}</span>
          </button>
          <button
            type="button"
            onclick={() => { newlyCreated = null; copied = false; }}
            class="btn-secondary !min-h-[44px] text-xs sm:text-sm"
          >
            Selesai &amp; Tutup
          </button>
        </div>
      </div>
    {/if}

    <!-- Token List States (R-27) -->
    {#if loading && tokens.length === 0}
      <p class="text-xs sm:text-sm text-[var(--text-muted)] py-4">Memuat daftar token bridge...</p>
    {:else if loadError}
      <div class="p-4 rounded-2xl bg-[var(--secondary-soft)] border border-[var(--secondary)] flex flex-wrap items-center justify-between gap-3" role="alert">
        <p class="text-xs sm:text-sm font-semibold text-[var(--on-secondary-soft)]">{loadError}</p>
        <button type="button" onclick={loadTokens} class="btn-secondary !min-h-[44px] text-xs shrink-0">Coba Lagi</button>
      </div>
    {:else if tokens.length === 0}
      <div class="p-5 rounded-2xl bg-[var(--bg-low)] border border-dashed border-[var(--border-subtle)] text-center space-y-1">
        <p class="text-sm font-semibold text-[var(--text-primary)]">Belum ada token Bridge API</p>
        <p class="text-xs text-[var(--text-muted)]">Buat Master Bridge Token lewat terminal server atau buat token per akun di atas.</p>
      </div>
    {:else}
      <div class="divide-y divide-[var(--border-subtle)] rounded-2xl border border-[var(--border-subtle)] overflow-hidden min-w-0">
        {#each tokens as tok (tok.id)}
          {@const isMaster = Boolean(tok.is_master || tok.scopes?.includes('admin'))}
          {@const canRevoke = !isMaster || Boolean(dm.appAdmin || dm.user?.is_app_admin)}
          <div class="p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-[var(--bg-surface)] min-w-0">
            <div class="min-w-0 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2 min-w-0">
                <span class="text-sm font-bold text-[var(--text-primary)] break-words">{tok.label}</span>
                <span
                  class="px-2 py-0.5 rounded-md text-[11px] font-bold
                    {tok.active
                      ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]'
                      : 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'}"
                >
                  {tok.active ? 'Aktif' : 'Dicabut'}
                </span>
                {#if isMaster}
                  <span class="px-2 py-0.5 rounded-md text-[11px] font-bold bg-[var(--zest-soft)] text-[var(--on-zest-soft)]">
                    Master Bridge (CLI)
                  </span>
                {/if}
                {#each tok.scopes as sc}
                  <span class="px-2 py-0.5 rounded-md text-[11px] font-semibold bg-[var(--bg-low)] border border-[var(--border-subtle)] text-[var(--text-secondary)] num">
                    {sc}
                  </span>
                {/each}
                {#if !isMaster && tok.owner_username}
                  <span class="px-2 py-0.5 rounded-md text-[11px] font-semibold bg-[var(--accent-soft)] text-[var(--on-accent-soft)] max-w-full break-words">
                    Pemilik: {tok.owner_username}{tok.owner_role ? ` (${tok.owner_role})` : ''}
                  </span>
                {/if}
                {#if tok.default_account_id}
                  <span class="px-2 py-0.5 rounded-md text-[11px] font-semibold bg-[var(--zest-soft)] text-[var(--on-zest-soft)] max-w-full break-words">
                    Dompet: {resolveAccountName(tok.default_account_id)}
                  </span>
                {/if}
              </div>
              <p class="text-xs text-[var(--text-muted)] break-words">
                ID: <span class="num">{tok.id}</span> · Dibuat: {formatUnixTime(tok.created_at)} · Terakhir dipakai: {formatUnixTime(tok.last_used_at)}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2 shrink-0">
              {#if tok.active}
                {#if confirmRevokeId === tok.id}
                  <button
                    type="button"
                    disabled={revokingId === tok.id}
                    onclick={() => handleRevoke(tok.id)}
                    class="btn-danger !min-h-[44px] !px-3.5 text-xs font-bold"
                  >
                    {revokingId === tok.id ? 'Mencabut...' : 'Ya, Cabut'}
                  </button>
                  <button
                    type="button"
                    onclick={() => (confirmRevokeId = '')}
                    class="btn-secondary !min-h-[44px] !px-3 text-xs"
                  >
                    Batal
                  </button>
                {:else}
                  <button
                    type="button"
                    disabled={!canRevoke}
                    title={!canRevoke ? 'Hanya Admin Aplikasi yang dapat mencabut Master Bridge Token.' : undefined}
                    onclick={() => (confirmRevokeId = tok.id)}
                    class="btn-danger !min-h-[44px] !px-3.5 text-xs disabled:opacity-40"
                  >
                    Cabut
                  </button>
                {/if}
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</section>
