// Mede a página. Roda em um contexto isolado, sem acesso ao JavaScript dela.
// Cada regra devolve { aplicavel, total, falhas }. Nada aqui altera o conteúdo.
(() => {
  const MAX = 20;
  const texto = (s, n = 160) => (s || "").replace(/\s+/g, " ").trim().slice(0, n);
  const lista = (sel, raiz = document) => [...raiz.querySelectorAll(sel)];
  const estilo = (el) => getComputedStyle(el);

  const visivel = (el) => {
    const r = el.getBoundingClientRect();
    if (r.width < 2 || r.height < 2) return false;
    // Fora da área alcançável pela rolagem, como um menu lateral recolhido.
    const d = document.scrollingElement || document.documentElement;
    if (r.right <= 0 || r.bottom + d.scrollTop <= 0 || r.left >= Math.max(innerWidth, d.scrollWidth)) return false;
    if (el.closest('[aria-hidden="true"],[inert]')) return false;
    return el.checkVisibility({ opacityProperty: true, visibilityProperty: true });
  };

  // Recortado por técnicas de texto só para leitor de tela.
  const recortado = (el) => {
    const s = estilo(el);
    return s.clip === "rect(0px, 0px, 0px, 0px)" || /inset\((50|100)%/.test(s.clipPath);
  };

  const seletor = (el) => {
    const partes = [];
    for (let e = el; e && e.nodeType === 1 && partes.length < 5; e = e.parentElement) {
      if (e.id && document.querySelectorAll("#" + CSS.escape(e.id)).length === 1) {
        partes.unshift("#" + CSS.escape(e.id));
        break;
      }
      let p = e.localName;
      const irmaos = e.parentElement ? [...e.parentElement.children].filter((x) => x.localName === e.localName) : [];
      if (irmaos.length > 1) p += `:nth-of-type(${irmaos.indexOf(e) + 1})`;
      partes.unshift(p);
      if (e.localName === "body") break;
    }
    return partes.join(" > ").slice(0, 300);
  };

  const encurtar = (s) => { const t = texto(s, 81); return t.length > 80 ? `${t.replace(/\s*\S*$/, "") || t.slice(0, 79)}…` : t; };
  const falha = (el, medido, esperado) => ({
    seletor: el ? seletor(el) : "html",
    trecho: el ? encurtar(el.innerText || el.getAttribute("aria-label") || el.getAttribute("name") || el.localName) : "",
    medido: String(medido).slice(0, 200),
    esperado,
  });
  const res = (total, falhas) => ({ aplicavel: total > 0, total, quantas: falhas.length, falhas: falhas.slice(0, MAX) });
  const px = (n) => `${Math.round(n * 10) / 10}`.replace(".", ",");
  const num = (s) => parseFloat(s) || 0;

  const nome = (el) => {
    const ids = el.getAttribute("aria-labelledby");
    if (ids) return texto(ids.split(/\s+/).map((i) => document.getElementById(i)?.textContent).join(" "));
    return texto(el.getAttribute("aria-label") || el.innerText || lista("img[alt]", el).map((i) => i.alt).join(" ") || el.title);
  };

  const FOCAVEL = 'a[href],button,input:not([type="hidden"]),select,textarea,summary,[tabindex]:not([tabindex="-1"]),[contenteditable="true"]';
  const focaveis = () => lista(FOCAVEL).filter((e) => !e.disabled && visivel(e));
  const CAMPO = 'input:not([type="hidden"]):not([type="submit"]):not([type="button"]):not([type="reset"]):not([type="image"]):not([type="checkbox"]):not([type="radio"]):not([type="range"]):not([type="color"]):not([type="file"]),select,textarea';
  const campos = () => lista(CAMPO).filter(visivel);

  // Elementos que contêm texto próprio visível.
  const comTexto = () => {
    const vistos = new Set();
    if (!document.body) return [];
    const w = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    while (w.nextNode() && vistos.size < 4000) {
      const p = w.currentNode.parentElement;
      if (p && w.currentNode.data.trim() && !vistos.has(p) && !p.closest("script,style,noscript,template,svg")) vistos.add(p);
    }
    return [...vistos].filter((e) => visivel(e) && !recortado(e));
  };

  const linhas = (el) => {
    const r = document.createRange();
    r.selectNodeContents(el);
    const topos = new Set([...r.getClientRects()].filter((c) => c.width > 1).map((c) => Math.round(c.top / 6)));
    return topos.size;
  };

  const regras = {
    "A11Y-teclado": () => {
      const cs = lista('[onclick],[role="button"],[role="link"],[role="tab"],[role="menuitem"],[role="checkbox"],[role="switch"]')
        .filter((e) => visivel(e) && !["html", "body", "form"].includes(e.localName) && e.getAttribute("aria-disabled") !== "true");
      const composto = '[role="tablist"],[role="menu"],[role="menubar"],[role="toolbar"],[role="radiogroup"],[role="listbox"]';
      return res(cs.length, cs.filter((e) => e.tabIndex < 0 && !e.disabled && !e.closest(composto) && !e.closest(FOCAVEL) && !e.querySelector(FOCAVEL))
        .map((e) => falha(e, "sem foco pelo teclado", "recebe foco com Tab")));
    },

    "A11Y-titulo": () => {
      const t = texto(document.title);
      const vago = /^(untitled( (document|page))?|no title|new page( \d+)?|document|title|page title|sem t[íi]tulo|(documento|p[áa]gina) sem t[íi]tulo|nova p[áa]gina|t[íi]tulo( da p[áa]gina)?|react app|vite( \+ \w+)*( app)?|create next app|[^\s/]+\.(html?|php|aspx?|jsp))$/i;
      // Sem título, quem aponta é o axe-core.
      return res(t ? 1 : 0, vago.test(t) ? [{ ...falha(null, texto(t, 60), "assunto da página"), seletor: "title" }] : []);
    },

    "ERG-01": () => {
      if (!navigator.maxTouchPoints) return res(0, []);
      // Sem a meta viewport, o celular desenha a página larga e a encolhe para caber.
      const escala = Math.min(1, screen.width / innerWidth);
      const alvos = focaveis().filter((e) => {
        if (recortado(e)) return false;
        // Links dentro de frases são exceção, como na WCAG.
        if (e.localName === "a" && estilo(e).display === "inline") {
          // Negrito e outras marcas em volta do link não são a frase.
          let pai = e.parentElement;
          while (pai && pai.parentElement && estilo(pai).display === "inline") pai = pai.parentElement;
          if (pai && texto(pai.innerText, 9999).length > texto(e.innerText, 9999).length + 10) return false;
        }
        return true;
      });
      const falhas = [];
      for (const e of alvos) {
        let r = e.getBoundingClientRect();
        // O rótulo também é área clicável em caixas de seleção.
        if (["checkbox", "radio"].includes(e.type) && e.labels?.[0]) {
          const l = e.labels[0].getBoundingClientRect();
          r = { width: Math.max(r.right, l.right) - Math.min(r.left, l.left), height: Math.max(r.bottom, l.bottom) - Math.min(r.top, l.top) };
        }
        r = { width: r.width * escala, height: r.height * escala };
        if (r.width < 43.5 || r.height < 43.5) falhas.push(falha(e, `${px(r.width)} × ${px(r.height)} px`, "44 × 44 px ou mais"));
      }
      return res(alvos.length, falhas);
    },

    "ERG-02": () => {
      const ps = lista("p,li,dd,blockquote").filter((e) => visivel(e) && texto(e.innerText, 9999).length > 100 && !e.querySelector("p,li,div,table"));
      const falhas = [];
      for (const e of ps) {
        const n = linhas(e);
        if (n < 2) { if (texto(e.innerText, 9999).length > 80) falhas.push(falha(e, `${texto(e.innerText, 9999).length} caracteres em uma linha`, "até 80 caracteres")); continue; }
        // A última linha costuma ser curta: estima pela largura média do caractere.
        const c = document.createElement("canvas").getContext("2d");
        const s = estilo(e);
        c.font = `${s.fontWeight} ${s.fontSize} ${s.fontFamily}`;
        const t = texto(e.innerText, 9999);
        const util = e.clientWidth - num(s.paddingLeft) - num(s.paddingRight);
        const media = Math.round(util / (c.measureText(t).width / t.length));
        if (media > 82) falhas.push(falha(e, `cerca de ${media} caracteres por linha`, "até 80 caracteres"));
      }
      return res(ps.length, falhas);
    },

    "ERG-03": () => {
      const es = comTexto();
      return res(es.length, es.filter((e) => num(estilo(e).fontSize) < 11.95 && !e.closest("sup,sub"))
        .map((e) => falha(e, `${px(num(estilo(e).fontSize))} px`, "12 px ou mais")));
    },

    "ERG-04": () => {
      const ps = lista("p").filter((e) => visivel(e) && linhas(e) >= 3);
      const razao = (e) => { const s = estilo(e); return s.lineHeight === "normal" ? 1.2 : num(s.lineHeight) / num(s.fontSize); };
      return res(ps.length, ps.filter((e) => razao(e) < 1.495).map((e) => falha(e, razao(e).toFixed(2).replace(".", ","), "1,5 ou mais")));
    },

    "ERG-05": () => {
      const ps = lista("p,li,dd,blockquote").filter((e) => visivel(e) && texto(e.innerText).length > 60);
      return res(ps.length, ps.filter((e) => estilo(e).textAlign === "justify").map((e) => falha(e, "justificado", "alinhado ao início")));
    },

    "ERG-06": () => {
      const es = comTexto().filter((e) => (e.innerText.match(/\p{L}/gu) || []).length > 25);
      // innerText já reflete text-transform.
      return res(es.length, es.filter((e) => { const l = e.innerText.replace(/[^\p{L}]/gu, ""); return l === l.toUpperCase() && l !== l.toLowerCase(); })
        .map((e) => falha(e, "tudo em maiúsculas", "maiúsculas só onde a escrita pede")));
    },

    "ERG-07": () => {
      const ss = lista("select").filter((e) => visivel(e) && e.options.length > 15);
      const ordenada = (e) => {
        const t = [...e.options].filter((o) => o.value !== "" && !o.disabled).map((o) => o.text.trim());
        const vai = (f) => t.slice(1).every((x, i) => f(t[i], x) <= 0) || t.slice(1).every((x, i) => f(t[i], x) >= 0);
        const cmp = new Intl.Collator(document.documentElement.lang || undefined, { numeric: true }).compare;
        return vai(cmp);
      };
      return res(ss.length, ss.filter((e) => !e.querySelector("optgroup") && !ordenada(e))
        .map((e) => falha(e, `${e.options.length} opções sem grupo nem ordem`, "agrupadas ou ordenadas")));
    },

    "ERG-08": () => {
      const f = new Set(comTexto().map((e) => estilo(e).fontFamily.split(",")[0].replace(/["']/g, "").trim().toLowerCase()));
      return res(f.size, f.size > 3 ? [falha(document.body, `${f.size} famílias: ${[...f].slice(0, 6).join(", ")}`, "até 3 famílias")] : []);
    },

    "ERG-09": () => {
      const cs = campos().map((c) => ({ c, l: c.labels?.[0] })).filter((x) => x.l && visivel(x.l) && !recortado(x.l) && !x.l.contains(x.c));
      const falhas = [];
      let total = 0;
      for (let i = 1; i < cs.length; i++) {
        const l = cs[i].l.getBoundingClientRect(), c = cs[i].c.getBoundingClientRect(), a = cs[i - 1].c.getBoundingClientRect();
        // Só compara campos empilhados, com o rótulo acima.
        if (l.bottom > c.top + 2 || a.bottom > l.top + 2 || a.right < l.left || a.left > l.right) continue;
        total++;
        const proprio = c.top - l.bottom, outro = l.top - a.bottom;
        if (proprio > outro + 0.5) falhas.push(falha(cs[i].l, `${px(proprio)} px do seu campo e ${px(outro)} px do anterior`, "mais perto do próprio campo"));
      }
      return res(total, falhas);
    },

    "ERG-10": () => {
      const ls = lista("a[href]").filter((a) => visivel(a) && nome(a));
      const vago = /^(clique( aqui)?|aqui|(acesse|veja|confira) aqui|(este )?link|mais|click( here)?|here|(this )?link|more)$/i;
      const limpo = (a) => nome(a).replace(/[\s.!:…>»→]+$/u, "");
      return res(ls.length, ls.filter((a) => vago.test(limpo(a))).map((a) => falha(a, `"${texto(nome(a), 40)}"`, "nome do destino ou da ação")));
    },

    "ERG-11": () => {
      const ps = lista("p,li,dd,blockquote").filter((e) => visivel(e) && !e.querySelector("p,li,div,table") && linhas(e) > 4);
      return res(ps.length, ps.filter((e) => /center/.test(estilo(e).textAlign)).map((e) => falha(e, `${linhas(e)} linhas centralizadas`, "alinhado ao início")));
    },

    "ERG-12": () => {
      const es = comTexto().filter((e) => estilo(e).textDecorationLine.includes("underline"));
      const pode = 'a,button,label,summary,abbr,ins,[onclick],[role="link"],[role="button"],[role="tab"],[contenteditable="true"]';
      // O cursor de mão indica que o texto responde ao clique.
      return res(comTexto().length, es.filter((e) => !e.closest(pode) && estilo(e).cursor !== "pointer" && e.tabIndex < 0)
        .map((e) => falha(e, "sublinhado sem link", "sublinhado só em links")));
    },

    "HEU-01": () => {
      const aqui = location.origin + location.pathname.replace(/\/$/, "");
      const navs = lista('nav,[role="navigation"]').filter(visivel);
      const atuais = navs.flatMap((n) => lista("a[href]", n)).filter((a) => {
        const h = a.getAttribute("href");
        return visivel(a) && h && !h.startsWith("#") && !a.hash && a.origin + a.pathname.replace(/\/$/, "") === aqui && !a.querySelector("img,svg");
      });
      return res(atuais.length, atuais.some((a) => a.hasAttribute("aria-current")) ? [] : atuais.slice(0, 1).map((a) => falha(a, "sem indicação da página atual", 'aria-current="page" e estilo próprio')));
    },

    "HEU-02": () => {
      const es = comTexto().filter((e) => !e.closest("code,pre,kbd,samp"));
      const ruim = /\[object Object\]|lorem ipsum|\{\{\s*[\w.]+\s*\}\}|^\s*(undefined|NaN|null)\s*$|(?:^|\s)(undefined|NaN)(?:\s|$)/i;
      const achado = (e) => [...e.childNodes].filter((n) => n.nodeType === 3).map((n) => n.data).join(" ").match(ruim);
      return res(es.length, es.filter(achado).map((e) => falha(e, texto(achado(e)[0], 40), "conteúdo real")));
    },

    "HEU-03": () => {
      const ds = lista('dialog[open],[role="dialog"],[role="alertdialog"]').filter(visivel);
      const fecha = (d) => lista('button,[role="button"],a[href]', d).some((b) => visivel(b) && /fechar|close|cancelar|cancel|dispensar|dismiss|agora não|recusar|rejeitar|reject|decline|aceitar|accept|entendi|ok\b|^[×✕x]$/i.test(nome(b)));
      return res(ds.length, ds.filter((d) => !fecha(d)).map((d) => falha(d, "sem botão de fechar", "botão de fechar visível")));
    },

    "HEU-04": () => {
      const falhas = [];
      let total = 0;
      for (const n of [2, 3, 4]) {
        const hs = lista("h" + n).filter((h) => visivel(h) && !recortado(h));
        if (hs.length < 2) continue;
        total += hs.length;
        const t = [...new Set(hs.map((h) => px(num(estilo(h).fontSize))))];
        if (t.length > 2) falhas.push(falha(hs[0], `h${n} em ${t.length} tamanhos: ${t.join(", ")} px`, "até 2 tamanhos"));
      }
      return res(total, falhas);
    },

    "HEU-05": () => {
      const m = new Map();
      for (const a of lista("a[href]").filter(visivel)) {
        const n = nome(a).toLowerCase();
        if (!n) continue;
        if (!m.has(n)) m.set(n, new Map());
        m.get(n).set(a.href.replace(/\/?(#.*)?$/, "$1"), a);
      }
      return res(m.size, [...m].filter(([, d]) => d.size > 1).map(([n, d]) => falha([...d.values()][1], `"${texto(n, 40)}" leva a ${d.size} destinos`, "um destino para cada texto")));
    },

    "HEU-06": () => {
      const esperado = (c) => {
        const t = `${c.name} ${c.id} ${c.autocomplete} ${c.labels?.[0]?.innerText || ""} ${c.placeholder}`.toLowerCase();
        if (/\be-?mail\b/.test(t)) return ["email"];
        if (/\b(telefone|celular|phone|mobile|tel)\b/.test(t)) return ["tel"];
        if (/\b(senha|password)\b/.test(t)) return ["password"];
        if (/\b(url|website)\b/.test(t)) return ["url"];
      };
      const cs = campos().filter((c) => c.localName === "input" && ["text", "email", "tel", "url", "password"].includes(c.type)).map((c) => ({ c, e: esperado(c) })).filter((x) => x.e);
      // inputmode adequado também mostra o teclado certo.
      return res(cs.length, cs.filter(({ c, e }) => !e.includes(c.type) && !e.includes(c.inputMode))
        .map(({ c, e }) => falha(c, `type="${c.type}"`, `type="${e[0]}"`)));
    },

    "HEU-09": () => {
      const grupos = new Map();
      for (const c of campos()) {
        if (!c.form || c.disabled || c.readOnly || c.type === "search") continue;
        grupos.set(c.form, [...(grupos.get(c.form) || []), c]);
      }
      const sinal = (el) => ["::before", "::after"].map((p) => getComputedStyle(el, p).content).join(" ");
      const volta = (c) => {
        // Sobe até o maior bloco que ainda pertence só a este campo.
        let b = c;
        while (b.parentElement && b.parentElement !== c.form && lista(CAMPO, b.parentElement).length === 1) b = b.parentElement;
        const rotulos = [...(c.labels || [])], ids = `${c.getAttribute("aria-labelledby") || ""} ${c.getAttribute("aria-describedby") || ""}`.split(/\s+/).filter(Boolean);
        const partes = [b, ...rotulos, ...ids.map((i) => document.getElementById(i)).filter(Boolean)];
        return partes.map((p) => `${p === c ? "" : p.innerText || ""} ${[p, ...lista("label,span,legend,abbr,em,strong", p)].map(sinal).join(" ")}`).join(" ") + ` ${c.placeholder || ""}`;
      };
      const falhas = [];
      let total = 0;
      for (const [f, cs] of grupos) {
        const exige = (c) => c.required || c.getAttribute("aria-required") === "true";
        const sim = cs.filter(exige), nao = cs.filter((c) => !exige(c));
        if (!sim.length || !nao.length) continue;
        total++;
        const mudos = sim.filter((c) => !/[*＊]|obrigat[óo]ri|required|mandatory/i.test(volta(c)));
        if (mudos.length && !nao.every((c) => /opciona|optional|facultativ/i.test(volta(c)))) falhas.push(falha(mudos[0], `${mudos.length} de ${sim.length} campos obrigatórios sem aviso`, "obrigatórios ou opcionais identificados"));
      }
      return res(total, falhas);
    },

    "HEU-07": () => {
      const cs = campos().filter((c) => c.type !== "search" && c.getAttribute("role") !== "searchbox");
      const rotulado = (c) => {
        if ([...(c.labels || [])].some((l) => visivel(l) && !recortado(l) && texto(l.innerText))) return true;
        const ids = (c.getAttribute("aria-labelledby") || "").split(/\s+/).filter(Boolean);
        return ids.some((i) => { const e = document.getElementById(i); return e && visivel(e) && !recortado(e); });
      };
      return res(cs.length, cs.filter((c) => c.placeholder && !rotulado(c)).map((c) => falha(c, "só placeholder", "rótulo sempre visível")));
    },

    "HEU-08": () => {
      const ls = lista("a[href],button").filter(visivel);
      const ajuda = /ajuda|contato|suporte|atendimento|fale conosco|d[úu]vidas|perguntas|faq|help|support|contact|sugerir|relatar|feedback/i;
      return res(ls.length, ls.some((a) => ajuda.test(nome(a)) || /^(mailto|tel):/.test(a.getAttribute("href") || "")) ? [] : ls.length ? [falha(document.body, "nenhum link de ajuda", "link de ajuda ou contato")] : []);
    },
  };

  const inventario = () => {
    const botoes = lista("button,[role=button],summary").filter(visivel);
    const abre = botoes.find((b) => b.getAttribute("aria-expanded") === "false" || b.hasAttribute("aria-haspopup"));
    const forms = lista("form").filter(visivel);
    return {
      titulo: texto(document.title, 120),
      idioma: document.documentElement.lang || "",
      formularios: forms.length,
      obrigatorios: campos().filter((c) => c.required).length,
      senha: lista('input[type="password"]').length > 0,
      midia: lista("video,audio,iframe[src*='youtube'],iframe[src*='vimeo']").length,
      quadros: lista("iframe").length,
      imagens: lista("img[alt]:not([alt=''])").filter(visivel).length,
      iconesSemTexto: lista("button,a[href]").filter((b) => visivel(b) && !texto(b.innerText) && b.querySelector("svg,img,i")).length,
      expansivel: abre ? nome(abre) : "",
      enviar: forms.length ? nome(forms[0].querySelector('button:not([type="button"]),input[type="submit"]') || forms[0]).slice(0, 60) : "",
      pagina: { altura: document.documentElement.scrollHeight, links: lista("a[href]").length },
    };
  };

  const fotoEstilo = (el) => {
    const f = (s) => [s.outlineStyle, s.outlineWidth, s.outlineColor, s.boxShadow, s.borderColor, s.borderWidth, s.backgroundColor, s.color, s.textDecorationLine, s.opacity, s.transform].join("|");
    const saida = [];
    for (let e = el, i = 0; e && i < 3; e = e.parentElement, i++) saida.push(f(estilo(e)));
    saida.push(f(getComputedStyle(el, "::before")), f(getComputedStyle(el, "::after")));
    if (el.nextElementSibling) saida.push(f(estilo(el.nextElementSibling)));
    return saida.join("#");
  };
  let antes = new Map();

  globalThis.bemteui = {
    medir: () => {
      const saida = {};
      for (const [id, f] of Object.entries(regras)) {
        try { saida[id] = f(); } catch (e) { saida[id] = { erro: String(e).slice(0, 200) }; }
      }
      return { regras: saida, inventario: inventario() };
    },
    reflow: () => {
      const d = document.scrollingElement || document.documentElement;
      const excesso = d.scrollWidth - innerWidth;
      const s = estilo(document.documentElement), b = document.body ? estilo(document.body) : s;
      const oculta = [s.overflowX, b.overflowX].some((o) => o === "hidden" || o === "clip");
      if (excesso <= 1) return res(1, []);
      // Com overflow escondido, só uma pessoa sabe se algo importante foi cortado.
      if (oculta) return { inconclusivo: true };
      const culpados = lista("body *").filter((e) => {
        if (!visivel(e) || e.getBoundingClientRect().right <= innerWidth + 1) return false;
        for (let p = e.parentElement; p && p !== document.body; p = p.parentElement) if (estilo(p).overflowX !== "visible") return false;
        return true;
      });
      const alvo = culpados.find((e) => !culpados.some((x) => x !== e && e.contains(x))) || document.body;
      return res(1, [falha(alvo, `${d.scrollWidth} px de conteúdo em ${innerWidth} px de tela`, "sem rolagem horizontal")]);
    },
    prepararFoco: () => {
      const folha = new CSSStyleSheet();
      folha.replaceSync("*,*::before,*::after{transition:none!important;animation:none!important}");
      document.adoptedStyleSheets = [...document.adoptedStyleSheets, folha];
      document.activeElement?.blur?.();
      scrollTo(0, 0);
      antes = new Map(focaveis().map((e) => [e, fotoEstilo(e)]));
      return antes.size;
    },
    lerFoco: () => {
      let e = document.activeElement;
      if (!e || e === document.body || e === document.documentElement) return { fim: true };
      if (e.localName === "iframe" || e.shadowRoot || !antes.has(e)) return { ignorar: true, seletor: seletor(e) };
      const s = estilo(e);
      const contorno = s.outlineStyle !== "none" && num(s.outlineWidth) > 0 && !/rgba\(\d+, \d+, \d+, 0\)|transparent/.test(s.outlineColor);
      return { seletor: seletor(e), visivel: contorno || fotoEstilo(e) !== antes.get(e), falha: falha(e, "nenhuma mudança visual ao focar", "contorno ou destaque visível") };
    },
  };
})();
