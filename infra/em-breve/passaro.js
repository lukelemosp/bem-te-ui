// Mascote da marca: chega voando, pousa e canta. Cada instante t gera sempre a mesma imagem.
const C = { branco: "#FFFDF9", amarelo: "#F7C948", asa: "#7A5C43", tinta: "#332C27", folha: "#2A7D70" };
const lim = (x) => Math.min(1, Math.max(0, x));
const mix = (a, b, p) => a + (b - a) * p;
const parte = (t, a, d) => lim((t - a) / d);
const suave = (p) => (p < .5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2);
const pulso = (t, a, d) => { const x = (t - a) / d; return x <= 0 || x >= 1 ? 0 : Math.sin(Math.PI * x); };
const NOTAS = [1.75, 2.1, 2.45], FIM = 4.4;

function cabeca(bico, pisca, crista) {
  return `<g transform="rotate(${-9 * crista})"><path d="M-14 -26Q-20 ${-30 - 16 * crista} -26 ${-34 - 12 * crista}Q-8 ${-40 - 10 * crista} 10 -27Z" fill="${C.amarelo}" opacity="${crista > .02 ? 1 : 0}"/></g>
  <g transform="rotate(${-bico * 17} 24 0)"><path d="M22 -10L49 -1Q52 .5 49 1.5L22 2Z" fill="${C.tinta}"/></g>
  <g transform="rotate(${bico * 20} 24 0)"><path d="M22 0L49 .5Q51 1.6 48.5 3L22 9.8Z" fill="${C.tinta}"/></g>
  <clipPath id="cabeca"><circle r="30"/></clipPath><circle r="30" fill="${C.branco}"/>
  <g clip-path="url(#cabeca)" fill="${C.tinta}"><rect x="-32" y="-32" width="64" height="18"/><rect x="-32" y="-6" width="64" height="13"/></g><path d="M25 -6H31V7H25Z" fill="${C.tinta}"/>
  <ellipse cx="13" cy=".5" rx="4" ry="${mix(4, .5, pisca)}" fill="${C.branco}"/>`;
}

export function quadro(t) {
  const chega = 1 - Math.pow(1 - parte(t, .1, 1.05), 3);
  const voo = 1 - suave(parte(t, .85, .3)), agacha = pulso(t, 1.08, .32);
  const bico = Math.max(...NOTAS.map((n, i) => pulso(t, n, i === 2 ? .55 : .24)));
  const crista = pulso(t, NOTAS[2], .9), pisca = Math.max(pulso(t, 3.4, .17), pulso(t, 3.75, .17));
  const inclina = -13 * bico + 9 * pulso(t, 3.2, 1.1);
  const x = mix(-110, 212, chega), y = mix(120, 296, Math.pow(chega, 1.6));
  const bate = voo * (Math.sin(t * 26) * 62 - 48), balanco = 5 * pulso(t, 1.08, .5);
  const perna = (p) => { const a = p - 16 * voo, b = mix(-2, -8, voo); return `<path d="M${p} -18L${a} ${b}l9 ${voo * -2}M${a} ${b}l-6 1" stroke="${C.tinta}" stroke-width="3.4" stroke-linecap="round" fill="none"/>`; };
  const pena = "M-10 -9C22 -4 27 34 -4 56C-26 47 -34 14 -10 -9Z";
  return `<g transform="translate(0 ${balanco})"><path d="M36 300H364" stroke="${C.asa}" stroke-width="11" stroke-linecap="round"/>
  <path d="M0 0Q12 -13 30 -5Q16 8 0 0Z" fill="${C.folha}" transform="translate(292 305) rotate(28)"/><path d="M0 0Q12 -13 30 -5Q16 8 0 0Z" fill="${C.folha}" transform="translate(92 305) rotate(34)"/></g>
  <g transform="translate(${x} ${y + balanco}) scale(1.36) rotate(${mix(18, 0, chega)})"><g transform="scale(${1 + agacha * .12} ${1 - agacha * .16})">${perna(-8)}${perna(8)}
  ${voo > .05 ? `<path d="${pena}" fill="#5F4633" transform="translate(0 -78) rotate(${bate * .9 - 14}) scale(${1.1 * voo})"/>` : ""}
  <path d="M-28 -52L-86 -20Q-94 -12 -84 -8L-24 -20Z" fill="${C.asa}"/><path d="M-24 -104C-48 -62 -46 -14 -2 -13C42 -13 54 -56 32 -92Z" fill="${C.amarelo}"/>
  <g transform="translate(-20 -76) rotate(${bate}) scale(${mix(1, 1.28, voo)})"><path d="${pena}" fill="${C.asa}"/><path d="M-7 41C4 32 9 20 8 8" stroke="#94745A" stroke-width="3" stroke-linecap="round" fill="none"/></g>
  <g transform="translate(5 -110) rotate(${inclina})">${cabeca(bico, pisca, crista)}</g></g></g>`;
}

if (typeof document !== "undefined") {
  const cena = document.querySelector("#cena"), repetir = document.querySelector("#repetir"), pausar = document.querySelector("#pausar");
  let pedido = 0, espera = 0, pausado = false;
  const parar = () => { cancelAnimationFrame(pedido); clearTimeout(espera); };
  const animar = (dur, desenha, fim) => {
    const inicio = performance.now();
    const passo = (agora) => {
      const t = Math.min(dur, Math.max(0, agora - inicio) / 1000);
      desenha(t);
      if (t < dur) pedido = requestAnimationFrame(passo); else fim();
    };
    pedido = requestAnimationFrame(passo);
  };
  const olho = (p) => cena.querySelector("ellipse").setAttribute("ry", mix(4, .5, p));
  const piscar = (fim) => animar(.17, (t) => olho(pulso(t, 0, .17)), fim);
  // Pisca em intervalos de 1,2 a 5,5 segundos; às vezes, duas vezes seguidas.
  const vigiar = () => {
    espera = setTimeout(() => piscar(() => {
      if (Math.random() < .25) espera = setTimeout(() => piscar(vigiar), 110); else vigiar();
    }), 1200 + Math.random() * 4300);
  };
  const mostrar = (p) => {
    pausado = p;
    pausar.setAttribute("aria-label", p ? "Continuar a animação" : "Pausar a animação");
    pausar.classList.toggle("parado", p);
  };
  const pousar = () => { parar(); mostrar(false); animar(FIM, (t) => { cena.innerHTML = quadro(t); }, vigiar); };
  repetir.addEventListener("click", pousar);
  pausar.addEventListener("click", () => {
    if (pausado) { mostrar(false); vigiar(); return; }
    parar(); mostrar(true); cena.innerHTML = quadro(FIM);
  });
  repetir.hidden = pausar.hidden = false;
  // Quem pede menos movimento vê o pássaro parado e só anima se quiser.
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) mostrar(true); else pousar();
}
