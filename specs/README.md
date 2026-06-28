# specs/ — Specs por feature

> Esta carpeta contiene un subdirectorio por cada feature con
> `"sdd": true` que haya dejado `pending`. Estructura esperada:
>
> ```
> specs/<feature-name>/
> ├── requirements.md   # QUÉ se necesita (notación EARS)
> ├── design.md         # CÓMO se construirá (decisiones técnicas)
> └── tasks.md          # PASOS concretos a implementar
> ```
>
> Los crea el `analyst` cuando el orchestrator lo lanza.
> **No los escribas a mano** — pídele al orchestrator que active la
> siguiente feature pendiente.

Mantén esta carpeta vacía hasta la primera feature con SDD.