<!-- Translated from site/articles/claude-code-session-memory-tools-compared.md 1a860a2d724f. If they differ, the English one is right. -->
---
title: "Memoria de Claude Code entre sesiones: 8 herramientas comparadas"
published: false
description: "Claude Code olvida todo entre sesiones. Ocho herramientas que lo resuelven, de la memoria automática a plugins de handoff, y cuál te conviene."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/claude-code-session-memory-tools-compared/
---

Cada sesión nueva de Claude Code empieza con la ventana de contexto vacía. Las herramientas que resuelven esto son de dos tipos. Las herramientas de memoria registran lo que pasa mientras trabajas y lo vuelven a cargar solas: la memoria automática incluida en Claude Code, claude-mem y claude-remember. Las herramientas de handoff hacen que el agente escriba una nota al final de la sesión, y la sesión siguiente parte de esa nota: claude-handoff, cc-handoff, auto-handoff, handover y relevio.

Si quieres que simplemente recuerde, sin esfuerzo de tu parte, elige una herramienta de memoria. Si prefieres tener en cada cambio de sesión una nota legible que puedas revisar y corregir, elige una de handoff.

La versión corta, según el caso:

- Cero configuración, y sobre todo necesitas que se mantengan las preferencias y las reglas del proyecto: CLAUDE.md más la memoria automática, que ya vienen en Claude Code.
- Captura automática con búsqueda, y además usas Codex, Cursor u OpenCode: claude-mem.
- Resúmenes diarios automáticos guardados dentro de la carpeta del proyecto: claude-remember.
- Un comando `/handoff` que además te abra la sesión siguiente: claude-handoff.
- Handoffs guardados fuera del repo y cargados solo cuando los pides: cc-handoff.
- Sueles irte a mitad de la sesión: auto-handoff escribe uno después de 50 minutos de inactividad.
- Un único documento vivo de aprendizajes y caminos sin salida: handover.
- Un handoff por sesión en git, con un carril por rama para un equipo, y con la compactación y el borrado a los 30 días desactivados: relevio.

Las ocho, lado a lado:

| Herramienta | Quién escribe las notas, y cuándo | Dónde se guardan |
|---|---|---|
| **CLAUDE.md y memoria automática** | El primero lo escribes tú; la segunda la escribe Claude mientras trabajas | En el repo, y en `~/.claude/projects/<project>/memory/` |
| **claude-mem** | Un segundo agente, mientras trabajas | Una base de datos, `~/.claude-mem/claude-mem.db` |
| **claude-remember** | Haiku, como resúmenes diarios | `.remember/` en el proyecto |
| **claude-handoff** | El agente, cuando escribes `/handoff` | `~/.claude/projects/<encoded-cwd>/memory/` |
| **cc-handoff** | El agente, cuando escribes `/handoff` | `~/.claude/handoffs/<project>/` |
| **auto-handoff** | El agente, tras 50 minutos de inactividad | `docs/handoffs/`, sin commit |
| **handover** | El agente, cuando escribes `/handover` | Un solo archivo, `.claude/handover.md` |
| **Relevio** | El agente, cuando termina la sesión | `docs/handoff/`, con commit en git |

Aclaración: relevio es mío. Para que la comparación sea justa, todas las descripciones de abajo salen del README o la documentación de cada herramienta, leídos el 3 de diciembre de 2026 (la de relevio se actualizó el 30 de diciembre). Las cantidades de estrellas son de la API de GitHub, diciembre de 2026.

## Lo que ya viene: CLAUDE.md y la memoria automática

