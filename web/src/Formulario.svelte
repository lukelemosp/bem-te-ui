<script>
  import Externo from "./Externo.svelte";
  import Icone from "./Icone.svelte";
  import { REPOSITORIO } from "./enderecos.js";

  const LIMITE = 20;
  const origens = [
    ["link", "Link"],
    ["arquivos", "Arquivos"],
    ["github", "GitHub"],
    ["figma", "Figma"],
  ];
  const enderecos = {
    link: { rotulo: "Endereço do site", exemplo: "https://exemplo.com.br", erro: "Informe um endereço completo, como https://exemplo.com.br" },
    github: { rotulo: "Repositório público", exemplo: "https://github.com/pessoa/projeto", dominio: "github.com", erro: "Informe o endereço do repositório, como https://github.com/pessoa/projeto" },
    figma: { rotulo: "Arquivo do Figma", exemplo: "https://www.figma.com/design/...", dominio: "figma.com", erro: "Informe o endereço do arquivo, que começa com https://www.figma.com" },
  };
  const opcoes = [
    ["login", "A plataforma exige login", "Informe um usuário de teste só de leitura"],
    ["marca", "Comparar com a identidade da marca", "Brandbook, guideline ou design system"],
    ["ia", "Complementar com IA", "Use o modelo ou agente que preferir"],
    ["antes", "Já avaliei antes", "Compare com os relatórios que você baixou"],
  ];

  let origem = $state("link");
  let digitado = $state({ link: "", github: "", figma: "" });
  let enviados = $state.raw(/** @type {File[]} */ ([]));
  let marcadas = $state({ login: false, marca: false, ia: false, antes: false });
  let anteriores = $state.raw(/** @type {File[]} */ ([]));
  let erro = $state("");
  let avisoAnteriores = $state("");
  let pronto = $state(false);
  let campo = $state(/** @type {HTMLInputElement | undefined} */ (undefined));
  let seletor = $state(/** @type {HTMLInputElement | undefined} */ (undefined));

  /** Aceita o endereço sem https:// e confere o domínio, se a origem pedir. */
  function endereco() {
    const texto = digitado[origem].trim();
    const completo = /^[a-z][a-z\d+.-]*:/i.test(texto) && !/^[^/]+:\d+(\/|$)/.test(texto) ? texto : `https://${texto}`;
    if (!texto || !URL.canParse(completo)) return null;
    const { protocol, hostname, pathname } = new URL(completo);
    if (!/^https?:$/.test(protocol) || !hostname.includes(".")) return null;
    const { dominio } = enderecos[origem];
    if (dominio && ((hostname !== dominio && !hostname.endsWith(`.${dominio}`)) || pathname.length < 2)) return null;
    return completo;
  }

  /** @param {SubmitEvent} evento */
  function avaliar(evento) {
    evento.preventDefault();
    pronto = false;
    if (origem === "arquivos") erro = enviados.length ? "" : "Escolha um arquivo ZIP ou capturas de tela.";
    else {
      const certo = endereco();
      erro = certo ? "" : enderecos[origem].erro;
      if (certo) digitado[origem] = certo;
    }
    if (erro) campo?.focus();
    else pronto = true;
  }

  /** @param {Event & {currentTarget: HTMLInputElement}} evento */
  function adicionar(evento) {
    const novos = [...(evento.currentTarget.files ?? [])];
    evento.currentTarget.value = "";
    const aceitos = novos.filter((a) => /\.(md|pdf|json)$/i.test(a.name));
    const nomes = new Set(anteriores.map((a) => a.name));
    const todos = [...anteriores, ...aceitos.filter((a) => !nomes.has(a.name))];
    anteriores = todos.slice(0, LIMITE);
    avisoAnteriores =
      todos.length > LIMITE ? `O limite é de ${LIMITE} arquivos. Os demais ficaram de fora.`
      : aceitos.length < novos.length ? "Só arquivos .md, .pdf ou .json foram incluídos."
      : "";
  }

  /** @param {File} arquivo */
  function remover(arquivo) {
    anteriores = anteriores.filter((a) => a !== arquivo);
    avisoAnteriores = `${arquivo.name} foi removido.`;
    seletor?.focus();
  }

  /** A data vem do nome que o relatório recebe ao ser baixado. @param {string} nome */
  function data(nome) {
    const dia = nome.match(/\d{4}-\d{2}-\d{2}/)?.[0];
    const valor = dia && new Date(`${dia}T12:00:00`);
    return valor && !isNaN(+valor) ? valor.toLocaleDateString("pt-BR", { day: "numeric", month: "short", year: "numeric" }).replaceAll(" de ", " ") : "";
  }
