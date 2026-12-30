<script>
  /** Link para fora do site: abre em nova aba e avisa quem usa leitor de tela. */
  /** @type {{href: string, class?: string, children: import("svelte").Snippet}} */
  let { href, class: classe, children } = $props();
</script>

<a {href} class={classe} target="_blank" rel="noopener">{@render children()}<span class="so-leitor">&nbsp;(abre em nova aba)</span></a>
