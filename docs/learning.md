# Auto-aprendizaje del arnés

> Este arnés **mejora sus propias convenciones** con el tiempo. No es
> magia: es un ciclo explícito y auditable que revisa cada sesión
> cerrada y propone ediciones a `docs/conventions.md`.

## Por qué

Las convenciones vivas son valiosas solo si:

1. **Se basan en evidencia**, no en opiniones.
2. **Son auditables** (sabes quién cambió qué y por qué).
3. **No se degradan** con cada cambio impulsivo.

Por eso el aprendizaje aquí NO es "el agente edita el doc cuando le
apetece". Es un pipeline con check humanos.

## El ciclo

```
   ┌──────────────────────────────────────────────────────────┐
   │                                                          │
   ▼                                                          │
sesión cerrada ─► history.md actualizado ─► archivist       │
                                                  │           │
                                                  ▼           │
                              propuesta en conventions-evolution.md
                                                  │           │
                                                  ▼           │
                                       humano aprueba/rechaza│
                                                  │           │
                                                  ▼           │
                                    conventions.md actualizado
                                                  │           │
                                                  └───────────┘
```

## Paso a paso

### 1. Cierre de sesión

El orchestrator (o el humano) cierra la sesión siguiendo el checklist de
`AGENTS.md`. El resumen queda en `progress/history.md` con:

- Feature trabajada.
- Archivos tocados.
- Decisiones no obvias.
- Patrones que se repitieron (≥ 3 veces).

### 2. El `archivist` entra en acción

Se invoca al cierre (manual o automáticamente vía Stop hook). Su
trabajo:

1. Leer `progress/history.md` y `progress/current.md` de la última
   sesión.
2. Leer `docs/conventions.md` actual.
3. Buscar patrones repetidos en los archivos del repo:
   - Estilo de nombres (`grep -E "class [A-Z]"` etc.).
   - Forma de los docstrings.
   - Estructura de los tests.
   - Manejo de errores.
   - Cualquier cosa que aparezca ≥ 3 veces y NO esté en `conventions.md`.
4. Para cada patrón nuevo, escribir una propuesta en
   `docs/conventions-evolution.md` con:
   - Fecha.
   - Patrón observado (con evidencia: archivos + líneas).
   - Regla propuesta (qué añadir/quitar/cambiar en `conventions.md`).
   - Confianza estimada (alta / media / baja).
5. Devolver `learned -> docs/conventions-evolution.md` y parar.

### 3. Aprobación humana

El humano revisa las propuestas en
`docs/conventions-evolution.md`. Para cada una:

- **Acepta** → el doc se actualiza y la entrada se mueve a "Aplicadas"
  en la propia bitácora.
- **Rechaza** → se marca como rechazada con el motivo. No se borra
  (auditoría).

### 4. Patrones recurrentes → `src/conventions/`

Algunos patrones no son reglas de estilo sino **datos estructurados**
que otros agentes consumen (por ejemplo, "qué errores de dominio
existen", "qué comandos CLI están registrados"). Esos se extraen a
`src/conventions/` como JSON/YAML. Esto permite que:

- El `analyst` consulte convenciones activas al redactar.
- El `reviewer` valide contra convenciones, no solo contra su
  memoria.

## Garantías

- **Nada se cambia en `conventions.md` sin entrada en
  `conventions-evolution.md`.** Esto evita cambios fantasma.
- **Ninguna propuesta se aplica automáticamente.** El humano es el
  último gate.
- **El `archivist` no toca código.** Solo lee y propone.
- **Las propuestas con confianza < alta se marcan como
  experimentales** y se revocan si la siguiente sesión no las
  valida.

## Frecuencia recomendada

| Situación                                       | Acción                                    |
|-------------------------------------------------|-------------------------------------------|
| Sesión normal, nada nuevo                       | No invocar al learner.                    |
| Sesión con un patrón nuevo ≥ 3 veces            | Invocar al learner.                       |
| Sesión con bugs recurrentes de un mismo tipo    | Invocar al learner (causa raíz → regla).  |
| Antes de empezar una feature grande             | Invocar al learner para refrescar docs.   |

## Checkpoint C7 (auto-aprendizaje)

`CHECKPOINTS.md` tiene una sección C7 que audita que el learner se
invoca periódicamente y que las convenciones vivas reflejan la
realidad del código.