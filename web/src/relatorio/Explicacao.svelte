<script>
  import Icone from "../Icone.svelte";
  import ResumoTema from "../conhecimento/ResumoTema.svelte";
  import TabelaTema from "../conhecimento/TabelaTema.svelte";
  import VideoTema from "../conhecimento/VideoTema.svelte";

  /** @type {{tema: import("../conhecimento/temas.js").Tema, categoria?: import("./calculos.js").Categoria}} */
  let { tema, categoria } = $props();
  const UNIDADES = { acessibilidade: "critérios da WCAG", ergonomia: "regras", heuristicas: "heurísticas" };
  const id = $derived(`explica-${tema.id}`);
</script>

<dialog class="explicacao" {id} aria-labelledby="{id}-nome" closedby="any">
  <div class="rolagem">
    <div class="topo">
      <div class="titulo"><h2 id="{id}-nome">{tema.nome}</h2><p>{tema.resumo}</p></div>
      <form method="dialog"><button class="fechar" type="submit"><Icone nome="fechar" /><span class="so-leitor">Fechar</span></button></form>
    </div>
    <div class="video-e-resumo"><VideoTema {tema} /><ResumoTema {tema} /></div>
    <p class="correcao"><strong>Neste relatório:</strong>
      {#if categoria?.nota != null}nota {categoria.nota}. A página tinha o que medir em {categoria.verificado} de {categoria.universo} {UNIDADES[categoria.id]}.
      {:else if tema.id === "identidade"}não avaliada. Esta análise ainda está em construção.
      {:else}sem nota. O roteiro para uma pessoa avaliar está no plano de testes.{/if}
    </p>
    <h3 id="{id}-tabela">{tema.tabela.titulo}</h3>
    <TabelaTema tabela={tema.tabela} titulo="{id}-tabela" />
  </div>
  <div class="pe"><a class="botao" href="/conhecimento/{tema.id}/"><Icone nome="livro" tamanho={18} />Abrir na base de conhecimento</a></div>
</dialog>
