package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoValores(t *testing.T) {
	d := Demo()
	if d.TotalNotificacoesDia != 165 || d.TotalMensagensDia != 422 {
		t.Fatalf("totais inesperados: %+v", d)
	}
	if d.CargaTotalPct != 275 || d.Saturadas != 1 || d.IndiceBemEstar != 33 {
		t.Fatalf("carga/saturadas/índice: %d %d %d", d.CargaTotalPct, d.Saturadas, d.IndiceBemEstar)
	}
	if len(d.AmostrasSinalizadas) != 4 || d.TotalAmostras != 5 {
		t.Fatalf("amostras: %d de %d", len(d.AmostrasSinalizadas), d.TotalAmostras)
	}
	if !d.SimulacaoLocal {
		t.Fatal("demo precisa ser simulação local rotulada")
	}
}

func TestOrdenacaoENiveis(t *testing.T) {
	d := Demo()
	if d.Conversas[0].Nome != "Trabalho — geral" || d.Conversas[0].Nivel != "saturada" {
		t.Fatalf("topo inesperado: %+v", d.Conversas[0])
	}
	if d.Conversas[0].CargaPct != 120 {
		t.Fatalf("carga do topo: %d", d.Conversas[0].CargaPct)
	}
	ultima := d.Conversas[len(d.Conversas)-1]
	if ultima.Nivel != "silenciada" {
		t.Fatalf("última deveria estar silenciada: %+v", ultima)
	}
}

func TestMotivosDasAmostras(t *testing.T) {
	d := Demo()
	esperados := []string{"mencao_geral", "caixa_alta", "madrugada", "segredo_exposto"}
	for i, esperado := range esperados {
		achou := false
		for _, m := range d.AmostrasSinalizadas[i].Motivos {
			if m == esperado {
				achou = true
			}
		}
		if !achou {
			t.Fatalf("amostra %d sem motivo %s: %v", i, esperado, d.AmostrasSinalizadas[i].Motivos)
		}
	}
	longa := AmostraEntrada{Texto: strings.Repeat("oi ", 150), Hora: "10:00"}
	if motivos := motivosDaAmostra(longa); len(motivos) != 1 || motivos[0] != "textao" {
		t.Fatalf("textão não detectado: %v", motivos)
	}
}

func TestSegredoMascarado(t *testing.T) {
	saida, _ := json.Marshal(Demo())
	if strings.Contains(string(saida), "segredo456") {
		t.Fatalf("senha vazou: %s", saida)
	}
	if !strings.Contains(string(saida), "senha=••••") {
		t.Fatalf("máscara ausente: %s", saida)
	}
	if Mascarar("Bearer abc123 ok") != "Bearer •••• ok" {
		t.Fatal("Bearer não mascarado")
	}
}

func TestErrosDeEntrada(t *testing.T) {
	for _, entrada := range []string{
		"não é json",
		`{"limite_notificacoes_dia":0,"conversas":[{"nome":"x"}]}`,
		`{"limite_notificacoes_dia":10,"conversas":[]}`,
		`{"limite_notificacoes_dia":10,"conversas":[{"nome":""}]}`,
		`{"limite_notificacoes_dia":10,"conversas":[{"nome":"x","notificacoes_dia":-1}]}`,
	} {
		if _, err := Analisar([]byte(entrada)); err == nil {
			t.Fatalf("entrada deveria falhar: %s", entrada)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"165", "275%", "bem-estar 33/100", "Trabalho"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}

func TestIndiceSaudavel(t *testing.T) {
	res, err := Analisar([]byte(`{"limite_notificacoes_dia":60,"conversas":[
		{"nome":"Ana","tipo":"pessoal","participantes":2,"mensagens_dia":10,
		 "notificacoes_dia":8,"silenciada":false,"horario_silencio":"22:00-07:00"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if res.IndiceBemEstar != 100 || res.Conversas[0].Nivel != "tranquila" {
		t.Fatalf("retrato saudável inesperado: %+v", res)
	}
}
