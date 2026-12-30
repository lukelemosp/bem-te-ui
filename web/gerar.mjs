// Gera o site em dist/: primeiro o JavaScript e o CSS, depois o HTML de cada página.
import { copyFile, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { build, createServer } from "vite";

await build();
const manifesto = JSON.parse(await readFile("dist/.vite/manifest.json", "utf8"));
await rm("dist/.vite", { recursive: true });
const arquivos = { css: `/${manifesto["src/estilo.css"].file}`, ...Object.fromEntries(["cliente", "video", "relatorio"].map((nome) => [nome, `/${manifesto[`src/${nome}.js`].file}`])) };

const servidor = await createServer({ server: { middlewareMode: true, hmr: false, ws: false }, appType: "custom" });
try {
  const { arquivos: paraBaixar, montar, rotas } = await servidor.ssrLoadModule("/src/montar.js");
  for (const caminho of Object.keys(rotas)) {
    await mkdir(`dist${caminho}`, { recursive: true });
    const html = montar(caminho, arquivos);
    for (const [link] of html.matchAll(/<a\b[^>]*href="https?:[^>]*>/g)) {
      if (!link.includes('target="_blank"')) throw new Error(`Link externo sem nova aba em ${caminho}: ${link}`);
    }
    await writeFile(`dist${caminho}index.html`, html);
    console.log(`dist${caminho}index.html`);
  }
  await mkdir("dist/exemplo", { recursive: true });
  for (const [endereco, texto] of Object.entries(paraBaixar)) await writeFile(`dist${endereco}`, texto);
  await copyFile("exemplo/exemplo.pdf", `dist${Object.keys(paraBaixar).find((e) => e.endsWith(".testes.md")).replace(".testes.md", ".pdf")}`);
} finally {
  await servidor.close();
}
