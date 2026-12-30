const pegar = (id) => document.getElementById(id);
const janela = pegar("entrada"), abrir = pegar("abrir-entrada"), usuario = pegar("usuario"), senha = pegar("senha"), mostrar = pegar("mostrar"), erro = pegar("erro");
const enviar = janela.querySelector("[type=submit]");

function avisar(texto, invalida = false) {
  erro.hidden = !texto;
  erro.lastElementChild.textContent = texto;
  senha.setAttribute("aria-invalid", String(invalida));
}
function exibir(visivel) {
  senha.type = visivel ? "text" : "password";
  mostrar.setAttribute("aria-pressed", String(visivel));
}

abrir.hidden = false;
abrir.addEventListener("click", () => janela.showModal());
pegar("fechar-entrada").addEventListener("click", () => janela.close());
janela.addEventListener("close", () => { senha.value = ""; exibir(false); avisar(""); });
mostrar.addEventListener("click", () => exibir(senha.type === "password"));

janela.querySelector("form").addEventListener("submit", async (evento) => {
  evento.preventDefault();
  avisar("");
  enviar.disabled = true;
  try {
    // A senha vai em um cabeçalho, e não no endereço, para não ficar no histórico.
    const credencial = btoa(String.fromCharCode(...new TextEncoder().encode(`${usuario.value.trim()}:${senha.value}`)));
    const { status } = await fetch("/entrar/sessao", { headers: { authorization: `Basic ${credencial}` }, cache: "no-store" });
    if (status === 204) return location.reload();
    if (status === 401) {
      avisar("Usuário ou senha incorretos. Confira e tente de novo.", true);
      senha.focus();
    } else avisar("Não conseguimos entrar agora. Aguarde alguns minutos e tente de novo.");
  } catch {
    avisar("Sem conexão. Confira a internet e tente de novo.");
  }
  enviar.disabled = false;
});
