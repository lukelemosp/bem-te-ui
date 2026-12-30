<script>
  import Icone from "../Icone.svelte";
  import Severidade from "./Severidade.svelte";
  import { efeito, medidas } from "./calculos.js";

  /** @type {{relatorio: import("./calculos.js").Relatorio}} */
  let { relatorio } = $props();

  const MOSTRAR = 6;
  // Na ordem do relatório. Sem nota, a categoria aparece como não avaliada.
  const ordem = [
    ["acessibilidade", "Acessibilidade", "critérios"], ["ergonomia", "Ergonomia", "regras"], ["heuristicas", "Heurísticas", "com indícios"],
    ["identidade", "Identidade", "Não avaliada"], ["semiotica", "Semiótica", "Não avaliada"], ["percurso", "Percurso", "Não avaliado"],
  ];
  let cartoes = $derived(ordem.map(([id, nome, unidade]) => {
    const c = relatorio.categorias.find((c) => c.id === id);
    const nota = c?.nota ?? null;
    return { id, nome, nota, apoio: c && nota !== null ? `${c.verificado} de ${c.universo} ${unidade}` : c ? "Nada a medir" : unidade };
  }));
  let achados = $derived(medidas(relatorio, "reprovada"));
  let bons = $derived(medidas(relatorio, "aprovada").sort((a, b) => Number(a.id.startsWith("A11Y-aria")) - Number(b.id.startsWith("A11Y-aria"))));
  let comeco = $derived(achados.slice(0, 3));
  let mudanca = $derived(efeito(relatorio, comeco.map((v) => v.id)));
  let filtro = $state("todos");
  let visiveis = $derived(filtro === "todos" ? achados : achados.filter((v) => v.categoria === filtro));
  let filtros = $derived([["todos", "Todos", achados.length], ...relatorio.categorias.filter((c) => c.achados).map((c) => [c.id, c.nome, c.achados])]);

  /** @param {string} id */
  const explicar = (id) => /** @type {HTMLDialogElement | null} */ (document.getElementById(`explica-${id}`))?.showModal();
</script>

{#snippet positivos(/** @type {import("./calculos.js").Verificacao[]} */ itens)}
  <ul>{#each itens as v}<li><Icone nome="ok" />{v.positivo}</li>{/each}</ul>
{/snippet}

<ul class="notas">
  {#each cartoes as { id, nome, nota, apoio } (id)}
    <li>
      <button class="ajuda" type="button" onclick={() => explicar(id)}><Icone nome="ajuda" /><span class="so-leitor">Entenda {nome}</span></button>
      <div class="medidor">
        <svg viewBox="0 0 104 92" width="104" height="92" fill="none" stroke-width="8" aria-hidden="true">
          <path d="M18.060 85.940A48 48 0 1 1 85.940 85.940" pathLength="100" />
          {#if nota}<path class="valor" d="M18.060 85.940A48 48 0 1 1 85.940 85.940" pathLength="100" stroke-dasharray="{nota} 100" />{/if}
        </svg>
        <span class="numero">{#if nota !== null}<span class="so-leitor">Nota </span>{nota}{:else}<span aria-hidden="true">–</span>{/if}</span>
      </div>
      <strong>{nome}</strong>
      <p class="apoio">{apoio}</p>
    </li>
  {/each}
</ul>
<p class="apoio nota-explica">A nota considera só o que foi verificado, com peso pela severidade. Ela não substitui testes com pessoas.</p>

{#if bons.length}
  <section class="bons" aria-labelledby="bons">
    <h2 id="bons">O que já funciona bem</h2>
    {@render positivos(bons.slice(0, MOSTRAR))}
    {#if bons.length > MOSTRAR}<details><summary>Ver mais {bons.length - MOSTRAR}</summary>{@render positivos(bons.slice(MOSTRAR))}</details>{/if}
  </section>
{/if}

{#if comeco.length}
  <section class="painel" aria-labelledby="comeco">
    <h2 id="comeco">Um bom começo</h2>
    <ol class="comeco">
      {#each comeco as v, i}
        <li><span class="ordem" aria-hidden="true">{i + 1}</span><div><strong>{v.titulo}</strong><p class="apoio">{v.total === 1 ? "Afeta 1 elemento" : `Afeta ${v.total} elementos`} · {v.id}</p></div></li>
      {/each}
    </ol>
    {#if mudanca}<p class="correcao">Com {comeco.length === 1 ? "essa correção" : "essas correções"}, {mudanca}.</p>{/if}
  </section>
{/if}

<section aria-labelledby="melhorar">
  <div class="topo">
    <h2 id="melhorar">O que pode melhorar</h2>
    {#if filtros.length > 2}
      <fieldset class="origem filtros">
        <legend class="so-leitor">Mostrar achados de</legend>
        {#each filtros as [id, nome, quantos]}
          <label><input type="radio" name="filtro" value={id} bind:group={filtro} /><span>{nome} {quantos}</span></label>
        {/each}
      </fieldset>
    {/if}
  </div>
  {#if achados.length}
    <table class="tabela achados" role="table" aria-labelledby="melhorar">
      <thead role="rowgroup"><tr role="row"><th role="columnheader">O que encontramos</th><th role="columnheader">Onde</th><th role="columnheader">Medido</th><th role="columnheader">Severidade</th></tr></thead>
      <tbody role="rowgroup">
        {#each visiveis.map((v) => ({ v, o: v.ocorrencias?.[0] })) as { v, o } (v.id)}
          <tr role="row">
            <th role="rowheader" scope="row"><a href="#{v.id}">{v.titulo}</a><code>{v.id}</code></th>
            <td role="cell"><code>{o?.seletor}{v.total > 1 ? ` (${v.total})` : ""}</code></td>
            <td role="cell"><code>{o?.medido}</code>{#if o?.esperado}<code class="esperado">esperado: {o.esperado}</code>{/if}</td>
            <td role="cell"><Severidade valor={v.severidade} /></td>
          </tr>
        {/each}
      </tbody>
    </table>
  {:else}
    <p>Nada falhou no que foi verificado. O <a href="#testes">plano de testes</a> mostra o que ainda depende de pessoas.</p>
  {/if}
</section>
