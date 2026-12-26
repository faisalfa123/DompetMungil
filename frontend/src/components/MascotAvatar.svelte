<script module>
  let mascotUidCounter = 0;
</script>

<script>
  import { untrack } from 'svelte';
  import { Spring } from 'svelte/motion';

  let {
    mascot = 'mochi',
    mood = 'calm',
    size = 64,
    pulse = 0,
    idle = false,
  } = $props();

  const uid = `dm_m_${++mascotUidCounter}`;

  const hopY = new Spring(0, { stiffness: 0.26, damping: 0.4 });
  const tiltDeg = new Spring(0, { stiffness: 0.24, damping: 0.42 });
  let blinking = $state(false);

  $effect(() => {
    void mood;
    void pulse;
    void mascot;
    const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduced) return;

    untrack(() => {
      hopY.target = -6;
      tiltDeg.target = 6;
      blinking = true;
    });

    const t1 = setTimeout(() => {
      blinking = false;
      hopY.target = 0;
      tiltDeg.target = -3;
    }, 150);
    const t2 = setTimeout(() => {
      tiltDeg.target = 0;
    }, 340);

    return () => {
      clearTimeout(t1);
      clearTimeout(t2);
    };
  });

  const resolvedMascot = $derived(mascot === 'leaf' ? 'mochi' : mascot);
  const idleClass = $derived(idle ? `m-idle-${resolvedMascot}` : '');
  const mouthCurve = $derived(
    mood === 'happy'
      ? 'M35 47 Q40 53 45 47'
      : mood === 'careful'
        ? 'M36 50 Q40 47.5 44 50'
        : 'M36 47.5 Q40 50.5 44 47.5'
  );
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 80 80"
  fill="none"
  aria-hidden="true"
  data-mascot-svg={resolvedMascot}
  class={idleClass}
  style="transform: translateY({hopY.current}px) rotate({tiltDeg.current}deg); transform-origin: 40px 58px; will-change: transform;"
