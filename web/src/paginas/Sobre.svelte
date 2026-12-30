<script>
  import Externo from "../Externo.svelte";
  import Icone from "../Icone.svelte";
  import { fonte } from "../conhecimento/temas.js";
  import { REPOSITORIO } from "../enderecos.js";

  const externos = /** @type {const} */ ([
    ["lista", "Todas as referências", "A literatura que o motor usa", `${REPOSITORIO}/blob/main/api/internal/catalogo/referencias.yaml`],
    ["monitor", "Usar no seu computador", "Como instalar e rodar", `${REPOSITORIO}#como-usar`],
    ["escudo", "WCAG 2.2", "A norma de acessibilidade do W3C", fonte("wcag22")],
  ]);
</script>

{#snippet cartao(icone, seta, nome, texto)}
  <span class="util-topo"><Icone nome={icone} tamanho={22} /><Icone nome={seta} tamanho={18} /></span>
  <strong>{nome}</strong><span class="util-texto">{texto}</span>
{/snippet}

<div class="titulo">
  <h1>Sobre</h1>
  <p>Um projeto aberto para cuidar de interfaces.</p>
</div>

<div class="dupla corrido">
  <section class="painel" aria-labelledby="projeto">
    <h2 id="projeto">O projeto</h2>
    <p>O Bem-te-UI mede uma interface e mostra o que pode melhorar: o local exato, o valor encontrado e o esperado. É gratuito, tem código aberto e licença MIT.</p>
    <p>Criado por Lucas Lemos Pinheiro.</p>
  </section>
  <section class="painel" aria-labelledby="origem">
    <h2 id="origem">De onde veio</h2>
    <p>Este pássaro aprendeu a olhar com os livros. O gosto por olhar veio antes, nas aulas do Prof. Dr. <Externo href="https://lesandrop.github.io/site/">Lesandro Ponciano</Externo>, no curso de Sistemas de Informação da PUC Minas.</p>
  </section>
</div>

<section aria-labelledby="uteis">
  <h2 id="uteis">Links úteis</h2>
  <ul class="uteis">
    <li><a class="painel" href="/conhecimento/">{@render cartao("livro", "seta", "Base de conhecimento", "O que cada categoria avalia")}</a></li>
    {#each externos as [icone, nome, texto, endereco]}
      <li><Externo class="painel" href={endereco}>{@render cartao(icone, "externo", nome, texto)}</Externo></li>
    {/each}
  </ul>
</section>
