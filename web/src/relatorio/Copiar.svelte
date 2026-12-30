<script>
  import Icone from "../Icone.svelte";

  /** @type {{texto: () => string | Promise<string>, rotulo: string, principal?: boolean}} */
  let { texto, rotulo, principal = false } = $props();
  let aviso = $state("");

  async function copiar() {
    try {
      await navigator.clipboard.writeText(await texto());
      aviso = "Copiado";
    } catch {
      aviso = "Não deu para copiar";
    }
    setTimeout(() => (aviso = ""), 2500);
  }
</script>

<button class={["botao", { principal }]} type="button" onclick={copiar}><Icone nome={aviso === "Copiado" ? "ok" : "copiar"} tamanho={18} />{aviso || rotulo}</button>
<span class="so-leitor" role="status">{aviso}</span>
