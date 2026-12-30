// Troca os controles do navegador por um botão até a pessoa decidir assistir.
for (const caixa of document.querySelectorAll(".video")) {
  const video = caixa.querySelector("video");
  const botao = caixa.querySelector("button");
  if (!video || !botao) continue;
  const comecar = () => { video.controls = true; botao.hidden = true; };
  video.controls = false;
  botao.hidden = false;
  botao.addEventListener("click", () => {
    comecar();
    video.focus();
    video.play().catch(() => {}); // Se falhar, os controles já estão à vista.
  });
}
