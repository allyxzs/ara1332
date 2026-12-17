<p align="center"><img src="assets/demo.gif" alt="ARA 1332 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1332 logo" width="120"></p>

# ARA 1332 — Archivo de Literatura

**Preserva registros y metadatos de literatura en un cajón privado de fichas de biblioteca — validados, con suma de verificación y deduplicados, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1332/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1332 archiva metadatos bibliográficos de obras literarias (título, autor, año, género, idioma, páginas, ISBN, materias) y convierte cada registro en una ficha de biblioteca con signatura. Valida la completitud de los metadatos, comprueba el dígito de control ISBN-13, genera una huella SHA-256 de cada ficha para detectar ediciones posteriores, deduplica por ISBN (o título+autor normalizados) y construye estadísticas por género/idioma/década y un índice de materias sobre las obras únicas.

- Cajón de catálogo azul tinta con fichas crema, pestañas de género y sellos de estado
- Fichas con búsqueda; haz clic en una ficha para ver checksum, ISBN y problemas
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1332](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1332 demo
./bin/ara1332 catalog exemplo/registros.json
./bin/ara1332 grafico assets/grafico.svg
./bin/ara1332 serve   # http://127.0.0.1:13320
make check
```

## Demo determinista

```text
ARA 1332 — Literature Archive (demo, 2026-12-17)
- LIT ANON s.d. Crónica sin fecha                                      0  incomplete  30%  #3a80e58df61c
- ESS PRAD 2011 A Field Guide to Lost Verses       Ana Prado        2011  complete   100%  #719966baa733
- NOV VALE 1998 The Ink Blue Library               Marina Vale      1998  complete   100%  #ddf80f0f0bc0
- NOV VALE 1998 The Ink Blue Library               Marina Vale      1998  complete   100%  #ddf80f0f0bc0 dup-of=lit-001
8 records · 7 unique · 1 duplicates · 7 complete · 0 review · 1 incomplete · avg completeness 91.3% · 1514 pages
```

## Ejemplo de entrada

Consulta [`exemplo/registros.json`](exemplo/registros.json) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. La demo contiene a propósito un duplicado (mismo ISBN, con guiones distintos) y una ficha incompleta.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1332","porta":13320}` |
| GET | `/api/demo` | resumen determinista del archivo demo |
| POST | `/api/catalog` | cataloga `{"records":[...]}` (alias `/api/archive`) |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1:13320`, sin conexión, sin telemetría, sin CDN y sin nube. Tus registros nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un organizador local de los metadatos que aportas. **No** busca ni verifica registros en bibliotecas nacionales, catálogos colectivos ni agencias de ISBN, no guarda ni preserva textos completos, y la nota de completitud es una heurística simple de presencia de campos. La suma de verificación solo prueba que los metadatos siguen coincidiendo con lo archivado aquí; no prueba que el registro fuera correcto desde el principio.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
