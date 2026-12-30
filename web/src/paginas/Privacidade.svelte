<script>
  import Externo from "../Externo.svelte";
  import { REPOSITORIO } from "../enderecos.js";

  // Só o que já é verdade. Quando a avaliação pelo site existir, este texto muda junto.
  const hoje = [
    ["O formulário não envia nada", "Ele confere os dados no seu navegador e para por aí. Nenhum endereço, arquivo ou senha sai do seu aparelho."],
    ["Não acompanhamos você", "Não há cadastro, anúncios nem cookies de rastreamento. Fontes, imagens e vídeos saem do próprio site."],
    ["No seu computador, fica com você", "A versão de linha de comando abre a página e grava o relatório na pasta que você escolher."],
  ];
  const depois = [
    ["Endereço e páginas avaliadas", "Medir a interface"],
    ["Arquivos e documento da marca", "Comparar com a interface"],
    ["Senhas, tokens e chaves", "Acessar o que você pediu. Nunca vão para o relatório"],
  ];
</script>

<div class="titulo">
  <h1>Privacidade</h1>
  <p>O que acontece com o que você envia.</p>
</div>

<p class="aviso">A avaliação pelo site ainda não está no ar. Primeiro contamos como é hoje e, depois, a regra que vai valer.</p>

<section aria-labelledby="hoje">
  <h2 id="hoje">Como é hoje</h2>
  <ul class="bases">
    {#each hoje as [nome, texto]}<li class="painel"><strong>{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<section aria-labelledby="depois">
  <h2 id="depois">Como vai ser com a avaliação no ar</h2>
  <table class="tabela dados" role="table" aria-labelledby="depois">
    <thead role="rowgroup"><tr role="row"><th role="columnheader">O que é</th><th role="columnheader">Para que serve</th><th role="columnheader">Quando apagamos</th></tr></thead>
    <tbody role="rowgroup">
      {#each depois as [nome, uso]}
        <tr role="row"><th role="rowheader" scope="row">{nome}</th><td role="cell">{uso}</td><td role="cell"><span class="so-estreito">Apagado ao</span><span class="so-largo">Ao</span> fim da avaliação</td></tr>
      {/each}
    </tbody>
  </table>
</section>

<div class="dupla">
  <section class="painel" aria-labelledby="mudancas">
    <h2 id="mudancas">Se algo mudar</h2>
    <p>Esta página muda junto. Nenhum recurso que guarde ou envie dados entra no ar antes de estar explicado aqui.</p>
  </section>
  <section class="painel" aria-labelledby="conferir">
    <h2 id="conferir">Dá para conferir</h2>
    <p>O código é aberto: qualquer pessoa pode ver como os dados são tratados. <Externo href={REPOSITORIO}>Ver o código no GitHub</Externo></p>
  </section>
</div>
