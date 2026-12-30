<script>
  import referencias from "../../../api/internal/catalogo/referencias.yaml";
  import Icone from "../Icone.svelte";
  import { REPOSITORIO } from "../enderecos.js";

  const metodos = [
    ["Avaliação heurística", [["Nielsen e Molich (1990)", "nielsen1990"], ["Nielsen (1994)", "nielsen1994"]], "Indícios medidos, IA ou checklist"],
    ["Inspeção semiótica", [["de Souza (2005)", "desouza2005"], ["de Souza e Leitão (2009)", "desouza2009"]], "Cinco passos, por IA ou checklist guiado"],
    ["Percurso cognitivo", [["Wharton et al. (1994)", "wharton1994"], ["Polson et al. (1992)", "polson1992"]], "Quatro perguntas em cada ação da tarefa"],
    ["Acessibilidade", [["W3C, WCAG 2.2 (2024)", "wcag22"]], "Verificação automática e plano de testes"],
    ["Ergonomia", [["Bastien e Scapin (1993)", "bastien1993"], ["HHS (2006)", "hhs2006"], ["Fitts (1954)", "fitts1954"], ["Hick (1952)", "hick1952"]], "Medições de alvos, texto, layout e opções"],
    ["Comunicabilidade", [["Prates, de Souza e Barbosa (2000)", "prates2000"]], "Só com pessoas, no plano de testes"],
  ];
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

  /** @param {string} id */
  function fonte(id) {
    if (!referencias[id]?.url) throw new Error(`Referência fora do catálogo: ${id}`);
    return referencias[id].url;
  }
</script>

<div class="titulo">
  <h1>Sobre</h1>
  <p>Como a ferramenta avalia, em que se baseia e o que ela não consegue concluir.</p>
</div>

<section aria-labelledby="metodos">
  <h2 id="metodos">Métodos e referências</h2>
  <!-- Os papéis mantêm a tabela para leitores de tela quando o CSS a empilha no celular. -->
  <table class="tabela" role="table" aria-labelledby="metodos">
    <thead role="rowgroup"><tr role="row"><th role="columnheader">Método</th><th role="columnheader">Referência</th><th role="columnheader">Como é aplicado</th></tr></thead>
    <tbody role="rowgroup">
      {#each metodos as [nome, fontes, uso]}
        <tr role="row">
          <th role="rowheader" scope="row">{nome}</th>
          <td role="cell"><ul class="fontes">{#each fontes as [texto, id]}<li><a href={fonte(id)}>{texto}</a></li>{/each}</ul></td>
          <td role="cell">{uso}</td>
        </tr>
      {/each}
    </tbody>
  </table>
</section>

<section aria-labelledby="bases">
  <h2 id="bases">De onde vem cada limite</h2>
  <ul class="bases">
    {#each bases as [nome, texto]}<li class="painel"><strong class="etiqueta">{nome}</strong><p>{texto}</p></li>{/each}
  </ul>
</section>

<section aria-labelledby="divergencias">
  <h2 id="divergencias">Onde as fontes divergem</h2>
  <table class="tabela divergencias" role="table" aria-labelledby="divergencias">
    <thead role="rowgroup"><tr role="row"><th role="columnheader">Tema</th><th role="columnheader">O que dizem</th><th role="columnheader">O que adotamos</th></tr></thead>
    <tbody role="rowgroup">
      {#each divergencias as [tema, dizem, adotamos]}
        <tr role="row"><th role="rowheader" scope="row">{tema}</th><td role="cell">{dizem}</td><td role="cell"><span class="so-estreito">Aqui:{" "}</span>{adotamos}</td></tr>
      {/each}
    </tbody>
  </table>
</section>

<div class="dupla">
  <section class="painel" aria-labelledby="pontuacao">
    <h2 id="pontuacao">Como a pontuação é calculada</h2>
    <p class="formula">nota = 100 × peso das verificações aprovadas ÷ peso das verificações executadas</p>
    <p>O peso vai de 1 (detalhe) a 4 (impede o uso), da escala de severidade usada em avaliação heurística. Os pesos são uma escolha deste projeto. Sem verificação, não há nota.</p>
  </section>
  <section class="painel" aria-labelledby="limites">
    <h2 id="limites">Limites</h2>
    <p>Ferramentas automáticas encontram só parte dos problemas. A avaliação não simula usuários nem substitui especialistas. O que falta vai para o plano de testes.</p>
  </section>
</div>

<section class="painel" aria-labelledby="leituras">
  <h2 id="leituras">Leituras e código</h2>
  <ul class="botoes">
    <li><a class="botao secundario" href={REPOSITORIO}><Icone nome="github" tamanho={18} />Código deste projeto</a></li>
    <li><a class="botao secundario" href="{REPOSITORIO}/blob/main/api/internal/catalogo/referencias.yaml"><Icone nome="externo" tamanho={18} />Todas as referências</a></li>
    <li><a class="botao secundario" href={fonte("wcag22")}><Icone nome="externo" tamanho={18} />WCAG 2.2</a></li>
  </ul>
  <p class="atribuicao">Este pássaro aprendeu a olhar com os livros. O gosto por olhar veio antes, nas aulas do Prof. Dr. <a href="https://lesandrop.github.io/site/">Lesandro Ponciano</a>, no curso de Sistemas de Informação da PUC Minas.</p>
</section>
