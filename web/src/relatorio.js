import { hydrate } from "svelte";
import Relatorio from "./relatorio/Relatorio.svelte";
import "./video.js";

const alvo = document.getElementById("relatorio");
const dados = document.getElementById("dados")?.textContent;
if (alvo && dados) hydrate(Relatorio, { target: alvo, props: JSON.parse(dados) });

for (const janela of document.querySelectorAll("dialog")) {
  janela.addEventListener("close", () => janela.querySelector("video")?.pause());
  // Safari ainda não fecha com um toque fora da janela.
  janela.addEventListener("click", (evento) => { if (evento.target === janela) janela.close(); });
}
if (location.hash.startsWith("#explica-")) /** @type {HTMLDialogElement | null} */ (document.getElementById(location.hash.slice(1)))?.showModal();
