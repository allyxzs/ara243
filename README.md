# ARA 243 — Chats Saudáveis

![Demonstração do ARA 243](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: balão de chat teal com folha">

**Etiqueta, limites e bem-estar em mensageiros — descubra qual conversa está roubando seu dia.**

O ARA 243 monta um retrato local dos seus chats a partir de números que
você fornece: quantas notificações cada conversa gera por dia contra um
limite diário que você define, quais estão saturadas, quais merecem
silêncio ou resumo, e quais amostras de mensagens quebram a etiqueta
(caixa alta, textão, `@todos` por qualquer coisa, mensagem de
madrugada, segredo exposto). No fim, um índice de bem-estar de 0 a 100
com recomendações práticas. Go só com biblioteca padrão.

> **Ressalva honesta:** isto é organização de limites e etiqueta, não
> diagnóstico nem tratamento de saúde. Se o uso do celular estiver
> pesando de verdade, procure ajuda profissional — o índice daqui é só
> um termômetro dos números que você informou.

## O que ele faz

- **Medidor de volume** — notificações/dia por conversa como % do seu
  limite, com níveis `saturada`, `atencao`, `moderada`, `tranquila` e
  `silenciada`, ordenadas da mais barulhenta para a mais quieta.
- **Recomendação por conversa** — silenciar/resumir, silenciar no foco,
  manter revisando ou manter como está.
- **Etiqueta nas amostras** — motivos claros por mensagem sinalizada,
  exibidas em balões de chat na interface.
- **Horário de silêncio** — conversas pesadas sem horário de silêncio
  entram nas recomendações.
- **Segredos mascarados** — `senha=••••`, `Bearer ••••`, e-mails e
  números longos nunca aparecem por inteiro.

## Formato de entrada (JSON)

```json
{
  "limite_notificacoes_dia": 40,
  "conversas": [
    {"nome": "Turma da faculdade", "tipo": "grupo", "participantes": 62,
     "mensagens_dia": 140, "notificacoes_dia": 38,
     "silenciada": false, "horario_silencio": ""}
  ],
  "amostras": [
    {"conversa": "Turma da faculdade", "autor": "leo",
     "texto": "@todos prova mudou de sala", "hora": "08:05"}
  ]
}
```

Veja o arquivo completo em `exemplo/chats-exemplo.json`.

## Demonstração (valores conferidos)

```console
$ ./bin/ara243 demo
```

A demo embutida (simulação local) soma **165 notificações/dia** para um
limite de 60 — **275% do limite** — e **422 mensagens/dia**. "Trabalho —
geral" está saturada sozinha (72/dia, 120%); condomínio e família estão
em atenção; promoções já estão silenciadas. **4 de 5 amostras**
sinalizadas (@todos, caixa alta, madrugada e senha mascarada) e
**índice de bem-estar 33/100**.

![Interface: teal escuro, balões e medidor](assets/print.png)

![Gráfico: notificações por conversa contra o limite](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara243 demo                              # retrato offline
./bin/ara243 analisar exemplo/chats-exemplo.json
./bin/ara243 grafico                           # regenera assets/grafico.svg
./bin/ara243 serve                             # http://127.0.0.1:2430
./bin/ara243 --version
```

## Interface web

`./bin/ara243 serve` sobe o painel teal escuro em
**http://127.0.0.1:2430** (somente localhost): medidor de bem-estar em
número grande, volume por conversa com barras e níveis, amostras
sinalizadas em balões de chat alternados e formulário para colar o
JSON dos seus chats.

API JSON local:

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara243","porta":2430}` |
| `GET /api/demo` | o retrato da demo (simulação local) |
| `POST /api/analisar` | corpo JSON dos chats → volume, níveis, amostras e índice |

## Testes

```bash
make test    # go vet + go test: núcleo, etiqueta, máscaras, servidor
make check   # testes + grafico byte a byte + demo + exemplo
```

## Privacidade

Local e privado por construção: nenhum mensageiro é acessado, o JSON é
lido do seu disco, a interface escuta só em `127.0.0.1`, segredos são
mascarados antes de qualquer saída e não há contas nem telemetria.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
