<!-- Translated from README.md ea6eb39abb20. If they differ, the English one is right. -->
# relevio

**La memoria compartida de tu equipo de agentes.** relevio les da a las sesiones de Claude
Code un solo lugar para pasarse el trabajo: qué está hecho, qué falta, quién está en qué y
qué depende de ti. Lo escribe en Markdown, dentro de tu repo, el mismo agente que
hizo el trabajo. Para una sesión o para muchas. Sin un segundo modelo, sin base de datos y
sin ningún servicio corriendo de fondo.

[English](../../README.md) · Español · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

![Una sesión real de Claude Code que empieza con /kickoff: lee el último handoff, revisa la rama, la versión y el historial, lista lo pendiente y pregunta por dónde seguir](../assets/demo.gif)

## Por qué

Cada sesión empieza de cero. Con un solo agente, vuelves a explicar lo que la sesión de ayer
ya sabía. Con varios, rehacen el trabajo de los otros, cambian los mismos archivos y te dejan
preguntas en ventanas que ya cerraste.

relevio hace que cada sesión termine con un **handoff** (el relevo): un archivo corto que dice
qué se hizo, qué falta y por qué. La siguiente sesión parte de ahí, la abra quien la abra.

## Cómo es un handoff

Uno real de este proyecto, abreviado:

> **Pendiente, en orden**
> 1. Un proyecto sin remoto en GitHub: el primer `/kickoff` se detiene y pregunta cuál es la
>    rama principal. Esto cambia una decisión anterior, así que pregunta antes de tocarlo.
>
> **No volver a intentar, y por qué**
> - Una URL dentro del motivo de una falla: el mensaje se corta a los 150 caracteres, así que
>   nunca llega completa.

Puedes leerlo, corregirlo y revisarlo en un pull request como cualquier otro archivo.

## Inicio rápido

