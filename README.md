# flow — Harness SDD

Proyecto que adopta el patrón **Harness Engineering + Spec-Driven
Development** (inspirado en `betta-tech/harness-sdd`).

## Qué es esto

Un **arnés multi-agente** donde cada rol (orquestador, autor de specs,
implementador, revisor, creador de tests, **aprendiz de convenciones**)
trabaja sobre archivos versionados. El código nunca se escribe hasta
que un humano aprueba el spec, y el propio sistema **mejora sus
convenciones** con cada sesión cerrada.

## Estructura

```
flow/
├── AGENTS.md                # Mapa de navegación para agentes
├── CLAUDE.md                # Instrucciones del proyecto
├── CHECKPOINTS.md           # Criterios de "trabajo bien hecho"
├── feature_list.json        # Vacío — añade features aquí
├── init.ps1                 # Verificación ejecutable
├── README.md
├── docs/                    # Convenciones, arquitectura, SDD, learning
│   ├── architecture.md
│   ├── conventions.md       # Vivo: evoluciona con el proyecto
│   ├── conventions-evolution.md  # Bitácora de auto-aprendizaje
│   ├── learning.md          # Cómo el arnés aprende
│   ├── specs.md             # Flujo SDD + notación EARS
│   └── verification.md
├── specs/<feature>/         # Aquí aparecen requirements.md + design.md + tasks.md
├── progress/                # current.md (vivo) + history.md (append-only)
├── src/                     # Código fuente (vacío al inicio)
│   └── conventions/         # Patrones aprendidos auto-extraídos
├── tests/                   # Tests unittest (vacío al inicio)
└── .claude/agents/          # 6 subagentes
    ├── orchestrator.md
    ├── analyst.md
    ├── qa-engineer.md
    ├── developer.md
    ├── reviewer.md
    └── archivist.md
```

## Agentes

| Agente           | Rol                                                       |
|------------------|-----------------------------------------------------------|
| `orchestrator`   | Líder — coordina y delega, nunca implementa.              |
| `analyst`        | Redacta specs en EARS. Cambia status a `spec_ready`.      |
| `qa-engineer`    | Crea tests basados en `R<n>` antes del código.            |
| `developer`      | Implementa siguiendo Clean Code y convenciones aprendidas.|
| `reviewer`       | Verifica trazabilidad R↔test, tasks, convenciones.        |
| `archivist`      | Aprende patrones de `history.md` y propone mejoras.       |

## Cómo empezar

```powershell
# 1. Verificar el entorno
powershell -ExecutionPolicy Bypass -File .\init.ps1

# 2. Añadir tu primera feature a feature_list.json
#    (con "sdd": true si quieres el flujo completo EARS)

# 3. Lanzar Claude Code en la raíz
claude
```

## Primer feature — flujo completo

1. Añade una entrada a `feature_list.json` con `status: "pending"` y
   `"sdd": true`.
2. Lanza al **orchestrator** con: *"implementa la siguiente feature
   pendiente"*.
3. El orchestrator lanza al **analyst**, que escribe los 3 archivos
   en `specs/<name>/` y marca `spec_ready`.
4. **Tú** revisas y dices "aprobado" (o pides cambios).
5. El orchestrator transiciona a `in_progress` y lanza al
   **developer** (y opcionalmente al **qa-engineer** antes, para
   TDD-first).
6. El **reviewer** verifica trazabilidad R↔test y convenciones.
7. Si `APPROVED` → `done`. Si `CHANGES_REQUESTED` → vuelve al
   developer.

## Activar hooks (opcional)

Los hooks (`PostToolUse`, `Stop`, `SessionStart`) viven en
`.harness/settings.hooks.json`. Para activarlos:

```powershell
Copy-Item .harness\settings.hooks.json .claude\settings.json -Force
```

Esto cambia los permisos del agente (necesita tu aprobación).
Detalle en `.harness/HOOKS.md`.

## Diferencias con el `harness-sdd` original

- Adaptado a **Windows PowerShell** (`init.ps1`, no `init.sh`).
- **6 agentes** con nombres de rol SDLC estándar (`orchestrator`,
  `analyst`, `developer`, `reviewer`, `qa-engineer`, `archivist`).
- El agente **`archivist`** + `docs/learning.md` permiten que el arnés
  **aprenda** sus propias convenciones.
- **C7** en `CHECKPOINTS.md` audita el auto-aprendizaje.
- **Bitácora de evolución** (`docs/conventions-evolution.md`)
  mantiene trazabilidad de cada cambio a convenciones.