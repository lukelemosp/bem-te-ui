# Bem-te-UI

Avaliador de interface humano-computador: ferramenta open source e gratuita para avaliar interfaces de software com base em Interação Humano-Computador (IHC). Você informa um link ou envia arquivos e recebe um relatório em Markdown e PDF, pronto para ser lido por pessoas e por agentes que farão as correções.

> **Em desenvolvimento.** O site está em construção: a base de conhecimento e um relatório de exemplo já existem, mas o formulário ainda não faz a avaliação. A linha de comando já avalia páginas por endereço.

## Princípios

- **Sem armazenamento:** o conteúdo avaliado é descartado ao final do processamento.
- **Gratuito:** as regras automáticas não dependem de IA. A análise por IA é opcional e independe de provedor.
- **Transparente:** cada achado informa o critério, a referência e como foi obtido (medido, inferido por IA ou pendente de verificação humana).
- **Honesto sobre limites:** a ferramenta não simula usuários nem substitui avaliadores humanos.

## Como usar

É preciso ter o [Go](https://go.dev/dl/) e o Chrome, o Edge ou o Chromium instalados.

```sh
cd api
go run ./cmd/bemteui -saida relatorios https://exemplo.com
```

Opções:

- `-formatos md,pdf,json,testes`: escolhe os arquivos gerados. O padrão é `md,pdf`; `testes` gera um arquivo para Playwright.
- `-anterior relatorio.md`: compara com uma avaliação que você já baixou, em `.md`, `.pdf` ou `.json`. Repita a opção para incluir várias. Para isso, os relatórios levam um identificador com nome do arquivo, data, endereço e resultado de cada verificação: no fim do `.md`, à vista, e dentro do PDF, sem aparecer na leitura. Se você enviar o `.md` e o PDF da mesma avaliação, os dois são conferidos.
- `-rede-local`: permite avaliar `localhost` e endereços internos, bloqueados por padrão.

A página é aberta em desktop, celular e tema escuro. O avaliador só observa: não clica nem envia formulários.

## Como rodar o site

É preciso ter o [Node.js](https://nodejs.org) 22.12 ou mais novo.

```sh
cd web
npm ci
npm run dev
```

`npm run build` gera as páginas prontas em `web/dist`, e `npm run preview` as serve.

O relatório de exemplo vem de uma página fictícia avaliada pelo motor. Para gerar de novo, rode `go run ./cmd/exemplo ../web/exemplo` em `api`.

## O que está previsto

- **Entradas:** link de site, ZIP de site estático, repositório público do GitHub, capturas de tela e arquivos do Figma. Plataformas com login podem ser avaliadas com um usuário de teste só de leitura.
- **Relatório:** cada problema com local, valor medido, valor esperado e correção, em Markdown e PDF.
- **Pontuação por categoria:** calculada só sobre o que foi verificado e sempre acompanhada da cobertura.
- **Identidade da marca (opcional):** desvios em relação a um brandbook, guideline ou design system.
- **Plano de testes:** o que a ferramenta não consegue avaliar, em Markdown e em arquivo para Playwright.
- **IA (opcional):** use o modelo ou agente que preferir, com uma instruction sugerida.

## Referências

Avaliação heurística, engenharia semiótica, percurso cognitivo, ergonomia e WCAG.

> *Este pássaro aprendeu a olhar com os livros. O gosto por olhar veio antes, nas aulas do Prof. Dr. [Lesandro Ponciano](https://lesandrop.github.io/site/), no curso de Sistemas de Informação da PUC Minas.*

## Stack

Svelte 5 no front-end e Go no motor de avaliação.

## Licença

[MIT](LICENSE). O [axe-core](https://github.com/dequelabs/axe-core), incluído no motor, usa a licença MPL 2.0. As fontes Nunito e JetBrains Mono usam a SIL Open Font License. Os materiais citados pertencem aos seus autores.
