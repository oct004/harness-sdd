<#
init.ps1 — Verificación e inicialización del entorno (Windows)

Equivalente PowerShell del `init.sh` de harness-sdd. Lo ejecuta el
agente al COMENZAR una sesión y antes de declarar cualquier tarea
como `done`. Si falla, la sesión no debe avanzar.

Salida esperada: bloques marcados [OK]/[WARN]/[FAIL] y exit code
claro.
#>

[CmdletBinding()]
param(
    [switch]$Quiet
)

$ErrorActionPreference = "Continue"
$EXIT_CODE = 0

function Ok    { param([string]$msg) Write-Host "[OK]    $msg" -ForegroundColor Green }
function Warn  { param([string]$msg) Write-Host "[WARN]  $msg" -ForegroundColor Yellow }
function Fail  { param([string]$msg) Write-Host "[FAIL]  $msg" -ForegroundColor Red; $script:EXIT_CODE = 1 }
function Sect  { param([string]$msg) Write-Host ""; Write-Host "── $msg ──" -ForegroundColor Cyan }

# --- 1. Verificando entorno -----------------------------------------
Sect "1. Verificando entorno"

$python = $null
foreach ($candidate in @("python", "py", "python3")) {
    $cmd = Get-Command $candidate -ErrorAction SilentlyContinue
    if ($cmd) {
        $python = $candidate
        break
    }
}

if (-not $python) {
    Fail "Python no está instalado o no está en PATH"
    exit 1
}
$pyVer = & $python --version 2>&1
Ok "Python -> $pyVer"

# Versión mínima 3.9 (dataclasses + typing moderno)
$pyMajor = & $python -c "import sys; print(sys.version_info[0])"
$pyMinor = & $python -c "import sys; print(sys.version_info[1])"
if ([int]$pyMajor -lt 3 -or ([int]$pyMajor -eq 3 -and [int]$pyMinor -lt 9)) {
    Fail "Se requiere Python >= 3.9 (encontrado $pyMajor.$pyMinor)"
    exit 1
}
Ok "Versión de Python compatible (>= 3.9)"

# --- 2. Verificando archivos base del arnés ------------------------
Sect "2. Verificando archivos base del arnés"

$baseFiles = @(
    "AGENTS.md",
    "CLAUDE.md",
    "feature_list.json",
    "progress/current.md",
    "progress/history.md",
    "docs/architecture.md",
    "docs/conventions.md",
    "docs/conventions-evolution.md",
    "docs/verification.md",
    "docs/specs.md",
    "docs/learning.md",
    "CHECKPOINTS.md",
    "README.md"
)
# docs/prd.md es opcional al inicio (lo genera /superpower);
# se valida más abajo como soft-check, no como [FAIL].

foreach ($f in $baseFiles) {
    if (-not (Test-Path $f)) {
        Fail "Falta archivo base: $f"
    } else {
        Ok "Existe $f"
    }
}

# Agentes
$agents = @(
    "orchestrator",
    "analyst",
    "developer",
    "reviewer",
    "qa-engineer",
    "archivist"
)
foreach ($a in $agents) {
    $path = ".claude/agents/$a.md"
    if (-not (Test-Path $path)) {
        Fail "Falta agente: $path"
    } else {
        Ok "Agente $a definido"
    }
}

# --- 3. Validando feature_list.json y specs ------------------------
Sect "3. Validando feature_list.json y specs"

$validationScript = @'
import json, os, sys

try:
    with open("feature_list.json", encoding="utf-8") as fh:
        data = json.load(fh)
except Exception as e:
    print(f"[FAIL]  feature_list.json no parseable: {e}")
    sys.exit(1)

valid = {"pending", "spec_ready", "in_progress", "done", "blocked"}
in_progress = [f for f in data.get("features", []) if f.get("status") == "in_progress"]
if len(in_progress) > 1:
    print(f"[FAIL]  Hay {len(in_progress)} features en in_progress (máximo 1)")
    sys.exit(1)

