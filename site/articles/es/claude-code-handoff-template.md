<!-- Translated from site/articles/claude-code-handoff-template.md 2b641b8c5ccd. If they differ, the English one is right. -->
---
title: "Plantilla de handoff para Claude Code, con buenos y malos ejemplos"
published: false
description: "Plantilla de handoff de Claude Code para copiar y pegar, y qué separa una nota con la que se puede seguir de otra que obliga a investigar."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/claude-code-handoff-template/
---

Pega esto al final de una sesión de Claude Code, mientras todavía tiene todo cargado:

```text
Escribe un handoff para la próxima sesión en docs/handoff/YYYY-MM-DD_<tema>.md y
haz commit. Usa exactamente estos encabezados. Donde no haya nada que decir, pon
"Nada".

## Where it stands
Dos o tres frases que se entiendan sin contexto previo.

## Pending, in order
Numerado, lo próximo primero, cada punto con detalle suficiente para empezarlo.

## Decided by the user
Lo que decidí, citando mis palabras y la pregunta que respondían.

## Do not try again, and why
Lo que descartaste, y por qué no funciona el arreglo obvio.

## Not verified
Lo que crees pero no comprobaste.

## Detail
Qué se hizo, con los hashes de los commits, y todo lo que git no muestra.
```

Mañana, abre una sesión nueva y empieza con: "Lee el último handoff de `docs/handoff/` y sigue desde su primer pendiente".

Ese es todo el método. El resto de esta página explica por qué esos encabezados y no otros, con ejemplos de handoffs reales de un proyecto de código abierto (traducidos y abreviados).

## Lo malo y lo bueno, lado a lado

**Trabajo pendiente.** Mal:

```text
- Arreglar el bug de reintentos
- Terminar la documentación
```

La sesión siguiente tiene que averiguar qué bug, dónde y qué significa "terminar". Bien:

```text
1. Un proyecto sin remoto en GitHub: la primera ejecución se detiene y pregunta
   por la rama principal. Si hay una sola rama local, usarla. Esto cambia una
   decisión anterior, así que pregunta antes de tocarlo.
```

Dice qué pasa, qué hacer y cuál es la única cosa con la que hay que tener cuidado.

**Callejones sin salida.** Mal:

```text
Los mensajes de error dieron trabajo.
```

Bien:

```text
Un mensaje de error tiene dos límites ocultos: 200 caracteres en el archivo de
estado y 150 en el aviso de inicio. Una URL dentro del motivo de una falla nunca
llega entera.
```

La primera es una sensación. La segunda ahorra una tarde.

**Decisiones.** Mal:

```text
El índice ya no se sube a git.
```

Una sesión nueva lee eso, ve que falta un archivo y, con la mejor intención, lo vuelve a agregar. Bien:

```text
Ante "¿sacamos el índice de git?", la respuesta fue "sí, sácalo".
```

Citar la pregunta importa tanto como la respuesta. Un sí sin pregunta se puede estirar hasta cubrir casi cualquier cosa.

## El encabezado que la gente omite

"Not verified" (sin verificar) suena a admitir algo. Es el que impide que una suposición se convierta en un hecho.

Una sesión escribe "el build de Windows funciona". Quería decir que la compilación terminó. La sesión siguiente lee "funciona", te dice que Windows está soportado, y la que viene después lo pone en el README. Nadie mintió en ningún momento. Si la primera nota hubiera dicho "compila para Windows; nadie lo ejecutó ahí", la cadena se corta.

## Qué dejar afuera

- **Lo que git ya sabe.** Nombra el commit. Una lista de archivos modificados envejece y `git show` no.
- **Lo que va en `CLAUDE.md`.** Los comandos de compilación y las convenciones siguen valiendo el mes que viene. Un handoff vale mañana.
- **El relato de la sesión.** La siguiente necesita saber dónde quedaron las cosas, no en qué orden llegaste.

Si la primera página no se puede leer en un minuto, pasa cosas a Detail. La sesión siguiente abre esa parte solo cuando una tarea lo necesita.

## Comprueba la nota antes de confiar en ella

Un handoff es una afirmación hecha en un momento. Puede haber habido trabajo después: un commit posterior a la nota, un merge de alguien de tu equipo. Antes de empezar con el punto 1, haz que el agente compare:

```bash
git log --oneline "$(git log -1 --format=%H -- docs/handoff)"..HEAD
```

Esos son los commits más nuevos que el último handoff. Si alguno ya hizo el punto 1, acabas de ahorrarte hacerlo dos veces.

## Quién debe escribirlo

La sesión que hizo el trabajo. Un segundo modelo que lea la transcripción puede listar qué cambió, pero el motivo por el que se descartó un camino suele estar en el razonamiento, no en un archivo. Además, cuesta tokens cada vez.

Escríbelo antes de que la ventana se llene. Una sesión al 95% tiene espacio para unas pocas líneas apuradas. Al 80% tiene espacio para hacerlo bien ([qué pasa al llegar al límite](https://compota334.github.io/relevio/es/articles/claude-code-context-window-full/)).

## Hacerlo sin tener que acordarte

Puedes guardar el prompt de arriba en un comando de barra (slash command), y tal vez no necesites más. Yo escribí [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito y de código abierto para Claude Code, porque siempre me olvidaba de ejecutar el mío a tiempo. Le dice al agente cuán llena está su ventana, le pide el handoff al 80%, imprime estos encabezados con la fecha, la rama y los commits ya completados, y le entrega la primera página a la sesión siguiente, junto con los commits hechos desde entonces. Si una sesión muere antes de escribir uno, la siguiente la nombra y te da el comando para reabrirla.

Escribe archivos Markdown en tu repo. No hay un servicio que mantener en marcha ni un segundo modelo que pagar. Los ejemplos de arriba vienen de [sus propios handoffs](https://github.com/compota334/relevio/tree/main/docs/handoff), que son públicos (en español).
