<p align="center"><img src="assets/demo.gif" alt="ARA 1900 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1900 logo" width="120"></p>

# ARA 1900 — Receituário Vivo · Feiras e Mercados

**Receitas organizadas a partir do que a banca da feira realmente oferece hoje.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1900/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1900 — Receituário Vivo · Feiras e Mercados — pega sua cesta da feira (itens, quantidades, unidades e preços) e um receituário, e ordena cada receita pelo quanto a cesta já cobre. Converte g/kg, ml/l e unidade/dúzia, precifica os ingredientes que cada receita usaria, lista o que falta e marca o que dá para cozinhar agora.

- Quadro de banca de feira com toldo listrado e caixas de ingredientes
- Cobertura %, itens faltantes e custo dos ingredientes usados por receita
- Conversão g/kg · ml/l · unidade/dúzia, preços proporcionais da cesta
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1900](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1900 demo
./bin/ara1900 match exemplo/feira.json
./bin/ara1900 grafico assets/grafico.svg
./bin/ara1900 serve   # http://127.0.0.1:19000
make check
```

## Demo determinística

```text
ARA 1900 — Receituário Vivo · Feiras e Mercados (demo, 2026-12-18)
basket 10 items · cost 68.00 · 3 cookable now · best Omelete da feira
1. Omelete da feira                   coverage 100.0% · score  98.5 · 15 min · 2 servings · ingredients 8.40 · nothing missing
2. Feijao fradinho com couve e farofa coverage 100.0% · score  96.5 · 35 min · 4 servings · ingredients 9.45 · nothing missing
3. Caldo de mandioca com couve        coverage 100.0% · score  96.0 · 40 min · 4 servings · ingredients 8.90 · nothing missing
4. Bolo de fuba com queijo            coverage  60.0% · score  47.0 · 50 min · 8 servings · ingredients 8.25 · missing fuba 0/300 g, acucar 0/200 g
5. Moqueca de peixe                   coverage  50.0% · score  37.5 · 45 min · 4 servings · ingredients 4.20 · missing peixe 0/800 g, leite de coco 0/400 ml
```

## Exemplo de entrada

[`exemplo/feira.json`](exemplo/feira.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1900","porta":19000}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/match` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local-first: o servidor escuta só em `127.0.0.1:19000`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Limites honestos: cobertura e custos vêm só da cesta e das receitas que você fornece; os preços são os que você digitou, não cotações ao vivo da feira. Não avalia frescor, nutrição nem segurança alimentar — inspecione os produtos, lave-os, respeite validades e cozinhe bem quando necessário. Não substitui nutricionista nem orientações de segurança alimentar.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
