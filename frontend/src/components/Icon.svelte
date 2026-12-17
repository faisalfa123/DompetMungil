<script>
  import { getIconPaths } from '../lib/icons.js';
  let { name = 'tag', size = 18, class: className = '' } = $props();
  const paths = $derived(getIconPaths(name));
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width="2"
  stroke-linecap="round"
  stroke-linejoin="round"
  class={className}
  aria-hidden="true"
>
  {@html paths}
</svg>
