<script>
  import { Spring } from 'svelte/motion';

  let {
    mascot = 'mochi',
    mood = 'calm',
    size = 56,
    pulse = 0,
  } = $props();

  export const MASCOT_OPTIONS = [
    { id: 'mochi', name: 'Mochi Kucing', role: 'Penjaga catatan harian' },
    { id: 'kibo', name: 'Kibo Shiba', role: 'Pengawas anggaran' },
    { id: 'yuzu', name: 'Yuzu Capybara', role: 'Pendamping tabungan tenang' },
    { id: 'usagi', name: 'Usagi Kelinci', role: 'Pemilah transaksi cepat' },
    { id: 'bambu', name: 'Bambu Panda', role: 'Penjaga celengan' },
    { id: 'leaf', name: 'Tunai Daun', role: 'Roh kebun DompetMungil' },
  ];

  // Event-driven spring physics (zero endless loop per antislop R-19)
  const nod = new Spring(0, { stiffness: 0.24, damping: 0.42 });

  $effect(() => {
    // Trigger brief nod reaction when mood or explicit pulse counter changes
    void mood;
    void pulse;
    if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      return;
    }
    nod.target = -4;
    const t = setTimeout(() => {
      nod.target = 0;
    }, 170);
    return () => clearTimeout(t);
  });

  const mouthPath = $derived(
    mood === 'happy'
      ? 'M23 35 Q28 40 33 35'
      : mood === 'careful'
        ? 'M24 37 Q28 35 32 37'
        : 'M24 35.5 Q28 38 32 35.5'
  );
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 56 56"
  fill="none"
  aria-hidden="true"
  style="transform: translateY({nod.current}px); will-change: transform;"
