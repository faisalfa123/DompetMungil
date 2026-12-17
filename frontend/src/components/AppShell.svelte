<script>
  import { onMount, tick } from 'svelte';
  import { Spring } from 'svelte/motion';
  import {
    dm,
    navigate,
    toggleTheme,
    togglePrivacy,
    openTxModal,
  } from '../lib/store.svelte.js';
  import Icon from './Icon.svelte';

  let { children } = $props();

  const DESKTOP_NAV = [
    { id: 'dashboard', label: 'Beranda', icon: 'home' },
    { id: 'transactions', label: 'Transaksi', icon: 'list' },
    { id: 'import', label: 'Impor Bank', icon: 'import' },
    { id: 'planning', label: 'Rencana', icon: 'piggy' },
    { id: 'print', label: 'Cetak', icon: 'printer' },
    { id: 'settings', label: 'Pengaturan', icon: 'settings' },
  ];

  let navContainerEl = $state(null);
  let btnEls = $state({});
  let pillReady = $state(false);

  const pillLeft = new Spring(0, { stiffness: 0.18, damping: 0.62 });
  const pillWidth = new Spring(84, { stiffness: 0.18, damping: 0.62 });

  async function syncPillPosition() {
    await tick();
    const target = btnEls[dm.route];
    if (!target || !navContainerEl) return;
    pillLeft.target = target.offsetLeft;
    pillWidth.target = target.offsetWidth;
    pillReady = true;
  }

  $effect(() => {
    void dm.route;
    syncPillPosition();
  });

  onMount(() => {
    syncPillPosition();
    const onResize = () => syncPillPosition();
    const onKeyDown = (e) => {
      if (e.key === 'Escape' && dm.mobileMenuOpen) {
        dm.mobileMenuOpen = false;
      }
    };
    window.addEventListener('resize', onResize);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('resize', onResize);
      window.removeEventListener('keydown', onKeyDown);
    };
  });
</script>

