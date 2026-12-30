<script>
  import Icone from "./Icone.svelte";
  import { REPOSITORIO } from "./enderecos.js";

  /** @type {{caminho: string, conteudo: import("svelte").Component, dados?: object}} */
  let { caminho, conteudo: Conteudo, dados = {} } = $props();

  const secoes = [
    ["/", "Avaliar"],
    ["/relatorio/", "Relatório"],
    ["/marca/", "Marca"],
    ["/ia/", "Análise por IA"],
    ["/sobre/", "Sobre"],
  ];
</script>

{#snippet links()}
  {#each secoes as [endereco, nome]}
    <li><a href={endereco} aria-current={endereco === caminho ? "page" : undefined}>{nome}</a></li>
  {/each}
  <li class="separado"><a href="{REPOSITORIO}/issues/new/choose">Sugerir ou relatar</a></li>
  <li><a href={REPOSITORIO}>GitHub</a></li>
{/snippet}

<a class="pular" href="#conteudo">Pular para o conteúdo</a>
<header class="cabecalho">
  <a class="logo" href="/">
    <picture>
      <source srcset="/logo-escuro.svg" media="(prefers-color-scheme: dark)" />
      <img src="/logo.svg" alt="Bem-te-UI, página inicial" width="166" height="30" />
    </picture>
  </a>
  <nav class="menu-largo" aria-label="Principal"><ul>{@render links()}</ul></nav>
  <button class="abrir-menu" type="button" popovertarget="menu"><Icone nome="menu" tamanho={22} /><span class="so-leitor">Menu</span></button>
  <nav class="menu-estreito" id="menu" popover aria-label="Menu"><ul>{@render links()}</ul></nav>
</header>
<main id="conteudo" tabindex="-1"><Conteudo {...dados} /></main>
<footer class="rodape">
  <p>© 2026 Lucas Lemos Pinheiro. Código aberto sob licença MIT.</p>
  <ul>
    <li class="so-largo">Nada é armazenado</li>
    <li><a href="/privacidade/">Privacidade</a></li>
    <li><a href={REPOSITORIO}>Código no GitHub</a></li>
    <li class="so-estreito"><a href="{REPOSITORIO}/issues/new/choose">Sugerir ou relatar</a></li>
  </ul>
</footer>
