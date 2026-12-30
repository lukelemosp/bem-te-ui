# Avaliador de interface humano-computador

Ferramenta open source e gratuita para avaliar interfaces de software com base em Interação Humano-Computador (IHC). Você informa um link ou envia arquivos e recebe um relatório em Markdown e PDF, pronto para ser lido por pessoas e por agentes que farão as correções.

> **Em desenvolvimento.** Ainda não há versão utilizável. O que segue descreve o que está sendo construído.

## Princípios

- **Sem armazenamento:** o conteúdo avaliado é descartado ao final do processamento.
- **Gratuito:** as regras automáticas não dependem de IA. A análise por IA é opcional e usa a chave da própria pessoa.
- **Transparente:** cada achado informa o critério, a referência e como foi obtido (medido, inferido por IA ou pendente de verificação humana).
- **Honesto sobre limites:** a ferramenta não simula usuários nem substitui avaliadores humanos.

## Entradas previstas

Link de site, ZIP de site estático, repositório público do GitHub, capturas de tela e arquivos do Figma.

## Aderência à marca (opcional)

Também está previsto o envio de um brandbook, guideline ou design system, para verificar se a interface segue as cores, a tipografia, os tamanhos de ícone e os espaçamentos da marca.

## Base científica

O ponto de partida são as [notas de aula de IHC](https://lesandrop.github.io/site/teaching/IHC/index.html) do Prof. Lesandro Ponciano, confrontadas com a literatura da área: avaliação heurística, engenharia semiótica, percurso cognitivo, ergonomia e WCAG.

## Stack

Svelte 5 no front-end e Go no motor de avaliação.

## Licença

[MIT](LICENSE). Os materiais citados pertencem aos seus autores.
