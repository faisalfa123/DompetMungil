<script>
  import {
    dm,
    closeReleaseModal,
    startTutorial,
  } from '../lib/store.svelte.js';
  import { APP_VERSION, RELEASE_HISTORY } from '../lib/release-notes.js';
  import { getMascotNpcMeta } from '../lib/tutorial-steps.js';
  import MascotAvatar from './MascotAvatar.svelte';
  import Icon from './Icon.svelte';

  let activeTab = $state('latest');
  let modalEl = $state(null);

  const latestRelease = RELEASE_HISTORY[0];
  const pastReleases = RELEASE_HISTORY.slice(1);
  const npc = $derived(getMascotNpcMeta(dm.mascot));

  $effect(() => {
    if (dm.releaseModal.open) {
      activeTab = dm.releaseModal.initialTab || 'latest';
      setTimeout(() => {
        if (modalEl && typeof modalEl.focus === 'function') modalEl.focus();
      }, 20);
    }
  });

  function onKeyDown(e) {
    if (dm.releaseModal.open && e.key === 'Escape') {
      e.preventDefault();
      closeReleaseModal({ markSeen: true });
    }
  }

  function handleBackdropClick(e) {
    if (e.target === e.currentTarget) {
      closeReleaseModal({ markSeen: true });
    }
  }

  function badgeClass(kind) {
    if (kind === 'Fitur Baru' || kind === 'Desain Baru') {
      return 'bg-[var(--zest-soft)] text-[var(--on-zest-soft)]';
    }
    if (kind === 'Keamanan Data' || kind === 'Perbaikan') {
      return 'bg-[var(--primary-soft)] text-[var(--on-primary-soft)]';
    }
    return 'bg-[var(--accent-soft)] text-[var(--on-accent-soft)]';
  }
</script>

<svelte:window onkeydown={onKeyDown} />

