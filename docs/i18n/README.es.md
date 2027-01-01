<!-- Translated from README.md 6bb589c0e289. If they differ, the English one is right. -->
# <picture><source media="(prefers-color-scheme: dark)" srcset="../assets/logo-dark.svg"><img src="../assets/logo-light.svg" alt="relevio" height="52"></picture>

**Memoria compartida para Claude Code.** Al final de cada sesión, el agente escribe en tu repo
qué se hizo, qué falta y por qué. La siguiente parte de ahí: la tuya, la de alguien de tu
equipo o la de otro agente. Relevio además avisa cuando dos ramas cambian los mismos archivos,
y conserva todas las conversaciones, y puede guardar una copia cifrada que solo tú puedes abrir.

[English](../../README.md) · Español · [Português](README.pt-BR.md) · [简体中文](README.zh-Hans.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [Українська](README.uk.md)

[![Tests](https://github.com/compota334/relevio/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/compota334/relevio/actions/workflows/test.yml) [![Latest release](https://img.shields.io/github/v/release/compota334/relevio)](https://github.com/compota334/relevio/releases/latest) [![License: MIT](https://img.shields.io/github/license/compota334/relevio)](../../LICENSE)

![Una sesión real de Claude Code: Relevio se presenta, /kickoff lee la nota de la sesión anterior y arregla lo primero que falta, y el panel hace tres preguntas que se contestan con una tecla](../assets/demo.gif)

## Por qué

| Hoy | Con relevio |
|---|---|
| Cada sesión empieza sin saber dónde quedó la anterior, y lo vuelves a explicar | Lee la nota que dejó la sesión anterior y te dice en qué habían quedado las cosas |
| Una conversación larga se reemplaza por un resumen, y se pierde lo que habían acordado | Dices que sí una vez, y nada se resume solo. Antes de que la conversación se llene, el agente escribe lo que importa, y tú abres una nueva que sigue desde ahí |
| Claude Code borra las conversaciones de la terminal a los 30 días | Dices que sí una vez, y ese borrado se desactiva. Si aun así se pierde una, por un error o un disco roto, una copia cifrada puede recuperarla |
| Dos personas, o dos agentes, cambian los mismos archivos sin saberlo | Antes de su primera edición, el agente busca otras ramas con commits en esos archivos, y te avisa |
| Te vas, y el agente se detiene en la primera pregunta | Sigue con lo que puede, y te guarda sus preguntas, todas juntas |

## Qué obtienes

- **Un handoff por cada sesión.** Esa es la nota: qué se hizo, qué falta, qué decidiste
  y qué no volver a intentar. La escribe el agente que hizo el trabajo, no un segundo modelo
  que lo resume. Puedes leerla y corregirla como cualquier archivo. Di "escribe el handoff"
  cuando termines, o deja que relevio lo pida cerca del 80% del límite de la conversación.
- **Todas las conversaciones, conservadas.** Puedes reabrir una vieja semanas después y preguntarle
  por qué algo se hizo de esa manera. `/relevio:revisit` la encuentra por tema.
- **Una copia cifrada de tus chats** (opcional). Di "configura la copia cifrada". Empieza
  con las conversaciones que ya tienes, y agrega cada nueva cuando termina su sesión.
  Todo se cifra en tu computadora. Tú eliges si además va una copia a tu propio Google
  Drive, Dropbox, Backblaze B2 o S3 (a través de una carpeta sincronizada, o con `rclone`, un programa gratuito), con los nombres también cifrados, y puedes traer todo
  de vuelta en una computadora nueva. Hay dos claves, una frase de contraseña y una clave de recuperación, y solo tú
  las tienes: si pierdes las dos, nadie puede abrirla. [Cómo funciona](../archive.md).
- **Una sola historia para todas las personas del proyecto.** Los handoffs viajan con el código, en git. Una vez que hiciste push del tuyo,
  alguien de tu equipo puede seguir desde donde se detuvo tu sesión. Pide el tablero y ves cada
  rama abierta que tiene un handoff: quién, qué y hasta dónde llegó. El aviso sobre archivos ve los
  commits de esta computadora y los que ya tienen push. No ve el trabajo sin commit, los
  commits de alguien de tu equipo que no tienen push, ni a dos agentes en la misma rama. [Para varias personas](../teams.md).
- **Trabajo que sigue cuando te vas.** Di "me voy, sigue por tu cuenta". El agente no recibe
  permisos nuevos, así que un permiso que tenga que pedir todavía puede detenerlo.
- **Un agente que dirige a otros agentes** (modo equipo). Un archivo más dice cómo está el proyecto
  completo: qué sigue abierto, quién dirige, qué se decidió y qué depende de ti. Relevio te dice
  qué líneas están desactualizadas. Aquí el equipo son los agentes, no las personas. [Dos formas de trabajar](#dos-formas-de-trabajar).
- **Un agente que sabe cuánto espacio le queda.** No puede verlo por sí mismo. Relevio
  se lo dice, para que no empiece algo grande sin espacio para terminarlo.

## Cómo es un handoff

Líneas reales de este proyecto, abreviadas y traducidas:

> **Pendiente, en orden**
> 1. Un proyecto sin remoto en GitHub: el primer `/kickoff` se detiene y pregunta cuál es la
>    rama principal. Esto cambia una decisión anterior, así que pregunta antes de tocarlo.
>
> **No volver a intentar, y por qué**
> - Una URL dentro del motivo de una falla: el mensaje se corta a los 150 caracteres, así que
>   nunca llega completa.

Puedes leerlo, corregirlo y revisarlo en un pull request como cualquier otro archivo.

## Qué se comparte y qué sigue siendo tuyo

| | Dónde está | Quién puede leerlo | Cifrado |
|---|---|---|---|
| **Handoffs y estado del proyecto** | En tu repo: `docs/handoff/` y `docs/STATE.md` | Quien pueda leer el repo. **En un repo público, todo el mundo** | No |
| **Conversaciones completas** | En tu computadora, donde Claude Code las guarda | Tú | No |
| **Copia cifrada** (opcional) | En tu computadora, y en tu propia nube si quieres | Solo alguien con tus claves | Sí. En tu computadora, una lista con nombres y tamaños de carpetas no lo está |

Relevio no comparte conversaciones entre personas: tu equipo recibe el handoff, que puede
citar lo que decidiste, y no el chat. No tiene servidor ni cuenta, y no le envía tu código ni tus conversaciones a nadie. Tal como viene, se conecta
a internet solo para hacer fetch de tus propios remotos, para ver si hay una versión nueva y para descargar su
programa una vez por versión. [Más](faq.es.md#envía-mi-código-o-mis-conversaciones-a-algún-lado).

## Inicio rápido

**Necesitas:** Linux, macOS o Windows, y un proyecto que sea un repositorio de git (`git init`
crea uno). En Windows, [Git for Windows](https://git-scm.com/downloads/win). En Linux,
`curl`.

**La forma fácil:** pega esto en Claude Code, y él lo instala por ti:

```text
Instálame el plugin relevio. Ejecuta: claude plugin marketplace add compota334/relevio
Después ejecuta: claude plugin install relevio@relevio
Si esta carpeta no es un repositorio de git, explica qué es eso y ofrece convertirla en uno.
```

**O paso a paso:**

1. En Claude Code, escribe:

   ```
   /plugin marketplace add compota334/relevio
   /plugin install relevio@relevio
   ```

2. Abre una **sesión nueva** y saluda. Relevio se presenta en tu idioma: qué está activo
   en este proyecto y qué decir para activar el resto.
3. Trabaja como siempre. Cuando termines, di "escribe el handoff". La próxima vez, abre una
   sesión con `/relevio:kickoff` y sigue desde ahí.

Para la mayoría de los proyectos, eso es todo. Si el tuyo no tiene remoto, el agente pregunta
una sola vez cuál es la rama principal. Para compartir relevio con otras personas en un repo, o
para usarlo en ZCode o Codex: [docs/install.md](../install.md).

## Qué cambia en tu computadora

- **Dos hábitos de Claude Code, para todos tus proyectos, y solo si dices que sí.** En la primera
  sesión te pregunta: ¿puede Claude Code dejar de borrar conversaciones viejas, y dejar de reemplazar
  las largas por un resumen? Puedes aceptar solo una, y cambiar de idea después. Son cuatro líneas en
  `~/.claude/settings.json`: [cuáles son](../reference.md#claude-codes-settings-only-if-you-say-yes).
  Si tu empresa administra esos ajustes, mandan los de la empresa.
- **Sin resúmenes automáticos, una conversación llena se detiene.** Por eso al agente se le pide
  escribir el handoff mucho antes. Todavía puedes escribir `/compact` cuando quieras.
- **Un programa de unos 7 MB**, descargado de los releases de este repo y usado solo si su
  huella es la publicada.
- **Commits en tu repo:** el agente hace commit de cada handoff y le hace push junto con tu trabajo.
  En el repo de un cliente, o si los quieres solo para ti, no instales el plugin: usa el
  [instalador por script con `--private`](../install.md#option-2-script-installer-one-repo-shared-with-your-team),
  que los deja fuera de git con unas líneas en `.gitignore`. Nunca los dos en un mismo proyecto.
- **Para quitarlo:** primero di "deshaz los ajustes de relevio" en una sesión, y luego
  `claude plugin uninstall relevio@relevio`. Tus handoffs y tu copia cifrada se quedan:
  [qué más se queda](../install.md#uninstall). Relevio es gratis y de código abierto, bajo la licencia MIT.

## Cómo se compara

| | Para qué sirve | Qué agrega relevio |
|---|---|---|
| **CLAUDE.md y memoria automática** | Reglas, preferencias y datos duraderos sobre el proyecto | En qué está el trabajo hoy. Usa las dos cosas |
| **`claude --resume`** | Reabrir una conversación, en la computadora que la tiene | Una nota desde la que puede partir cualquier sesión o persona del equipo. Y la conversación sigue ahí para reabrirla |
| **claude-mem y otras herramientas de memoria** | Registrar todo por su cuenta, y buscar en ello | Una sola nota, escrita por quien hizo el trabajo, que puedes revisar. No tiene búsqueda sobre todo |

[Ocho herramientas comparadas](https://compota334.github.io/relevio/es/articles/claude-code-session-memory-tools-compared/), con cuándo elegir cada una.

## Dos formas de trabajar

| | Un agente a la vez | Varios agentes (modo equipo) |
|---|---|---|
| **Para** | Tú y una sesión | Un agente que dirige a otros, o varias sesiones a la vez |
| **Cómo se activa** | Viene activado | Di "activa el modo equipo". Pregunta "¿qué es relevio?" y te dice si a este proyecto le conviene |
| **La siguiente sesión sabe** | Lo que dejó la anterior | Cómo está el proyecto completo, quién dirige, qué sigue abierto y qué depende de ti |
| **Qué agrega** | Un handoff por sesión, en `docs/handoff/` | Un archivo más, `docs/STATE.md`, que relevio revisa para que no quede desactualizado |

La instalación es la misma para los dos, y puedes cambiar de opinión: si borras `docs/STATE.md`,
termina el modo equipo. Relevio no lanza agentes ni les da órdenes. Eso queda en tus manos,
en las de Claude Code o en las de la herramienta que ya uses. Relevio evita que se pierda lo que saben.
[Más sobre el modo equipo](../reference.md#team-mode-a-project-led-by-one-agent).

## Dónde funciona

| | Handoffs y modo equipo | Avisos de contexto | Sigue trabajando sin ti, copia cifrada |
|---|---|---|---|
| **Claude Code** | Sí | Sí | Sí |
| **ZCode** | Sí; no puede saber si la sesión que dirige sigue abierta | Sí, cuando actives sus hooks; necesita `python3` | No |
| **Codex** (experimental, no en Windows) | Sí; no puede saber si la sesión que dirige sigue abierta | Sí | No |

## Cuándo no es para ti

- Tus sesiones son cortas y no tienen relación entre sí: no hay nada que traspasar.
- Quieres que una misma conversación siga sola cuando se llena: puedes dejar activado el resumen
  automático, pero relevio está hecho para empezar una sesión nueva a partir del handoff.
- Quieres algo que lance y dirija una flota de agentes: relevio no lo hace.
- Quieres buscar en todo lo que hiciste alguna vez: eso lo hace una herramienta de memoria
  como claude-mem.

## Documentación

- [Instalar, actualizar, desinstalar](../install.md), y qué agrega a tu proyecto
- [Cómo funciona, en el día a día](../how-it-works.md)
- [Equipos: ramas, tablero y quién tocó qué](../teams.md)
- [Referencia: cada mensaje, ajuste y límite](../reference.md)
- [La copia cifrada](../archive.md)
- [Privacidad: qué lee, qué guarda y qué envía](../privacy.md)
- [Preguntas](faq.es.md)
- [Cómo se midió la adaptación a ZCode](../2026-08-26_zcode-investigation.md)

Relevio se desarrolla con relevio: sus propios [handoffs](../handoff/) y su [estado](../STATE.md)
están en este repositorio, en español.

## Guías

Respuestas más largas, primero con la solución manual y con enlaces a las fuentes:

- [Copia de seguridad cifrada de tus conversaciones de Claude Code](https://compota334.github.io/relevio/es/articles/back-up-claude-code-conversations/)
- [Varias sesiones de Claude Code en un proyecto sin perder el hilo](https://compota334.github.io/relevio/es/articles/run-several-claude-code-sessions/)
- [Cómo evitar que agentes de IA en paralelo se pisen el trabajo](https://compota334.github.io/relevio/es/articles/stop-parallel-ai-agents-overwriting-work/)
- [Cómo dejar a Claude Code trabajando solo y que no se trabe](https://compota334.github.io/relevio/es/articles/leave-claude-code-working-alone/)
- [Claude Code borra conversaciones a los 30 días: cómo evitarlo](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/)
- [Cómo recuperar conversaciones borradas de Claude Code](https://compota334.github.io/relevio/es/articles/recover-deleted-claude-code-conversations/)
- [Cómo desactivar auto-compact en Claude Code (los tres ajustes)](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/)
- [Claude Code: Prompt is too long (límite de contexto). Solución](https://compota334.github.io/relevio/es/articles/claude-code-context-window-full/)
- [Cómo continuar en Claude Code la sesión de ayer (y cuándo no)](https://compota334.github.io/relevio/es/articles/continue-claude-code-session-next-day/)
- [Plantilla de handoff para Claude Code, con buenos y malos ejemplos](https://compota334.github.io/relevio/es/articles/claude-code-handoff-template/)
- [Memoria de Claude Code entre sesiones: 8 herramientas comparadas](https://compota334.github.io/relevio/es/articles/claude-code-session-memory-tools-compared/)

## Licencia

[MIT](../../LICENSE)
