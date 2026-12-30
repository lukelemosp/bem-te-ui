// Conteúdo da base de conhecimento. Nome, peso e origem de cada regra vêm do catálogo do motor.
import conceitos from "../../../api/internal/catalogo/conceitos.yaml";
import criterios from "../../../api/internal/catalogo/criterios.yaml";
import referencias from "../../../api/internal/catalogo/referencias.yaml";
import regras from "../../../api/internal/catalogo/regras.yaml";

/** @param {string} id */
export function fonte(id) {
  if (!referencias[id]?.url) throw new Error(`Referência fora do catálogo: ${id}`);
  return referencias[id].url;
}

const BASES = { norma: "Norma", estudo: "Estudo", projeto: "Projeto" };
const PESOS = { 1: "1, detalhe", 2: "2, vale ajustar", 3: "3, importante", 4: "4, impede o uso" };
const NOTA = "100 × peso do que passou ÷ peso do que foi verificado. Sem verificação, não há nota.";

const PEDIDOS = {
  "ERG-01": "Pelo menos 44 × 44 px no celular",
  "ERG-02": "Até 80 caracteres por linha",
  "ERG-03": "Pelo menos 12 px",
  "ERG-04": "1,5 em parágrafos com três linhas ou mais",
  "ERG-05": "Sem texto justificado",
  "ERG-06": "Só em textos de até 25 letras",
  "ERG-07": "Mais de 15 opções pedem ordem ou grupos",
  "ERG-08": "Até três famílias de fonte",
  "ERG-09": "Rótulo mais perto do seu campo do que de outro",
  "ERG-10": "Sem textos como “clique aqui”",
  "ERG-11": "Parágrafos de até quatro linhas",
  "ERG-12": "Só em links, botões e abreviações",
  "HEU-01": "O menu mostra a página atual",
  "HEU-02": "Sem textos técnicos ou provisórios à vista",
  "HEU-03": "Toda janela aberta tem um botão de fechar",
  "HEU-04": "Até dois tamanhos em cada nível de título",
  "HEU-05": "Links de mesmo nome levam ao mesmo lugar",
  "HEU-06": "Campos com o tipo certo, como e-mail e telefone",
  "HEU-07": "O rótulo continua visível ao digitar",
  "HEU-08": "Há um caminho para ajuda ou contato",
  "HEU-09": "O formulário diz o que precisa ser preenchido",
};

const CRITERIOS = {
  "1.1.1": "Se imagens com significado têm texto no código",
  "1.2.2": "Se há vídeos sem faixa de legendas",
  "1.3.1": "Se listas e tabelas também existem no código",
  "1.3.5": "Se os campos informam um dado válido",
  "1.4.1": "Se links no texto têm outro sinal além da cor",
  "1.4.2": "Se algo toca sozinho, sem controle",
  "1.4.3": "A cor do texto contra a cor do fundo",
  "1.4.4": "Se a página bloqueia o zoom",
  "1.4.10": "Se surge rolagem horizontal com 320 px",
  "1.4.12": "Se algo impede ajustar o espaço do texto",
  "2.1.1": "Se tudo o que é clicável recebe foco",
  "2.2.1": "Se a página recarrega ou muda sozinha",
  "2.2.2": "Se há elementos que piscam ou correm",
  "2.4.1": "Se dá para ir direto ao conteúdo",
  "2.4.2": "Se a aba diz de que página se trata",
  "2.4.4": "Se cada link tem um nome",
  "2.4.7": "Se o foco aparece ao navegar com Tab",
  "2.5.3": "Se o texto do botão e o do código combinam",
  "2.5.8": "Tamanho dos alvos e distância entre eles",
  "3.1.1": "Se o código informa um idioma válido",
  "3.1.2": "Se os idiomas informados são válidos",
  "3.3.2": "Se algum campo tem mais de um rótulo",
  "4.1.2": "Se botões e campos têm nome e função",
};

/** Junta as regras do motor ao texto do site. Falha se um lado tiver algo que o outro não tem. */
function linhas(categoria, montar) {
  const doMotor = regras.filter((r) => r.categoria === categoria);
  const daqui = Object.keys(PEDIDOS).filter((id) => id.startsWith(doMotor[0].id.slice(0, 4)));
  const falta = [...doMotor.map((r) => r.id).filter((id) => !PEDIDOS[id]), ...daqui.filter((id) => !doMotor.some((r) => r.id === id))];
  if (falta.length) throw new Error(`Base de conhecimento e motor não batem: ${falta.join(", ")}`);
  return doMotor.map((r) => [conceitos[r.id].conceito, PEDIDOS[r.id], ...montar(r)]);
}

