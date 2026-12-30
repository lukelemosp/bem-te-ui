import { render } from "svelte/server";
import Pagina from "./Pagina.svelte";
import exemplo from "../exemplo/exemplo.json";
import { pontuar } from "./relatorio/calculos.js";
import { temas } from "./conhecimento/temas.js";
import Conhecimento from "./paginas/Conhecimento.svelte";
import EmObras from "./paginas/EmObras.svelte";
import Inicio from "./paginas/Inicio.svelte";
import Privacidade from "./paginas/Privacidade.svelte";
import Relatorio from "./paginas/Relatorio.svelte";
import Sobre from "./paginas/Sobre.svelte";
import Tema from "./paginas/Tema.svelte";

const { relatorio } = exemplo;
// O motor é a fonte das notas. O site só refaz a conta para simular correções.
for (const c of relatorio.categorias) {
  if (pontuar(relatorio.verificacoes, c.id) !== c.nota) throw new Error(`A nota de ${c.nome} no site difere da do motor.`);
}
/** Arquivos para baixar, pelo endereço em que ficam. */
export const arquivos = Object.fromEntries(Object.entries(exemplo.arquivos).map(([tipo, texto]) => [`/exemplo/${relatorio.arquivo}.${tipo}`, texto]));
const enderecos = Object.fromEntries([...Object.keys(exemplo.arquivos), "pdf"].map((tipo) => [tipo, `/exemplo/${relatorio.arquivo}.${tipo}`]));

/** @type {Record<string, {titulo: string, descricao: string, conteudo: import("svelte").Component, dados?: object, script?: "cliente" | "video" | "relatorio"}>} */
export const rotas = {
  "/": {
    titulo: "Bem-te-UI: avalie sua interface de graça",
    descricao: "Informe o endereço da sua interface e veja o que pode melhorar: o local exato, o valor medido e o valor esperado. Gratuito e sem guardar seus dados.",
    conteudo: Inicio,
    script: "cliente",
  },
  "/sobre/": {
    titulo: "Sobre · Bem-te-UI",
    descricao: "O que é o Bem-te-UI, de onde ele veio e onde encontrar o código, as referências e a base de conhecimento.",
    conteudo: Sobre,
  },
  "/relatorio/": {
    titulo: "Relatório de exemplo · Bem-te-UI",
    descricao: "Um relatório de exemplo do Bem-te-UI: notas por categoria, o que pode melhorar, como corrigir e o plano de testes.",
    conteudo: Relatorio,
    dados: { dados: { relatorio, arquivos: enderecos, exemplo: true } },
    script: "relatorio",
  },
  "/marca/": emObras("Marca", "Aqui você vai poder comparar a interface com a identidade da sua marca."),
  "/ia/": emObras("Análise por IA", "Aqui você vai poder complementar a avaliação com o modelo ou agente que preferir."),
  "/privacidade/": {
    titulo: "Privacidade · Bem-te-UI",
    descricao: "O que acontece com o que você envia ao Bem-te-UI, hoje e quando a avaliação pelo site estiver no ar.",
    conteudo: Privacidade,
  },
  "/conhecimento/": {
    titulo: "Base de conhecimento · Bem-te-UI",
    descricao: "O que cada categoria do relatório avalia, em que se baseia e como sai o resultado, em vídeo e em texto.",
    conteudo: Conhecimento,
  },
  ...Object.fromEntries(temas.map((tema) => [`/conhecimento/${tema.id}/`, {
    titulo: `${tema.nome} · Base de conhecimento · Bem-te-UI`,
    descricao: `${tema.resumo} Veja como funciona, o que é verificado e em que a avaliação se baseia.`,
    conteudo: Tema,
    dados: { tema },
    script: tema.duracao ? "video" : undefined,
  }])),
};

function emObras(nome, texto) {
  return { titulo: `${nome} · Bem-te-UI`, descricao: texto, conteudo: EmObras, dados: { nome, texto } };
}

/**
 * Monta o HTML completo de uma página.
 * @param {string} caminho
 * @param {{cliente: string, video: string, relatorio: string, css: string}} arquivos
 */
export function montar(caminho, arquivos) {
  const rota = rotas[caminho];
  if (!rota) return null;
  const { body } = render(Pagina, { props: { caminho, conteudo: rota.conteudo, dados: rota.dados } });
  return `<!doctype html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${rota.titulo}</title>
<meta name="description" content="${rota.descricao}">
<meta name="theme-color" content="#FFFDF9" media="(prefers-color-scheme: light)">
<meta name="theme-color" content="#28231F" media="(prefers-color-scheme: dark)">
<link rel="icon" href="/icone.svg" type="image/svg+xml">
<link rel="preload" href="/nunito.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="${arquivos.css}">
${rota.script ? `<script type="module" src="${arquivos[rota.script]}"></script>\n` : ""}</head>
<body>
${body}
</body>
</html>
`;
}
