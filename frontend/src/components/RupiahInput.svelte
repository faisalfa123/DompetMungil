<script>
  import { formatThousandInput, parseFormattedNumber } from '../lib/format.js';

  let {
    id = undefined,
    value = $bindable(0),
    placeholder = '0',
    variant = 'field', // 'ghost' | 'field'
    required = false,
    disabled = false,
    showQuickChips = false,
    ariaLabel = undefined,
    onchange = undefined,
  } = $props();

  let inputEl = $state(null);

  const formattedDisplay = $derived.by(() => {
    const n = parseFormattedNumber(value);
    return n > 0 ? formatThousandInput(n) : (String(value) === '0' ? '0' : '');
  });

  function handleInput(e) {
    const el = e.currentTarget;
    const raw = el.value;
    const cursor = el.selectionStart ?? raw.length;
    const digitsBeforeCursor = raw.slice(0, cursor).replace(/\D/g, '').length;

    const nextFormatted = formatThousandInput(raw);
    const nextNumber = parseFormattedNumber(nextFormatted);

    value = nextNumber;
    onchange?.(nextNumber);
    el.value = nextFormatted;

    // Restore caret after matching count of digits
    let seenDigits = 0;
    let nextPos = 0;
    while (nextPos < nextFormatted.length && seenDigits < digitsBeforeCursor) {
      if (/\d/.test(nextFormatted[nextPos])) seenDigits++;
      nextPos++;
    }
    requestAnimationFrame(() => {
      if (document.activeElement === el) {
        try {
          el.setSelectionRange(nextPos, nextPos);
        } catch {
          // ignore on unsupported inputs
        }
      }
    });
  }

  function addChunk(delta) {
    const cur = parseFormattedNumber(value);
    const next = cur + delta;
    value = next;
    onchange?.(next);
    inputEl?.focus();
  }
</script>

{#if variant === 'ghost'}
  <div class="space-y-2.5">
    <div class="group flex items-baseline gap-2.5 border-b-2 border-[var(--border-subtle)] focus-within:border-[var(--primary)] pb-2 transition-colors">
      <span class="text-xl sm:text-2xl font-semibold text-[var(--text-muted)] opacity-70 select-none" aria-hidden="true">
        Rp
      </span>
      <input
        bind:this={inputEl}
        {id}
        type="text"
        inputmode="numeric"
        autocomplete="off"
        {required}
        {disabled}
        aria-label={ariaLabel}
        value={formattedDisplay}
        oninput={handleInput}
        {placeholder}
        class="w-full bg-transparent border-0 outline-none focus-visible:outline-none p-0 text-3xl sm:text-4xl font-bold num text-[var(--text-primary)] placeholder:text-[var(--text-muted)] placeholder:opacity-40"
      />
    </div>

    {#if showQuickChips}
      <div class="flex flex-wrap gap-1.5" role="group" aria-label="Tambah nominal cepat">
        {#each [10000, 25000, 50000, 100000, 500000] as chunk}
          <button
            type="button"
            onclick={() => addChunk(chunk)}
            class="px-2.5 min-h-[32px] rounded-full text-xs font-semibold num bg-[var(--bg-low)] hover:bg-[var(--zest)] hover:text-[var(--on-zest)] text-[var(--text-secondary)] border border-[var(--border-subtle)] transition-colors"
          >
            +{formatThousandInput(chunk)}
          </button>
        {/each}
        {#if parseFormattedNumber(value) > 0}
          <button
            type="button"
            onclick={() => (value = 0)}
            class="px-2.5 min-h-[32px] rounded-full text-xs font-semibold bg-[var(--secondary-soft)] text-[var(--on-secondary-soft)]"
          >
            Hapus
          </button>
        {/if}
      </div>
    {/if}
  </div>
{:else}
  <div class="relative flex items-center">
    <span class="absolute left-3 text-xs font-semibold text-[var(--text-muted)] pointer-events-none select-none" aria-hidden="true">
      Rp
    </span>
    <input
      bind:this={inputEl}
      {id}
      type="text"
      inputmode="numeric"
      autocomplete="off"
      {required}
      {disabled}
      aria-label={ariaLabel}
      value={formattedDisplay}
      oninput={handleInput}
      {placeholder}
      class="input-control w-full !pl-9 num font-semibold"
    />
  </div>
{/if}
