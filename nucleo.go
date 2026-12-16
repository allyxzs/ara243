package main

// Núcleo do ARA 243 — Chats Saudáveis.
// Etiqueta, limites e bem-estar em mensageiros, 100% local: mede o
// volume de notificações por conversa contra um limite diário que o
// próprio usuário define, recomenda silenciar/resumir/manter e sinaliza
// amostras de mensagens (caixa alta, textão, madrugada, @todos, segredo
// mascarado). Nenhum mensageiro é acessado; é um retrato offline dos
// números que o usuário fornece. Não é diagnóstico de saúde.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

const versao = "1.0.0"

type ConversaEntrada struct {
	Nome             string `json:"nome"`
	Tipo             string `json:"tipo"`
	Participantes    int    `json:"participantes"`
	MensagensDia     int    `json:"mensagens_dia"`
	NotificacoesDia  int    `json:"notificacoes_dia"`
	Silenciada       bool   `json:"silenciada"`
	HorarioSilencio  string `json:"horario_silencio"`
}

type AmostraEntrada struct {
	Conversa string `json:"conversa"`
	Autor    string `json:"autor"`
	Texto    string `json:"texto"`
	Hora     string `json:"hora"`
}

type Entrada struct {
	LimiteNotificacoesDia int               `json:"limite_notificacoes_dia"`
	Conversas             []ConversaEntrada `json:"conversas"`
	Amostras              []AmostraEntrada  `json:"amostras"`
}

type ConversaAnalisada struct {
	Nome            string `json:"nome"`
	Tipo            string `json:"tipo"`
	Participantes   int    `json:"participantes"`
	MensagensDia    int    `json:"mensagens_dia"`
	NotificacoesDia int    `json:"notificacoes_dia"`
	Silenciada      bool   `json:"silenciada"`
	HorarioSilencio string `json:"horario_silencio,omitempty"`
	CargaPct        int    `json:"carga_pct"`
	Nivel           string `json:"nivel"`
	Recomendacao    string `json:"recomendacao"`
}

type AmostraSinalizada struct {
	Conversa string   `json:"conversa"`
	Autor    string   `json:"autor"`
	Texto    string   `json:"texto"`
	Hora     string   `json:"hora"`
	Motivos  []string `json:"motivos"`
}

type Resultado struct {
	SimulacaoLocal        bool                `json:"simulacao_local"`
	LimiteNotificacoesDia int                 `json:"limite_notificacoes_dia"`
	TotalNotificacoesDia  int                 `json:"total_notificacoes_dia"`
	TotalMensagensDia     int                 `json:"total_mensagens_dia"`
	CargaTotalPct         int                 `json:"carga_total_pct"`
	Conversas             []ConversaAnalisada `json:"conversas"`
	Saturadas             int                 `json:"conversas_saturadas"`
	AmostrasSinalizadas   []AmostraSinalizada `json:"amostras_sinalizadas"`
	TotalAmostras         int                 `json:"total_amostras"`
	IndiceBemEstar        int                 `json:"indice_bem_estar"`
	Recomendacoes         []string            `json:"recomendacoes"`
	Nota                  string              `json:"nota"`
}

