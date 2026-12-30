// Mostra as notas de um relatório em JSON e falha se alguma for menor que 100. Uso: node conferir.mjs <página> <pasta>
import { readFileSync, readdirSync } from "node:fs";

const [pagina, pasta] = process.argv.slice(2);
const arquivo = readdirSync(pasta).find((nome) => nome.endsWith(".json"));
const relatorio = JSON.parse(readFileSync(`${pasta}/${arquivo}`, "utf8"));
const medidas = relatorio.categorias.filter((c) => typeof c.nota === "number");
console.log(`/${pagina}`, medidas.map((c) => `${c.id} ${c.nota}`).join(", "));
if (!medidas.length) throw new Error("Nenhuma categoria foi medida.");
if (medidas.some((c) => c.nota < 100)) {
  for (const v of relatorio.verificacoes.filter((v) => v.situacao === "reprovada")) {
    console.error(`  ${v.id} ${v.titulo}`);
    for (const o of v.ocorrencias ?? []) console.error(`    ${o.seletor}: ${o.medido}`);
  }
  process.exitCode = 1;
}
