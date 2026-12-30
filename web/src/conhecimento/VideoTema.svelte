<script>
  import Icone from "../Icone.svelte";

  /** @type {{tema: import("./temas.js").Tema}} */
  let { tema } = $props();
</script>

{#if tema.duracao}
  <div class="video">
    <!-- Sem o JavaScript, os controles do navegador continuam aqui. -->
    <video src="/videos/{tema.id}.mp4" poster="/videos/{tema.id}.webp" width="1280" height="720" preload="none" controls playsinline aria-label="Vídeo sobre {tema.nome}, sem narração. O texto ao lado e abaixo traz o mesmo conteúdo.">
      <track kind="captions" src="/videos/legendas.vtt" srclang="pt-BR" label="Português" />
    </video>
    <button class="botao assistir" type="button" hidden><Icone nome="tocar" tamanho={22} />Assistir, {tema.duracao}</button>
  </div>
{:else}
  <div class="video"><img src="/videos/{tema.id}.webp" alt="" width="1280" height="720" /></div>
{/if}
