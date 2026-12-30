const [formulario] = document.forms;
const usuario = document.getElementById("usuario");
const senha = document.getElementById("senha");
const mostrar = document.getElementById("mostrar");
const erro = document.getElementById("erro");
const enviar = formulario.querySelector("[type=submit]");

mostrar.addEventListener("click", () => {
  const visivel = senha.type === "password";
  senha.type = visivel ? "text" : "password";
  mostrar.setAttribute("aria-pressed", String(visivel));
});

formulario.addEventListener("submit", async (evento) => {
  evento.preventDefault();
  erro.textContent = "";
  enviar.disabled = true;
  try {
    // A senha vai em um cabeçalho, e não no endereço, para não ficar no histórico.
    const credencial = btoa(String.fromCharCode(...new TextEncoder().encode(`${usuario.value.trim()}:${senha.value}`)));
    const resposta = await fetch("/entrar/sessao", { headers: { authorization: `Basic ${credencial}` }, cache: "no-store" });
    if (resposta.status === 204) return location.replace("/");
    erro.textContent = resposta.status === 401 ? "Usuário ou senha incorretos. Confira e tente de novo." : "Não conseguimos entrar agora. Aguarde alguns minutos e tente de novo.";
    if (resposta.status === 401) senha.focus();
  } catch {
    erro.textContent = "Sem conexão. Confira a internet e tente de novo.";
  }
  enviar.disabled = false;
});
