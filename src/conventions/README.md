# src/conventions/ — Patrones aprendidos

> Esta carpeta guarda **datos estructurados** que el
> `archivist` extrae del código y que otros agentes consumen
> en tiempo real. Por ejemplo:
>
> - `cli_commands.json` — lista de comandos CLI registrados.
> - `domain_errors.json` — excepciones del dominio y dónde se usan.
> - `approved_deps.json` — dependencias externas explícitamente
>   aprobadas.
>
> Los archivos de aquí los **crea el humano** o el `archivist`
> tras aprobación. **No los escribas a mano sin dejar entrada en
> `docs/conventions-evolution.md`.**

Mantén esta carpeta vacía hasta que tu primera sesión produzca un
patrón estructurado que merezca la pena persistir.