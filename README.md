# flow

> **Go SDK + CLI** for autonomous coding agents. Claude Code-style terminal
> experience with multi-provider LLM support (DeepSeek, Anthropic).
> Opinionated workflows (SDD, TDD) — the differentiator.

## Install

```powershell
# Windows (PowerShell) — one command
iwr -useb https://raw.githubusercontent.com/oct004/flow/main/install.ps1 | iex
```

```bash
# Linux / macOS — one command
curl -fsSL https://raw.githubusercontent.com/oct004/flow/main/install.sh | bash
```

```bash
# Or via Go
go install github.com/oct004/flow/cmd/flow@latest
```

## Quick start

```powershell
flow --help
flow doctor
flow plan my_feature --dry-run
flow chat
flow run --goal "Your goal here"
```

### Opción 1 — Desde GitHub (recomendado)

1. Click **"Use this template"** en
   [github.com/oct004/harness-sdd](https://github.com/oct004/harness-sdd).
2. Crea tu nuevo repo a partir del template.
3. Clónalo localmente.
4. Ejecuta `powershell -ExecutionPolicy Bypass -File .\init.ps1` para
   verificar que todo está en verde.

### Opción 2 — Clonar y empezar local

```bash
git clone https://github.com/oct004/harness-sdd.git mi-proyecto
cd mi-proyecto
powershell -ExecutionPolicy Bypass -File .\init.ps1
```

## Qué obtienes

```
mi-proyecto/
├── AGENTS.md                # Mapa para agentes
├── CLAUDE.md                # Instrucciones del proyecto
├── CHECKPOINTS.md           # Criterios de "trabajo bien hecho"
├── feature_list.json        # Vacío — añade features aquí
├── init.ps1                 # Verificación (Windows PowerShell)
├── README.md
├── docs/                    # Convenciones, arquitectura, SDD, learning
├── specs/<feature>/         # Aquí aparecen requirements + design + tasks
├── progress/                # current.md (vivo) + history.md (append-only)
├── src/                     # Tu código (vacío al inicio)
│   └── conventions/         # Patrones aprendidos auto-extraídos
├── tests/                   # Tests unittest (vacío al inicio)
├── .claude/agents/          # 6 subagentes
└── .harness/                # Manifiesto de hooks (no activo por defecto)
```

## Los 6 agentes

| Agente           | Rol SDLC                                                |
|------------------|---------------------------------------------------------|
| `orchestrator`   | Líder — coordina y delega, nunca implementa.            |
| `analyst`        | Redacta specs en EARS. Cambia status a `spec_ready`.    |
| `qa-engineer`    | Crea tests basados en `R<n>` antes del código.          |
| `developer`      | Implementa siguiendo Clean Code y convenciones.         |
| `reviewer`       | Verifica trazabilidad R↔test, tasks, convenciones.       |
| `archivist`      | Aprende patrones de `history.md` y propone mejoras.     |

## Flujo SDD

```
pending → [analyst] → spec_ready → ⏸ humano → in_progress → [developer → reviewer] → done
```

1. Añades una feature a `feature_list.json` con `status: "pending"` y
   `"sdd": true`.
2. Claude Code corre el `orchestrator`, que lanza al `analyst` para
   escribir el spec EARS.
3. **Tú** revisas el spec y dices "aprobado".
4. El orchestrator lanza al `developer` (y opcionalmente al
   `qa-engineer` antes, para TDD-first).
5. El `reviewer` verifica trazabilidad R↔test y convenciones.
6. Si todo OK → `done`.

## Documentos del arnés

| Doc                                  | Para qué sirve                                |
|--------------------------------------|-----------------------------------------------|
| `docs/specs.md`                      | Flujo SDD + notación EARS                     |
| `docs/architecture.md`               | Capas, qué entra y qué NO entra en `src/`     |
| `docs/conventions.md`                | Estilo, nombres, errores (vivo: evoluciona)   |
| `docs/verification.md`               | Cómo demostrar que funciona                   |
| `docs/learning.md`                   | Cómo el arnés aprende convenciones           |
| `docs/conventions-evolution.md`      | Bitácora auditable de cambios a convenciones  |
| `CHECKPOINTS.md` (C1–C7)             | Criterios objetivos de cierre                 |

## Hooks (opcionales)

Los hooks viven en `.harness/settings.hooks.json` pero **no se
activan automáticamente** (cambiarían los permisos del agente). Para
activarlos:

```powershell
Copy-Item .harness\settings.hooks.json .claude\settings.json -Force
```

Más detalle en `.harness/HOOKS.md`.

## Verificar el entorno

```powershell
powershell -ExecutionPolicy Bypass -File .\init.ps1
```

Salida esperada: `[OK] Entorno listo`. Si hay algún `[FAIL]`, corrígelo
antes de trabajar.

## Diferencias con `betta-tech/harness-sdd` original

- Adaptado a **Windows PowerShell** (`init.ps1`, no `init.sh`).
- **6 agentes** con nombres de rol SDLC estándar.
- El agente **`archivist`** + `docs/learning.md` permiten que el arnés
  **aprenda** sus propias convenciones con cada sesión cerrada.
- **C7** en `CHECKPOINTS.md` audita el auto-aprendizaje.
- **Bitácora de evolución** (`docs/conventions-evolution.md`) mantiene
  trazabilidad de cada cambio a convenciones.
- Hooks vienen como manifiesto, no activos (más seguro para un
  template).

## Próximos pasos

1. Edita `docs/architecture.md` y `docs/conventions.md` para reflejar
   tu proyecto (o usa `/superpower` si tienes la skill).
2. Añade tu primera feature a `feature_list.json`.
3. Lanza Claude Code y dile: *"implementa la siguiente feature
   pendiente"*.