<script module>
  let manifestPromise = null;
  let cachedManifest = null;

  function loadMascotManifest() {
    if (cachedManifest) return Promise.resolve(cachedManifest);
    if (!manifestPromise) {
      manifestPromise = fetch('./assets/mascots/manifest.json', { cache: 'no-cache' })
        .then((res) => (res.ok ? res.json() : {}))
        .then((data) => {
          cachedManifest = data && typeof data === 'object' ? data : {};
          return cachedManifest;
        })
        .catch(() => {
          cachedManifest = {};
          return cachedManifest;
        });
    }
    return manifestPromise;
  }
</script>

<script>
  import { onMount } from 'svelte';
  import { dm, navigate, triggerMascotReaction } from '../lib/store.svelte.js';
  import MascotAvatar from './MascotAvatar.svelte';

  const MASCOT_META = {
    usagi: { name: 'Usagi Kelinci', role: 'Pengingat Teliti' },
    yuzu: { name: 'Yuzu Capybara', role: 'Penjaga Tenang' },
    mochi: { name: 'Mochi Kucing', role: 'Sahabat Hemat' },
    kibo: { name: 'Kibo Shiba', role: 'Pemandu Sigap' },
    bambu: { name: 'Bambu Panda', role: 'Pelatih Tabungan' },
  };

  const TAB_COPY = {
    usagi: {
      dashboard: 'Aku siap mencatat detail kecil hari ini agar saldo tetap manis.',
      transactions: 'Cek cepat riwayatmu! Klik kotak minggu untuk memfokuskan catatan.',
      import: 'Pastikan dompet tujuan sudah pas sebelum menekan simpan mutasi.',
      planning: 'Batas kecil yang rapi bikin target tabungan terasa makin dekat.',
      print: 'Pilih orientasi Lanskap bila catatan bulan ini punya keterangan panjang.',
      settings: 'Pilih teman favoritmu di sini, aku akan langsung menemani semua tab.',
    },
    yuzu: {
      dashboard: 'Tarik napas tenang. Kita pantau arus kas bulan ini pelan-pelan.',
      transactions: 'Saring per minggu saat ingin melihat ke mana saja uangmu mengalir.',
      import: 'Impor mutasi langsung beres lokal di perangkatmu, jadi tetap privat.',
      planning: 'Anggaran yang realistis bikin akhir bulan tetap santai dan damai.',
      print: 'Mode Hemat Tinta cocok untuk arsip cetak keluarga yang lebih ringan.',
      settings: 'Sesuaikan tema Starlight atau Terang agar matamu selalu nyaman.',
    },
    mochi: {
      dashboard: 'Meow! Jangan lupa intip pos pengeluaran terbesar di diagram pie.',
      transactions: 'Koreksi kategori sekali saja, nanti aku ingat untuk mutasi berikutnya.',
      import: 'Unggah CSV, Excel, atau PDF bank. Duplikat otomatis aku saring rapi.',
      planning: 'Sisihkan sedikit ke Celengan Impian setiap kali ada surplus bersih.',
      print: 'Pastikan rentang tanggal sudah sesuai sebelum menyimpan ke PDF A4.',
      settings: 'Semua perubahan tema dan maskot langsung aktif di seluruh halaman.',
    },
    kibo: {
      dashboard: 'Siap jaga arus kas! Cek kenaikan pemasukan dan pengeluaranmu.',
      transactions: 'Gunakan pencarian merchant atau filter minggu untuk audit cepat.',
      import: 'Tombol simpan selalu menanti hasil cek akhir di daftar pratinjau.',
      planning: 'Waspadai kategori yang mendekati batas agar tidak melebihi anggaran.',
      print: 'Kolom nominal kini terkunci rapi agar tidak terpotong di kertas A4.',
      settings: 'Atur tanggal gajian agar siklus ringkasan bulanmu selalu tepat.',
    },
    bambu: {
      dashboard: 'Satu langkah hemat kecil hari ini menumbuhkan tabungan besar nanti.',
      transactions: 'Buka grafik mingguan untuk melihat minggu paling hemat bulan ini.',
      import: 'Memilah mutasi rutin membantu melatih otak lokal makin akurat.',
      planning: 'Bandingkan pie pengeluaran dengan batas anggaran untuk evaluasi bulanan.',
      print: 'Arsip bulanan rapi memudahkan evaluasi keuangan keluarga kapan saja.',
      settings: 'Simpan cadangan JSON berkala supaya catatan keluargamu selalu aman.',
    },
  };

  let {
    mascotId = 'mochi',
    activeTab = 'dashboard',
    variant = 'strip', // 'card' | 'strip'
    mood = 'calm',
    customTitle = '',
    customBody = '',
    ctaLabel = '',
    ctaRoute = '',
    showMemoryMeta = false,
  } = $props();

  let manifest = $state(cachedManifest || {});
  let mediaFailed = $state(false);
  let bouncing = $state(false);
  let burstKey = $state(0);
  let bounceTimer = null;

  const BURST_COLORS = {
    mochi: ['#B9F34C', '#F69B90', '#057A44'],
    kibo: ['#F6B25E', '#B9F34C', '#34D399'],
    yuzu: ['#F7A828', '#FFE6A8', '#34D399'],
    usagi: ['#F9B5BC', '#B9F34C', '#FF8A70'],
    bambu: ['#34D399', '#B9F34C', '#A7F3D0'],
  };

  const resolvedId = $derived(mascotId === 'leaf' || !MASCOT_META[mascotId] ? 'mochi' : mascotId);
  const meta = $derived(MASCOT_META[resolvedId]);
  const burstPalette = $derived(BURST_COLORS[resolvedId] || BURST_COLORS.mochi);

  onMount(async () => {
    manifest = await loadMascotManifest();
  });

  // Reset failed state whenever mascot changes
  $effect(() => {
    void resolvedId;
    mediaFailed = false;
  });

  const assetFile = $derived.by(() => {
    const entry = manifest?.[resolvedId];
    if (typeof entry !== 'string' || !entry.trim()) return '';
    return entry.trim();
  });

  const assetSrc = $derived(assetFile ? `./assets/mascots/${assetFile}` : '');
  const isVideo = $derived(/\.(mp4|webm)$/i.test(assetFile));
  const useCustomMedia = $derived(Boolean(assetSrc && !mediaFailed));

  const greetingText = $derived(
    customBody || TAB_COPY[resolvedId]?.[activeTab] || TAB_COPY.mochi.dashboard
  );

  const badgeText = $derived(
    mood === 'careful' ? 'Perlu Perhatian' : mood === 'happy' ? 'Kondisi Sehat' : meta.role
  );

  function handleMascotClick() {
    triggerMascotReaction();
    if (typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      return;
    }
    bouncing = false;
    burstKey += 1;
    requestAnimationFrame(() => {
      bouncing = true;
      if (bounceTimer) clearTimeout(bounceTimer);
      bounceTimer = setTimeout(() => {
        bouncing = false;
      }, 480);
    });
  }
