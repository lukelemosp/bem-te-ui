import { hydrate } from "svelte";
import Formulario from "./Formulario.svelte";

const alvo = document.getElementById("formulario");
if (alvo) hydrate(Formulario, { target: alvo });
