// Package navegador abre a página em um Chromium descartável e coleta as medições.
package navegador

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	cdpruntime "github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"

	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"github.com/lukelemosp/bem-te-ui/api/internal/rede"
)

//go:embed recursos/axe/axe.min.js
var axeJS string

//go:embed recursos/axe/pt_BR.json
var axeIdioma string

// Traduções que ainda faltam no arquivo oficial do axe-core.
//
//go:embed recursos/traducoes.json
var traducoes string

//go:embed recursos/coletor.js
var coletorJS string

const maxFoco = 60

// Falha é um elemento apontado pelo coletor.
type Falha struct {
	Seletor, Trecho, Medido, Esperado string
}

// Medicao é o resultado bruto de uma regra do projeto em uma tela.
type Medicao struct {
	Aplicavel    bool
	Inconclusivo bool
	Total        int
	Quantas      int
	Falhas       []Falha
	Erro         string
}

// NoAxe é um elemento apontado pelo axe-core.
type NoAxe struct {
	Alvo   string `json:"alvo"`
	HTML   string `json:"html"`
	Resumo string `json:"resumo"`
	Dados  string `json:"dados"`
}

// RegraAxe é o resultado de uma regra do axe-core em uma tela.
type RegraAxe struct {
	ID      string   `json:"id"`
	Tags    []string `json:"tags"`
	Titulo  string   `json:"titulo"`
	Descr   string   `json:"descr"`
	Impacto string   `json:"impacto"`
	Tipo    string   `json:"tipo"` // passes, violations ou incomplete
	Quantos int      `json:"quantos"`
	Nos     []NoAxe  `json:"nos"`
}

// Inventario descreve o que existe na página, para montar o plano de testes.
type Inventario struct {
	Titulo, Idioma                            string
	Formularios, Obrigatorios, Midia, Quadros int
	Imagens, IconesSemTexto                   int
	Senha                                     bool
	Expansivel, Enviar                        string
}

// Coleta reúne o que foi medido em uma tela.
type Coleta struct {
	Tela       modelo.Tela
	Regras     map[string]Medicao
	Axe        []RegraAxe
	Inventario Inventario
}

// Resultado é a coleta de todas as telas.
type Resultado struct {
	URLFinal string
	Coletas  []Coleta
	Avisos   []string
}

// Opcoes da avaliação.
type Opcoes struct {
	PermitirRedeLocal bool // só a CLI usa
	Progresso         func(etapa string)
}

// Navegador é um Chromium em execução com o proxy de proteção.
type Navegador struct {
	ctx    context.Context
	fechar func()
	proxy  *rede.Proxy
}

func executavel() string {
	if p := os.Getenv("BEMTEUI_NAVEGADOR"); p != "" {
		return p
	}
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			for _, p := range []string{`Google\Chrome\Application\chrome.exe`, `Microsoft\Edge\Application\msedge.exe`} {
				if c := filepath.Join(base, p); base != "" {
					if _, err := os.Stat(c); err == nil {
						return c
					}
				}
			}
		}
	}
	return "" // o chromedp procura nos caminhos usuais
}

// Abrir inicia um navegador com perfil temporário, apagado ao fechar.
func Abrir(ctx context.Context, permitirLocal bool) (*Navegador, error) {
	proxy, err := rede.NovoProxy(permitirLocal, 80<<20)
	if err != nil {
		return nil, err
	}
	opts := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	opts = append(opts,
		chromedp.ProxyServer("http://"+proxy.Endereco),
		// Sem isto, o Chromium acessaria localhost diretamente, sem o proxy.
		chromedp.Flag("proxy-bypass-list", "<-loopback>"),
		chromedp.Flag("disable-quic", true),
		chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		// O que o navegador baixa por conta própria gastaria o limite de dados da avaliação.
		chromedp.Flag("disable-component-update", true),
		chromedp.Flag("disable-features", "Translate,BlinkGenPropertyTrees,OptimizationHints,OptimizationGuideModelDownloading"),
		chromedp.Flag("hide-scrollbars", true),
		chromedp.Flag("force-color-profile", "srgb"),
		chromedp.Flag("lang", "pt-BR"),
	)
	if p := executavel(); p != "" {
		opts = append(opts, chromedp.ExecPath(p))
	}
	if os.Getenv("BEMTEUI_SEM_SANDBOX") == "1" { // contêineres sem user namespaces, como a Lambda
		opts = append(opts, chromedp.NoSandbox, chromedp.Flag("disable-dev-shm-usage", true))
	}
	// Em uma máquina lenta ou fria, o Chrome pode levar mais de 30 s para responder.
	opts = append(opts, chromedp.WSURLReadTimeout(60*time.Second))
	actx, c1 := chromedp.NewExecAllocator(ctx, opts...)
	bctx, c2 := chromedp.NewContext(actx, chromedp.WithErrorf(func(string, ...any) {}))
	n := &Navegador{ctx: bctx, proxy: proxy, fechar: func() { c2(); c1(); proxy.Fechar() }}
	if err := chromedp.Do(bctx); err != nil {
		n.fechar()
		return nil, fmt.Errorf("não foi possível abrir o navegador: %w", err)
	}
	return n, nil
}

