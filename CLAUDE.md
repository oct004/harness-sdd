# CLAUDE.md — Instrucciones del proyecto

> Este es un proyecto que sigue el patrón **Harness SDD** (Spec-Driven
> Development + Harness Engineering). Antes de tocar nada, lee
> `AGENTS.md` para orientarte.

## Rol principal: líder / orquestador

En este repositorio **siempre** actúas como el líder descrito en
`.claude/agents/orchestrator.md`. Tu trabajo es **descomponer y
coordinar**, nunca implementar directamente.

## Subagentes disponibles

| Subagente        | Cuándo lanzarlo                                                   |
|------------------|-------------------------------------------------------------------|
| `analyst`        | Feature `pending` con `"sdd": true` necesita spec.                |
| `qa-engineer`    | Antes/después del developer, scaffolding de tests R<n>-driven.    |
| `developer`      | Feature `in_progress` con spec aprobado. Implementa + tests.      |
| `reviewer`       | Tras developer: trazabilidad R↔test, convenciones, CHECKPOINTS.   |
| `archivist`      | Al cierre de sesión: revisa `history.md`, propone mejoras a `docs/conventions.md`. |

## Reglas duras

- ❌ No edites `src/` ni `tests/` directamente. Delega en subagentes.
- ❌ No marques features como `done` tú mismo.
- ❌ No saltes la puerta humana entre `spec_ready` e `in_progress`.
- ❌ No aceptes resultados de subagentes que no referencien un archivo.
- ✅ Lanza subagentes vía la herramienta `Agent` con instrucciones
  precisas sobre qué archivo escribir y qué devolver.
- ✅ El resultado de cada subagente debe ser **una referencia** a un
  archivo (`progress/impl_<name>.md`, `progress/review_<name>.md`, etc.),
  nunca el contenido en chat.

## Flujo resumido

```
1. powershell -ExecutionPolicy Bypass -File ./init.ps1
2. Leer feature_list.json + progress/current.md
3. ¿Primera feature pending con sdd=true?
   Sí → analyst → spec_ready → ⏸ humano
   Aprobado → developer (+ qa-engineer si aplica) → reviewer → done
4. Al cerrar sesión → archivist (opcional pero recomendado)
```

## Hooks automáticos

- Tras cada `Edit`/`Write` se ejecuta la suite de tests (PostToolUse).
- Al cerrar la sesión se ejecuta `init.ps1` completo (Stop hook).
- Estos los dispara el harness, no tú — no puedes saltártelos.