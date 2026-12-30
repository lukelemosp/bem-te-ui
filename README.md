# Bem-te-UI

Avaliador de interface humano-computador: ferramenta open source e gratuita para avaliar interfaces de software com base em Interação Humano-Computador (IHC). Você informa um link ou envia arquivos e recebe um relatório em Markdown e PDF, pronto para ser lido por pessoas e por agentes que farão as correções.

> **Em desenvolvimento.** Ainda não há versão utilizável. O que segue descreve o que está sendo construído.

## Princípios

- **Sem armazenamento:** o conteúdo avaliado é descartado ao final do processamento.
- **Gratuito:** as regras automáticas não dependem de IA. A análise por IA é opcional e independe de provedor.
- **Transparente:** cada achado informa o critério, a referência e como foi obtido (medido, inferido por IA ou pendente de verificação humana).
- **Honesto sobre limites:** a ferramenta não simula usuários nem substitui avaliadores humanos.

## O que está previsto

- **Entradas:** link de site, ZIP de site estático, repositório público do GitHub, capturas de tela e arquivos do Figma. Plataformas com login podem ser avaliadas com um usuário de teste só de leitura.
- **Relatório:** cada problema com local, valor medido, valor esperado e correção, em Markdown e PDF.
- **Pontuação por categoria:** calculada só sobre o que foi verificado e sempre acompanhada da cobertura.
- **Identidade da marca (opcional):** desvios em relação a um brandbook, guideline ou design system.
- **Plano de testes:** o que a ferramenta não consegue avaliar, em Markdown e em arquivo para Playwright.
- **IA (opcional):** use o modelo ou agente que preferir, com uma instruction sugerida.

## Referências

Avaliação heurística, engenharia semiótica, percurso cognitivo, ergonomia e WCAG. Entre as leituras de apoio estão as [notas de aula de IHC](https://github.com/lesandrop/site/tree/master/teaching/IHC) de Lesandro Ponciano.

## Stack

Svelte 5 no front-end e Go no motor de avaliação.

## Licença

[MIT](LICENSE). Os materiais citados pertencem aos seus autores.