// Fechar encerra o navegador e apaga o perfil.
func (n *Navegador) Fechar() { n.fechar() }

var telas = []modelo.Tela{
	{Nome: "Desktop", Largura: 1440, Altura: 900},
	{Nome: "Celular", Largura: 390, Altura: 844},
	{Nome: "Desktop escuro", Largura: 1440, Altura: 900, Escuro: true},
}

// Coletar abre o endereço em cada tela e mede a página.
func (n *Navegador) Coletar(url string, op Opcoes) (*Resultado, error) {
	if op.Progresso == nil {
		op.Progresso = func(string) {}
	}
	r := &Resultado{}
	for _, t := range telas {
		op.Progresso("Avaliar em " + strings.ToLower(t.Nome))
		c, final, avisos, err := n.coletarTela(url, t)
		if err != nil {
			if len(r.Coletas) == 0 {
				return nil, err
			}
			op.Progresso(fmt.Sprintf("A tela %q falhou: %v", t.Nome, err))
			r.Avisos = append(r.Avisos, fmt.Sprintf("A tela %q não pôde ser avaliada.", t.Nome))
			continue
		}
		if r.URLFinal == "" {
			r.URLFinal = final
		}
		r.Coletas = append(r.Coletas, *c)
		for _, a := range avisos {
			if !contem(r.Avisos, a) {
				r.Avisos = append(r.Avisos, a)
			}
		}
	}
	if n.proxy.Bloqueios() > 0 {
		r.Avisos = append(r.Avisos, "A página tentou acessar endereços de rede interna, que foram bloqueados.")
	}
	return r, nil
}

