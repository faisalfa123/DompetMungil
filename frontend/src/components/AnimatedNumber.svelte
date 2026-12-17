<script>
  import { untrack } from 'svelte';
  import { Tween } from 'svelte/motion';
  import { cubicOut } from 'svelte/easing';
  import { dm } from '../lib/store.svelte.js';

  let { value = 0, signed = false } = $props();

  const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const tweened = new Tween(untrack(() => Number(value) || 0), {
    duration: reduced ? 0 : 420,
    easing: cubicOut,
  });

  $effect(() => {
    tweened.target = Number(value) || 0;
  });

  const display = $derived.by(() => {
    if (dm.hideAmounts) return 'Rp ••••••';
    const v = Math.round(tweened.current);
    const absText = Math.abs(v).toLocaleString('id-ID');
    if (signed) {
      return `${v > 0 ? '+' : v < 0 ? '-' : ''}Rp ${absText}`;
    }
    return `${v < 0 ? '-' : ''}Rp ${absText}`;
  });
</script>

<span class="num">{display}</span>
