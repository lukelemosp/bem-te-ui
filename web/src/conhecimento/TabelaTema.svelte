<script>
  /** @type {{tabela: import("./temas.js").Tema["tabela"], titulo: string}} titulo é o id do título que nomeia a tabela. */
  let { tabela, titulo } = $props();
</script>

<!-- Os papéis mantêm a tabela para leitores de tela quando o CSS a empilha no celular. -->
<table class="tabela regras" role="table" aria-labelledby={titulo}>
  <thead role="rowgroup"><tr role="row">{#each tabela.colunas as coluna}<th role="columnheader">{coluna}</th>{/each}</tr></thead>
  <tbody role="rowgroup">
    {#each tabela.linhas as [nome, texto, origem, fim]}
      <tr role="row">
        <th role="rowheader" scope="row">{nome}</th>
        <td role="cell">{texto}</td>
        <td role="cell"><strong class="etiqueta">{#if tabela.prefixos[0]}<span class="so-estreito">{tabela.prefixos[0]}{" "}</span>{/if}{origem}</strong></td>
        <td role="cell">{#if tabela.prefixos[1]}<span class="so-estreito">{tabela.prefixos[1]}{" "}</span>{/if}{fim}</td>
      </tr>
    {/each}
  </tbody>
</table>
