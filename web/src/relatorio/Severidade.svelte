<script>
  import { SEVERIDADES } from "./calculos.js";

  /** @type {{valor: 1 | 2 | 3 | 4}} */
  let { valor } = $props();
</script>

<strong class="severidade s{valor}">
  <svg width="18" height="12" viewBox="0 0 18 12" fill="currentColor" aria-hidden="true">
    {#each [1, 2, 3, 4] as n}<rect x={(n - 1) * 5} y={9 - n * 2} width="3" height={3 + n * 2} rx="1" opacity={n <= valor ? 1 : 0.35} />{/each}
  </svg>{SEVERIDADES[valor]}
</strong>