var (
	reSegredo = regexp.MustCompile(`(?i)\b(token|senha|password|api[_-]?key|segredo)\s*=\s*\S+`)
	reBearer  = regexp.MustCompile(`(?i)\bBearer\s+\S+`)
	reEmail   = regexp.MustCompile(`\b([\w.+-])[\w.+-]*@([\w-]+\.[\w.-]+)`)
	reNumero  = regexp.MustCompile(`\b\d[\d .-]{7,}\d\b`)
	reHora    = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

// Mascarar esconde segredos antes de qualquer saída.
func Mascarar(texto string) string {
	texto = reSegredo.ReplaceAllString(texto, "$1=••••")
	texto = reBearer.ReplaceAllString(texto, "Bearer ••••")
	texto = reEmail.ReplaceAllString(texto, "$1•••@$2")
	texto = reNumero.ReplaceAllStringFunc(texto, func(m string) string {
		digitos := strings.Map(func(r rune) rune {
			if unicode.IsDigit(r) {
				return r
			}
			return -1
		}, m)
		if len(digitos) >= 4 {
			return "••••" + digitos[len(digitos)-4:]
		}
		return "••••"
	})
	return texto
}

func nivelDaCarga(cargaPct int, silenciada bool) (string, string) {
	switch {
	case silenciada:
		return "silenciada", "manter silenciada e ler em lote, no seu horário"
	case cargaPct >= 100:
		return "saturada", "silenciar ou ativar resumo diário: sozinha ela estoura seu limite"
	case cargaPct >= 50:
		return "atencao", "considerar silenciar nos horários de foco"
	case cargaPct >= 20:
		return "moderada", "manter, revisando se crescer"
	default:
		return "tranquila", "manter como está"
	}
}

func motivosDaAmostra(a AmostraEntrada) []string {
	motivos := []string{}
	texto := a.Texto
	letras, maiusculas := 0, 0
	for _, r := range texto {
		if unicode.IsLetter(r) {
			letras++
			if unicode.IsUpper(r) {
				maiusculas++
			}
		}
	}
	if letras >= 10 && float64(maiusculas)/float64(letras) > 0.7 {
		motivos = append(motivos, "caixa_alta")
	}
	if len([]rune(texto)) > 400 {
		motivos = append(motivos, "textao")
	}
	baixo := strings.ToLower(texto)
	if strings.Contains(baixo, "@todos") || strings.Contains(baixo, "@all") ||
		strings.Contains(baixo, "@everyone") {
		motivos = append(motivos, "mencao_geral")
	}
	if reSegredo.MatchString(texto) || reBearer.MatchString(texto) {
		motivos = append(motivos, "segredo_exposto")
	}
	if reHora.MatchString(a.Hora) {
		hora := int(a.Hora[0]-'0')*10 + int(a.Hora[1]-'0')
		if hora >= 23 || hora < 6 {
			motivos = append(motivos, "madrugada")
		}
	}
	return motivos
}

// Analisar valida a entrada e produz o retrato de bem-estar.
func Analisar(dados []byte) (Resultado, error) {
	var entrada Entrada
	if err := json.Unmarshal(dados, &entrada); err != nil {
		return Resultado{}, fmt.Errorf("JSON inválido: %w", err)
	}
	if entrada.LimiteNotificacoesDia <= 0 {
		return Resultado{}, fmt.Errorf("limite_notificacoes_dia precisa ser maior que zero")
	}
	if len(entrada.Conversas) == 0 {
		return Resultado{}, fmt.Errorf("informe ao menos uma conversa em 'conversas'")
	}
	res := Resultado{
		SimulacaoLocal:        true,
		LimiteNotificacoesDia: entrada.LimiteNotificacoesDia,
		TotalAmostras:         len(entrada.Amostras),
		Nota: "retrato local dos números que você forneceu; nenhum mensageiro " +
			"foi acessado e isto não é diagnóstico de saúde",
	}
	for i, c := range entrada.Conversas {
		if strings.TrimSpace(c.Nome) == "" {
			return Resultado{}, fmt.Errorf("conversa %d sem nome", i+1)
		}
		if c.MensagensDia < 0 || c.NotificacoesDia < 0 || c.Participantes < 0 {
			return Resultado{}, fmt.Errorf("conversa %q com número negativo", c.Nome)
		}
		carga := c.NotificacoesDia * 100 / entrada.LimiteNotificacoesDia
		nivel, recomendacao := nivelDaCarga(carga, c.Silenciada)
		if nivel == "saturada" {
			res.Saturadas++
		}
		res.TotalNotificacoesDia += c.NotificacoesDia
		res.TotalMensagensDia += c.MensagensDia
		res.Conversas = append(res.Conversas, ConversaAnalisada{
			Nome: Mascarar(c.Nome), Tipo: c.Tipo, Participantes: c.Participantes,
			MensagensDia: c.MensagensDia, NotificacoesDia: c.NotificacoesDia,
			Silenciada: c.Silenciada, HorarioSilencio: c.HorarioSilencio,
			CargaPct: carga, Nivel: nivel, Recomendacao: recomendacao,
		})
	}
	sort.Slice(res.Conversas, func(i, j int) bool {
		if res.Conversas[i].NotificacoesDia != res.Conversas[j].NotificacoesDia {
			return res.Conversas[i].NotificacoesDia > res.Conversas[j].NotificacoesDia
		}
		return res.Conversas[i].Nome < res.Conversas[j].Nome
	})
	res.CargaTotalPct = res.TotalNotificacoesDia * 100 / entrada.LimiteNotificacoesDia
	for _, a := range entrada.Amostras {
		if motivos := motivosDaAmostra(a); len(motivos) > 0 {
			res.AmostrasSinalizadas = append(res.AmostrasSinalizadas, AmostraSinalizada{
				Conversa: Mascarar(a.Conversa), Autor: Mascarar(a.Autor),
				Texto: Mascarar(a.Texto), Hora: a.Hora, Motivos: motivos,
			})
		}
	}
	if res.AmostrasSinalizadas == nil {
		res.AmostrasSinalizadas = []AmostraSinalizada{}
	}
	indice := 100
	if res.CargaTotalPct > 100 {
		indice -= min(40, (res.CargaTotalPct-100)/5)
	}
	indice -= res.Saturadas * 10
	indice -= len(res.AmostrasSinalizadas) * 3
	semSilencio := 0
	for _, c := range res.Conversas {
		if !c.Silenciada && c.HorarioSilencio == "" && c.CargaPct >= 50 {
			semSilencio++
		}
	}
	indice -= semSilencio * 5
	res.IndiceBemEstar = max(0, indice)
	if res.Saturadas > 0 {
		res.Recomendacoes = append(res.Recomendacoes, fmt.Sprintf(
			"%d conversa(s) saturada(s): silencie ou resuma as do topo da lista", res.Saturadas))
	}
	if res.CargaTotalPct > 100 {
		res.Recomendacoes = append(res.Recomendacoes, fmt.Sprintf(
			"você recebe %d%% do seu limite diário de notificações", res.CargaTotalPct))
	}
	if semSilencio > 0 {
		res.Recomendacoes = append(res.Recomendacoes,
			"defina horário de silêncio (ex.: 22:00-07:00) nas conversas pesadas")
	}
	if len(res.AmostrasSinalizadas) > 0 {
		res.Recomendacoes = append(res.Recomendacoes,
			"combine etiqueta no grupo: sem @todos por qualquer coisa e nada de madrugada")
	}
	if len(res.Recomendacoes) == 0 {
		res.Recomendacoes = append(res.Recomendacoes,
			"volume sob controle: mantenha os limites atuais")
	}
	return res, nil
}

const demoJSON = `{
  "limite_notificacoes_dia": 60,
  "conversas": [
    {"nome":"Família","tipo":"grupo","participantes":14,"mensagens_dia":86,"notificacoes_dia":34,"silenciada":false,"horario_silencio":"22:00-07:00"},
    {"nome":"Trabalho — geral","tipo":"trabalho","participantes":48,"mensagens_dia":210,"notificacoes_dia":72,"silenciada":false,"horario_silencio":""},
    {"nome":"Condomínio","tipo":"grupo","participantes":120,"mensagens_dia":64,"notificacoes_dia":41,"silenciada":false,"horario_silencio":""},
    {"nome":"Ana (pessoal)","tipo":"pessoal","participantes":2,"mensagens_dia":22,"notificacoes_dia":18,"silenciada":false,"horario_silencio":""},
    {"nome":"Promoções da loja","tipo":"grupo","participantes":300,"mensagens_dia":40,"notificacoes_dia":0,"silenciada":true,"horario_silencio":"sempre"}
  ],
  "amostras": [
    {"conversa":"Trabalho — geral","autor":"chefe","texto":"@todos reunião adiantada para agora","hora":"09:12"},
    {"conversa":"Condomínio","autor":"vizinho","texto":"ALGUÉM VIU MEU PACOTE NA PORTARIA???","hora":"18:40"},
    {"conversa":"Família","autor":"primo","texto":"acorda gente, olha esse vídeo","hora":"02:17"},
    {"conversa":"Ana (pessoal)","autor":"ana","texto":"te mando a senha=segredo456 do wifi","hora":"20:05"},
    {"conversa":"Família","autor":"mãe","texto":"Almoço domingo ao meio-dia, traz a sobremesa!","hora":"11:30"}
  ]
}`

// Demo é o retrato determinístico embutido (simulação local).
func Demo() Resultado {
	res, err := Analisar([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return res
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