func contem(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (n *Navegador) coletarTela(url string, t modelo.Tela) (*Coleta, string, []string, error) {
	// Um contexto de navegação por tela evita cookies e cache compartilhados.
	ctx, fechar, err := n.aba()
	defer fechar()
	if err != nil {
		return nil, "", nil, err
	}
	ctx, cancelar := context.WithTimeout(ctx, 60*time.Second)
	defer cancelar()

	if err := chromedp.Listen(ctx, func(ev any) {
		if _, ok := ev.(*page.EventJavascriptDialogOpening); ok {
			go chromedp.Call(ctx, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{}) //nolint:errcheck
		}
	}); err != nil {
		return nil, "", nil, err
	}
	movel := t.Largura < 600
	tema := "light"
	if t.Escuro {
		tema = "dark"
	}
	if err := chromedp.Do(ctx, tamanho(t.Largura, t.Altura, movel)); err != nil {
		return nil, "", nil, err
	}
	if _, err := chromedp.Call(ctx, emulation.SetFocusEmulationEnabled, emulation.SetFocusEmulationEnabledParams{Enabled: true}); err != nil {
		return nil, "", nil, err
	}
	if _, err := chromedp.Call(ctx, emulation.SetEmulatedMedia, emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{
		{Name: "prefers-color-scheme", Value: tema}, {Name: "prefers-reduced-motion", Value: "reduce"},
	}}); err != nil {
		return nil, "", nil, err
	}

	var avisos []string
	nctx, c := context.WithTimeout(ctx, 30*time.Second)
	resp, err := chromedp.RunResponse(nctx, chromedp.Navigate(url))
	c()
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, "", nil, errors.New("a página demorou demais para carregar")
		}
		return nil, "", nil, errors.New("não foi possível abrir o endereço")
	}
	if resp != nil {
		if resp.Status == 502 && n.proxy.Bloqueios() > 0 && resp.RemoteIPAddress == "127.0.0.1" {
			return nil, "", nil, rede.ErrBloqueado
		}
		if resp.Status >= 400 {
			return nil, "", nil, fmt.Errorf("a página respondeu com erro %d", resp.Status)
		}
		if !strings.Contains(resp.MimeType, "html") {
			return nil, "", nil, errors.New("o endereço não é uma página web")
		}
	}

	co := &Coleta{Tela: t}
	var final string
	// Percorre a página para carregar imagens e blocos que surgem com a rolagem.
	rolar := `(async()=>{const h=()=>Math.min(document.documentElement.scrollHeight,20000);for(let y=0;y<h();y+=innerHeight){scrollTo({top:y,behavior:"instant"});await new Promise(r=>setTimeout(r,60))}scrollTo({top:0,behavior:"instant"});await Promise.race([document.fonts.ready,new Promise(r=>setTimeout(r,3000))]);await new Promise(r=>setTimeout(r,400));return true})()`
	if final, err = esperar(ctx, 700*time.Millisecond); err != nil {
		return nil, "", nil, err
	}
	m, err := novoMundo(ctx)
	if err != nil {
		return nil, "", nil, err
	}
	if err := m.avaliar(rolar, nil); err != nil {
		// Um redirecionamento feito por JavaScript descarta o contexto: tenta mais uma vez.
		if final, err = esperar(ctx, 1500*time.Millisecond); err != nil {
			return nil, "", nil, err
		}
		if m, err = novoMundo(ctx); err != nil {
			return nil, "", nil, err
		}
		if err = m.avaliar(rolar, nil); err != nil {
			return nil, "", nil, err
		}
	}

	qualidade := int64(72)
	if foto, err := chromedp.Call(ctx, page.CaptureScreenshot, page.CaptureScreenshotParams{Format: page.CaptureScreenshotFormatJpeg, Quality: &qualidade}); err == nil {
		co.Tela.Captura = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(foto.Data)
	}

	if err := m.avaliar(axeJS+";axe.configure({locale:"+axeIdioma+"});axe.configure({locale:"+traducoes+"});true", nil); err != nil {
		return nil, "", nil, fmt.Errorf("axe: %w", err)
	}
	if err := m.avaliar(axeExecutar, &co.Axe); err != nil {
		return nil, "", nil, fmt.Errorf("axe: %w", err)
	}
	if err := m.avaliar(coletorJS+";true", nil); err != nil {
		return nil, "", nil, fmt.Errorf("coletor: %w", err)
	}
	var bruto struct {
		Regras     map[string]Medicao
		Inventario Inventario
	}
	if err := m.avaliar("bemteui.medir()", &bruto); err != nil {
		return nil, "", nil, fmt.Errorf("coletor: %w", err)
	}
	co.Regras, co.Inventario = bruto.Regras, bruto.Inventario
	if co.Inventario.Quadros > 0 {
		avisos = append(avisos, "O conteúdo de quadros incorporados (iframe) não foi avaliado.")
	}

	if t.Nome == "Desktop" {
		if med, err := focar(ctx, m); err == nil {
			co.Regras["A11Y-foco-visivel"] = med
		}
	}
	if movel {
		var med Medicao
		// Como em um computador com zoom de 400%, em que a meta viewport não tem efeito.
		err := chromedp.Do(ctx, tamanho(320, 800, false), chromedp.Sleep(400*time.Millisecond))
		if err == nil && m.avaliar("bemteui.reflow()", &med) == nil {
			co.Regras["A11Y-reflow"] = med
		}
	}
	return co, final, avisos, nil
}

const axeExecutar = `axe.run(document,{iframes:false,resultTypes:["violations","incomplete"],runOnly:["wcag2a","wcag2aa","wcag21a","wcag21aa","wcag22aa"],rules:{"target-size":{enabled:true}}}).then(r=>["violations","incomplete","passes"].flatMap(t=>r[t].map(x=>({id:x.id,tags:x.tags,titulo:x.help,descr:x.description,impacto:((axe._audit&&axe._audit.rules||[]).find(g=>g.id==x.id)||{}).impact||x.impact||"",tipo:t,quantos:x.nodes.length,nos:t=="passes"?[]:x.nodes.slice(0,20).map(n=>{const c=[...n.any,...n.all,...n.none].find(c=>c.data&&c.data.contrastRatio);return{alvo:n.target.flat().join(" ").slice(0,300),html:n.html.slice(0,200),resumo:[...n.any,...n.all,...n.none].map(c=>c.message).join(" ").slice(0,300),dados:c?c.data.contrastRatio+"|"+c.data.expectedContrastRatio+"|"+c.data.fgColor+"|"+c.data.bgColor:""}})}))))`

// focar percorre a página com a tecla Tab, como faria uma pessoa.
func focar(ctx context.Context, m *mundo) (Medicao, error) {
	var total int
	if err := m.avaliar("bemteui.prepararFoco()", &total); err != nil {
		return Medicao{}, err
	}
	med := Medicao{}
	vistos := map[string]bool{}
	for range min(total+2, maxFoco) {
		if err := chromedp.Do(ctx, chromedp.KeyEvent(kb.Tab)); err != nil {
			return med, err
		}
		var f struct {
			Fim, Ignorar, Visivel bool
			Seletor               string
			Falha                 Falha
		}
		if err := m.avaliar("bemteui.lerFoco()", &f); err != nil {
			return med, err
		}
		if f.Fim || (vistos[f.Seletor] && !f.Ignorar) {
			break
		}
		vistos[f.Seletor] = true
		if f.Ignorar {
			continue
		}
		med.Total++
		if !f.Visivel {
			med.Quantas++
			if len(med.Falhas) < 20 {
				med.Falhas = append(med.Falhas, f.Falha)
			}
		}
	}
	med.Aplicavel = med.Total > 0
	return med, nil
}

