package avaliacao

import (
	"encoding/json"
	"fmt"

	"github.com/lukelemosp/bem-te-ui/api/internal/modelo"
	"github.com/lukelemosp/bem-te-ui/api/internal/navegador"
)

// js devolve o texto como literal seguro de JavaScript. O conteúdo vem da página avaliada.
func js(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// planejar monta testes para o que a medição automática não conclui.
func planejar(inv navegador.Inventario, vs []modelo.Verificacao) []modelo.Teste {
	var ts []modelo.Teste
	add := func(t modelo.Teste) {
		t.ID = fmt.Sprintf("TST-%02d", len(ts)+1)
		ts = append(ts, t)
	}
	add(modelo.Teste{
		Titulo: "Percorrer a página só com o teclado", Como: "playwright", Criterio: "WCAG 2.1.2 e 2.4.3, nível A",
		Motivo:   "A ferramenta confere se o foco aparece, mas não se a ordem faz sentido.",
		Passos:   []string{"Abra a página.", "Pressione Tab até o fim e observe a ordem.", "Volte com Shift+Tab."},
		Esperado: "O foco segue a ordem de leitura e nunca fica preso.",
		Codigo: `const vistos = new Set<string>();
for (let i = 0; i < 100; i++) {
  await page.keyboard.press("Tab");
  const atual = await page.evaluate(() => {
    const e = document.activeElement;
    if (!e || e === document.body) return "";
    return [...document.querySelectorAll("*")].indexOf(e) + "";
  });
  if (!atual || vistos.has(atual)) break;
  vistos.add(atual);
}
const total = await page.locator("a[href]:visible, button:visible:enabled").count();
if (total > 1) expect(vistos.size, "o foco ficou preso").toBeGreaterThan(1);`,
	})
	add(modelo.Teste{
		Titulo: "Ampliar o texto para 200%", Como: "pessoa", Criterio: "WCAG 1.4.4, nível AA",
		Motivo:   "Só olhando dá para saber se algo importante foi cortado ou coberto.",
		Passos:   []string{"Abra a página em um computador.", "Aumente o zoom do navegador para 200%.", "Percorra a página inteira."},
		Esperado: "Todo o conteúdo continua legível e utilizável.",
	})
	add(modelo.Teste{
		Titulo: "Ouvir a página com um leitor de tela", Como: "pessoa", Criterio: "WCAG 1.3.1, 1.3.2 e 4.1.2, nível A",
		Motivo:   "O código pode estar correto e, ainda assim, soar confuso.",
		Passos:   []string{"Ative o NVDA, o VoiceOver ou o TalkBack.", "Navegue por títulos, links e controles.", "Tente concluir a tarefa principal."},
		Esperado: "A pessoa entende onde está, o que cada controle faz e o que aconteceu após cada ação.",
	})
	if inv.Expansivel != "" {
		add(modelo.Teste{
			Titulo: "Abrir e fechar um conteúdo expansível", Como: "playwright", Criterio: "WCAG 4.1.2, nível A; heurística 3",
			Motivo:   "A avaliação só observa a página: não clica nos controles.",
			Passos:   []string{"Clique no controle que abre o conteúdo.", "Confira se o conteúdo aparece.", "Pressione Esc."},
			Esperado: "O estado do controle muda ao abrir, e há um jeito simples de fechar.",
			Codigo: `const controle = page.getByRole("button", { name: ` + js(inv.Expansivel) + ` }).first();
await controle.click();
await expect(controle).toHaveAttribute("aria-expanded", "true");`,
		})
	}
	if inv.Formularios > 0 {
		t := modelo.Teste{
			Titulo: "Enviar o formulário com erros", Como: "pessoa", Criterio: "WCAG 3.3.1 e 3.3.3; heurística 9",
			Motivo:   "A ferramenta não envia formulários, para não alterar dados.",
			Passos:   []string{"Em um ambiente de testes, deixe campos obrigatórios vazios.", "Envie o formulário.", "Leia as mensagens exibidas."},
			Esperado: "Cada erro aponta o campo, explica o problema e diz como corrigir. O que já foi preenchido permanece.",
		}
		if inv.Obrigatorios > 0 && inv.Enviar != "" {
			t.Como, t.Desativado = "playwright", true
			t.Codigo = `await page.getByRole("button", { name: ` + js(inv.Enviar) + ` }).first().click();
await expect(page.locator(":invalid, [aria-invalid=true]").first()).toBeVisible();`
		}
		add(t)
	}
	if inv.Imagens > 0 {
		add(modelo.Teste{
			Titulo: "Conferir os textos alternativos", Como: "pessoa", Criterio: "WCAG 1.1.1, nível A",
			Motivo:   "A ferramenta vê que o texto existe, mas não se ele descreve a imagem.",
			Passos:   []string{"Liste as imagens com texto alternativo.", "Compare cada texto com o papel da imagem na página."},
			Esperado: "O texto comunica o mesmo que a imagem.",
		})
	}
	if inv.Midia > 0 {
		add(modelo.Teste{
			Titulo: "Conferir legendas e controles de mídia", Como: "pessoa", Criterio: "WCAG 1.2.2, nível A, e 1.2.5, nível AA",
			Motivo:   "O conteúdo de vídeos e áudios não é avaliado.",
			Passos:   []string{"Reproduza cada mídia sem som.", "Confira legendas, pausa e volume."},
			Esperado: "O conteúdo é compreendido sem som, e a pessoa controla a reprodução.",
		})
	}
	if inv.IconesSemTexto > 0 {
		add(modelo.Teste{
			Titulo: "Perguntar o que cada ícone significa", Como: "usuarios", Criterio: "Engenharia semiótica; heurística 6",
			Motivo:   "Só quem usa pode dizer se o ícone comunica o que se pretendia.",
			Passos:   []string{"Mostre os ícones sem texto a algumas pessoas.", "Pergunte o que esperam que aconteça ao tocar em cada um."},
			Esperado: "A interpretação das pessoas coincide com a função do ícone.",
		})
	}
	if inv.Senha {
		add(modelo.Teste{
			Titulo: "Entrar e recuperar o acesso", Como: "pessoa", Criterio: "WCAG 3.3.8, nível AA; heurística 9",
			Motivo:   "A página pede senha, e o fluxo de acesso não foi percorrido.",
			Passos:   []string{"Use uma conta de teste.", "Entre colando a senha ou usando um gerenciador.", "Erre a senha e tente recuperá-la."},
			Esperado: "É possível colar a senha, e a mensagem de erro mostra o próximo passo.",
		})
	}
	for _, v := range vs {
		if v.Situacao == modelo.Inconclusiva {
			add(modelo.Teste{
				Titulo: "Confirmar: " + v.Positivo, Como: "pessoa", Criterio: v.Criterio,
				Motivo:   "A verificação " + v.ID + " não chegou a uma conclusão automática.",
				Passos:   []string{"Abra a página nas telas avaliadas.", "Confira o critério nos elementos relacionados."},
				Esperado: v.Aceite,
			})
		}
	}
	add(modelo.Teste{
		Titulo: "Fazer uma inspeção semiótica", Como: "pessoa", Criterio: "Método de inspeção semiótica",
		Motivo: "Entender o que a interface comunica exige interpretação.",
		Passos: []string{
			"Defina quem usa, com que objetivo e que parte será examinada.",
			"Leia ajudas, avisos e mensagens de erro. Escreva o que eles dizem sobre para quem é o sistema, para que serve e como usar.",
			"Repita com o que aparece parado na tela: textos, ícones e disposição.",
			"Repita com o que só se percebe ao interagir: mudanças, respostas e transições.",
			"Compare as três mensagens e procure contradições, repetições e lacunas.",
			"Conclua se a interface comunica bem o que pretende e a quem.",
		},
		Esperado: "As três mensagens são coerentes entre si e com a intenção de quem projetou.",
	})
	add(modelo.Teste{
		Titulo: "Fazer um percurso cognitivo", Como: "pessoa", Criterio: "Percurso cognitivo",
		Motivo: "Depende de conhecer a tarefa e quem vai realizá-la.",
		Passos: []string{
			"Descreva quem vai usar e o que essa pessoa já sabe.",
			"Escolha uma tarefa representativa e liste as ações para concluí-la.",
			"Em cada ação, pergunte: a pessoa vai tentar chegar a esse resultado? Vai notar que a ação certa está disponível? Vai associá-la ao que quer? Depois de agir, vai perceber que avançou?",
			"Justifique cada resposta com o que aparece na tela. Onde não houver justificativa, há um problema.",
		},
		Esperado: "As quatro respostas são “sim” em todas as ações, com uma justificativa plausível.",
	})
	add(modelo.Teste{
		Titulo: "Observar pessoas usando a interface", Como: "usuarios", Criterio: "Teste de usabilidade; SUS; avaliação de comunicabilidade",
		Motivo: "Nenhuma medição automática substitui observar quem usa.",
		Passos: []string{
			"Convide pessoas do público real. Cinco por rodada é um bom começo, mas problemas raros podem escapar: corrija e teste de novo.",
			"Explique o estudo, diga que o teste é da interface, e não da pessoa, e peça o consentimento dela.",
			"Faça antes um teste-piloto com alguém de fora da equipe.",
			"Peça que realize tarefas reais, sem conduzir nem ajudar. Pensar em voz alta revela os motivos, mas não meça o tempo nesse caso.",
			"Se a pessoa permitir, grave a tela para rever o uso depois.",
			"Anote os momentos em que a comunicação falha, como “Cadê?”, “E agora?” e “O que é isto?”.",
			"Ao final, aplique o SUS. A média costuma ficar perto de 68, e o resultado não é uma porcentagem.",
		},
		Esperado: "As pessoas concluem as tarefas, e as dificuldades viram melhorias.",
	})
	return ts
}
