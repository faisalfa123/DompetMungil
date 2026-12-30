<script>
  import { onMount, tick } from 'svelte';
  import { Spring } from 'svelte/motion';
  import {
    dm,
    navigate,
    toggleTheme,
    togglePrivacy,
    openTxModal,
    startTutorial,
    openChangelogModal,
  } from '../lib/store.svelte.js';
  import { APP_VERSION } from '../lib/release-notes.js';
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

  // Desktop pill spring
  let navContainerEl = $state(null);
  let btnEls = $state({});
  let pillReady = $state(false);
  const pillLeft = new Spring(0, { stiffness: 0.2, damping: 0.64 });
  const pillWidth = new Spring(84, { stiffness: 0.2, damping: 0.64 });

  // Mobile 5-slot bottom dock sliding pill spring
  let dockContainerEl = $state(null);
  let dockBtnEls = $state({});
  let dockPillVisible = $state(false);
  const dockLeft = new Spring(0, { stiffness: 0.22, damping: 0.62 });
  const dockWidth = new Spring(64, { stiffness: 0.22, damping: 0.62 });

  async function syncPills() {
    await tick();
    const targetDesktop = btnEls[dm.route];
    if (targetDesktop && navContainerEl) {
      pillLeft.target = targetDesktop.offsetLeft;
      pillWidth.target = targetDesktop.offsetWidth;
      pillReady = true;
    }

    const targetDock = dockBtnEls[dm.route];
    if (targetDock && dockContainerEl) {
      dockLeft.target = targetDock.offsetLeft + 4;
      dockWidth.target = Math.max(44, targetDock.offsetWidth - 8);
      dockPillVisible = true;
    } else {
      dockPillVisible = false;
    }
  }

  $effect(() => {
    void dm.route;
    syncPills();
  });

  onMount(() => {
    syncPills();
    const onResize = () => syncPills();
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
  <!-- Top Floating Navigation Shell (Single Glass Element per R-10) -->
  <header class="no-print sticky top-3 z-40 px-3 sm:px-6 max-w-6xl w-full mx-auto">
    <div class="nav-glass rounded-2xl border border-[var(--border-subtle)] px-2.5 sm:px-4 h-16 flex items-center justify-between gap-1.5 sm:gap-2.5">
      <!-- Brand Identity + Sibling Version Badge -->
      <div class="flex items-center gap-2 min-w-0">
        <a
          href="#beranda"
          onclick={(e) => { e.preventDefault(); navigate('dashboard'); }}
          class="flex items-center gap-2 sm:gap-2.5 min-w-0 no-underline rounded-xl px-1 py-1"
        >
          <span class="w-9 h-9 rounded-xl bg-[var(--zest)] text-[var(--on-zest)] flex items-center justify-center shrink-0">
            <Icon name="sprout" size={20} />
          </span>
          <span class="leading-tight min-w-0">
            <span class="block font-display font-semibold text-sm sm:text-base tracking-tight text-[var(--text-primary)] truncate">
              {dm.settings.family_title || 'DompetMungil'}
            </span>
            <span class="block text-[11px] font-medium text-[var(--text-muted)] truncate">
              {dm.mode === 'server' ? 'Mode Server' : 'Mode Lokal'}
            </span>
          </span>
        </a>
        <button
          type="button"
          onclick={() => openChangelogModal('latest')}
          title="Lihat catatan rilis"
          aria-label={`Lihat catatan rilis ${APP_VERSION}`}
          class="hidden lg:inline-flex items-center px-2 min-h-[26px] rounded-full text-[10px] font-bold bg-[var(--bg-low)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:border-[var(--primary)] hover:text-[var(--primary)] transition-colors whitespace-nowrap shrink-0 num"
        >
          {APP_VERSION}
        </button>
      </div>

      <!-- Desktop Spring Pill Navigation -->
      <nav
        bind:this={navContainerEl}
        aria-label="Navigasi Utama"
        class="hidden md:flex items-center relative bg-[var(--bg-low)] border border-[var(--border-subtle)] rounded-full p-1 gap-0.5"
      >
        {#if pillReady}
          <span
            aria-hidden="true"
            class="absolute top-1 bottom-1 rounded-full bg-[var(--zest)] pointer-events-none"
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
            class="relative z-10 inline-flex items-center gap-1.5 px-3 min-h-[36px] rounded-full text-sm font-bold transition-colors whitespace-nowrap
              {active ? 'text-[var(--on-zest)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
          >
            <Icon name={item.icon} size={16} />
            <span>{item.label}</span>
          </button>
        {/each}
      </nav>

      <!-- Utility Controls & Primary CTA -->
      <div class="flex items-center gap-0.5 sm:gap-1 shrink-0">
        <button
          type="button"
          onclick={() => startTutorial(0)}
          aria-label="Mulai tutorial interaktif"
          title="Tutorial Interaktif"
          class="w-11 h-11 rounded-xl flex items-center justify-center text-[var(--text-secondary)] hover:bg-[var(--bg-low)] hover:text-[var(--primary)] transition-colors"
        >
          <Icon name="help" size={18} />
        </button>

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

        <!-- Mobile Menu Sheet Trigger (Impor Bank, Studio Cetak & Catatan Rilis) -->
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

    <!-- Mobile Secondary Sheet (Impor Mutasi, Studio Cetak & Catatan Rilis) -->
    {#if dm.mobileMenuOpen}
      <div
        class="md:hidden mt-2 p-2 rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] shadow-lg flex flex-col gap-1"
        role="region"
        aria-label="Menu tambahan"
      >
        <button
          type="button"
          onclick={() => navigate('import')}
          class="flex items-center gap-3 px-3.5 min-h-[44px] rounded-xl text-left text-sm font-semibold
            {dm.route === 'import' ? 'bg-[var(--zest)] text-[var(--on-zest)]' : 'text-[var(--text-primary)] hover:bg-[var(--bg-low)]'}"
        >
          <Icon name="import" size={18} />
          <span>Impor Mutasi Bank</span>
        </button>
        <button
          type="button"
          onclick={() => navigate('print')}
          class="flex items-center gap-3 px-3.5 min-h-[44px] rounded-xl text-left text-sm font-semibold
            {dm.route === 'print' ? 'bg-[var(--zest)] text-[var(--on-zest)]' : 'text-[var(--text-primary)] hover:bg-[var(--bg-low)]'}"
        >
          <Icon name="printer" size={18} />
          <span>Studio Cetak Laporan</span>
        </button>
        <button
          type="button"
          onclick={() => openChangelogModal('latest')}
          class="flex items-center justify-between gap-3 px-3.5 min-h-[44px] rounded-xl text-left text-sm font-semibold text-[var(--text-secondary)] hover:bg-[var(--bg-low)] border-t border-[var(--border-subtle)] mt-1 pt-1"
        >
          <span class="flex items-center gap-3">
            <Icon name="history" size={18} />
            <span>Catatan Rilis</span>
          </span>
          <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-[var(--bg-low)] text-[var(--text-primary)] num">
            {APP_VERSION}
          </span>
        </button>
      </div>
    {/if}
  </header>

  <!-- Main Workspace -->
  <main id="main-content" class="flex-1 max-w-6xl w-full mx-auto px-3 sm:px-6 pt-5 pb-28 md:pb-12">
    {@render children()}
  </main>

  <!-- Mobile 5-Slot Bottom Navigation Dock (4 Menu + Center '+' FAB + Animated Sliding Pill) -->
  <nav
    aria-label="Navigasi Seluler"
    class="no-print md:hidden fixed bottom-0 inset-x-0 z-40 nav-glass border-t border-[var(--border-subtle)] px-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] pt-1.5"
  >
    <div bind:this={dockContainerEl} class="grid grid-cols-5 items-center max-w-md mx-auto relative">
      {#if dockPillVisible}
        <span
          aria-hidden="true"
          data-dock-pill="true"
          class="absolute top-0.5 bottom-0.5 rounded-2xl bg-[var(--zest)] pointer-events-none"
          style="left: {dockLeft.current}px; width: {dockWidth.current}px;"
        ></span>
      {/if}

      <button
        type="button"
        bind:this={dockBtnEls['dashboard']}
        onclick={() => navigate('dashboard')}
        aria-current={dm.route === 'dashboard' ? 'page' : undefined}
        class="relative z-10 flex flex-col items-center justify-center min-h-[48px] rounded-2xl text-[11px] font-bold gap-0.5 transition-colors
          {dm.route === 'dashboard' ? 'text-[var(--on-zest)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="home" size={20} />
        <span>Beranda</span>
      </button>

      <button
        type="button"
        bind:this={dockBtnEls['transactions']}
        onclick={() => navigate('transactions')}
        aria-current={dm.route === 'transactions' ? 'page' : undefined}
        class="relative z-10 flex flex-col items-center justify-center min-h-[48px] rounded-2xl text-[11px] font-bold gap-0.5 transition-colors
          {dm.route === 'transactions' ? 'text-[var(--on-zest)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="list" size={20} />
        <span>Transaksi</span>
      </button>

      <div class="relative z-10 flex justify-center">
        <button
          type="button"
          onclick={() => openTxModal(null, 'expense')}
          aria-label="Catat transaksi baru"
          class="-mt-5 w-13 h-13 rounded-2xl bg-[var(--primary)] text-[var(--on-primary)] border-2 border-[var(--zest)] flex items-center justify-center transition-transform active:scale-90"
          style="box-shadow: var(--shadow-fab);"
        >
          <Icon name="plus" size={24} />
        </button>
      </div>

      <button
        type="button"
        bind:this={dockBtnEls['planning']}
        onclick={() => navigate('planning')}
        aria-current={dm.route === 'planning' ? 'page' : undefined}
        class="relative z-10 flex flex-col items-center justify-center min-h-[48px] rounded-2xl text-[11px] font-bold gap-0.5 transition-colors
          {dm.route === 'planning' ? 'text-[var(--on-zest)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="piggy" size={20} />
        <span>Rencana</span>
      </button>

      <button
        type="button"
        bind:this={dockBtnEls['settings']}
        onclick={() => navigate('settings')}
        aria-current={dm.route === 'settings' ? 'page' : undefined}
        class="relative z-10 flex flex-col items-center justify-center min-h-[48px] rounded-2xl text-[11px] font-bold gap-0.5 transition-colors
          {dm.route === 'settings' ? 'text-[var(--on-zest)]' : 'text-[var(--text-muted)]'}"
      >
        <Icon name="settings" size={20} />
        <span>Pengaturan</span>
      </button>
    </div>
  </nav>
</div>
