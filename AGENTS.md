# AGENTS.md — Mapa de navegación para agentes

> Este archivo es un **mapa**, no un libro de reglas. Léelo de forma
> progresiva según lo que necesites. Cuando un detalle te urja, salta al
> doc específico.

## Antes de empezar (obligatorio)

1. Lee `progress/current.md` para ver el estado de la sesión activa.
2. Lee `feature_list.json`. Las features con `"sdd": true` requieren el
   flujo Spec Driven Development completo (ver `docs/specs.md`).
3. Ejecuta `powershell -ExecutionPolicy Bypass -File ./init.ps1`. Si
   falla, **para** y reporta. (Este sistema tiene Windows PowerShell
   5.1, no PowerShell Core; `pwsh` no está disponible.)
4. **¿Primera vez en este proyecto?** Si `docs/prd.md` no existe o
   la arquitectura es todavía el scaffold genérico, corre
   **`/superpower`** antes de añadir features. La skill entrevista
   al usuario y genera el PRD + arquitectura + convenciones
   específicas del proyecto.

## Mapa del repositorio

| Carpeta / archivo         | Qué contiene                                              |
|---------------------------|-----------------------------------------------------------|
| `AGENTS.md`               | Este mapa. Punto de entrada.                              |
| `CLAUDE.md`               | Instrucciones del proyecto para Claude Code.              |
| `CHECKPOINTS.md`          | Criterios objetivos de "trabajo bien hecho".              |
| `feature_list.json`       | Lista de features con estado (`pending` → `done`).        |
| `init.ps1`               | Verificación ejecutable (Windows PowerShell). Debe pasar antes de cerrar. |
| `docs/specs.md`           | Flujo SDD, notación EARS, puerta humana.                  |
| `docs/architecture.md`    | Capas, qué entra y qué NO entra en `src/`.                |
| `docs/conventions.md`     | Estilo, nombres, errores. **Evoluciona con el proyecto.** |
| `docs/verification.md`    | Cómo demostrar que funciona (tests, smoke, trazabilidad). |
| `docs/learning.md`        | Cómo el arnés **aprende** convenciones por sí solo.       |
| `docs/prd.md`             | PRD del proyecto (lo genera `/superpower`).              |
| `docs/conventions-evolution.md` | Bitácora de cambios a convenciones (auditable).   |
| `specs/<feature>/`        | `requirements.md`, `design.md`, `tasks.md` (Kiro-style).  |
| `progress/current.md`     | Estado vivo de la sesión actual.                          |
| `progress/history.md`     | Log append-only de sesiones pasadas.                      |
| `progress/impl_<name>.md` | Output del implementer (archivos tocados + mapa R↔test).  |
| `progress/review_<name>.md`| Output del reviewer (veredicto + trazabilidad).           |
| `src/`                    | Código fuente (Python 3.9+, stdlib-only por defecto).     |
| `src/conventions/`        | Patrones aprendidos auto-extraídos (JSON/YAML).           |
| `tests/`                  | Tests unittest; un `test_<módulo>.py` por módulo.         |
| `.claude/agents/`         | Definiciones de subagentes (orchestrator, analyst, developer, reviewer, qa-engineer, archivist). |
| `.harness/`               | Estado interno del arnés (no se commitea).                |

## Reglas duras (no negociables)

- **Una feature por sesión.** Si `init.ps1` detecta más de una en
  `in_progress`, falla.
- **No `done` sin tests verdes** (excepto bootstrap/meta-features
  documentadas en su spec; `init.ps1` distingue `[FAIL]` de `[WARN]`).
  Ejecuta `init.ps1` antes de marcar.
- **No saltar la fase de spec** para features con `"sdd": true`.
- **No saltar la puerta humana** entre `spec_ready` e `in_progress`.
- **Documentar en `progress/current.md`** mientras trabajas.
- **Dejar el repo limpio** antes de cerrar (sin `*.tmp`, sin prints sueltos).
- **Buscar en `docs/` antes de inventar.** Si la duda no está, añádela
  a `docs/conventions.md` (vía el `archivist`).

## Flujo SDD

```
pending → [analyst] → spec_ready → ⏸ HUMANO → in_progress → [developer → reviewer] → done
```

1. El orchestrator elige la primera feature `pending` con `"sdd": true`.
2. Lanza al **analyst**, que escribe los 3 archivos en
   `specs/<name>/` y marca `spec_ready`.
3. **Para.** Espera el "aprobado" humano.
4. Cambia a `in_progress` y lanza al **developer** + opcionalmente al
   **qa-engineer** para scaffolding de tests.
5. Lanza al **reviewer** que verifica trazabilidad R↔test y tasks.
6. Si todo OK → `done`. Si no → vuelve al developer con feedback.

Para features sin `"sdd": true` el flujo es más simple: implementer +
reviewer directos.

## Auto-aprendizaje del arnés

Este arnés **mejora sus propias convenciones** revisando lo que
funciona y lo que no en cada sesión. Ver `docs/learning.md`. En resumen:

- Cada sesión cierra con un delta en `progress/history.md`.
- El `archivist` revisa esos deltas y propone ediciones a
  `docs/conventions.md`.
- El humano aprueba/rechaza cada edición (auditoría visible en
  `docs/conventions-evolution.md`).
- El `archivist` también extrae patrones recurrentes a
  `src/conventions/`.

## Cierre de sesión — checklist

1. `powershell -ExecutionPolicy Bypass -File ./init.ps1` → todos los
   bloques en verde (puede haber `[WARN]` legítimos; nunca `[FAIL]`).
2. Si trabajaste una feature → marca `done` en `feature_list.json`.
3. Mueve el resumen de `progress/current.md` al final de
   `progress/history.md`.
4. Limpia `progress/current.md` para que arranque como plantilla vacía.
5. Sin archivos temporales, prints de debug, TODOs sin contexto.

## Si te quedas bloqueado

- Re-lee la sección de `docs/` que toque.
- Si una herramienta falla, NO improvises workarounds. Documenta el
  bloqueo en `progress/current.md` y pon la feature en `blocked`.