</script>

{#if variant === 'card'}
  <section
    class="min-w-0 card-tonal p-5 sm:p-6 flex flex-col justify-between gap-4"
    aria-label={`Pendamping keuangan ${meta.name}`}
  >
    <div class="flex items-start gap-3.5 min-w-0">
      <div class="relative shrink-0">
        {#if burstKey > 0}
          {#key burstKey}
            <div class="pointer-events-none absolute inset-0 flex items-center justify-center" aria-hidden="true">
              <span class="mascot-burst-particle w-2 h-2 rounded-full" style="background: {burstPalette[0]}; --dx: -24px; --dy: -26px;"></span>
              <span class="mascot-burst-particle w-2.5 h-2.5 rounded-full" style="background: {burstPalette[1]}; --dx: 24px; --dy: -24px;"></span>
              <span class="mascot-burst-particle w-1.5 h-1.5 rounded-full" style="background: {burstPalette[2]}; --dx: 0px; --dy: -34px;"></span>
            </div>
          {/key}
        {/if}
        <button
          type="button"
          onclick={handleMascotClick}
          aria-label={`Sapa ${meta.name}`}
          class="w-[82px] h-[82px] rounded-full p-1 flex items-center justify-center border border-[var(--border-subtle)] overflow-hidden transition-transform active:scale-95 {bouncing ? 'mascot-bounce' : ''}"
          style="background-color: var(--mascot-frame-bg);"
        >
          {#if useCustomMedia}
            {#if isVideo}
              <video
                src={assetSrc}
                autoplay
                loop
                muted
                playsinline
                onerror={() => (mediaFailed = true)}
                class="w-full h-full object-cover rounded-full"
              ></video>
            {:else}
              <img
                src={assetSrc}
                alt={meta.name}
                width="74"
                height="74"
                onerror={() => (mediaFailed = true)}
                class="w-full h-full object-cover rounded-full"
              />
            {/if}
          {:else}
            <MascotAvatar mascot={resolvedId} {mood} size={74} pulse={dm.mascotPulse} idle={true} />
          {/if}
        </button>
      </div>

      <div class="min-w-0">
        <span
          class="inline-block text-[11px] font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full mb-1.5
            {mood === 'careful'
              ? 'bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]'
              : 'bg-[var(--zest)] text-[var(--on-zest)]'}"
        >
          {badgeText}
        </span>
        <h2 class="text-base font-bold leading-snug break-words">{customTitle || meta.name}</h2>
      </div>
    </div>

    <p class="text-sm text-[var(--text-secondary)] leading-relaxed break-words">
      {greetingText}
    </p>

    {#if showMemoryMeta || (ctaLabel && ctaRoute)}
      <div class="flex flex-wrap items-center justify-between pt-2 border-t border-[var(--border-subtle)] gap-2">
        {#if showMemoryMeta}
          <span class="text-xs text-[var(--text-muted)]">
            Memori pemilah: <strong class="num">{Object.keys(dm.classifierMemory.merchants || {}).length}</strong> merchant
          </span>
        {/if}
        {#if ctaLabel && ctaRoute}
          <button
            type="button"
            onclick={() => navigate(ctaRoute)}
            class="btn-secondary !min-h-[38px] !px-3.5 text-xs shrink-0"
          >
            {ctaLabel}
          </button>
        {/if}
      </div>
    {/if}
  </section>
{:else}
  <aside
    class="no-print min-w-0 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-low)] px-3.5 py-2.5 sm:px-4 sm:py-3 flex items-center gap-3 overflow-hidden"
    aria-label={`Pesan dari ${meta.name}`}
  >
    <div class="relative shrink-0">
      {#if burstKey > 0}
        {#key burstKey}
          <div class="pointer-events-none absolute inset-0 flex items-center justify-center" aria-hidden="true">
            <span class="mascot-burst-particle w-1.5 h-1.5 rounded-full" style="background: {burstPalette[0]}; --dx: -18px; --dy: -20px;"></span>
            <span class="mascot-burst-particle w-2 h-2 rounded-full" style="background: {burstPalette[1]}; --dx: 18px; --dy: -18px;"></span>
            <span class="mascot-burst-particle w-1.5 h-1.5 rounded-full" style="background: {burstPalette[2]}; --dx: 0px; --dy: -26px;"></span>
          </div>
        {/key}
      {/if}
      <button
        type="button"
        onclick={handleMascotClick}
        aria-label={`Sapa ${meta.name}`}
        class="w-12 h-12 sm:w-14 sm:h-14 rounded-full p-0.5 flex items-center justify-center border border-[var(--border-subtle)] overflow-hidden transition-transform active:scale-95 {bouncing ? 'mascot-bounce' : ''}"
        style="background-color: var(--mascot-frame-bg);"
      >
        {#if useCustomMedia}
          {#if isVideo}
            <video
              src={assetSrc}
              autoplay
              loop
              muted
              playsinline
              onerror={() => (mediaFailed = true)}
              class="w-full h-full object-cover rounded-full"
            ></video>
          {:else}
            <img
              src={assetSrc}
              alt={meta.name}
              width="52"
              height="52"
              onerror={() => (mediaFailed = true)}
              class="w-full h-full object-cover rounded-full"
            />
          {/if}
        {:else}
          <MascotAvatar mascot={resolvedId} {mood} size={50} pulse={dm.mascotPulse} idle={true} />
        {/if}
      </button>
    </div>

    <div class="min-w-0 flex-1">
      <div class="flex flex-wrap items-center gap-1.5 mb-0.5">
        <span class="text-xs font-bold text-[var(--text-primary)]">{meta.name}</span>
        <span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full bg-[var(--zest)] text-[var(--on-zest)]">
          {meta.role}
        </span>
      </div>
      <p class="text-xs sm:text-[13px] text-[var(--text-secondary)] leading-snug break-words">
        {greetingText}
      </p>
    </div>
  </aside>
{/if}