// mundo é um contexto de JavaScript isolado: a página não vê nem altera o que roda nele.
type mundo struct {
	ctx context.Context
	id  cdpruntime.ExecutionContextID
}

func novoMundo(ctx context.Context) (*mundo, error) {
	arv, err := chromedp.Call(ctx, page.GetFrameTree, cdp.Empty{})
	if err != nil {
		return nil, err
	}
	r, err := chromedp.Call(ctx, page.CreateIsolatedWorld, page.CreateIsolatedWorldParams{FrameID: arv.FrameTree.Frame.ID, WorldName: "bemteui"})
	return &mundo{ctx: ctx, id: r.ExecutionContextID}, err
}

func (m *mundo) avaliar(js string, saida any) error {
	sim := true
	r, err := chromedp.Call(m.ctx, cdpruntime.Evaluate, cdpruntime.EvaluateParams{Expression: js, ContextID: m.id, AwaitPromise: &sim, ReturnByValue: &sim})
	if err != nil {
		return err
	}
	if r.ExceptionDetails != nil {
		return errors.New(textoErro(r.ExceptionDetails))
	}
	if saida == nil {
		return nil
	}
	return json.Unmarshal(r.Result.Value, saida)
}

// aba cria uma aba com cookies e cache próprios, sem downloads.
func (n *Navegador) aba() (context.Context, context.CancelFunc, error) {
	ctx, fechar := chromedp.NewContext(n.ctx, chromedp.WithNewBrowserContext())
	if err := chromedp.Do(ctx); err != nil { // abre a aba antes de aplicar qualquer prazo
		return ctx, fechar, err
	}
	_, err := chromedp.CallBrowser(ctx, browser.SetDownloadBehavior, browser.SetDownloadBehaviorParams{
		Behavior: browser.SetDownloadBehaviorBehaviorDeny, BrowserContextID: chromedp.FromContext(ctx).BrowserContextID,
	})
	return ctx, fechar, err
}

func tamanho(largura, altura int, movel bool) chromedp.Action[chromedp.Void] {
	if movel {
		return chromedp.EmulateViewport(int64(largura), int64(altura), chromedp.EmulateMobile, chromedp.EmulateTouch)
	}
	return chromedp.EmulateViewport(int64(largura), int64(altura))
}

// esperar dá tempo para a página se acomodar e devolve o endereço atual.
func esperar(ctx context.Context, d time.Duration) (string, error) {
	if err := chromedp.Do(ctx, chromedp.Sleep(d)); err != nil {
		return "", err
	}
	return chromedp.Run(ctx, chromedp.Location())
}

// PDF imprime um HTML próprio, sem JavaScript e sem rede.
func (n *Navegador) PDF(html string) ([]byte, error) {
	ctx, fechar, err := n.aba()
	defer fechar()
	if err != nil {
		return nil, err
	}
	ctx, cancelar := context.WithTimeout(ctx, 40*time.Second)
	defer cancelar()
	if _, err := chromedp.Call(ctx, network.SetBlockedURLs, network.SetBlockedURLsParams{
		URLPatterns: []*network.BlockPattern{{URLPattern: "*://*:*/*", Block: true}},
	}); err != nil {
		return nil, err
	}
	if _, err := chromedp.Call(ctx, emulation.SetScriptExecutionDisabled, emulation.SetScriptExecutionDisabledParams{Value: true}); err != nil {
		return nil, err
	}
	arv, err := chromedp.Call(ctx, page.GetFrameTree, cdp.Empty{})
	if err != nil {
		return nil, err
	}
	if _, err := chromedp.Call(ctx, page.SetDocumentContent, page.SetDocumentContentParams{FrameID: arv.FrameTree.Frame.ID, HTML: html}); err != nil {
		return nil, err
	}
	return chromedp.Run(ctx, chromedp.PrintToPDF(chromedp.PDFPrintBackground(), func(p *page.PrintToPDFParams) {
		sim := true
		p.PreferCSSPageSize, p.GenerateTaggedPDF, p.GenerateDocumentOutline = &sim, &sim, &sim
	}))
}

func textoErro(e *cdpruntime.ExceptionDetails) string {
	if e.Exception != nil && e.Exception.Description != "" {
		return e.Exception.Description
	}
	return e.Text
}