**Necesitas:** Linux, macOS o Windows, y un proyecto que sea un repositorio de git (`git init`
crea uno). En Windows, [Git for Windows](https://git-scm.com/downloads/win). En Linux,
`curl`.

1. En Claude Code:

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. Abre una **sesión nueva** y saluda. relevio se presenta en tu idioma: qué está activo en
   este proyecto y qué decir para activar el resto.
3. Trabaja como siempre. Cuando termines, di "escribe el handoff". La próxima vez, abre una
   sesión con `/relevio:kickoff` y el agente sigue desde ahí.

Para la mayoría de los proyectos, eso es todo. Si el tuyo no tiene remoto, el agente pregunta
una sola vez cuál es la rama principal. Para compartir relevio con otras personas en un repo, o
para usarlo en ZCode o Codex: [docs/install.md](../install.md).

## Dos formas de trabajar

| | Un agente a la vez | Modo equipo |
|---|---|---|
| **Para** | Tú y una sesión | Un agente que dirige a otros, o varias sesiones a la vez |
| **Cómo se activa** | Viene activado | Di "activa el modo equipo". Pregunta "¿qué es relevio?" y te dice si a este proyecto le conviene |
| **La siguiente sesión sabe** | Lo que dejó la anterior | Cómo está el proyecto completo, quién dirige, qué sigue abierto y qué depende de ti |
| **Qué agrega** | Un handoff por sesión, en `docs/handoff/` | Un archivo más, `docs/STATE.md`, que relevio revisa para que no quede desactualizado |

La instalación es la misma para los dos, y puedes cambiar de opinión: si borras `docs/STATE.md`,
termina el modo equipo. relevio no lanza agentes ni les da órdenes. De eso se encargan tú,
Claude Code o la herramienta que ya uses. relevio evita que se pierda lo que saben.
[Más sobre el modo equipo](../reference.md#team-mode-a-project-led-by-one-agent).

## Qué obtienes

- **Handoffs escritos por quien sabe.** Cuando la conversación llega al 80% de su capacidad, o
  cuando lo pides, el mismo agente que hizo el trabajo lo deja por escrito. Ningún otro modelo
  lo resume.
- **Menos choques.** Antes de la primera edición, el agente revisa si otra rama abierta tiene
  commits que cambian los mismos archivos. Funciona mejor con una rama por sesión. Un tablero
  muestra las ramas que tienen handoff: quién, qué y hasta dónde llegó.
- **Un agente que sabe cuánto espacio le queda.** No puede ver su propia ventana de contexto.
  relevio se lo dice.
- **Trabajo que sigue cuando te vas.** Di "me voy, sigue por tu cuenta": tus preguntas te
  esperan, todas juntas (Claude Code).
- **Conversaciones que se conservan.** Claude Code borra las sesiones de la terminal a los 30 días
  y reemplaza las largas por un resumen. relevio cambia los dos ajustes y te avisa. Hay un
  historial cifrado opcional.

## Dónde funciona

| | Handoffs y modo equipo | Avisos de contexto | Sigue trabajando sin ti, historial cifrado |
|---|---|---|---|
| **Claude Code** | Sí | Sí | Sí |
| **ZCode** | Sí; relevio no puede saber si la sesión que dirige al equipo sigue abierta | Sí, cuando actives sus hooks; necesita `python3` | No |
| **Codex** (experimental, no en Windows) | Sí; relevio no puede saber si la sesión que dirige al equipo sigue abierta | Sí | No |

## Cuándo no es para ti

- Tus sesiones son cortas y no tienen relación entre sí: no hay nada que pasar.
- Quieres que una misma conversación siga sola cuando se llena: relevio desactiva a propósito el
  resumen automático y empieza una sesión nueva a partir del handoff.
- Quieres algo que lance y dirija una flota de agentes: relevio no lo hace.
- Quieres buscar en todo lo que hiciste alguna vez: para eso hay herramientas de memoria
  como claude-mem.

## Tus datos

relevio no tiene servidor y no le envía tu código ni tus conversaciones a nadie. Los handoffs
son archivos de tu repo: el agente hace commit y push a tu propio remoto, así que **en un repo
público son públicos**. relevio se conecta a internet para hacer fetch de tus remotos, para ver
si hay una versión nueva y para descargar su programa una vez por versión, verificado con una
suma de verificación publicada. El historial opcional también puede guardar una copia cifrada donde tú elijas.
[Más](faq.es.md#envía-mi-código-o-mis-conversaciones-a-algún-lado).

## Documentación

- [Instalar, actualizar, desinstalar](../install.md), y qué agrega a tu proyecto
- [Cómo funciona, en el día a día](../how-it-works.md)
- [Equipos: ramas, tablero y quién tocó qué](../teams.md)
- [Referencia: cada mensaje, ajuste y límite](../reference.md)
- [El historial cifrado](../archive.md)
- [Preguntas](faq.es.md)
- [Cómo se midió la adaptación a ZCode](../2026-08-26_zcode-investigation.md)

relevio se desarrolla con relevio: sus propios [handoffs](../handoff/) y su [estado](../STATE.md)
están en este repositorio, en español.

## Guías

Respuestas más largas, primero con la solución manual y con enlaces a las fuentes. Están en inglés:

- [How to run several Claude Code sessions on one project without losing track](https://compota334.github.io/relevio/articles/run-several-claude-code-sessions/)
- [How to stop parallel AI agents from overwriting each other's work](https://compota334.github.io/relevio/articles/stop-parallel-ai-agents-overwriting-work/)
- [How to leave Claude Code working on its own and find it done, not stuck](https://compota334.github.io/relevio/articles/leave-claude-code-working-alone/)
- [Claude Code deletes conversations after 30 days: the one-line fix](https://compota334.github.io/relevio/articles/claude-code-deletes-conversations/)
- [How to recover deleted Claude Code conversations](https://compota334.github.io/relevio/articles/recover-deleted-claude-code-conversations/)
- [How to disable auto-compact in Claude Code (all three settings)](https://compota334.github.io/relevio/articles/claude-code-disable-auto-compact/)
- [Claude Code context limit reached (Prompt is too long): how to fix it](https://compota334.github.io/relevio/articles/claude-code-context-window-full/)
- [How to continue yesterday's Claude Code session (and when you shouldn't)](https://compota334.github.io/relevio/articles/continue-claude-code-session-next-day/)
- [Claude Code handoff template: what to write, with good and bad examples](https://compota334.github.io/relevio/articles/claude-code-handoff-template/)
- [Claude Code memory between sessions: 8 tools compared](https://compota334.github.io/relevio/articles/claude-code-session-memory-tools-compared/)

## Licencia

[MIT](../../LICENSE)