Claude Code tiene dos mecanismos propios ([documentación](https://code.claude.com/docs/en/memory)). CLAUDE.md contiene las instrucciones que escribes tú: `~/.claude/CLAUDE.md` para todos tus proyectos, `./CLAUDE.md` para uno solo, compartido por git. Se carga en todas las sesiones.

La memoria automática contiene notas que Claude escribe por su cuenta a partir de tus correcciones y preferencias. Vive en `~/.claude/projects/<project>/memory/`, se queda en tu máquina y la comparten todos los worktrees de un repositorio. Al empezar la sesión se cargan las primeras 200 líneas o 25KB de `MEMORY.md`. Viene activada por defecto en las sesiones locales; `/memory` la activa o desactiva, o puedes poner `autoMemoryEnabled: false`.

No hay nada que instalar, y convive con todas las herramientas de abajo. Está pensada para datos duraderos sobre ti y el proyecto, no para "dónde quedé ayer".

## claude-mem

El peso pesado del grupo, con 121.580 estrellas. Según su README, "ejecuta a su lado un segundo agente que toma notas mientras trabaja" ([README](https://github.com/thedotmack/claude-mem)). Unos hooks entregan cada llamada a una herramienta a un proceso local, un observador convierte esa actividad en observaciones y el agente las busca con herramientas MCP y una skill llamada mem-search. Una sesión nueva recibe un índice compacto de las observaciones relevantes y pide los detalles cuando los necesita. La inyección de memoria empieza en la segunda sesión de un proyecto.

El almacenamiento es SQLite en `~/.claude-mem/claude-mem.db`, con Chroma para sumar búsqueda semántica a la búsqueda por palabras clave. La sincronización en la nube es opcional. Las estadísticas de uso anónimas vienen activadas y se pueden desactivar, algo que conviene saber antes de instalar.

Se instala con `npx claude-mem install`, o con `/plugin marketplace add thedotmack/claude-mem` y luego `/plugin install claude-mem`. El observador puede correr en un servicio alojado (prueba de 30 días), con tu propia clave de OpenRouter o Gemini, o con tu plan de Anthropic. También funciona con Codex, Cursor, OpenCode y otros agentes. Apache-2.0.

## claude-remember

Guarda las sesiones automáticamente, las comprime con Haiku en resúmenes diarios por capas, y un hook SessionStart los vuelve a cargar sin que lo pidas ([README](https://github.com/Digital-Process-Tools/claude-remember)). Los archivos viven en `.remember/` dentro del proyecto (o en `~/.remember/<slug>/` en el modo de almacenamiento externo): `remember.md` es la nota de la última sesión, y luego vienen `now.md`, `today-*.md`, `recent.md` y `archive.md`.

Se instala con `/plugin marketplace add Digital-Process-Tools/claude-marketplace` y luego `/plugin install remember@dpt-plugins`. Necesita Python 3.9+, `jq` y un Claude CLI con acceso a Haiku; el README calcula menos de 0,01 dólares por guardado de sesión. La licencia es una "Community License" propia, gratuita para uso personal, educativo e interno de empresas según su archivo LICENSE, así que léela si eso te importa. 219 estrellas.

## claude-handoff (392fyc)

Una skill `/handoff` que convierte la conversación en un "Starting Prompt" (prompt de arranque) autosuficiente ([README](https://github.com/392fyc/claude-handoff)). Lo guarda en `~/.claude/projects/<encoded-cwd>/memory/session-handoff.md`, dentro de la carpeta de la memoria automática. Puede abrir una pestaña nueva de terminal con `claude`, y un hook SessionStart inyecta ahí el handoff. Solo se ejecuta cuando escribes `/handoff`.

Se instala con `claude plugin marketplace add 392fyc/claude-handoff` y luego `claude plugin install claude-handoff@claude-handoff`. Python 3.8+, solo la biblioteca estándar. MIT.

## cc-handoff (rhuss)

`/handoff` escribe un documento narrativo con cinco secciones: Session Summary, Key Decisions, Unfinished Work, Context & Gotchas y Next Steps ([README](https://github.com/rhuss/cc-handoff)). Los handoffs van a `~/.claude/handoffs/<project>/` con un encabezado YAML (proyecto, fecha y hora, rama, resumen), así que quedan fuera de tu repo. Al empezar la sesión, un hook te dice cuántos hay pendientes, y tú dices "load handoff" o "load latest handoff". Los cargados pasan a `consumed/`; los límites de retención se pueden configurar.

Se instala clonando el repositorio y ejecutando `make install`. Apache-2.0.

## auto-handoff (obie)

Este resuelve un problema puntual: te alejas y la sesión se enfría. Tras 50 minutos de inactividad, mientras la caché de prompts de una hora sigue vigente, ejecuta un comando de handoff ([README](https://github.com/obie/auto-handoff)). La skill que trae escribe `docs/handoffs/<timestamp>-<slug>.md` (objetivo, estado, decisiones, caminos sin salida, archivos, próximos pasos, preguntas abiertas) y no hace ningún commit. El tiempo de inactividad y el comando se pueden configurar, así que puede disparar el handoff de otra herramienta.

Se instala con `/plugin marketplace add obie/auto-handoff` y luego `/plugin install auto-handoff@auto-handoff`. Usa la API de plugins con function hooks, que el README describe como de acceso anticipado. MIT, 106 estrellas.

## handover (marcj)

En lugar de un archivo por sesión, handover mantiene un solo documento vivo, `.claude/handover.md`, que va acumulando aprendizajes, caminos sin salida y un registro de generaciones ([README](https://github.com/marcj/handover)). Tú ejecutas `/handover` cuando el contexto ronda el 80%; cada ejecución hace además un commit WIP. Si una sesión se cerró sin uno, `/takeover` lo recupera. Hay una línea de estado opcional que muestra el uso del contexto. El agente siguiente empieza cuando le dices que lea `.claude/handover.md`, que incluye una lista de arranque.

Se instala pidiéndole a Claude que lo instale desde el repositorio, o copiando los archivos de la skill en `.claude/skills/`. MIT, según el README.

## Relevio

Es mío, así que lee esta parte teniéndolo en cuenta ([README](https://github.com/compota334/relevio)). Cada sesión termina con un handoff escrito, un archivo fechado por sesión en `docs/handoff/`, con commit en git. El encabezado (fecha, rama, rango de commits, áreas tocadas y el comando `claude --resume`) se calcula a partir de git, no lo escribe el modelo, y un índice generado, que queda fuera de tus commits, lista todos los handoffs de todas las ramas.

Si le dices que sí, también cambia dos valores por defecto de Claude Code: pone `cleanupPeriodDays` en 36500 para que las conversaciones no se borren a los 30 días, y desactiva las tres compactaciones automáticas. Le informa al agente su uso de contexto en tokens más o menos cada 10%, y la lista de cierre llega al 80%. Una copia opcional, cifrada con age, conserva cada conversación en `~/.relevio/`.

Para empezar, `/relevio:kickoff` lee el último handoff de tu rama y sigue desde ahí, y solo pregunta qué rama continuar cuando tu último trabajo quedó en otra. En un equipo, cada rama es su propio carril ([equipos](https://github.com/compota334/relevio/blob/main/docs/teams.md)). Funciona en Linux, macOS y Windows; necesita un repositorio de git. Además de Claude Code funciona en ZCode, y en Codex a modo experimental. MIT.

## Cuándo relevio no es la opción correcta

- Quieres buscar en sesiones pasadas. Relevio no tiene búsqueda semántica ni de texto completo; `/relevio:revisit` encuentra sesiones a través del índice de handoffs. claude-mem tiene búsqueda por palabras clave y semántica.
- Quieres una memoria que se escriba sola. Relevio escribe un handoff solo cuando termina una sesión, cuando lo pides o cuando su aviso del 80% empuja al agente a hacerlo. La memoria automática, claude-mem y claude-remember van registrando sobre la marcha.
- No estás en un repositorio de git. Los handoffs de relevio viven en git.
- Quieres que las sesiones largas sigan solas. Relevio te aconseja desactivar la compactación, y entonces una sesión que llena su ventana se detiene en lugar de resumirse ([por qué](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/)).
- Usas Cursor, OpenCode u otro agente aparte de Claude Code y ZCode. El soporte de relevio para Codex es experimental: se probó dentro de un Codex real en Linux con un modelo simulado, todavía no en el trabajo diario, y la copia cifrada no guarda las conversaciones de Codex. claude-mem cubre Codex, Cursor, OpenCode y otros.

## Combinarlas

Estas herramientas no se excluyen. CLAUDE.md funciona con cualquiera de ellas, y auto-handoff puede disparar el comando de handoff de otro plugin. Elijas lo que elijas, comprueba que tus conversaciones viejas sobrevivan a la limpieza de 30 días que Claude Code trae por defecto ([detalles](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/)).

Para probar relevio:

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