<div class="min-h-screen flex flex-col">
  <!-- Desktop Floating Navigation Shell (Single Glass Element per R-10) -->
  <header class="no-print sticky top-3 z-40 px-3 sm:px-6 max-w-6xl w-full mx-auto">
    <div class="nav-glass rounded-2xl border border-[var(--border-subtle)] px-3 sm:px-4 h-16 flex items-center justify-between gap-3">
      <!-- Brand Identity -->
      <a
        href="#beranda"
        onclick={(e) => { e.preventDefault(); navigate('dashboard'); }}
        class="flex items-center gap-2.5 min-w-0 no-underline rounded-xl px-1 py-1"
      >
        <span class="w-9 h-9 rounded-xl bg-[var(--primary)] text-[var(--on-primary)] flex items-center justify-center shrink-0">
          <Icon name="sprout" size={20} />
        </span>
        <span class="leading-tight min-w-0">
          <span class="block font-display font-semibold text-base tracking-tight text-[var(--text-primary)] truncate">
            {dm.settings.family_title || 'DompetMungil'}
          </span>
          <span class="block text-[11px] font-medium text-[var(--text-muted)] truncate">
            {dm.mode === 'server' ? 'Mode Server' : 'Mode Lokal'}
          </span>
        </span>
      </a>

      <!-- Desktop Spring Pill Navigation -->
      <nav
        bind:this={navContainerEl}
        aria-label="Navigasi Utama"
        class="hidden md:flex items-center relative bg-[var(--bg-low)] border border-[var(--border-subtle)] rounded-full p-1 gap-0.5"
      >
        {#if pillReady}
          <span
            aria-hidden="true"
            class="absolute top-1 bottom-1 rounded-full bg-[var(--primary)] pointer-events-none"
            style="left: {pillLeft.current}px; width: {pillWidth.current}px;"
          ></span>
        {/if}

        {#each DESKTOP_NAV as item}
          {@const active = dm.route === item.id}
          <button
            type="button"
            bind:this={btnEls[item.id]}
            onclick={() => navigate(item.id)}
            aria-current={active ? 'page' : undefined}
            class="relative z-10 inline-flex items-center gap-1.5 px-3.5 min-h-[36px] rounded-full text-sm font-semibold transition-colors whitespace-nowrap
              {active ? 'text-[var(--on-primary)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
          >
            <Icon name={item.icon} size={16} />
            <span>{item.label}</span>
          </button>
        {/each}
      </nav>

      <!-- Utility Controls & Primary CTA -->
      <div class="flex items-center gap-1 shrink-0">
        <button
          type="button"
          onclick={togglePrivacy}
          aria-label={dm.hideAmounts ? 'Tampilkan nominal rupiah' : 'Sembunyikan nominal rupiah'}
          title={dm.hideAmounts ? 'Tampilkan Nominal' : 'Mode Privasi'}
          class="w-11 h-11 rounded-xl flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--bg-low)] transition-colors"
        >
          <Icon name={dm.hideAmounts ? 'eyeOff' : 'eye'} size={18} />
        </button>

        <button
          type="button"
          onclick={toggleTheme}
          aria-label={dm.theme === 'dark' ? 'Aktifkan mode terang' : 'Aktifkan mode malam Starlight'}
          title={dm.theme === 'dark' ? 'Mode Terang' : 'Mode Malam Starlight'}
          class="w-11 h-11 rounded-xl flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--bg-low)] transition-colors"
        >
          <Icon name={dm.theme === 'dark' ? 'sun' : 'moon'} size={18} />
        </button>

        <button
          type="button"
          onclick={() => openTxModal(null, 'expense')}
          class="hidden md:inline-flex btn-primary !min-h-[40px] !px-4 !py-2 !rounded-full text-sm"
        >
          <Icon name="plus" size={16} />
          <span>Catat</span>
        </button>

        <!-- Mobile Menu Sheet Trigger (for Cetak & Pengaturan) -->
        <button
          type="button"
          onclick={() => (dm.mobileMenuOpen = !dm.mobileMenuOpen)}
          aria-expanded={dm.mobileMenuOpen}
          aria-label="Buka menu tambahan"
          class="md:hidden w-11 h-11 rounded-xl flex items-center justify-center text-[var(--text-primary)] hover:bg-[var(--bg-low)]"
        >
          <Icon name={dm.mobileMenuOpen ? 'close' : 'menu'} size={20} />
        </button>
      </div>
    </div>

    <!-- Mobile Secondary Sheet (Cetak & Pengaturan) -->
    {#if dm.mobileMenuOpen}
      <div
        class="md:hidden mt-2 p-2 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-lg flex flex-col gap-1"
        role="region"
        aria-label="Menu tambahan"
      >
        <button
          type="button"
          onclick={() => navigate('print')}
          class="flex items-center gap-3 px-3.5 min-h-[44px] rounded-xl text-left text-sm font-semibold
            {dm.route === 'print' ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' : 'text-[var(--text-primary)] hover:bg-[var(--bg-low)]'}"
        >
          <Icon name="printer" size={18} />
          <span>Studio Cetak Laporan</span>
        </button>
        <button
          type="button"
          onclick={() => navigate('settings')}
          class="flex items-center gap-3 px-3.5 min-h-[44px] rounded-xl text-left text-sm font-semibold
            {dm.route === 'settings' ? 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]' : 'text-[var(--text-primary)] hover:bg-[var(--bg-low)]'}"
        >
          <Icon name="settings" size={18} />
          <span>Pengaturan &amp; Otak Pemilah</span>
        </button>
      </div>
    {/if}
  </header>

  <!-- Main Workspace -->
  <main id="main-content" class="flex-1 max-w-6xl w-full mx-auto px-3 sm:px-6 pt-5 pb-28 md:pb-12">
    {@render children()}
  </main>

  <!-- Mobile Bottom Navigation Dock (with Center Raised Tactile FAB) -->
  <nav
    aria-label="Navigasi Seluler"
    class="no-print md:hidden fixed bottom-0 inset-x-0 z-40 nav-glass border-t border-[var(--border-subtle)] px-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] pt-1.5"
  >
    <div class="grid grid-cols-5 items-center max-w-md mx-auto">
      <button
        type="button"
        onclick={() => navigate('dashboard')}
        aria-current={dm.route === 'dashboard' ? 'page' : undefined}
        class="flex flex-col items-center justify-center min-h-[48px] rounded-xl text-[11px] font-semibold gap-0.5
          {dm.route === 'dashboard' ? 'text-[var(--primary)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="home" size={20} />
        <span>Beranda</span>
      </button>

      <button
        type="button"
        onclick={() => navigate('transactions')}
        aria-current={dm.route === 'transactions' ? 'page' : undefined}
        class="flex flex-col items-center justify-center min-h-[48px] rounded-xl text-[11px] font-semibold gap-0.5
          {dm.route === 'transactions' ? 'text-[var(--primary)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="list" size={20} />
        <span>Transaksi</span>
      </button>

      <div class="flex justify-center">
        <button
          type="button"
          onclick={() => openTxModal(null, 'expense')}
          aria-label="Catat transaksi baru"
          class="-mt-5 w-13 h-13 rounded-2xl bg-[var(--primary)] text-[var(--on-primary)] flex items-center justify-center transition-transform active:scale-95"
          style="box-shadow: var(--shadow-fab);"
        >
          <Icon name="plus" size={24} />
        </button>
      </div>

      <button
        type="button"
        onclick={() => navigate('import')}
        aria-current={dm.route === 'import' ? 'page' : undefined}
        class="flex flex-col items-center justify-center min-h-[48px] rounded-xl text-[11px] font-semibold gap-0.5
          {dm.route === 'import' ? 'text-[var(--primary)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="import" size={20} />
        <span>Impor</span>
      </button>

      <button
        type="button"
        onclick={() => navigate('planning')}
        aria-current={dm.route === 'planning' ? 'page' : undefined}
        class="flex flex-col items-center justify-center min-h-[48px] rounded-xl text-[11px] font-semibold gap-0.5
          {dm.route === 'planning' ? 'text-[var(--primary)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="piggy" size={20} />
        <span>Rencana</span>
      </button>
    </div>
  </nav>
</div>