>
  {#if mascot === 'kibo'}
    <circle cx="28" cy="29" r="22" fill="#FCECD2" />
    <path d="M14 23 L17 10 L25 18 Z" fill="#C9732B" />
    <path d="M42 23 L39 10 L31 18 Z" fill="#C9732B" />
    <ellipse cx="28" cy="31" rx="15" ry="13.5" fill="#DF8E42" />
    <path d="M17 34 C17 28 39 28 39 34 C39 41 34 44.5 28 44.5 C22 44.5 17 41 17 34 Z" fill="#FFFBF4" />
    <circle cx="22.5" cy="28" r="2.2" fill="#231914" />
    <circle cx="33.5" cy="28" r="2.2" fill="#231914" />
    <circle cx="28" cy="32" r="2.1" fill="#231914" />
    <path d={mouthPath} stroke="#231914" stroke-width="1.8" stroke-linecap="round" />
  {:else if mascot === 'yuzu'}
    <circle cx="28" cy="29" r="22" fill="#DCEFE3" />
    <ellipse cx="18" cy="20" rx="3.2" ry="3.8" fill="#8C6447" />
    <ellipse cx="38" cy="20" rx="3.2" ry="3.8" fill="#8C6447" />
    <rect x="13" y="19" width="30" height="25" rx="13" fill="#B68A65" />
    <ellipse cx="28" cy="33" rx="9" ry="7" fill="#D5B190" />
    <path d="M21 27 H24.5" stroke="#2D1E16" stroke-width="2" stroke-linecap="round" />
    <path d="M31.5 27 H35" stroke="#2D1E16" stroke-width="2" stroke-linecap="round" />
    <circle cx="28" cy="14" r="4" fill="#F29E38" />
    <path d="M28 10 C29.5 8 31.5 8.5 32 10" stroke="#0A5234" stroke-width="1.6" stroke-linecap="round" />
    <path d={mouthPath} stroke="#2D1E16" stroke-width="1.7" stroke-linecap="round" />
  {:else if mascot === 'usagi'}
    <circle cx="28" cy="30" r="21.5" fill="#FCE4DE" />
    <ellipse cx="21" cy="14" rx="4" ry="10" fill="#FFFFFF" stroke="#D3C4BE" stroke-width="1.2" />
    <ellipse cx="35" cy="14" rx="4" ry="10" fill="#FFFFFF" stroke="#D3C4BE" stroke-width="1.2" />
    <ellipse cx="21" cy="14" rx="2" ry="6.5" fill="#F4B2AA" />
    <ellipse cx="35" cy="14" rx="2" ry="6.5" fill="#F4B2AA" />
    <ellipse cx="28" cy="33" rx="14" ry="12" fill="#FFFFFF" />
    <circle cx="23" cy="30.5" r="2.1" fill="#2A1F1D" />
    <circle cx="33" cy="30.5" r="2.1" fill="#2A1F1D" />
    <circle cx="19.5" cy="33.5" r="2.1" fill="#F29E95" opacity="0.65" />
    <circle cx="36.5" cy="33.5" r="2.1" fill="#F29E95" opacity="0.65" />
    <path d={mouthPath} stroke="#2A1F1D" stroke-width="1.7" stroke-linecap="round" />
  {:else if mascot === 'bambu'}
    <circle cx="28" cy="29" r="22" fill="#DCEFE3" />
    <circle cx="17" cy="17" r="5" fill="#232B26" />
    <circle cx="39" cy="17" r="5" fill="#232B26" />
    <ellipse cx="28" cy="31" rx="15" ry="13.5" fill="#FFFFFF" />
    <ellipse cx="22.5" cy="29" rx="4" ry="3.2" transform="rotate(-14 22.5 29)" fill="#232B26" />
    <ellipse cx="33.5" cy="29" rx="4" ry="3.2" transform="rotate(14 33.5 29)" fill="#232B26" />
    <circle cx="22.5" cy="29" r="1.4" fill="#FFFFFF" />
    <circle cx="33.5" cy="29" r="1.4" fill="#FFFFFF" />
    <circle cx="28" cy="33" r="1.8" fill="#232B26" />
    <path d={mouthPath} stroke="#232B26" stroke-width="1.7" stroke-linecap="round" />
  {:else if mascot === 'leaf'}
    <circle cx="28" cy="30" r="21" fill="#DCEFE3" />
    <path d="M28 16 C28 10 34 7 39 9 C38 14 33 17 28 16 Z" fill="#0A5234" />
    <path d="M28 17 V12" stroke="#073D27" stroke-width="2" stroke-linecap="round" />
    <path d="M15 34 C15 22 21 17 28 17 C35 17 41 22 41 34 C41 42 36 46 28 46 C20 46 15 42 15 34 Z" fill="#7D9682" />
    <ellipse cx="28" cy="37" rx="9.5" ry="7" fill="#FFFFFF" />
    <circle cx="23" cy="28" r="2.2" fill="#181E1A" />
    <circle cx="33" cy="28" r="2.2" fill="#181E1A" />
    <path d={mouthPath} stroke="#181E1A" stroke-width="1.8" stroke-linecap="round" />
  {:else}
    <!-- Default: Mochi si Kucing -->
    <circle cx="28" cy="30" r="21.5" fill="#FCE4DE" />
    <path d="M15 23 L18 10 L26 18 Z" fill="#3B2B26" />
    <path d="M41 23 L38 10 L30 18 Z" fill="#3B2B26" />
    <ellipse cx="28" cy="31.5" rx="14.5" ry="13" fill="#3B2B26" />
    <circle cx="23" cy="29.5" r="2.3" fill="#FFFFFF" />
    <circle cx="33" cy="29.5" r="2.3" fill="#FFFFFF" />
    <circle cx="23.5" cy="29.5" r="1.0" fill="#231914" />
    <circle cx="33.5" cy="29.5" r="1.0" fill="#231914" />
    <path d="M18 14 C23 10 33 10 38 14 L33 17.5 L23 17.5 Z" fill="#A33D26" />
    <circle cx="28" cy="14.5" r="2.2" fill="#FCE4DE" />
    <path d={mouthPath} stroke="#FFFFFF" stroke-width="1.8" stroke-linecap="round" />
  {/if}
</svg>
