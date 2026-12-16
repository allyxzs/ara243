package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha o medidor de notificações da demo: barras por
// conversa contra o limite diário. Determinístico byte a byte.
func GraficoSVG() string {
	d := Demo()
	cores := map[string]string{
		"saturada": "#fb7185", "atencao": "#facc15", "moderada": "#2dd4bf",
		"tranquila": "#5eead4", "silenciada": "#64748b",
	}
	var b strings.Builder
	altura := 120 + len(d.Conversas)*42 + 30
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" "+
		"viewBox=\"0 0 760 %d\" font-family=\"Arial, sans-serif\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" fill=\"#062a2e\"/>\n", altura)
	b.WriteString("<text x=\"40\" y=\"46\" font-size=\"23\" font-weight=\"bold\" fill=\"#ffffff\">" +
		"ARA 243 — Chats Saudáveis</text>\n")
	fmt.Fprintf(&b, "<text x=\"40\" y=\"76\" font-size=\"15\" fill=\"#99e5dd\">demo local: %d "+
		"notificações/dia para um limite de %d (%d%%) · bem-estar %d/100</text>\n",
		d.TotalNotificacoesDia, d.LimiteNotificacoesDia, d.CargaTotalPct, d.IndiceBemEstar)
	y := 104
	for _, c := range d.Conversas {
		largura := c.NotificacoesDia * 360 / max(1, d.LimiteNotificacoesDia)
		if largura > 430 {
			largura = 430
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"14\" fill=\"#e6fffb\">%s</text>",
			y+15, html.EscapeString(c.Nome))
		fmt.Fprintf(&b, "<rect x=\"230\" y=\"%d\" width=\"%d\" height=\"20\" rx=\"10\" fill=\"%s\"/>",
			y, largura, cores[c.Nivel])
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"14\" fill=\"#e6fffb\">%d/dia · %s</text>\n",
			242+largura, y+15, c.NotificacoesDia, c.Nivel)
		y += 42
	}
	// linha do limite
	fmt.Fprintf(&b, "<line x1=\"590\" y1=\"96\" x2=\"590\" y2=\"%d\" stroke=\"#facc15\" "+
		"stroke-width=\"2\" stroke-dasharray=\"6 5\"/>\n", y-18)
	fmt.Fprintf(&b, "<text x=\"596\" y=\"112\" font-size=\"13\" fill=\"#facc15\">limite %d</text>\n",
		d.LimiteNotificacoesDia)
	b.WriteString("</svg>\n")
	return b.String()
}
