<script>
  import { onDestroy, tick } from 'svelte';
  import {
    dm,
    goToTutorialStep,
    closeTutorial,
    navigate,
  } from '../lib/store.svelte.js';
  import {
    TUTORIAL_STEPS,
    getMascotNpcMeta,
    computeSpotlightLayout,
  } from '../lib/tutorial-steps.js';
  import MascotAvatar from './MascotAvatar.svelte';
  import Icon from './Icon.svelte';

  const CONFETTI_PARTICLES = [
    { tx: '-74px', ty: '-58px', color: '#B9F34C', size: 10 },
    { tx: '-42px', ty: '-82px', color: '#34D399', size: 8 },
    { tx: '0px', ty: '-92px', color: '#F6BD60', size: 10 },
    { tx: '48px', ty: '-78px', color: '#FF8A70', size: 8 },
    { tx: '76px', ty: '-54px', color: '#B9F34C', size: 10 },
    { tx: '-88px', ty: '-12px', color: '#F6BD60', size: 7 },
    { tx: '88px', ty: '-10px', color: '#34D399', size: 7 },
    { tx: '-64px', ty: '34px', color: '#FF8A70', size: 8 },
    { tx: '66px', ty: '36px', color: '#B9F34C', size: 8 },
    { tx: '-28px', ty: '52px', color: '#34D399', size: 6 },
    { tx: '30px', ty: '50px', color: '#F6BD60', size: 6 },
    { tx: '0px', ty: '-48px', color: '#A7F3D0', size: 7 },
  ];

  let targetRect = $state(null);
  let viewport = $state({ width: 1280, height: 800 });
  let dialogWidth = $state(380);
  let dialogHeight = $state(260);
  let timers = [];
  let dialogCardEl = $state(null);

  const step = $derived(TUTORIAL_STEPS[dm.tour.stepIndex] || TUTORIAL_STEPS[0]);
  const totalSteps = TUTORIAL_STEPS.length;
  const progressPct = $derived(Math.round(((dm.tour.stepIndex + 1) / totalSteps) * 100));
  const npc = $derived(getMascotNpcMeta(dm.mascot));
  const isLastStep = $derived(dm.tour.stepIndex >= totalSteps - 1);

  const layout = $derived(
    computeSpotlightLayout(
      targetRect,
      viewport,
      {
        width: Math.min(392, Math.max(280, viewport.width - 24)),
        height: dialogHeight || 260,
      }
    )
  );

  function clearMeasureTimers() {
    for (const id of timers) clearTimeout(id);
    timers = [];
  }

  function updateViewport() {
    if (typeof window === 'undefined') return;
    viewport = { width: window.innerWidth, height: window.innerHeight };
  }

  function measureTarget(selector) {
    if (typeof document === 'undefined' || !selector) {
      targetRect = null;
      return null;
    }
    const el = document.querySelector(selector);
    if (!el) {
      targetRect = null;
      return null;
    }
    const rect = el.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) {
      targetRect = null;
      return null;
    }
    targetRect = {
      left: rect.left,
      top: rect.top,
      width: rect.width,
      height: rect.height,
    };
    return el;
  }

  function scrollAndTrack(selector, attempt = 0) {
    if (!dm.tour.active || dm.tour.completedView) return;
    const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const el = document.querySelector(selector);
    if (!el) {
      if (attempt < 3) {
        timers.push(setTimeout(() => scrollAndTrack(selector, attempt + 1), 180));
      } else {
        targetRect = null;
      }
      return;
    }

    if (attempt === 0) {
      const rect = el.getBoundingClientRect();
      const needsScroll = rect.top < 78 || rect.bottom > window.innerHeight - 96;
      if (needsScroll) {
        el.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'center' });
      }
    }

    measureTarget(selector);
    timers.push(setTimeout(() => measureTarget(selector), 140));
    timers.push(setTimeout(() => measureTarget(selector), 340));
    timers.push(setTimeout(() => measureTarget(selector), 580));
  }

  $effect(() => {
    const active = dm.tour.active;
    const completed = dm.tour.completedView;
    const currentStep = step;
    void dm.route;

    clearMeasureTimers();
    if (!active || completed) {
      targetRect = null;
      return;
    }

    updateViewport();
    tick().then(() => {
      // Allow App.svelte in:fly transition to mount new route content
      timers.push(setTimeout(() => {
        scrollAndTrack(currentStep.selector, 0);
      }, 220));
    });
  });

  $effect(() => {
    if (!dm.tour.active || typeof window === 'undefined') return;
    const onResizeOrScroll = () => {
      updateViewport();
      if (!dm.tour.completedView) {
        measureTarget(step.selector);
      }
    };
    window.addEventListener('resize', onResizeOrScroll);
    window.addEventListener('scroll', onResizeOrScroll, true);
    return () => {
      window.removeEventListener('resize', onResizeOrScroll);
      window.removeEventListener('scroll', onResizeOrScroll, true);
    };
  });

  $effect(() => {
    if (dm.tour.active && !dm.tour.completedView && dialogCardEl && typeof dialogCardEl.focus === 'function') {
      const t = setTimeout(() => {
        if (dialogCardEl && !dialogCardEl.contains(document.activeElement)) {
          dialogCardEl.focus({ preventScroll: true });
        }
      }, 80);
      return () => clearTimeout(t);
    }
  });

  onDestroy(() => {
    clearMeasureTimers();
  });

  function handleKeyDown(e) {
    if (!dm.tour.active) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      closeTutorial({ markDone: false });
      return;
    }
    if (dm.tour.completedView) return;
    if (e.key === 'ArrowRight') {
      e.preventDefault();
      goToTutorialStep(dm.tour.stepIndex + 1);
    } else if (e.key === 'ArrowLeft' && dm.tour.stepIndex > 0) {
      e.preventDefault();
      goToTutorialStep(dm.tour.stepIndex - 1);
    }
  }

  function finishAndGoHome() {
    closeTutorial({ markDone: true });
    navigate('dashboard');
  }
