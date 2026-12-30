<script>
  import Externo from "../Externo.svelte";
  import Icone from "../Icone.svelte";
  import { fonte, temas } from "../conhecimento/temas.js";

  const leitura = /** @type {const} */ ([
    ["regua", "Nota", "De 0 a 100 em cada categoria, só com o que foi verificado. O que pesa mais no uso vale mais. Não há nota geral."],
    ["olho", "Cobertura", "Mostra quanto a nota conseguiu ver. Nota 100 com pouca cobertura ainda deixa muito por conferir."],
    ["lista", "Severidade", "Vai de detalhe a impede o uso. É por ela que a lista do que pode melhorar é ordenada."],
  ]);
  const bases = [
    ["Norma", "O limite está em uma norma, como a WCAG. Exemplo: até 80 caracteres por linha."],
    ["Estudo", "O limite se apoia em pesquisa publicada. Exemplo: não usar sublinhado fora de links."],
    ["Projeto", "As fontes não dão um número, e nós escolhemos um. Exemplo: até quatro linhas centralizadas."],
  ];
  const divergencias = [
    ["Comprimento da linha", "Os valores vão de 50 a 100 caracteres", "80, o teto da WCAG"],
    ["Texto em maiúsculas", "A maioria desaconselha; um estudo vê vantagem em letras pequenas", "Apontamos só em frases, como detalhe"],
    ["Campos do formulário", "Marcar os obrigatórios, os opcionais ou os dois", "Aceitamos qualquer uma das formas"],
    ["Quantas pessoas testar", "Cinco bastam para problemas comuns, não para os raros", "Cinco por rodada, com novas rodadas"],
  ];
  const motivos = [
    ["A mão é a mesma", "Fitts mediu quanto tempo a mão leva para acertar um alvo. Pesquisas de 1992 e 2006 levaram a ideia ao computador e ao polegar no celular."],
    ["O princípio não depende da tela", "Mostrar o que está acontecendo e evitar erros são ideias dos anos 1990. Servem para um site, um aplicativo ou um caixa eletrônico."],
    ["O que envelhece, a gente confere", "Quando a WCAG 2.2, de 2024, traz um número para a tela, usamos o dela. Quando as fontes divergem, contamos o que adotamos."],
  ];
</script>

<div class="titulo">
  <h1>Base de conhecimento</h1>
  <p>O que cada categoria avalia, em que se baseia e como sai o resultado. Em vídeo e em texto.</p>
</div>

<ul class="temas">
  {#each temas as { id, nome, resumo, chamada, duracao }}
    <li>
      <a class="tema" href="/conhecimento/{id}/">
        <span class="capa">
          <img src="/videos/{id}.webp" alt="" width="1280" height="720" />
          {#if duracao}<span class="duracao"><Icone nome="tocar" tamanho={16} /><span class="so-leitor">Vídeo de </span>{duracao}</span>{/if}
        </span>
        <span class="tema-texto"><strong>{nome}</strong><span>{resumo}</span><span class="apoio">{chamada}</span></span>
      </a>
    </li>
  {/each}
</ul>

<section aria-labelledby="leitura">
  <h2 id="leitura">Para ler o relatório</h2>
  <ul class="bases">
    {#each leitura as [icone, nome, texto]}<li class="painel"><Icone nome={icone} tamanho={22} /><strong>{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<section aria-labelledby="bases">
  <h2 id="bases">De onde vem cada limite</h2>
  <ul class="bases">
    {#each bases as [nome, texto]}<li class="painel"><strong class="etiqueta">{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<section aria-labelledby="divergencias">
  <h2 id="divergencias">Onde as fontes divergem</h2>
  <!-- Os papéis mantêm a tabela para leitores de tela quando o CSS a empilha no celular. -->
  <table class="tabela divergencias" role="table" aria-labelledby="divergencias">
    <thead role="rowgroup"><tr role="row"><th role="columnheader">Tema</th><th role="columnheader">O que dizem</th><th role="columnheader">O que adotamos</th></tr></thead>
    <tbody role="rowgroup">
      {#each divergencias as [tema, dizem, adotamos]}
        <tr role="row"><th role="rowheader" scope="row">{tema}</th><td role="cell">{dizem}</td><td role="cell"><span class="so-estreito">Aqui:{" "}</span>{adotamos}</td></tr>
      {/each}
    </tbody>
  </table>
</section>

<section class="painel velhinho" id="velhinhas" aria-labelledby="titulo-velhinhas">
  <div class="fala">
    <img src="/velhinho.svg" alt="Bem-te-vi velhinho, de óculos, cachecol e bengala" width="148" height="148" />
    <div>
      <h2 id="titulo-velhinhas">Essas referências não estão velhinhas?</h2>
      <blockquote>
        <p>“Estão, e eu também. Quando Hick e Fitts publicaram, em 1952 e 1954, nem existia site. Só que ninguém ali mediu site: mediram gente. E gente muda bem mais devagar do que tela.”</p>
        <footer class="apoio">Bem-te-vi velhinho, que ainda acha o botão de primeira</footer>
      </blockquote>
    </div>
  </div>
  <ul class="motivos">
    {#each motivos as [nome, texto]}<li><strong>{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<div class="dupla">
  <section class="painel" aria-labelledby="limites">
    <h2 id="limites">O que a ferramenta não conclui</h2>
    <p>Regras automáticas encontram só parte dos problemas. A avaliação não simula usuários nem substitui especialistas. O que falta vai para o plano de testes.</p>
  </section>
  <section class="painel" aria-labelledby="pessoas">
    <h2 id="pessoas">O que só existe com pessoas</h2>
    <p>Teste de usabilidade, questionários e a avaliação de comunicabilidade (<Externo href={fonte("prates2000")}>Prates, de Souza e Barbosa, 2000</Externo>) dependem de gente usando a interface. Nunca são simulados.</p>
  </section>
</div>