function acessibilidade() {
  const itens = new Map(Object.entries(criterios).map(([n, c]) => [n, { nome: c.conceito, nivel: c.limite.match(/nível (A+)/)[1] }]));
  for (const r of regras.filter((r) => r.categoria === "acessibilidade")) {
    for (const n of r.cobre) if (!itens.has(n)) itens.set(n, { nome: conceitos[r.id].conceito, nivel: r.criterio.match(/nível (A+)/)[1] });
  }
  const falta = [...itens.keys()].filter((n) => !CRITERIOS[n]).concat(Object.keys(CRITERIOS).filter((n) => !itens.has(n)));
  if (falta.length) throw new Error(`Base de conhecimento e critérios não batem: ${falta.join(", ")}`);
  return Object.keys(CRITERIOS).map((n) => [itens.get(n).nome, CRITERIOS[n], itens.get(n).nivel, n]);
}

const wcag = acessibilidade();
const ergonomia = linhas("ergonomia", (r) => [BASES[conceitos[r.id].base], PESOS[r.severidade]]);
const heuristicas = linhas("heuristicas", (r) => [r.cobre[0], PESOS[r.severidade]]);

/**
 * @typedef {object} Tema
 * @property {string} id
 * @property {string} nome
 * @property {string} resumo
 * @property {string} chamada
 * @property {string} [duracao] Só quando há vídeo publicado.
 * @property {string} [aviso]
 * @property {[string, string, string, string]} emResumo O que avalia, em que se baseia, como sai a nota, o que fica com as pessoas.
 * @property {[string, string][]} passos
 * @property {{titulo: string, colunas: string[], prefixos: string[], linhas: string[][]}} tabela
 * @property {string[]} pessoas
 * @property {[string, string][]} [fontes]
 * @property {string} [origem]
 * @property {string} [antiga]
 */

