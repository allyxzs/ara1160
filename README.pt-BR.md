<p align="center"><img src="assets/demo.gif" alt="ARA 1160 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1160 logo" width="120"></p>

# ARA 1160 — Companheiro de Gestantes

**Sua semana, suas órbitas — sono, água, caminhadas e cuidados num painel local e calmo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1160/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1160 organiza a rotina diária da gestante: pontua sono, hidratação, movimento leve e refeições, identifica o trimestre e lista uma checklist simples de cuidados da semana.

- Interface roxo profundo de órbitas com a nota da rotina no centro
- Trimestre, nota da rotina e checklist de cuidados da semana
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código

## Interface

![ARA 1160](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1160 demo
./bin/ara1160 routine exemplo/rotina.json
./bin/ara1160 grafico assets/grafico.svg
./bin/ara1160 serve   # http://127.0.0.1:11600
make check
```

## Demo determinística

```text
ARA 1160 — Companheiro de Gestantes (demo, 2026-12-17)
week 24 · trimester 2 · routine score 88/100
- checklist: appointment
- checklist: rest
- checklist: water
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | verificação de saúde `{"ok":true,"agente":"ara1160","porta":11600}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/routine` | pontua uma rotina diária |

## Testes

```bash
make check
```

Núcleo, API, dicionários trilíngues e READMEs são cobertos pelos testes.

## Privacidade

Tudo roda na sua máquina, só em `127.0.0.1`. Sem contas, sem telemetria, sem chamadas de rede externa; seus dados nunca saem do computador.

## Limites honestos

Não substitui obstetra nem qualquer profissional de saúde. Apenas organiza as informações que você fornece; diante de sintomas, dor, sangramento, redução dos movimentos do bebê ou qualquer preocupação, procure atendimento profissional sem demora.

## Licença

MIT — veja [LICENSE](LICENSE).
