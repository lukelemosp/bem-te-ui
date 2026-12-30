<script>
  import { temas } from "../conhecimento/temas.js";
  import Explicacao from "../relatorio/Explicacao.svelte";
  import Relatorio from "../relatorio/Relatorio.svelte";

  /** @type {{dados: {relatorio: import("../relatorio/calculos.js").Relatorio, arquivos: Record<string, string>, exemplo: boolean}}} */
  let { dados } = $props();
  const json = $derived(JSON.stringify(dados).replaceAll("<", "\\u003c"));
</script>

<div id="relatorio"><Relatorio {...dados} /></div>
{@html `<script type="application/json" id="dados">${json}</` + "script>"}
{#each temas as tema}<Explicacao {tema} categoria={dados.relatorio.categorias.find((c) => c.id === tema.id)} />{/each}
