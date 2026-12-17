<script>
  import { onMount } from 'svelte';
  import { dm, initApp } from './lib/store.svelte.js';
  import AppShell from './components/AppShell.svelte';
  import OnboardingView from './components/OnboardingView.svelte';
  import TxModal from './components/TxModal.svelte';
  import DashboardView from './views/DashboardView.svelte';
  import TransactionsView from './views/TransactionsView.svelte';
  import BankImportView from './views/BankImportView.svelte';
  import PlanningView from './views/PlanningView.svelte';
  import PrintView from './views/PrintView.svelte';
  import SettingsView from './views/SettingsView.svelte';

  onMount(() => {
    initApp();
  });
</script>

{#if dm.mode === 'booting'}
  <div class="min-h-screen flex items-center justify-center p-6">
    <p class="text-sm font-semibold text-[var(--text-muted)]">Menyiapkan DompetMungil...</p>
  </div>
{:else if dm.mode === 'onboarding'}
  <OnboardingView />
{:else}
  <AppShell>
    {#if dm.route === 'dashboard'}
      <DashboardView />
    {:else if dm.route === 'transactions'}
      <TransactionsView />
    {:else if dm.route === 'import'}
      <BankImportView />
    {:else if dm.route === 'planning'}
      <PlanningView />
    {:else if dm.route === 'print'}
      <PrintView />
    {:else if dm.route === 'settings'}
      <SettingsView />
    {/if}
  </AppShell>
  <TxModal />
{/if}

<!-- Live Toast Region (non-blocking top-right below navbar) -->
<div class="no-print fixed top-22 right-4 z-50 flex flex-col gap-2 max-w-sm pointer-events-none" aria-live="polite" aria-atomic="true">
  {#each dm.toasts as t (t.id)}
    <div
      class="pointer-events-auto px-4 py-3 rounded-2xl text-sm font-semibold border shadow-lg
        {t.kind === 'error'
          ? 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)] border-[var(--secondary)]'
          : 'bg-[var(--bg-surface)] text-[var(--text-primary)] border-[var(--border-strong)]'}"
    >
      {t.message}
    </div>
  {/each}
</div>
