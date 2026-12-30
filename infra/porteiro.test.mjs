// Testa a função do CloudFront que está em site.yml. Uso: node --test infra/porteiro.test.mjs
import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash, createHmac } from "node:crypto";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";

const modelo = readFileSync(new URL("site.yml", import.meta.url), "utf8");
const codigo = modelo.match(/FunctionCode: !Sub \|\n([\s\S]*?)\n\n  Distribuicao:/)[1].replace(/^ {8}/gm, "");
const CHAVE = "c".repeat(64);
const credencial = (texto) => Buffer.from(texto).toString("base64");
const HASH = createHash("sha256").update(credencial("ninho:senha-de-teste")).digest("hex");

export function criar(hash = HASH, chave = CHAVE) {
  const pronto = codigo.replaceAll("${Dominio}", "exemplo.com").replaceAll("${AcessoHash}", hash).replaceAll("${AcessoChave}", chave);
  assert.ok(!pronto.includes("${"), "sobrou um parâmetro sem valor");
  assert.ok(Buffer.byteLength(pronto) < 10240, "a função passa do limite de 10 KB");
  return new Function("require", `${pronto}\nreturn handler;`)(createRequire(import.meta.url));
}
const pedir = (handler, uri, { cookie, authorization, host = "exemplo.com", querystring = {} } = {}) =>
  handler({ request: { uri, method: "GET", querystring, cookies: cookie ? { "__Host-ninho": { value: cookie } } : {},
    headers: { host: { value: host }, ...(authorization && { authorization: { value: authorization } }) } } });
const assinar = (fim, chave = CHAVE) => `${fim}.${createHmac("sha256", chave).update(String(fim)).digest("hex")}`;
const agora = () => Math.floor(Date.now() / 1000);
const porteiro = criar();

test("sem cookie, só a página provisória", () => {
  for (const [uri, esperado] of [["/", "/em-breve/index.html"], ["/passaro.js", "/em-breve/passaro.js"], ["/entrar/", "/em-breve/entrar/index.html"],
    ["/site/index.html", "/em-breve/site/index.html"], ["/site/assets/a.js", "/em-breve/site/assets/a.js"], ["/sobre/", "/em-breve/sobre/index.html"]])
    assert.equal(pedir(porteiro, uri).uri, esperado);
});
test("caminhos que tentam sair da pasta são recusados", () => {
  for (const uri of ["/../site/index.html", "/%2e%2e/site/index.html", "/%2E./site/", "/a%2f..%2fsite/", "//mal.com", "/\\mal.com", "/%5cmal.com"])
    assert.equal(pedir(porteiro, uri).statusCode, 400, uri);
});
test("o login certo cria uma sessão de 12 h", () => {
  const r = pedir(porteiro, "/entrar/sessao", { authorization: `Basic ${credencial("ninho:senha-de-teste")}` });
  assert.equal(r.statusCode, 204);
  assert.equal(r.headers["cache-control"].value, "no-store");
  const c = r.cookies["__Host-ninho"];
  assert.equal(c.attributes, "Path=/; Max-Age=43200; HttpOnly; Secure; SameSite=Strict");
  assert.equal(pedir(porteiro, "/", { cookie: c.value }).uri, "/site/index.html");
  assert.equal(pedir(porteiro, "/sobre/", { cookie: c.value }).uri, "/site/sobre/index.html");
  assert.equal(pedir(porteiro, "/entrar/", { cookie: c.value }).uri, "/em-breve/entrar/index.html");
});
test("o login errado é recusado e não cria cookie", () => {
  for (const authorization of [undefined, "", "Basic ", `Basic ${credencial("ninho:errada")}`, `Basic ${credencial("outro:senha-de-teste")}`, `Bearer ${credencial("ninho:senha-de-teste")}`, `Basic ${HASH}`]) {
    const r = pedir(porteiro, "/entrar/sessao", { authorization });
    assert.equal(r.statusCode, 401);
    assert.equal(r.cookies, undefined);
  }
});
test("cookie vencido, alterado ou de outra chave não vale", () => {
  const bom = assinar(agora() + 60);
  assert.equal(pedir(porteiro, "/", { cookie: bom }).uri, "/site/index.html");
  for (const cookie of [assinar(agora() - 1), assinar(agora() + 60, "d".repeat(64)), bom.replace(/^\d+/, String(agora() + 999)), bom.slice(0, -1), `${bom}.x`, "", "x.y", ".", assinar("")])
    assert.equal(pedir(porteiro, "/", { cookie }).uri, "/em-breve/index.html", cookie);
});
test("sem senha configurada, ninguém entra", () => {
  for (const vazio of [criar("", ""), criar("", CHAVE), criar(HASH, "")]) {
    assert.equal(pedir(vazio, "/entrar/sessao", { authorization: `Basic ${credencial("ninho:senha-de-teste")}` }).statusCode, 401);
    assert.equal(pedir(vazio, "/", { cookie: assinar(agora() + 60, "") }).uri, "/em-breve/index.html");
  }
});
test("sair apaga o cookie", () => {
  const r = pedir(porteiro, "/sair", { cookie: assinar(agora() + 60) });
  assert.equal(r.headers.location.value, "https://exemplo.com/");
  assert.match(r.cookies["__Host-ninho"].attributes, /Max-Age=0;/);
});
test("completa a barra e leva outros domínios ao principal", () => {
  assert.equal(pedir(porteiro, "/sobre").headers.location.value, "https://exemplo.com/sobre/");
  const r = pedir(porteiro, "/a", { host: "antigo.com", querystring: { x: { value: "1", multiValue: [{ value: "1" }, { value: "2" }] }, y: { value: "" } } });
  assert.deepEqual([r.statusCode, r.headers.location.value], [301, "https://exemplo.com/a?x=1&x=2&y"]);
});