{#if dm.releaseModal.open}
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_noninteractive_element_interactions -->
  <div
    class="no-print fixed inset-0 z-[70] flex items-center justify-center p-4 bg-black/60"
    style="backdrop-filter: blur(4px); -webkit-backdrop-filter: blur(4px);"
    onclick={handleBackdropClick}
    role="presentation"
  >
    <div
      bind:this={modalEl}
      tabindex="-1"
      role="dialog"
      aria-modal="true"
      aria-labelledby="release-modal-title"
      class="w-full max-w-lg max-h-[calc(100dvh-2rem)] flex flex-col rounded-3xl bg-[var(--bg-surface)] border border-[var(--border-subtle)] overflow-hidden"
      style="box-shadow: var(--shadow-modal);"
    >
      {#if dm.releaseModal.kind === 'welcome'}
        <div class="p-6 overflow-y-auto space-y-5">
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3.5 min-w-0">
              <div
                class="w-16 h-16 rounded-2xl border border-[var(--border-subtle)] flex items-center justify-center shrink-0"
                style="background-color: var(--mascot-frame-bg);"
              >
                <MascotAvatar mascot={dm.mascot} mood="happy" size={56} idle={true} />
              </div>
              <div class="min-w-0">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-[var(--zest)] text-[var(--on-zest)]">
                  {APP_VERSION}
                </span>
                <h2 id="release-modal-title" class="font-display text-xl sm:text-2xl font-semibold tracking-tight mt-1 text-[var(--text-primary)]">
                  Selamat Datang di DompetMungil
                </h2>
              </div>
            </div>
            <button
              type="button"
              onclick={() => closeReleaseModal({ markSeen: true })}
              aria-label="Tutup jendela selamat datang"
              class="w-10 h-10 rounded-xl flex items-center justify-center text-[var(--text-muted)] hover:bg-[var(--bg-low)] hover:text-[var(--text-primary)] shrink-0"
            >
              <Icon name="close" size={18} />
            </button>
          </div>

          <p class="text-sm text-[var(--text-secondary)] leading-relaxed">
            Halo! Aku <strong>{npc.name}</strong>. DompetMungil siap membantu mencatat arus kas harian dan membagi anggaran keluarga tanpa mengirim data pribadimu ke luar perangkat.
          </p>

          <ul class="space-y-2.5">
            <li class="flex items-start gap-3 p-3 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
              <span class="w-8 h-8 rounded-xl bg-[var(--primary-soft)] text-[var(--on-primary-soft)] flex items-center justify-center shrink-0">
                <Icon name="lock" size={16} />
              </span>
              <div class="text-xs sm:text-sm min-w-0">
                <p class="font-bold text-[var(--text-primary)]">Privat &amp; Lokal di Perangkat</p>
                <p class="text-[var(--text-secondary)]">Catatan disimpan di browser (IndexedDB) atau server pribadi terenkripsi, lengkap dengan Mode Privasi.</p>
              </div>
            </li>
            <li class="flex items-start gap-3 p-3 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
              <span class="w-8 h-8 rounded-xl bg-[var(--zest-soft)] text-[var(--on-zest-soft)] flex items-center justify-center shrink-0">
                <Icon name="import" size={16} />
              </span>
              <div class="text-xs sm:text-sm min-w-0">
                <p class="font-bold text-[var(--text-primary)]">Impor Mutasi Bank Anti-Duplikat</p>
                <p class="text-[var(--text-secondary)]">Baca file CSV, Excel, atau PDF e-Statement dan pilah kategori secara otomatis tanpa tercatat ganda.</p>
              </div>
            </li>
            <li class="flex items-start gap-3 p-3 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)]">
              <span class="w-8 h-8 rounded-xl bg-[var(--accent-soft)] text-[var(--on-accent-soft)] flex items-center justify-center shrink-0">
                <Icon name="piggy" size={16} />
              </span>
              <div class="text-xs sm:text-sm min-w-0">
                <p class="font-bold text-[var(--text-primary)]">Porsi Gaji (%) &amp; Celengan Impian</p>
                <p class="text-[var(--text-secondary)]">Rencanakan pembagian gaji 50/20/20/10, batas kategori bulanan, dan arsip laporan A4 siap cetak.</p>
              </div>
            </li>
          </ul>
        </div>

        <div class="px-6 py-4 bg-[var(--bg-low)] border-t border-[var(--border-subtle)] flex flex-col-reverse sm:flex-row items-stretch sm:items-center justify-end gap-2.5">
          <button
            type="button"
            onclick={() => closeReleaseModal({ markSeen: true })}
            class="btn-secondary !min-h-[44px] text-sm"
          >
            Langsung Pakai
          </button>
          <button
            type="button"
            onclick={() => startTutorial(0)}
            class="btn-primary !min-h-[44px] text-sm"
          >
            <Icon name="help" size={16} />
            <span>Mulai Tutorial Interaktif</span>
          </button>
        </div>
      {:else}
        <!-- Changelog / Patch Update Mode -->
        <div class="px-6 pt-5 pb-4 border-b border-[var(--border-subtle)] space-y-3">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-2 mb-1">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-[var(--zest)] text-[var(--on-zest)]">
                  {APP_VERSION}
                </span>
                <span class="text-xs font-medium text-[var(--text-muted)]">{latestRelease.date}</span>
              </div>
              <h2 id="release-modal-title" class="font-display text-xl sm:text-2xl font-semibold tracking-tight text-[var(--text-primary)]">
                Apa yang Baru di DompetMungil
              </h2>
            </div>
            <button
              type="button"
              onclick={() => closeReleaseModal({ markSeen: true })}
              aria-label="Tutup catatan rilis"
              class="w-10 h-10 rounded-xl flex items-center justify-center text-[var(--text-muted)] hover:bg-[var(--bg-low)] hover:text-[var(--text-primary)] shrink-0"
            >
              <Icon name="close" size={18} />
            </button>
          </div>

          <div class="inline-flex p-1 rounded-xl bg-[var(--bg-low)] border border-[var(--border-subtle)] gap-1" role="tablist" aria-label="Tab catatan rilis">
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'latest'}
              onclick={() => (activeTab = 'latest')}
              class="px-3.5 min-h-[36px] rounded-lg text-xs sm:text-sm font-semibold transition-colors
                {activeTab === 'latest' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
            >
              Terbaru ({APP_VERSION})
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === 'history'}
              onclick={() => (activeTab = 'history')}
              class="inline-flex items-center gap-1.5 px-3.5 min-h-[36px] rounded-lg text-xs sm:text-sm font-semibold transition-colors
                {activeTab === 'history' ? 'bg-[var(--primary)] text-[var(--on-primary)]' : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)]'}"
            >
              <Icon name="history" size={14} />
              <span>Riwayat Rilis</span>
            </button>
          </div>
        </div>

        <div class="p-6 overflow-y-auto space-y-4">
          {#if activeTab === 'latest'}
            <p class="text-sm font-semibold text-[var(--text-primary)]">{latestRelease.headline}</p>
            <div class="space-y-3">
              {#each latestRelease.items as item}
                <article class="p-3.5 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-1.5">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[10px] font-bold {badgeClass(item.kind)}">
                      {item.kind}
                    </span>
                    <h3 class="text-sm font-bold text-[var(--text-primary)]">{item.title}</h3>
                  </div>
                  <p class="text-xs sm:text-sm text-[var(--text-secondary)] leading-relaxed">{item.detail}</p>
                </article>
              {/each}
            </div>
          {:else}
            <div class="space-y-4">
              {#each pastReleases as rel (rel.version)}
                <section class="p-4 rounded-2xl bg-[var(--bg-low)] border border-[var(--border-subtle)] space-y-2.5">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex items-center gap-2">
                      <span class="px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-primary)]">
                        {rel.version}
                      </span>
                      <span class="text-[11px] font-semibold text-[var(--text-muted)]">{rel.badge}</span>
                    </div>
                    <span class="text-[11px] font-medium text-[var(--text-muted)]">{rel.date}</span>
                  </div>
                  <h3 class="text-sm font-bold text-[var(--text-primary)]">{rel.headline}</h3>
                  <ul class="space-y-1.5 text-xs text-[var(--text-secondary)]">
                    {#each rel.items as item}
                      <li class="leading-relaxed">
                        <strong class="text-[var(--text-primary)]">{item.title}:</strong> {item.detail}
                      </li>
                    {/each}
                  </ul>
                </section>
              {/each}
            </div>
          {/if}
        </div>

        <div class="px-6 py-4 bg-[var(--bg-low)] border-t border-[var(--border-subtle)] flex flex-col-reverse sm:flex-row items-stretch sm:items-center justify-between gap-2.5">
          <button
            type="button"
            onclick={() => startTutorial(0)}
            class="btn-secondary !min-h-[44px] text-sm"
          >
            <Icon name="help" size={16} />
            <span>Buka Tutorial</span>
          </button>
          <button
            type="button"
            onclick={() => closeReleaseModal({ markSeen: true })}
            class="btn-primary !min-h-[44px] text-sm"
          >
            Mengerti
          </button>
        </div>
      {/if}
    </div>
  </div>
{/if}
