<script>
  import Externo from "../Externo.svelte";
  import ResumoTema from "../conhecimento/ResumoTema.svelte";
  import TabelaTema from "../conhecimento/TabelaTema.svelte";
  import VideoTema from "../conhecimento/VideoTema.svelte";
  import { fonte } from "../conhecimento/temas.js";

  /** @type {{tema: import("../conhecimento/temas.js").Tema}} */
  let { tema } = $props();
</script>

<div class="titulo">
  <nav class="migalha" aria-label="Onde você está"><a href="/conhecimento/">Base de conhecimento</a><span aria-hidden="true">/</span><span aria-current="page">{tema.nome}</span></nav>
  <h1>{tema.nome}</h1>
  <p>{tema.resumo}</p>
</div>

{#if tema.aviso}<p class="aviso">{tema.aviso}</p>{/if}

<div class="video-e-resumo">
  <VideoTema {tema} />
  <section class="painel" aria-labelledby="resumo">
    <h2 id="resumo">Em resumo</h2>
    <ResumoTema {tema} />
  </section>
</div>

<section aria-labelledby="como">
  <h2 id="como">Como funciona</h2>
  <ul class="bases">
    {#each tema.passos as [nome, texto]}<li class="painel"><strong>{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<section aria-labelledby="tabela">
  <h2 id="tabela">{tema.tabela.titulo}</h2>
  <TabelaTema tabela={tema.tabela} titulo="tabela" />
</section>

<div class="dupla">
  <section class="painel" aria-labelledby="pessoas">
    <h2 id="pessoas">O que fica com as pessoas</h2>
    {#each tema.pessoas as texto}<p>{texto}</p>{/each}
  </section>
  <section class="painel" aria-labelledby="referencias">
    {#if tema.fontes}
      <h2 id="referencias">Referências</h2>
      <ul class="referencias">{#each tema.fontes as [texto, id]}<li><Externo href={fonte(id)}>{texto}</Externo></li>{/each}</ul>
      {#if tema.antiga}
        <div class="antiga"><img src="/velhinho.svg" alt="" width="44" height="44" /><p>{tema.antiga} <a href="/conhecimento/#velhinhas">Entenda por quê</a></p></div>
      {/if}
    {:else}
      <h2 id="referencias">De onde vem cada regra</h2>
      <p>{tema.origem}</p>
    {/if}
  </section>
</div>
