<script>
  import Formulario from "../Formulario.svelte";
  import Icone from "../Icone.svelte";

  const entregas = [
    "Pontuação por categoria, com o que foi e o que não foi avaliado",
    "Desvios em relação à identidade da sua marca",
    "Plano de testes para o que a ferramenta não alcança",
  ];
  const destaques = /** @type {const} */ ([
    ["arquivo", "Relatório em Markdown e PDF", "Feito para pessoas lerem e agentes corrigirem."],
    ["lista", "Plano de testes", "Roteiro em Markdown e arquivo para Playwright."],
    ["escudo", "Nada é armazenado", "O conteúdo é descartado ao fim da avaliação."],
  ]);
</script>

<div class="abertura">
  <div class="apresentacao">
    <img class="so-largo" src="/simbolo.svg" alt="" width="88" height="88" />
    <h1>Vamos cuidar da sua interface?</h1>
    <p>Conte onde ela está e mostramos o que pode melhorar: o local exato, o valor medido e o valor esperado.</p>
    <ul class="entregas so-largo">
      {#each entregas as entrega}<li><Icone nome="ok" />{entrega}</li>{/each}
    </ul>
  </div>
  <div id="formulario" class="painel"><Formulario /></div>
</div>
<ul class="destaques so-largo">
  {#each destaques as [icone, titulo, texto]}
    <li><Icone nome={icone} tamanho={22} /><div><strong>{titulo}</strong><p class="apoio">{texto}</p></div></li>
  {/each}
</ul>
