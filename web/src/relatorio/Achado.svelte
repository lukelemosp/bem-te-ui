<script>
  import Externo from "../Externo.svelte";
  import Icone from "../Icone.svelte";
  import Copiar from "./Copiar.svelte";
  import Severidade from "./Severidade.svelte";
  import { fonteCurta, pontuar, textoDoAchado } from "./calculos.js";

  /** @type {{relatorio: import("./calculos.js").Relatorio, achado: import("./calculos.js").Verificacao, posicao: number, total: number}} */
  let { relatorio, achado, posicao, total } = $props();

  const VISIVEIS = 4;
  let ocorrencias = $derived(achado.ocorrencias ?? []);
  let categoria = $derived(relatorio.categorias.find((c) => c.id === achado.categoria));
  let ganho = $derived((pontuar(relatorio.verificacoes, achado.categoria, [achado.id]) ?? 0) - (categoria?.nota ?? 0));
  let telas = $derived(new Set(ocorrencias.flatMap((o) => o.tela.split(", "))).size);
  let ficha = $derived([
    ["Elementos", `${achado.total}, em ${telas} ${telas === 1 ? "tela" : "telas"}`],
    ["Obtido por", achado.obtidoPor === "medido" ? "Medição" : achado.obtidoPor],
    ["Critério", achado.criterio],
    ["Pontuação", `${categoria?.nome}: ${ganho > 0 ? `+${ganho} ao corrigir` : "não muda sozinha"}`],
  ]);
</script>

{#snippet lista(/** @type {import("./calculos.js").Ocorrencia[]} */ itens)}
  <ul class="evidencias">
    {#each itens as o}
      <li>
        {#if o.trecho}<p class="trecho">{o.trecho}</p>{/if}
        <dl>
          <div><dt>onde</dt><dd><code>{o.seletor}</code></dd></div>
          {#if o.medido}<div><dt>medido</dt><dd><code>{o.medido}</code></dd></div>{/if}
          {#if o.esperado}<div><dt>esperado</dt><dd><code>{o.esperado}</code></dd></div>{/if}
        </dl>
      </li>
    {/each}
  </ul>
{/snippet}

<a class="voltar" href="#resumo"><Icone nome="voltar" />Voltar ao relatório</a>
<div class="topo">
  <div class="titulo">
    <p class="codigo">{achado.id} · {posicao} de {total}</p>
    <h1 tabindex="-1">{achado.titulo}</h1>
  </div>
  <div class="acoes"><Copiar principal rotulo="Copiar achado" texto={() => textoDoAchado(relatorio, achado)} /></div>
</div>

<div class="detalhe">
  <div class="painel corpo">
    {#if achado.explicacao}<h2>Por que importa</h2><p>{achado.explicacao.porque}</p>{/if}
    <h2>Evidência</h2>
    {@render lista(ocorrencias.slice(0, VISIVEIS))}
    {#if ocorrencias.length > VISIVEIS}
      <details><summary>Ver mais {ocorrencias.length - VISIVEIS}</summary>{@render lista(ocorrencias.slice(VISIVEIS))}</details>
    {/if}
    {#if achado.total > ocorrencias.length}<p class="apoio">Há mais {achado.total - ocorrencias.length} não listados.</p>{/if}
    <h2>Correção</h2>
    <p class="correcao">{achado.correcao}</p>
    <h2>Está pronto quando</h2>
    <p class="pronto"><Icone nome="ok" />{achado.aceite}</p>
  </div>
  <div class="painel ficha">
    <Severidade valor={achado.severidade} />
    <dl>{#each ficha as [nome, valor]}<div><dt>{nome}</dt><dd>{valor}</dd></div>{/each}</dl>
  </div>
</div>

{#if achado.explicacao}
  <section class="painel" aria-labelledby="limite">
    <h2 id="limite">De onde vem este limite <strong class="etiqueta">Base: {achado.explicacao.base}</strong></h2>
    <div class="motivos">
      <div><strong>O que seguimos</strong><p>{achado.explicacao.limite} {achado.explicacao.medida}</p></div>
      <div><strong>Vale saber</strong><p>{achado.explicacao.ressalva}</p></div>
      <div><strong>Fontes</strong><ul>{#each achado.explicacao.fontes as f}<li><Externo href={f.url}>{fonteCurta(f.texto)}</Externo></li>{/each}</ul></div>
    </div>
  </section>
{/if}
