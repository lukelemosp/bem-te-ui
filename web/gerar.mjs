// Gera o site em dist/: primeiro o JavaScript e o CSS, depois o HTML de cada página.
import { mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { build, createServer } from "vite";

await build();
const manifesto = JSON.parse(await readFile("dist/.vite/manifest.json", "utf8"));
await rm("dist/.vite", { recursive: true });
const arquivos = { js: `/${manifesto["src/cliente.js"].file}`, css: `/${manifesto["src/estilo.css"].file}` };

const servidor = await createServer({ server: { middlewareMode: true, hmr: false, ws: false }, appType: "custom" });
try {
  const { montar, rotas } = await servidor.ssrLoadModule("/src/montar.js");
  for (const caminho of Object.keys(rotas)) {
    await mkdir(`dist${caminho}`, { recursive: true });
    await writeFile(`dist${caminho}index.html`, montar(caminho, arquivos));
    console.log(`dist${caminho}index.html`);
  }
} finally {
  await servidor.close();
}
