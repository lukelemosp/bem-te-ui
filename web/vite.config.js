import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";
import { parse } from "yaml";

/** Lê o catálogo do motor, para que o site e o avaliador usem as mesmas referências. */
const yaml = {
  name: "yaml",
  transform: (codigo, id) => (id.endsWith(".yaml") ? `export default ${JSON.stringify(parse(codigo))}` : undefined),
};

/** Em desenvolvimento, monta cada página a cada pedido. */
const paginas = {
  name: "paginas",
  configureServer(servidor) {
    servidor.middlewares.use(async (pedido, resposta, seguir) => {
      const caminho = new URL(pedido.url, "http://local").pathname;
      if (!caminho.endsWith("/")) return seguir();
      try {
        const { montar } = await servidor.ssrLoadModule("/src/montar.js");
        const html = montar(caminho, { cliente: "/src/cliente.js", video: "/src/video.js", relatorio: "/src/relatorio.js", relatorio: "/src/relatorio.js", css: "/src/estilo.css" });
        if (!html) return seguir();
        resposta.setHeader("content-type", "text/html; charset=utf-8");
        resposta.end(await servidor.transformIndexHtml(pedido.url, html));
      } catch (erro) {
        seguir(erro);
      }
    });
  },
};

export default defineConfig({
  appType: "mpa",
  plugins: [yaml, svelte({
    emitCss: false,
    // Os papéis repetidos nas tabelas são intencionais: o CSS do celular apagaria os nativos.
    onwarn: (aviso, tratar) => aviso.code === "a11y_no_redundant_roles" || tratar(aviso),
  }), paginas],
  server: { fs: { allow: [".."] } },
  build: { manifest: true, rollupOptions: { input: ["src/cliente.js", "src/video.js", "src/relatorio.js", "src/estilo.css"] } },
});