</script>

<svelte:window onkeydown={handleKeyDown} />

{#if dm.tour.active}
  {#if dm.tour.completedView}
    <!-- Victory Celebration Card (10/10 Missions Done) -->
    <div
      class="no-print fixed inset-0 z-[80] flex items-center justify-center p-4 bg-black/70"
      style="backdrop-filter: blur(4px); -webkit-backdrop-filter: blur(4px);"
      role="dialog"
      aria-modal="true"
      aria-labelledby="tour-victory-title"
    >
      <div
        class="relative w-full max-w-md rounded-3xl bg-[var(--bg-surface)] border-2 border-[var(--zest)] p-6 text-center space-y-5 overflow-hidden"
        style="box-shadow: var(--shadow-modal);"
      >
        <!-- Lightweight CSS Confetti Burst -->
        <div class="pointer-events-none absolute inset-0 flex items-center justify-center" aria-hidden="true">
          {#each CONFETTI_PARTICLES as p}
            <span
              class="tour-confetti-dot absolute rounded-full"
              style="--tx: {p.tx}; --ty: {p.ty}; width: {p.size}px; height: {p.size}px; background-color: {p.color};"
            ></span>
          {/each}
        </div>

        <div class="relative z-10 flex flex-col items-center gap-3">
          <div
            class="w-20 h-20 rounded-2xl border-2 border-[var(--zest)] flex items-center justify-center"
            style="background-color: var(--mascot-frame-bg);"
          >
            <MascotAvatar mascot={dm.mascot} mood="happy" size={68} idle={true} />
          </div>

          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-bold bg-[var(--zest)] text-[var(--on-zest)]">
            <Icon name="trophy" size={14} />
            <span>Semua Misi Selesai! {totalSteps}/{totalSteps}</span>
          </span>

          <h2 id="tour-victory-title" class="font-display text-2xl font-semibold tracking-tight text-[var(--text-primary)]">
            Selamat, Panduan Tuntas!
          </h2>
          <p class="text-sm text-[var(--text-secondary)] leading-relaxed">
            {npc.victoryLine}
          </p>
        </div>

        <div class="relative z-10 flex flex-col-reverse sm:flex-row gap-2.5 justify-center pt-1">
          <button
            type="button"
            onclick={() => closeTutorial({ markDone: true })}
            class="btn-secondary !min-h-[44px] text-sm"
          >
            Tutup
          </button>
          <button
            type="button"
            onclick={finishAndGoHome}
            class="btn-primary !min-h-[44px] text-sm"
          >
            Kembali ke Beranda
          </button>
        </div>
      </div>
    </div>
  {:else}
    <!-- Active RPG Cozy Spotlight Tour Overlay -->
    <div class="no-print fixed inset-0 z-[80]" role="dialog" aria-modal="true" aria-labelledby="tour-step-title">
      <!-- SVG Spotlight Cutout Backdrop -->
      <svg
        class="fixed inset-0 w-full h-full pointer-events-none"
        width={viewport.width}
        height={viewport.height}
        viewBox={`0 0 ${viewport.width} ${viewport.height}`}
        aria-hidden="true"
      >
        <defs>
          <mask id="dm-tour-mask">
            <rect x="0" y="0" width={viewport.width} height={viewport.height} fill="white" />
            {#if layout.spotlight}
              <rect
                x={layout.spotlight.left}
                y={layout.spotlight.top}
                width={layout.spotlight.width}
                height={layout.spotlight.height}
                rx={layout.spotlight.radius}
                ry={layout.spotlight.radius}
                fill="black"
              />
            {/if}
          </mask>
        </defs>
        <rect
          x="0"
          y="0"
          width={viewport.width}
          height={viewport.height}
          fill="rgba(8, 15, 11, 0.72)"
          mask="url(#dm-tour-mask)"
        />
      </svg>

      {#if layout.spotlight}
        <!-- 4 Shield Panes blocking accidental clicks outside the spotlight -->
        <div class="fixed left-0 right-0 top-0" style="height: {layout.spotlight.top}px;"></div>
        <div class="fixed left-0 right-0 bottom-0" style="top: {layout.spotlight.top + layout.spotlight.height}px;"></div>
        <div
          class="fixed left-0"
          style="top: {layout.spotlight.top}px; height: {layout.spotlight.height}px; width: {layout.spotlight.left}px;"
        ></div>
        <div
          class="fixed right-0"
          style="top: {layout.spotlight.top}px; height: {layout.spotlight.height}px; left: {layout.spotlight.left + layout.spotlight.width}px;"
        ></div>

        <!-- Hybrid Safe Clickable Spotlight Cutout + Pulsing Zest Ring -->
        <button
          type="button"
          onclick={() => goToTutorialStep(dm.tour.stepIndex + 1)}
          aria-label={`Sorotan misi ${dm.tour.stepIndex + 1}: klik untuk lanjut`}
          title="Klik untuk lanjut ke misi berikutnya"
          class="tour-spotlight-ring fixed bg-transparent transition-all duration-200 focus-visible:outline-offset-4"
          style="left: {layout.spotlight.left}px; top: {layout.spotlight.top}px; width: {layout.spotlight.width}px; height: {layout.spotlight.height}px; border-radius: {layout.spotlight.radius}px;"
        ></button>
      {:else}
        <div class="fixed inset-0"></div>
      {/if}

      <!-- RPG Cozy Mascot Dialogue Card -->
      <div
        bind:this={dialogCardEl}
        bind:clientWidth={dialogWidth}
        bind:clientHeight={dialogHeight}
        tabindex="-1"
        class="fixed z-[82] rounded-3xl bg-[var(--bg-surface)] border-2 border-[var(--zest)] p-4 sm:p-5 space-y-3 max-h-[calc(100dvh-24px)] overflow-y-auto transition-all duration-200"
        style="left: {layout.dialog.left}px; top: {layout.dialog.top}px; width: {layout.dialog.width}px; box-shadow: var(--shadow-modal);"
      >
        <!-- Quest Header & XP Bar -->
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-1.5 min-w-0">
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-bold bg-[var(--zest)] text-[var(--on-zest)] num">
                Misi {dm.tour.stepIndex + 1} / {totalSteps}
              </span>
              <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-[var(--primary-soft)] text-[var(--on-primary-soft)]">
                Tab {step.tabLabel}
              </span>
            </div>
            <button
              type="button"
              onclick={() => closeTutorial({ markDone: false })}
              class="px-2.5 min-h-[32px] rounded-lg text-xs font-semibold text-[var(--text-muted)] hover:bg-[var(--bg-low)] hover:text-[var(--text-primary)] shrink-0"
            >
              Lewati
            </button>
          </div>

          <div
            class="h-1.5 w-full rounded-full bg-[var(--bg-low)] overflow-hidden"
            role="progressbar"
            aria-valuenow={progressPct}
            aria-valuemin="0"
            aria-valuemax="100"
            aria-label="Progres misi tutorial"
          >
            <div
              class="h-full rounded-full bg-[var(--primary)] transition-all duration-300"
              style="width: {progressPct}%;"
            ></div>
          </div>
        </div>

        <!-- NPC Mascot Avatar + Dialogue -->
        <div class="flex items-start gap-3">
          <div
            class="w-14 h-14 rounded-2xl border border-[var(--border-subtle)] flex items-center justify-center shrink-0"
            style="background-color: var(--mascot-frame-bg);"
          >
            <MascotAvatar mascot={dm.mascot} mood="happy" size={48} idle={true} />
          </div>
          <div class="min-w-0 space-y-1">
            <p class="text-[11px] font-bold text-[var(--primary)]">{npc.name} ({npc.role})</p>
            <h3 id="tour-step-title" class="font-display text-base sm:text-lg font-semibold leading-snug text-[var(--text-primary)]">
              {step.title}
            </h3>
          </div>
        </div>

        <p class="text-xs sm:text-sm text-[var(--text-secondary)] leading-relaxed">
          {step.body}
        </p>

        {#if step.mobileHint}
          <p class="md:hidden text-[11px] font-semibold text-[var(--on-accent-soft)] bg-[var(--accent-soft)] px-2.5 py-1.5 rounded-xl">
            {step.mobileHint}
          </p>
        {/if}

        <p class="text-[11px] font-medium text-[var(--text-muted)]">
          Tips: {step.tip}
        </p>

        <!-- Controls -->
        <div class="flex items-center justify-between gap-2 pt-1">
          <button
            type="button"
            disabled={dm.tour.stepIndex === 0}
            onclick={() => goToTutorialStep(dm.tour.stepIndex - 1)}
            class="btn-secondary !min-h-[40px] !px-3.5 text-xs sm:text-sm"
          >
            <Icon name="chevronLeft" size={16} />
            <span>Kembali</span>
          </button>

          <button
            type="button"
            onclick={() => goToTutorialStep(dm.tour.stepIndex + 1)}
            class="btn-primary !min-h-[40px] !px-4 text-xs sm:text-sm"
          >
            <span>{isLastStep ? 'Selesai Misi!' : 'Lanjut'}</span>
            {#if !isLastStep}
              <Icon name="chevronRight" size={16} />
            {/if}
          </button>
        </div>
      </div>
    </div>
  {/if}
{/if}
