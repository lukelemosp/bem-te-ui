<script>
  import Icone from "../Icone.svelte";

  /** @type {{tema: import("./temas.js").Tema}} */
  let { tema } = $props();

  const rotulos = /** @type {const} */ ([["olho", "O que avalia"], ["livro", "Em que se baseia"], ["regua", "Como sai a nota"], ["pessoa", "O que fica com as pessoas"]]);
</script>

<ul class="resumo">
  {#each rotulos as [icone, nome], i}<li><Icone nome={icone} /><div><strong>{nome}</strong><p>{tema.emResumo[i]}</p></div></li>{/each}
</ul>