requires_spec = {"spec_ready", "in_progress", "done"}
spec_errors = []
for f in data.get("features", []):
    if f.get("status") not in valid:
        print(f"[FAIL]  Estado inválido en feature {f.get('id')}: {f.get('status')}")
        sys.exit(1)
    if f.get("sdd") and f.get("status") in requires_spec:
        spec_dir = os.path.join("specs", f.get("name", ""))
        for fname in ("requirements.md", "design.md", "tasks.md"):
            if not os.path.isfile(os.path.join(spec_dir, fname)):
                spec_errors.append(
                    f"feature {f.get('id')} ({f.get('name')}) en {f.get('status')} "
                    f"sin {spec_dir}/{fname}"
                )

if spec_errors:
    for e in spec_errors:
        print(f"[FAIL]  {e}")
    sys.exit(1)

print(f"[OK]    feature_list.json válido ({len(data.get('features', []))} features)")
print(f"[OK]    Specs presentes para features sdd con estado no-pending")
sys.exit(0)
'@

$validationTmp = New-TemporaryFile
$validationPath = $validationTmp.FullName + ".py"
Move-Item $validationTmp $validationPath -Force
try {
    Set-Content -Path $validationPath -Value $validationScript -Encoding UTF8
    $output = & $python $validationPath 2>&1
    foreach ($line in $output) {
        if ($line -match "^\[FAIL\]") { Fail ($line -replace "^\[FAIL\]\s*", "") }
        elseif ($line -match "^\[OK\]") { Ok ($line -replace "^\[OK\]\s*", "") }
        else { Write-Host $line }
    }
    if ($LASTEXITCODE -ne 0) { $EXIT_CODE = 1 }
} finally {
    Remove-Item $validationPath -ErrorAction SilentlyContinue
}

# --- 4. Ejecutando tests -------------------------------------------
Sect "4. Ejecutando tests"

if (Test-Path "tests") {
    $pyTestCount = & $python -c "import os; print(len([f for f in os.listdir('tests') if f.startswith('test_') and f.endswith('.py')]))"
    if ([int]$pyTestCount -gt 0) {
        & $python -m unittest discover -s tests -v
        if ($LASTEXITCODE -eq 0) {
            Ok "Todos los tests pasan"
        } else {
            Fail "Hay tests rotos"
        }
    } else {
        Warn "tests/ existe pero no contiene test_*.py (aún no se escribieron tests)"
    }
} else {
    Warn "Carpeta tests/ no existe todavía"
}

# --- 4b. Validando coherencia de feature_list.json vs specs --------
Sect "4b. Validando coherencia"

# ¿Existe PRD? Si no, sugiere /superpower (soft check, [INFO] no [FAIL]).
if (-not (Test-Path "docs/prd.md")) {
    Write-Host "[INFO]  docs/prd.md no existe. Sugerencia: corre /superpower" -ForegroundColor Magenta
    Write-Host "        para generar el PRD del proyecto via entrevista guiada." -ForegroundColor Magenta
} else {
    Ok "Existe docs/prd.md (PRD del proyecto)"
}

# ¿La arquitectura es todavía el scaffold genérico?
if (Test-Path "docs/architecture.md") {
    $archContent = Get-Content "docs/architecture.md" -Raw -ErrorAction SilentlyContinue
    if ($archContent -match "Este doc define el estándar de calidad\.") {
        Write-Host "[INFO]  docs/architecture.md parece el scaffold del template." -ForegroundColor Magenta
        Write-Host "        Sugerencia: corre /superpower para regenerarla." -ForegroundColor Magenta
    }
}

# ¿Hay features done sin tests?
try {
    $pyTestCount2 = if (Test-Path "tests") { & $python -c "import os; print(len([f for f in os.listdir('tests') if f.startswith('test_') and f.endswith('.py')]))" } else { 0 }
    $hasTests = [int]$pyTestCount2 -gt 0
    $doneWithoutTests = & $python -c "import json; data=json.load(open('feature_list.json', encoding='utf-8')); print(sum(1 for f in data['features'] if f['status']=='done'))"
    if ([int]$doneWithoutTests -gt 0 -and -not $hasTests) {
        Warn "Hay $doneWithoutTests feature(s) en 'done' pero no hay tests aún (legítimo en bootstrap, no en features de producto)"
    }
} catch {
    # no-op
}

# --- 5. Resumen ----------------------------------------------------
Sect "5. Resumen"

if ($EXIT_CODE -eq 0) {
    Ok "Entorno listo. Puedes empezar a trabajar."
} else {
    Fail "Entorno NO está listo. Resuelve los errores antes de avanzar."
}

exit $EXIT_CODE