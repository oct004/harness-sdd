# Hooks del arnés

> El manifiesto de hooks vive en `.harness/settings.hooks.json`. Para
> **activarlo** copia su contenido a `C:\Users\Octavio Taveras\Projects\flow\.claude\settings.json`.
>
> ⚠️ **No se aplica automáticamente.** Modificar `.claude/settings.json`
> cambia el comportamiento del agente (permisos + hooks) y la sesión lo
> confirma. Tú decides si lo activas.

## Qué hace cada hook

### `SessionStart` — Pre-vuelo al arrancar

```
powershell -ExecutionPolicy Bypass -File ./init.ps1 | Select-String '\\[FAIL\\]'
```

Si hay `[FAIL]` en el entorno, el harness lo imprime al iniciar la
sesión. **Falla rápido:** sabes antes de empezar si la base está
rota.

### `PostToolUse` (matcher: `Edit|Write`) — Verificación continua

Tras cada edición o escritura, corre `init.ps1` y muestra las
últimas 8 líneas `[OK]/[FAIL]/[WARN]`.

Beneficio: si rompes un test o borras un archivo base, lo ves en el
mismo turno, no tres turnos después.

### `Stop` — Verificación final al cerrar

Antes de que la sesión termine, vuelve a correr `init.ps1` y deja el
log en `.harness/init.log`. Si falla, te avisa. Esto cierra el ciclo:
**el harness no permite cerrar en rojo.**

## Cómo activarlo

### Opción A — manual

```powershell
Copy-Item .harness\settings.hooks.json .claude\settings.json -Force
```

### Opción B — desde Claude Code

Pide a Claude: *"Copia `.harness/settings.hooks.json` a
`.claude/settings.json` y confírmame que está activo."*. Claude Code
te pedirá confirmación explícita antes de modificar settings.json.

## Sanity check

Tras activarlo, valida que cada comando del manifiesto apunta a un
archivo real:

```powershell
# Comprueba que init.ps1 existe y se ejecuta
powershell -ExecutionPolicy Bypass -File .\.harness\..\init.ps1 | Select-Object -First 3
```

## Por qué no se activa solo

`settings.json` modifica:
- Los permisos del agente (qué comandos puede correr sin prompt).
- Los hooks que se ejecutan automáticamente.

Cambiar esto sin tu visto bueno sería equivalente a que el agente se
auto-otorgue permisos. El sistema lo bloquea por diseño. La
aprobación es tuya.