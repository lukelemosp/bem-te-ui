<script>
  /** @type {{nome: string, texto: string}} */
  let { nome, texto } = $props();
</script>

<div class="em-obras">
  <img src="/simbolo.svg" alt="" width="88" height="88" />
  <h1>{nome}</h1>
  <p>{texto}</p>
  <p>Esta parte do ninho ainda está em construção.</p>
  <a class="botao secundario" href="/">Voltar ao início</a>
</div>