>
  <defs>
    <!-- Botanical ring backdrop gradients -->
    <linearGradient id="{uid}_bg_happy" x1="10" y1="8" x2="70" y2="74" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#DCF8B8" />
      <stop offset="100%" stop-color="#A7E8C2" />
    </linearGradient>
    <linearGradient id="{uid}_bg_careful" x1="10" y1="8" x2="70" y2="74" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FDE8D7" />
      <stop offset="100%" stop-color="#F9CBBF" />
    </linearGradient>
    <linearGradient id="{uid}_bg_calm" x1="10" y1="8" x2="70" y2="74" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#E4F5E9" />
      <stop offset="100%" stop-color="#CCE8D8" />
    </linearGradient>

    <!-- Character body cel-shading gradients -->
    <linearGradient id="{uid}_mochi_fur" x1="20" y1="18" x2="60" y2="66" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFBF5" />
      <stop offset="65%" stop-color="#F4EAE0" />
      <stop offset="100%" stop-color="#E3D2C3" />
    </linearGradient>
    <linearGradient id="{uid}_kibo_fur" x1="20" y1="18" x2="60" y2="66" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#F6B25E" />
      <stop offset="70%" stop-color="#DE8A38" />
      <stop offset="100%" stop-color="#C46E22" />
    </linearGradient>
    <linearGradient id="{uid}_yuzu_fur" x1="20" y1="20" x2="60" y2="66" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#CFA47E" />
      <stop offset="70%" stop-color="#B0815A" />
      <stop offset="100%" stop-color="#926542" />
    </linearGradient>
    <linearGradient id="{uid}_usagi_fur" x1="24" y1="14" x2="58" y2="66" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF" />
      <stop offset="75%" stop-color="#F9EFF0" />
      <stop offset="100%" stop-color="#EAD8DC" />
    </linearGradient>
    <linearGradient id="{uid}_bambu_fur" x1="22" y1="18" x2="60" y2="66" gradientUnits="userSpaceOnUse">
      <stop offset="0%" stop-color="#FFFFFF" />
      <stop offset="75%" stop-color="#EEF2EE" />
      <stop offset="100%" stop-color="#D7E0D8" />
    </linearGradient>
  </defs>

  <!-- Soft Tonal Halo Frame -->
  <circle
    cx="40"
    cy="40"
    r="35"
    fill={mood === 'happy' ? `url(#${uid}_bg_happy)` : mood === 'careful' ? `url(#${uid}_bg_careful)` : `url(#${uid}_bg_calm)`}
    stroke="rgba(18, 28, 22, 0.12)"
    stroke-width="1.5"
  />
  <!-- Subtle Leaf Accent on Frame -->
  <path d="M58 10 C65 7 70 11 67 17 C62 17 59 14 58 10 Z" fill="#057A44" opacity="0.85" />

  {#if resolvedMascot === 'kibo'}
    <!-- KIBO SHIBA INU: Energetic wagging tail, alert ears, fluttering bandana -->
    <g class="m-body">
      <g class="m-tail">
        <path d="M55 56 C66 53 71 42 63 39 C58 37 56 44 60 47" stroke="#C97324" stroke-width="5.5" stroke-linecap="round" fill="none" />
        <path d="M55 56 C65 53 69 43 63 40" stroke="#FFF8EE" stroke-width="1.8" stroke-linecap="round" fill="none" />
      </g>
      <g class="m-ears">
        <path d="M20 34 L22 14 L34 25 Z" fill="#C97324" stroke="#362214" stroke-width="1.8" stroke-linejoin="round" />
        <path d="M60 34 L58 14 L46 25 Z" fill="#C97324" stroke="#362214" stroke-width="1.8" stroke-linejoin="round" />
        <path d="M22.5 30 L24 18.5 L31 25 Z" fill="#FAD2BD" />
        <path d="M57.5 30 L56 18.5 L49 25 Z" fill="#FAD2BD" />
      </g>
      <path d="M17 44 C17 28 27 21 40 21 C53 21 63 28 63 44 C63 57 53 64 40 64 C27 64 17 57 17 44 Z" fill="url(#{uid}_kibo_fur)" stroke="#362214" stroke-width="1.8" />
      <path d="M19 46 C19 40 27 38 33 41 C37 43 43 43 47 41 C53 38 61 40 61 46 C61 56 52 63 40 63 C28 63 19 56 19 46 Z" fill="#FFF8EE" />
      <g class="m-bandana">
        <path d="M23 59 Q40 68 57 59 L51 67 Q40 71 29 67 Z" fill="#B9F34C" stroke="#062E1B" stroke-width="1.6" stroke-linejoin="round" />
      </g>
      <ellipse cx="30" cy="34" rx="2.8" ry="1.6" fill="#FFF6EA" />
      <ellipse cx="50" cy="34" rx="2.8" ry="1.6" fill="#FFF6EA" />
      <g class="m-eyes">
        {#if blinking}
          <path d="M27 40 Q30.5 43 34 40" stroke="#2D1E14" stroke-width="2.2" stroke-linecap="round" />
          <path d="M46 40 Q49.5 43 53 40" stroke="#2D1E14" stroke-width="2.2" stroke-linecap="round" />
        {:else if mood === 'happy'}
          <path d="M27 41 Q30.5 36.5 34 41" stroke="#2D1E14" stroke-width="2.4" stroke-linecap="round" />
          <path d="M46 41 Q49.5 36.5 53 41" stroke="#2D1E14" stroke-width="2.4" stroke-linecap="round" />
        {:else}
          <circle cx="30.5" cy="40" r="3.4" fill="#2B1D14" />
          <circle cx="49.5" cy="40" r="3.4" fill="#2B1D14" />
          <circle cx="29.3" cy="38.7" r="1.2" fill="#FFFFFF" />
          <circle cx="48.3" cy="38.7" r="1.2" fill="#FFFFFF" />
          <circle cx="31.5" cy="41.2" r="0.6" fill="#FFFFFF" />
          <circle cx="50.5" cy="41.2" r="0.6" fill="#FFFFFF" />
        {/if}
      </g>
      <ellipse cx="24.5" cy="45.5" rx="3.4" ry="2" fill="#F69B8A" opacity="0.65" />
      <ellipse cx="55.5" cy="45.5" rx="3.4" ry="2" fill="#F69B8A" opacity="0.65" />
      <ellipse cx="40" cy="44.5" rx="3" ry="2.1" fill="#2B1D14" />
      <path d="M40 46.5 V48.5" stroke="#2B1D14" stroke-width="1.6" stroke-linecap="round" />
      <path d={mouthCurve} stroke="#2B1D14" stroke-width="1.7" stroke-linecap="round" />
    </g>

  {:else if resolvedMascot === 'yuzu'}
    <!-- YUZU CAPYBARA: Slow zen sway, bobbing yuzu fruit, rising onsen steam wisps -->
    <g class="m-body">
      <ellipse cx="23" cy="27" rx="4.5" ry="5" fill="#8C603E" stroke="#332115" stroke-width="1.7" />
      <ellipse cx="57" cy="27" rx="4.5" ry="5" fill="#8C603E" stroke="#332115" stroke-width="1.7" />
      <path d="M17 45 C17 29 26 23 40 23 C54 23 63 29 63 45 C63 58 54 64 40 64 C26 64 17 58 17 45 Z" fill="url(#{uid}_yuzu_fur)" stroke="#332115" stroke-width="1.8" />
      <ellipse cx="40" cy="48" rx="13" ry="9.5" fill="#DEC0A4" />
      <g class="m-fruit">
        <circle cx="40" cy="18.5" r="6.2" fill="#F7A828" stroke="#332115" stroke-width="1.5" />
        <circle cx="38" cy="16.5" r="1.4" fill="#FFE6A8" />
        <path d="M40 12.5 C42 9 46 9 47 12 C44 13.5 41.5 13.5 40 12.5 Z" fill="#057A44" stroke="#062E1B" stroke-width="1.1" />
      </g>
      <!-- Rising subtle zen steam wisps -->
      <path class="m-steam-1" d="M27 16 C26 13 28 11 27 8" stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" opacity="0.7" />
      <path class="m-steam-2" d="M53 16 C54 13 52 11 53 8" stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" opacity="0.7" />
      {#if blinking}
        <path d="M27 39 H33" stroke="#2D1D12" stroke-width="2.2" stroke-linecap="round" />
        <path d="M47 39 H53" stroke="#2D1D12" stroke-width="2.2" stroke-linecap="round" />
      {:else}
        <path d="M26.5 38.5 Q30 36 33.5 38.5" stroke="#2D1D12" stroke-width="2.3" stroke-linecap="round" />
        <path d="M46.5 38.5 Q50 36 53.5 38.5" stroke="#2D1D12" stroke-width="2.3" stroke-linecap="round" />
        <circle cx="30" cy="39.5" r="1.4" fill="#2D1D12" />
        <circle cx="50" cy="39.5" r="1.4" fill="#2D1D12" />
      {/if}
      <ellipse cx="24" cy="44" rx="3.5" ry="2" fill="#E88B7B" opacity="0.55" />
      <ellipse cx="56" cy="44" rx="3.5" ry="2" fill="#E88B7B" opacity="0.55" />
      <path d="M37 45 Q40 43.5 43 45" stroke="#332115" stroke-width="2" stroke-linecap="round" />
      <path d={mouthCurve} stroke="#332115" stroke-width="1.7" stroke-linecap="round" />
    </g>

  {:else if resolvedMascot === 'usagi'}
    <!-- USAGI KELINCI: Springy double bunny hop, alternating floppy ears, twitching nose -->
    <g class="m-body">
      <g class="m-ear-l">
        <ellipse cx="30" cy="20" rx="5.5" ry="13.5" transform="rotate(-9 30 20)" fill="url(#{uid}_usagi_fur)" stroke="#382529" stroke-width="1.7" />
        <ellipse cx="30" cy="20.5" rx="2.7" ry="9" transform="rotate(-9 30 20.5)" fill="#F9B5BC" />
      </g>
      <g class="m-ear-r">
        <ellipse cx="50" cy="20" rx="5.5" ry="13.5" transform="rotate(9 50 20)" fill="url(#{uid}_usagi_fur)" stroke="#382529" stroke-width="1.7" />
        <ellipse cx="50" cy="20.5" rx="2.7" ry="9" transform="rotate(9 50 20.5)" fill="#F9B5BC" />
      </g>
      <path d="M18 46 C18 32 27 26 40 26 C53 26 62 32 62 46 C62 58 53 64 40 64 C27 64 18 58 18 46 Z" fill="url(#{uid}_usagi_fur)" stroke="#382529" stroke-width="1.8" />
      <path d="M44 26 L49 22 L51 27 L46 28 Z" fill="#D94626" stroke="#382529" stroke-width="1.1" />
      <circle cx="48" cy="26.5" r="1.8" fill="#B9F34C" />
      <g class="m-eyes">
        {#if blinking}
          <path d="M27 43 Q30.5 46 34 43" stroke="#2D1D20" stroke-width="2.2" stroke-linecap="round" />
          <path d="M46 43 Q49.5 46 53 43" stroke="#2D1D20" stroke-width="2.2" stroke-linecap="round" />
        {:else if mood === 'happy'}
          <path d="M27 44 Q30.5 39 34 44" stroke="#2D1D20" stroke-width="2.4" stroke-linecap="round" />
          <path d="M46 44 Q49.5 39 53 44" stroke="#2D1D20" stroke-width="2.4" stroke-linecap="round" />
        {:else}
          <circle cx="30.5" cy="43" r="3.4" fill="#2D1D20" />
          <circle cx="49.5" cy="43" r="3.4" fill="#2D1D20" />
          <circle cx="29.3" cy="41.7" r="1.2" fill="#FFFFFF" />
          <circle cx="48.3" cy="41.7" r="1.2" fill="#FFFFFF" />
        {/if}
      </g>
      <ellipse cx="24" cy="48.5" rx="3.5" ry="2.1" fill="#F99BA7" opacity="0.65" />
      <ellipse cx="56" cy="48.5" rx="3.5" ry="2.1" fill="#F99BA7" opacity="0.65" />
      <path class="m-nose" d="M38.5 46.5 L40 48 L41.5 46.5 Z" fill="#E36D7E" />
      <path d={mouthCurve} stroke="#382529" stroke-width="1.6" stroke-linecap="round" />
    </g>

  {:else if resolvedMascot === 'bambu'}
    <!-- BAMBU PANDA: Chubby waddle, swaying botanical sprout, calm blinks -->
    <g class="m-body">
      <circle cx="22" cy="24" r="7" fill="#222B25" />
      <circle cx="58" cy="24" r="7" fill="#222B25" />
      <path d="M17 44 C17 28 27 21 40 21 C53 21 63 28 63 44 C63 58 53 64 40 64 C27 64 17 58 17 44 Z" fill="url(#{uid}_bambu_fur)" stroke="#222B25" stroke-width="1.8" />
      <g class="m-sprout">
        <path d="M40 21 V13.5" stroke="#057A44" stroke-width="2" stroke-linecap="round" />
        <path d="M40 16 C35 12 33 15 36 18 C38 19 40 18 40 16 Z" fill="#B9F34C" stroke="#057A44" stroke-width="1.2" />
        <path d="M40 15 C44 10 48 12 45 16 C43 18 41 17 40 15 Z" fill="#057A44" />
      </g>
      <ellipse cx="30" cy="41" rx="6.2" ry="5" transform="rotate(-14 30 41)" fill="#222B25" />
      <ellipse cx="50" cy="41" rx="6.2" ry="5" transform="rotate(14 50 41)" fill="#222B25" />
      <g class="m-eyes">
        {#if blinking}
          <path d="M27.5 41 H32.5" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" />
          <path d="M47.5 41 H52.5" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" />
        {:else}
          <circle cx="30.5" cy="40.5" r="2.2" fill="#FFFFFF" />
          <circle cx="49.5" cy="40.5" r="2.2" fill="#FFFFFF" />
          <circle cx="30.5" cy="40.5" r="1" fill="#121C16" />
          <circle cx="49.5" cy="40.5" r="1" fill="#121C16" />
          <circle cx="29.7" cy="39.5" r="0.7" fill="#FFFFFF" />
          <circle cx="48.7" cy="39.5" r="0.7" fill="#FFFFFF" />
        {/if}
      </g>
      <ellipse cx="23.5" cy="48.5" rx="3.2" ry="1.8" fill="#F49A9A" opacity="0.65" />
      <ellipse cx="56.5" cy="48.5" rx="3.2" ry="1.8" fill="#F49A9A" opacity="0.65" />
      <ellipse cx="40" cy="46" rx="2.8" ry="1.9" fill="#222B25" />
      <path d={mouthCurve} stroke="#222B25" stroke-width="1.7" stroke-linecap="round" />
    </g>

  {:else}
    <!-- MOCHI KUCING: Twitching ears, swaying whiskers, wagging tail, gleaming coin charm -->
    <g class="m-body">
      <g class="m-tail">
        <path d="M56 59 C67 57 70 46 64 43" stroke="#E38B5B" stroke-width="5" stroke-linecap="round" fill="none" />
      </g>
      <g class="m-ear-l">
        <path d="M21 35 L21 15 L35 25 Z" fill="url(#{uid}_mochi_fur)" stroke="#332622" stroke-width="1.8" stroke-linejoin="round" />
        <path d="M23.5 31 L24 19.5 L32 25.5 Z" fill="#F9B5B0" />
      </g>
      <g class="m-ear-r">
        <path d="M59 35 L59 15 L45 25 Z" fill="url(#{uid}_mochi_fur)" stroke="#332622" stroke-width="1.8" stroke-linejoin="round" />
        <path d="M56.5 31 L56 19.5 L48 25.5 Z" fill="#F9B5B0" />
      </g>
      <path d="M18 42 C18 28 28 22 40 22 C52 22 62 28 62 42 C62 56 52 63 40 63 C28 63 18 56 18 42 Z" fill="url(#{uid}_mochi_fur)" stroke="#332622" stroke-width="1.8" />
      <path d="M21 33 C24 25 32 23 36 24 C34 30 27 34 21 33 Z" fill="#E38B5B" opacity="0.88" />
      <path d="M40 22.5 V26.5 M36.5 23 L37.5 26 M43.5 23 L42.5 26" stroke="#C46A3C" stroke-width="1.6" stroke-linecap="round" />
      <path d="M24 58 Q40 65 56 58 L54 65 Q40 70 26 65 Z" fill="#057A44" stroke="#062E1B" stroke-width="1.6" stroke-linejoin="round" />
      <g class="m-coin">
        <circle cx="40" cy="64" r="4.2" fill="#B9F34C" stroke="#062E1B" stroke-width="1.4" />
        <path d="M40 62 V66" stroke="#062E1B" stroke-width="1.4" stroke-linecap="round" />
      </g>
      <g class="m-eyes">
        {#if blinking}
          <path d="M27 40 Q30.5 43 34 40" stroke="#2D201B" stroke-width="2.2" stroke-linecap="round" />
          <path d="M46 40 Q49.5 43 53 40" stroke="#2D201B" stroke-width="2.2" stroke-linecap="round" />
        {:else if mood === 'happy'}
          <path d="M27 41 Q30.5 36.5 34 41" stroke="#2D201B" stroke-width="2.4" stroke-linecap="round" />
          <path d="M46 41 Q49.5 36.5 53 41" stroke="#2D201B" stroke-width="2.4" stroke-linecap="round" />
        {:else}
          <circle cx="30.5" cy="40" r="3.6" fill="#2A1D18" />
          <circle cx="49.5" cy="40" r="3.6" fill="#2A1D18" />
          <circle cx="29.3" cy="38.5" r="1.3" fill="#FFFFFF" />
          <circle cx="48.3" cy="38.5" r="1.3" fill="#FFFFFF" />
          <circle cx="31.5" cy="41.3" r="0.65" fill="#FFFFFF" />
          <circle cx="50.5" cy="41.3" r="0.65" fill="#FFFFFF" />
        {/if}
      </g>
      <ellipse cx="24" cy="45.5" rx="3.5" ry="2" fill="#F69B90" opacity="0.65" />
      <ellipse cx="56" cy="45.5" rx="3.5" ry="2" fill="#F69B90" opacity="0.65" />
      <g class="m-whiskers">
        <path d="M16 42 L22 43 M16 46 L22 45.5 M64 42 L58 43 M64 46 L58 45.5" stroke="#8C746A" stroke-width="1.3" stroke-linecap="round" />
      </g>
      <path d="M38.5 44.5 L40 46.2 L41.5 44.5 Z" fill="#E36E6A" />
      <path d={mouthCurve} stroke="#332622" stroke-width="1.7" stroke-linecap="round" />
    </g>
  {/if}

  {#if mood === 'careful'}
    <path d="M62 24 C62 24 65 28 65 30 A3 3 0 1 1 59 30 C59 28 62 24 62 24 Z" fill="#7DD3FC" stroke="#0C4A6E" stroke-width="1.1" />
  {/if}
</svg>
