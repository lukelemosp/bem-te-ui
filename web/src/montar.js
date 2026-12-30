import { render } from "svelte/server";
import Pagina from "./Pagina.svelte";
import EmObras from "./paginas/EmObras.svelte";
import Inicio from "./paginas/Inicio.svelte";
import Sobre from "./paginas/Sobre.svelte";

/** @type {Record<string, {titulo: string, descricao: string, conteudo: import("svelte").Component, dados?: object, interativa?: boolean}>} */
export const rotas = {
  "/": {
    titulo: "Bem-te-UI: avalie sua interface de graça",
    descricao: "Informe o endereço da sua interface e veja o que pode melhorar: o local exato, o valor medido e o valor esperado. Gratuito e sem guardar seus dados.",
    conteudo: Inicio,
    interativa: true,
  },
  "/sobre/": {
    titulo: "Sobre · Bem-te-UI",
    descricao: "Como o Bem-te-UI avalia, em que literatura se baseia, onde as fontes divergem e o que ele não consegue concluir.",
    conteudo: Sobre,
  },
  "/relatorio/": emObras("Relatório", "Aqui vai ficar o resultado da avaliação, com o que pode melhorar e como ajustar."),
  "/marca/": emObras("Marca", "Aqui você vai poder comparar a interface com a identidade da sua marca."),
  "/ia/": emObras("Análise por IA", "Aqui você vai poder complementar a avaliação com o modelo ou agente que preferir."),
  "/privacidade/": emObras("Privacidade", "Aqui vamos explicar, em detalhe, o que acontece com o que você envia. O princípio já está definido: nada é armazenado."),
};

function emObras(nome, texto) {
  return { titulo: `${nome} · Bem-te-UI`, descricao: texto, conteudo: EmObras, dados: { nome, texto } };
}

/**
 * Monta o HTML completo de uma página.
 * @param {string} caminho
 * @param {{js: string, css: string}} arquivos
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
${rota.interativa ? `<script type="module" src="${arquivos.js}"></script>\n` : ""}</head>
<body>
${body}
</body>
</html>
`;
}
