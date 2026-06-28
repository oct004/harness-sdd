# Architecture — What "doing a good job" means

> Este doc define el estándar de calidad. El `reviewer` evalúa el
> código contra este archivo. Si no está aquí, no es un requisito.

## Principios

1. **Capas claras.** El proyecto tiene tres capas y solo tres:
   - `storage.py` — persistencia (JSON en disco).
   - `notes.py` — modelo de dominio (`Note`).
   - `cli.py` — interfaz de usuario (argparse).
   No introduzcas capas adicionales (services, repos, ORMs) sin una razón
   concreta documentada en `feature_list.json` o en `docs/specs.md`.

2. **Sin dependencias externas.** Solo stdlib de Python. Si una feature
   requiere una dependencia, se discute primero y la feature queda en
   `blocked`.

3. **Errores explícitos.** Las funciones que pueden fallar (id no
   encontrado, archivo corrupto) lanzan excepciones nombradas, no
   devuelven `None`.

4. **Inmutabilidad por defecto.** `Note` es `@dataclass(frozen=True)`.
   Modificar = crear una instancia nueva.

5. **Atomicidad de disco.** Cada escritura a `notes.json` se hace primero
   a un archivo temporal y luego `os.replace()`. Nunca dejes el archivo a
   medio escribir.

## Flujo de datos

```
user  ─→  cli.py (argparse)
            │
            ├─ construye Note con notes.Note.new(...)
            │
            └─→  storage.load() / storage.save()
                     │
                     └─→  .notes.json (en CWD o NOTES_FILE)
```

## Qué NO hacer

- ❌ `print()` para errores. Usa `sys.stderr` y exit code != 0.
- ❌ Mezclar IO con lógica de dominio dentro de `notes.py`.
- ❌ Leer/escribir el archivo en cada operación dentro de un loop.
  Carga al inicio, modifica en memoria, guarda al final.
- ❌ Añadir un sistema de configuración. La ruta del archivo se pasa
  explícitamente o usa la constante por defecto.
- ❌ Introducir dependencias externas (pip install) sin aprobación.

## Estructura esperada de `src/`

```
src/
├── __init__.py
├── storage.py      # funciones load() / save() / path helpers
├── notes.py        # dataclass Note + excepciones de dominio
└── cli.py          # entrypoint argparse
```

Si necesitas más módulos, documenta el porqué en
`docs/specs.md/<feature>/design.md`.