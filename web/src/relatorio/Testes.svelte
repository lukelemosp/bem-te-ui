<script>
  import Icone from "../Icone.svelte";
  import Copiar from "./Copiar.svelte";
  import { textoDoTeste } from "./calculos.js";

  /** @type {{testes: import("./calculos.js").Teste[], escolhido?: string, arquivos: Record<string, string>}} */
  let { testes, escolhido, arquivos } = $props();

  const COMO = { playwright: ["monitor", "Playwright"], pessoa: ["pessoa", "Uma pessoa"], usuarios: ["pessoa", "Quem usa"] };
  let teste = $derived(testes.find((t) => t.id === escolhido) ?? testes[0]);
  let automaticos = $derived(testes.filter((t) => t.como === "playwright").length);
  let desativados = $derived(testes.some((t) => t.desativado));
</script>

<div class="topo">
  <div class="titulo">
    <h2>O que vale testar com calma</h2>
    <p>{testes.length} testes criados a partir da página: {automaticos} no Playwright e {testes.length - automaticos} com pessoas.</p>
  </div>
  <div class="acoes">
    {#if automaticos}<a class="botao" href={arquivos["spec.ts"]} download><Icone nome="baixar" tamanho={18} />Baixar .spec.ts</a>{/if}
    <a class="botao" href={arquivos["testes.md"]} download><Icone nome="baixar" tamanho={18} />Baixar .md</a>
  </div>
</div>

<div class={["testes", { aberto: escolhido }]}>
  <ul class="painel lista-testes">
    {#each testes as t (t.id)}
      <li>
        <a href="#{t.id}" aria-current={t === teste ? "true" : undefined}>
          <span><strong>{t.titulo}</strong><code>{t.id}</code></span>
          <span class="apoio como"><Icone nome={COMO[t.como][0]} tamanho={18} />{COMO[t.como][1]}</span>
        </a>
      </li>
    {/each}
  </ul>
  {#key teste.id}
    <section class="painel teste" aria-labelledby="teste">
      <a class="voltar" href="#testes"><Icone nome="voltar" />Voltar aos testes</a>
      <h2 id="teste" tabindex="-1">{teste.titulo}</h2>
      <p>{teste.motivo}</p>
      <ol>{#each teste.passos as passo}<li>{passo}</li>{/each}</ol>
      <p><strong>Resultado esperado:</strong> {teste.esperado}</p>
      <p class="apoio">{teste.criterio}</p>
      {#if teste.codigo}<pre><code>{teste.codigo}</code></pre>{/if}
      <div class="acoes"><Copiar rotulo="Copiar teste" texto={() => textoDoTeste(teste)} /></div>
    </section>
  {/key}
</div>

{#if desativados}<p class="informe"><Icone nome="info" />Testes que enviam dados saem desativados. Ative-os só em um ambiente de teste.</p>{/if}
