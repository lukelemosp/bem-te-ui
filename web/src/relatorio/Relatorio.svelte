<script>
  import { onMount, tick } from "svelte";
  import Icone from "../Icone.svelte";
  import Achado from "./Achado.svelte";
  import Copiar from "./Copiar.svelte";
  import Resumo from "./Resumo.svelte";
  import Testes from "./Testes.svelte";
  import { juntar, medidas, quando } from "./calculos.js";

  /** @type {{relatorio: import("./calculos.js").Relatorio, arquivos: Record<string, string>, exemplo?: boolean}} */
  let { relatorio, arquivos, exemplo = false } = $props();

  // A parte à mostra vem do endereço: #resumo, #testes, #TST-01 ou #ERG-02. Assim, o botão de voltar do navegador funciona.
  let parte = $state("");
  let achados = $derived(medidas(relatorio, "reprovada"));
  let indice = $derived(achados.findIndex((v) => v.id === parte));
  let teste = $derived(relatorio.testes.find((t) => t.id === parte)?.id);
  let nosTestes = $derived(parte === "testes" || Boolean(teste));
  let endereco = $derived.by(() => {
    const u = new URL(relatorio.alvo);
    return u.host + u.pathname.replace(/\/$/, "");
  });
  let telas = $derived(juntar(relatorio.telas.map((t) => (t.escuro ? "tema escuro" : `${t.nome.toLowerCase()} de ${t.largura} px`))));

  /** @type {HTMLElement} */
  let caixa;
  let alturaDoResumo = 0;

  /** @param {string} nova */
  async function mostrar(nova) {
    const antes = parte, dosTestes = nosTestes;
    if (nova === antes || nova.startsWith("explica-")) return;
    if (indice < 0 && !nosTestes) alturaDoResumo = scrollY;
    const trocar = async () => {
      parte = nova;
      await tick();
      const estreita = matchMedia("(max-width: 62rem)").matches;
      if (nosTestes && dosTestes && !estreita) return; // a lista continua ao lado
      const origem = caixa.querySelector(`a[href="#${CSS.escape(antes)}"]`);
      const voltou = (!nosTestes && indice < 0) || (nova === "testes" && dosTestes);
      if (voltou && origem) /** @type {HTMLElement} */ (origem).focus({ preventScroll: true });
      else /** @type {HTMLElement | null} */ (caixa.querySelector(teste && estreita ? "#teste" : "h1"))?.focus({ preventScroll: true });
      scrollTo({ top: voltou && !nosTestes && !dosTestes ? alturaDoResumo : 0, behavior: "instant" });
    };
    if (document.startViewTransition && matchMedia("(prefers-reduced-motion: no-preference)").matches) document.startViewTransition(trocar);
    else await trocar();
  }

  onMount(() => {
    const ler = () => mostrar(decodeURIComponent(location.hash.slice(1)));
    ler();
    addEventListener("hashchange", ler);
    return () => removeEventListener("hashchange", ler);
  });
</script>

<div class="relatorio" bind:this={caixa}>
  {#if exemplo && indice < 0}
    <p class="aviso">Exemplo feito com uma página fictícia, com problemas de propósito.</p>
  {/if}
  {#if indice >= 0}
    <Achado {relatorio} achado={achados[indice]} posicao={indice + 1} total={achados.length} />
  {:else}
    <div class="topo">
      <div class="titulo">
        <h1 tabindex="-1">{endereco}</h1>
        <p class="apoio">{quando(relatorio.data)} · {telas} · {achados.length} {achados.length === 1 ? "achado" : "achados"}</p>
      </div>
      <div class="acoes">
        <Copiar rotulo="Copiar para agente" texto={async () => (await fetch(arquivos.md)).text()} />
        <a class="botao" href={arquivos.pdf} download><Icone nome="baixar" tamanho={18} />PDF</a>
        <a class="botao principal" href={arquivos.md} download><Icone nome="baixar" tamanho={18} />Markdown</a>
      </div>
    </div>
    {#each relatorio.avisos ?? [] as aviso}<p class="aviso">{aviso}</p>{/each}
    <nav class="origem partes" aria-label="Partes do relatório">
      <a href="#resumo" aria-current={nosTestes ? undefined : "true"}>Resumo</a>
      <a href="#testes" aria-current={nosTestes ? "true" : undefined}>Plano de testes</a>
    </nav>
    {#if nosTestes}<Testes testes={relatorio.testes} escolhido={teste} {arquivos} />{:else}<Resumo {relatorio} />{/if}
  {/if}
</div>
