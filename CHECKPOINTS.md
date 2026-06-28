# CHECKPOINTS — Evaluación del estado final

> En sistemas multi-agente no se evalúa el camino, se evalúa el destino.
> Estos son los checkpoints objetivos que un juez (humano o IA) puede usar
> para decidir si el proyecto está sano.

## C1 — El arnés está completo

- [x] Existen los archivos base: `AGENTS.md`, `init.ps1`,
      `feature_list.json`, `progress/current.md`, `progress/history.md`.
- [x] Existen los docs: `docs/architecture.md`, `docs/conventions.md`,
      `docs/conventions-evolution.md`, `docs/verification.md`,
      `docs/specs.md`, `docs/learning.md`.
- [x] Existen los 6 subagentes en `.claude/agents/`.
- [x] `./init.ps1` termina con exit code 0.

## C2 — El estado es coherente

- [ ] Como mucho una feature en `in_progress` en `feature_list.json`.
- [ ] Toda feature `done` tiene tests asociados que pasan.
- [ ] `progress/current.md` describe la sesión activa (o está
      vacío si no hay sesión).

## C3 — El código respeta la arquitectura

- [ ] `src/` solo contiene los módulos previstos en
      `docs/architecture.md` (o documentados en specs).
- [ ] No hay dependencias externas en `requirements.txt` (debe estar
      vacío o no existir).
- [ ] No hay `print()` sueltos para debug, ni TODOs sin contexto.

## C4 — La verificación es real

- [ ] `tests/` tiene al menos un test por módulo de `src/`.
- [ ] Los tests usan `tempfile.TemporaryDirectory()`, no mocks de fs
      (cuando aplique).
- [ ] `python -m unittest discover -s tests -v` muestra > 0 tests
      y todos verdes.

## C5 — La sesión se cerró bien

- [ ] No hay archivos sin trackear sospechosos (`*.tmp`,
      `__pycache__` fuera del `.gitignore`).
- [ ] `progress/history.md` tiene una entrada por la última sesión.
- [ ] La última feature trabajada está reflejada en su estado
      correcto.

## C6 — Spec Driven Development

- [ ] Toda feature con `"sdd": true` en estado `spec_ready`,
      `in_progress` o `done` tiene su carpeta `specs/<name>/` con los
      3 archivos: `requirements.md`, `design.md`, `tasks.md`.
- [ ] `requirements.md` usa EARS estricto (ver `docs/specs.md`).
- [ ] Toda feature `done` con `"sdd": true` tiene todas sus tasks
      marcadas `[x]` en `tasks.md`.
- [ ] Cada `R<n>` de `requirements.md` está cubierto por al menos un
      test concreto en `tests/`.

## C7 — Auto-aprendizaje

- [ ] El `archivist` fue invocado al menos una vez en las
      últimas 5 sesiones (ver `docs/conventions-evolution.md`).
- [ ] Las convenciones activas en `docs/conventions.md` reflejan
      los patrones efectivamente observados en el código.
- [ ] Cada edición a `docs/conventions.md` quedó registrada con
      fecha, autor y motivo en `docs/conventions-evolution.md`.

## C8 — Project docs (PRD + arquitectura)

- [ ] `docs/prd.md` existe y está poblado (no es placeholder ni
      scaffold). Lo genera `/superpower` al inicio del proyecto.
- [ ] `docs/architecture.md` refleja la arquitectura real del
      proyecto (no es el scaffold genérico del template).
- [ ] `docs/conventions.md` está poblado con reglas específicas del
      proyecto (no defaults genéricos).
- [ ] Si falta cualquiera de los 3, el `orchestrator` lo detecta al
      arranque y sugiere correr `/superpower`.

---

**Cómo usar este archivo:** un agente revisor (`reviewer`)
recorre cada checkbox, marca `[x]` o `[ ]`, y rechaza el cierre de
sesión si quedan boxes vacíos en C1–C8 (C1 es estructural y se marca
al bootstrap; los demás se ganan sesión a sesión).

**Estado de plantilla:** al iniciar un proyecto nuevo desde el
template, C1 está marcado (estructura OK) y C2–C8 están sin marcar
(esperan la primera feature completada y el primer `/superpower`).