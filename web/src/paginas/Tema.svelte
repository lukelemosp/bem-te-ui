<script>
  import Externo from "../Externo.svelte";
  import Icone from "../Icone.svelte";
  import { fonte } from "../conhecimento/temas.js";

  /** @type {{tema: import("../conhecimento/temas.js").Tema}} */
  let { tema } = $props();

  const rotulos = /** @type {const} */ ([["olho", "O que avalia"], ["livro", "Em que se baseia"], ["regua", "Como sai a nota"], ["pessoa", "O que fica com as pessoas"]]);
</script>

<div class="titulo">
  <nav class="migalha" aria-label="Onde você está"><a href="/conhecimento/">Base de conhecimento</a><span aria-hidden="true">/</span><span aria-current="page">{tema.nome}</span></nav>
  <h1>{tema.nome}</h1>
  <p>{tema.resumo}</p>
</div>

{#if tema.aviso}<p class="aviso">{tema.aviso}</p>{/if}

<div class="video-e-resumo">
  {#if tema.duracao}
    <div class="video">
      <!-- Sem o JavaScript, os controles do navegador continuam aqui. -->
      <video src="/videos/{tema.id}.mp4" poster="/videos/{tema.id}.webp" width="1280" height="720" preload="none" controls playsinline aria-label="Vídeo sobre {tema.nome}, sem narração. O texto desta página traz o mesmo conteúdo.">
        <track kind="captions" src="/videos/legendas.vtt" srclang="pt-BR" label="Português" />
      </video>
      <button class="botao assistir" type="button" hidden><Icone nome="tocar" tamanho={22} />Assistir, {tema.duracao}</button>
    </div>
  {:else}
    <div class="video"><img src="/videos/{tema.id}.webp" alt="" width="1280" height="720" /></div>
  {/if}
  <section class="painel" aria-labelledby="resumo">
    <h2 id="resumo">Em resumo</h2>
    <ul class="resumo">
      {#each rotulos as [icone, nome], i}<li><Icone nome={icone} /><div><strong>{nome}</strong><p>{tema.emResumo[i]}</p></div></li>{/each}
    </ul>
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
  <!-- Os papéis mantêm a tabela para leitores de tela quando o CSS a empilha no celular. -->
  <table class="tabela regras" role="table" aria-labelledby="tabela">
    <thead role="rowgroup"><tr role="row">{#each tema.tabela.colunas as coluna}<th role="columnheader">{coluna}</th>{/each}</tr></thead>
    <tbody role="rowgroup">
      {#each tema.tabela.linhas as [nome, texto, origem, fim]}
        <tr role="row">
          <th role="rowheader" scope="row">{nome}</th>
          <td role="cell">{texto}</td>
          <td role="cell"><strong class="etiqueta">{#if tema.tabela.prefixos[0]}<span class="so-estreito">{tema.tabela.prefixos[0]}{" "}</span>{/if}{origem}</strong></td>
          <td role="cell">{#if tema.tabela.prefixos[1]}<span class="so-estreito">{tema.tabela.prefixos[1]}{" "}</span>{/if}{fim}</td>
        </tr>
      {/each}
    </tbody>
  </table>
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
