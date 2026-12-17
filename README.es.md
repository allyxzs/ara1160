<p align="center"><img src="assets/demo.gif" alt="ARA 1160 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1160 logo" width="120"></p>

# ARA 1160 — Acompañante de Embarazo

**Tu semana, tus órbitas — sueño, agua, paseos y cuidados en un panel local y tranquilo.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1160/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1160 organiza la rutina diaria de la embarazada: puntúa sueño, hidratación, movimiento suave y comidas, identifica el trimestre y lista una sencilla lista de cuidados de la semana.

- Interfaz morado profundo de órbitas con la nota de rutina en el centro
- Trimestre, nota de rutina y lista de cuidados de la semana
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1160](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1160 demo
./bin/ara1160 routine exemplo/rotina.json
./bin/ara1160 grafico assets/grafico.svg
./bin/ara1160 serve   # http://127.0.0.1:11600
make check
```

## Demo determinista

```text
ARA 1160 — Acompañante de Embarazo (demo, 2026-12-17)
week 24 · trimester 2 · routine score 88/100
- checklist: appointment
- checklist: rest
- checklist: water
```

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | comprobación de estado `{"ok":true,"agente":"ara1160","porta":11600}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/routine` | puntúa una rutina diaria |

## Pruebas

```bash
make check
```

El núcleo, la API, los diccionarios trilingües y los README están cubiertos por las pruebas.

## Privacidad

Todo funciona en tu máquina, solo en `127.0.0.1`. Sin cuentas, sin telemetría, sin llamadas de red externa; tus datos nunca salen del ordenador.

## Límites honestos

No sustituye a un obstetra ni a ningún profesional de la salud. Solo organiza la información que aportas; ante síntomas, dolor, sangrado, reducción de los movimientos del bebé o cualquier preocupación, busca atención profesional sin demora.

## Licencia

MIT — consulta [LICENSE](LICENSE).
