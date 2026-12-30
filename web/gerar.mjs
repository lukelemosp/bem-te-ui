// Gera o site em dist/: primeiro o JavaScript e o CSS, depois o HTML de cada página.
import { mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { build, createServer } from "vite";

await build();
const manifesto = JSON.parse(await readFile("dist/.vite/manifest.json", "utf8"));
await rm("dist/.vite", { recursive: true });
const arquivos = { cliente: `/${manifesto["src/cliente.js"].file}`, video: `/${manifesto["src/video.js"].file}`, css: `/${manifesto["src/estilo.css"].file}` };

const servidor = await createServer({ server: { middlewareMode: true, hmr: false, ws: false }, appType: "custom" });
try {
  const { montar, rotas } = await servidor.ssrLoadModule("/src/montar.js");
  for (const caminho of Object.keys(rotas)) {
    await mkdir(`dist${caminho}`, { recursive: true });
    const html = montar(caminho, arquivos);
    for (const [link] of html.matchAll(/<a\b[^>]*href="https?:[^>]*>/g)) {
      if (!link.includes('target="_blank"')) throw new Error(`Link externo sem nova aba em ${caminho}: ${link}`);
    }
    await writeFile(`dist${caminho}index.html`, html);
    console.log(`dist${caminho}index.html`);
  }
} finally {
  await servidor.close();
}