</script>

<form onsubmit={avaliar} novalidate aria-label="Avaliar uma interface">
  <fieldset class="origem">
    <legend class="so-leitor">Onde está a interface</legend>
    {#each origens as [valor, nome]}
      <label><input type="radio" name="origem" value={valor} bind:group={origem} onchange={() => { erro = ""; pronto = false; }} /><span>{nome}</span></label>
    {/each}
  </fieldset>

  {#if origem === "arquivos"}
    <div class="campo">
      <label for="endereco">Arquivos da interface</label>
      <input bind:this={campo} id="endereco" class="entrada-arquivo" type="file" multiple accept=".zip,image/png,image/jpeg,image/webp" aria-invalid={!!erro} aria-describedby={erro ? "erro" : "ajuda"} onchange={(e) => { enviados = [...(e.currentTarget.files ?? [])]; erro = ""; }} />
      {#if erro}<p class="erro" id="erro"><Icone nome="alerta" tamanho={18} />{erro}</p>{:else}<p class="apoio" id="ajuda">Um ZIP de site estático ou capturas de tela.</p>{/if}
    </div>
  {:else}
    {#key origem}
      <div class="campo">
        <label for="endereco">{enderecos[origem].rotulo}</label>
        <div class="entrada"><Icone nome={origem === "github" ? "github" : "link"} />
          <input bind:this={campo} id="endereco" type="text" inputmode="url" autocomplete="url" autocapitalize="none" spellcheck="false" placeholder={enderecos[origem].exemplo} bind:value={digitado[origem]} aria-required="true" aria-invalid={!!erro} aria-describedby={erro ? "erro" : undefined} />
        </div>
        {#if erro}<p class="erro" id="erro"><Icone nome="alerta" tamanho={18} />{erro}</p>{/if}
      </div>
    {/key}
  {/if}

  <div class="campo">
    <label for="tarefa">Tarefa principal (opcional)</label>
    <div class="entrada"><Icone nome="percurso" />
      <input id="tarefa" type="text" autocomplete="off" placeholder="Concluir a primeira compra" />
    </div>
  </div>

  <fieldset class="opcoes">
    <legend class="so-leitor">Opções da avaliação</legend>
    {#each opcoes as [id, titulo, texto]}
      <label class="opcao">
        <input type="checkbox" bind:checked={marcadas[id]} />
        <span class="caixa"><Icone nome="ok" tamanho={16} /></span>
        <span><strong>{titulo}</strong><span class="apoio">{texto}</span></span>
      </label>
    {/each}
  </fieldset>

  {#if marcadas.antes}
    <div class="anteriores" role="group" aria-label="Relatórios anteriores">
      {#if anteriores.length}
        <ul>
          {#each anteriores as arquivo (arquivo)}
            <li><Icone nome="arquivo" /><span class="nome">{arquivo.name}</span><span class="apoio">{data(arquivo.name)}</span>
              <button type="button" onclick={() => remover(arquivo)}><Icone nome="fechar" tamanho={18} /><span class="so-leitor">Remover {arquivo.name}</span></button></li>
          {/each}
        </ul>
      {/if}
      <label class="botao secundario adicionar">Adicionar arquivos<input bind:this={seletor} class="so-leitor" type="file" multiple accept=".md,.pdf,.json" aria-describedby="ajuda-anteriores" onchange={adicionar} /></label>
      <p class="apoio" role="status">{avisoAnteriores}</p>
      <p class="apoio" id="ajuda-anteriores">Envie os .md, .pdf ou .json que você baixou, em qualquer ordem. Eles são lidos e descartados ao fim da avaliação.</p>
    </div>
  {/if}

  <button class="botao principal" type="submit"><Icone nome="seta" tamanho={18} />Avaliar interface</button>
  <div role="status">
    {#if pronto}
      <p class="aviso">Tudo certo com os dados, mas a avaliação ainda não funciona por aqui. Nada foi enviado. Por enquanto, <Externo href="{REPOSITORIO}#como-usar">rode o Bem-te-UI no seu computador</Externo>.</p>
    {/if}
  </div>
</form>