/** @type {Tema[]} */
export const temas = [
  {
    id: "acessibilidade", nome: "Acessibilidade", duracao: "1:59",
    resumo: "Se pessoas diferentes conseguem usar a interface.",
    chamada: `${wcag.length} critérios verificados · com nota`,
    emResumo: ["Se pessoas diferentes conseguem usar a interface.", "WCAG 2.2, do W3C, nos níveis A e AA.", NOTA, "O que só gente percebe vai para o plano de testes."],
    passos: [
      ["Procuramos barreiras", "Abrimos a página no computador, no celular e no tema escuro. Conferimos o código, as cores e o uso pelo teclado."],
      ["Comparamos com a WCAG", "Cada critério vem de uma norma internacional. O nível A é o básico, e o AA pede um pouco mais."],
      ["Mostramos a cobertura", "A WCAG tem 55 critérios nesses níveis. Os que precisam de uma pessoa vão para o plano de testes."],
    ],
    tabela: { titulo: `Os ${wcag.length} critérios com verificação automática`, colunas: ["Critério", "O que verificamos", "Nível", "Na WCAG 2.2"], prefixos: ["Nível", "WCAG"], linhas: wcag },
    pessoas: [
      "O código pode estar correto e, ainda assim, soar confuso. Ouça a página com um leitor de tela e percorra tudo só com o teclado.",
      "Um texto alternativo pode existir e não descrever a imagem. Só uma pessoa percebe.",
    ],
    fontes: [["W3C, WCAG 2.2 (2024)", "wcag22"]],
  },
  {
    id: "ergonomia", nome: "Ergonomia", duracao: "2:00",
    resumo: "O que o corpo e a atenção pedem de uma tela.",
    chamada: `${ergonomia.length} regras · com nota`,
    emResumo: ["Se a tela poupa os olhos, a mão e a atenção.", "Estudos de ergonomia, a WCAG e escolhas nossas.", NOTA, "Observar o uso e confirmar o que ficou em dúvida."],
    passos: [
      ["Medimos na tela", "Abrimos a página em tamanho de computador e de celular e medimos alvos, textos, espaços e listas como eles aparecem."],
      ["Comparamos com o limite", "Cada regra tem um limite. Ele vem de uma norma, de um estudo ou, quando falta um número, de uma escolha nossa."],
      ["Dizemos o que ficou de fora", "Uma regra só conta quando há o que medir. Sem listas longas, por exemplo, a regra de opções não entra na nota."],
    ],
    tabela: { titulo: `As ${ergonomia.length} regras`, colunas: ["Regra", "O que pedimos", "De onde vem o limite", "Peso"], prefixos: ["", "Peso"], linhas: ergonomia },
    pessoas: [
      "As medidas mostram barreiras prováveis, não a experiência de quem usa. Para isso, observe pessoas concluindo tarefas reais.",
      "A ordem das opções também precisa de um olhar humano: uma lista do mais usado ao menos usado faz sentido, mas a ferramenta pode não reconhecer.",
    ],
    fontes: [["Bastien e Scapin (1993)", "bastien1993"], ["HHS (2006)", "hhs2006"], ["Fitts (1954)", "fitts1954"], ["Hick (1952)", "hick1952"], ["W3C, WCAG 2.2 (2024)", "wcag22"]],
    antiga: "Tem coisa de 1952 aqui, e continua valendo.",
  },
  {
    id: "heuristicas", nome: "Heurísticas", duracao: "1:59",
    resumo: "Dez princípios de uso e os indícios que dá para medir.",
    chamada: `${heuristicas.length} indícios · com nota`,
    emResumo: ["Indícios de que a interface segue dez princípios de uso.", "Nielsen e Molich (1990) e Nielsen (1994).", NOTA, "A avaliação completa, feita por especialistas."],
    passos: [
      ["Partimos de dez princípios", "São as heurísticas de Nielsen, como mostrar o que está acontecendo, evitar erros e oferecer ajuda."],
      ["Procuramos indícios", "Um indício é um sinal que dá para medir na tela. Ele aponta um problema provável, não o princípio inteiro."],
      ["Dizemos o que ficou de fora", "Três princípios não têm indício medido: atalhos para quem tem prática, visual sem excesso e recuperação de erros."],
    ],
    tabela: { titulo: `Os ${heuristicas.length} indícios`, colunas: ["Indício", "O que pedimos", "Heurística", "Peso"], prefixos: ["Heurística", "Peso"], linhas: heuristicas },
    pessoas: [
      "Peça a mais de uma pessoa especialista que avalie a interface em separado. Depois, juntem o que cada uma encontrou.",
      "Frases confusas, excesso de informação e mensagens de erro ruins só uma pessoa percebe.",
    ],
    fontes: [["Nielsen e Molich (1990)", "nielsen1990"], ["Nielsen (1994)", "nielsen1994"], ["HHS (2006)", "hhs2006"]],
    antiga: "Tem coisa de 1990 aqui, e continua valendo.",
  },
  {
    id: "identidade", nome: "Identidade",
    resumo: "Se a interface segue a identidade da sua marca.",
    chamada: "As regras da sua marca · em construção",
    aviso: "Esta análise ainda está em construção. Aqui está como ela vai funcionar. O vídeo chega junto com ela.",
    emResumo: ["Se a interface segue a identidade da marca.", "O material da própria marca, com regras confirmadas.", NOTA, "Confirmar as regras e decidir os conflitos."],
    passos: [
      ["Lemos o seu documento", "Você envia o brandbook, o guideline ou o design system. Encontramos as regras e mostramos a página de cada uma."],
      ["Você confirma", "Só entram na avaliação as regras que você confirmar. O que ficou ambíguo aparece como “Revisar”."],
      ["Comparamos com a tela", "Medimos o que a interface usa e mostramos a diferença para o que a marca pede."],
    ],
    tabela: {
      titulo: "O que comparamos", colunas: ["Tipo de regra", "O que comparamos", "De onde vem", "Exemplo"], prefixos: ["", "Exemplo:"],
      linhas: [
        ["Cores", "A cor usada na tela e a cor da marca", "Sua marca", "#0B5FFF"],
        ["Tipografia", "Família, peso e tamanho dos títulos e textos", "Sua marca", "Poppins 700, 24 px"],
        ["Ícones", "Tamanho e espessura do traço", "Sua marca", "24 px, traço de 2 px"],
        ["Espaçamento", "Se os espaços seguem a medida de base", "Sua marca", "Múltiplos de 8 px"],
      ],
    },
    pessoas: [
      "Às vezes a marca e a acessibilidade pedem coisas diferentes, como uma cor clara demais para textos. Mostramos o conflito, e a sua equipe decide.",
      "Tom de voz, fotos e ilustrações também fazem parte da marca, mas ficam para uma pessoa avaliar.",
    ],
    origem: "Do documento da sua marca, e não da literatura. Por isso, cada regra mostra a página de onde saiu.",
  },
  {
    id: "semiotica", nome: "Semiótica", duracao: "1:58",
    resumo: "O que a interface diz a quem usa.",
    chamada: "5 passos · sem nota",
    emResumo: ["O que a interface diz e se os recados combinam.", "Engenharia semiótica, segundo de Souza (2005).", "Não há nota: é interpretação, não medição.", "A avaliação de comunicabilidade, com uso real."],
    passos: [
      ["A tela é uma conversa", "Textos, ícones e respostas são recados de quem projetou para quem usa. A inspeção pergunta se eles fazem sentido."],
      ["Uma pessoa interpreta", "O plano de testes traz um roteiro com os passos. Quem segue precisa conhecer o público e o objetivo da interface."],
      ["Fica separado das notas", "O resultado é uma interpretação. Por isso, não muda a nota de nenhuma categoria."],
    ],
    tabela: {
      titulo: "Os 5 passos", colunas: ["Passo", "O que se faz", "Ordem", "O que sai daqui"], prefixos: ["", ""],
      linhas: [
        ["Ler o que explica", "Ler ajudas, avisos e mensagens de erro", "1º", "O recado das explicações"],
        ["Olhar a tela parada", "Repetir com textos, ícones e disposição", "2º", "O recado da tela parada"],
        ["Interagir", "Repetir com respostas, mudanças e transições", "3º", "O recado do uso"],
        ["Comparar", "Pôr os três recados lado a lado", "4º", "Contradições e lacunas"],
        ["Concluir", "Julgar se a interface comunica bem e a quem", "5º", "Uma conclusão justificada"],
      ],
    },
    pessoas: [
      "A inspeção mostra o que a interface diz. Para saber o que as pessoas entendem, é preciso observar o uso e anotar momentos como “Cadê?” e “E agora?”.",
      "Isso é a avaliação de comunicabilidade. Ela nunca é simulada aqui.",
    ],
    fontes: [["de Souza (2005)", "desouza2005"], ["de Souza et al. (2006)", "desouza2006"], ["de Souza e Leitão (2009)", "desouza2009"], ["Prates, de Souza e Barbosa (2000)", "prates2000"]],
  },
  {
    id: "percurso", nome: "Percurso", duracao: "1:59",
    resumo: "O caminho de quem chega pela primeira vez.",
    chamada: "4 perguntas · sem nota",
    emResumo: ["Se quem chega pela primeira vez descobre o caminho.", "Wharton et al. (1994) e Polson et al. (1992).", "Não há nota: as respostas mostram o que melhorar.", "Responder às perguntas e observar quem usa."],
    passos: [
      ["Escolha uma tarefa", "Pense em algo real, como criar uma conta, e em quem vai fazer isso pela primeira vez."],
      ["Liste as ações", "Escreva cada passo até concluir a tarefa: abrir o menu, tocar no botão, preencher o campo."],
      ["Faça quatro perguntas", "Em cada ação, responda às quatro perguntas e justifique com o que aparece na tela."],
    ],
    tabela: {
      titulo: "As 4 perguntas", colunas: ["Pergunta", "Em outras palavras", "Sobre", "Se a resposta for não"], prefixos: ["", ""],
      linhas: [
        ["Vai tentar?", "A pessoa vai querer chegar a esse resultado agora?", "Objetivo", "A etapa não faz sentido"],
        ["Vai notar?", "A ação certa está à vista?", "Visibilidade", "A ação passa despercebida"],
        ["Vai associar?", "O nome da ação combina com o que ela quer?", "Nome", "O texto não diz o que faz"],
        ["Vai perceber que avançou?", "Depois de agir, ela vê que deu certo?", "Resposta", "Falta uma confirmação"],
      ],
    },
    pessoas: [
      "Onde não houver justificativa para um “sim”, há um problema para corrigir.",
      "Quem responde precisa conhecer a tarefa e o público. Depois, observe pessoas reais fazendo o mesmo caminho.",
    ],
    fontes: [["Wharton et al. (1994)", "wharton1994"], ["Polson et al. (1992)", "polson1992"]],
    antiga: "Tem coisa de 1992 aqui, e continua valendo.",
  },
];
