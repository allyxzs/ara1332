<p align="center"><img src="assets/demo.gif" alt="ARA 1332 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1332 logo" width="120"></p>

# ARA 1332 — Arquivo de Literatura

**Preserva registros e metadados de literatura numa gaveta privada de fichas de biblioteca — validados, com checksum e deduplicados, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1332/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1332 arquiva metadados bibliográficos de obras literárias (título, autor, ano, gênero, idioma, páginas, ISBN, assuntos) e transforma cada registro numa ficha de biblioteca com número de chamada. Ele valida a completude dos metadados, confere o dígito verificador ISBN-13, gera uma impressão SHA-256 de cada ficha para detectar edições posteriores, deduplica por ISBN (ou título+autor normalizados) e monta estatísticas por gênero/idioma/década e um índice de assuntos sobre as obras únicas.

- Gaveta de catálogo azul-tinta com fichas creme, abas de gênero e carimbos de status
- Fichas pesquisáveis; clique numa ficha para ver checksum, ISBN e problemas
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1332](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1332 demo
./bin/ara1332 catalog exemplo/registros.json
./bin/ara1332 grafico assets/grafico.svg
./bin/ara1332 serve   # http://127.0.0.1:13320
make check
```

## Demo determinística

```text
ARA 1332 — Literature Archive (demo, 2026-12-17)
- LIT ANON s.d. Crónica sin fecha                                      0  incomplete  30%  #3a80e58df61c
- ESS PRAD 2011 A Field Guide to Lost Verses       Ana Prado        2011  complete   100%  #719966baa733
- NOV VALE 1998 The Ink Blue Library               Marina Vale      1998  complete   100%  #ddf80f0f0bc0
- NOV VALE 1998 The Ink Blue Library               Marina Vale      1998  complete   100%  #ddf80f0f0bc0 dup-of=lit-001
8 records · 7 unique · 1 duplicates · 7 complete · 0 review · 1 incomplete · avg completeness 91.3% · 1514 pages
```

## Exemplo de entrada

Veja [`exemplo/registros.json`](exemplo/registros.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. A demo contém de propósito um duplicado (mesmo ISBN, hifenizado diferente) e uma ficha incompleta.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1332","porta":13320}` |
| GET | `/api/demo` | resumo determinístico do arquivo demo |
| POST | `/api/catalog` | cataloga `{"records":[...]}` (alias `/api/archive`) |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1:13320`, offline, sem telemetria, sem CDN e sem nuvem. Seus registros nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um organizador local dos metadados que você fornece. Ele **não** busca nem confere registros em bibliotecas nacionais, catálogos coletivos ou agências de ISBN, não guarda nem preserva textos completos, e a nota de completude é uma heurística simples de presença de campos. O checksum só prova que os metadados ainda batem com o arquivado aqui — não prova que o registro estava correto desde o início.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
