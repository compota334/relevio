<!-- Translated from site/articles/continue-claude-code-session-next-day.md fe0e4d8c6575. If they differ, the English one is right. -->
---
title: "Cómo continuar en Claude Code la sesión de ayer (y cuándo no)"
published: false
description: "claude --continue reabre tu última sesión y claude --resume te deja elegir. Qué recuperan, qué se pierde y cómo empezar mejor el segundo día."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/continue-claude-code-session-next-day/
---

Abre una terminal en el mismo directorio del proyecto y ejecuta:

```bash
claude --continue
```

Eso reabre la conversación más reciente de ese directorio. Si la sesión de ayer no fue la última, ejecuta `claude --resume` y elígela de la lista.

Por lo general no hace falta más. El resto de esta página trata de los casos en que no funciona, y de por qué, en un trabajo de varios días, tal vez no te convenga reabrir la sesión anterior.

## Si --continue abre otra sesión, o ninguna

Hay algunas cosas que suelen confundir, todas sacadas de la [documentación de sesiones](https://code.claude.com/docs/en/sessions) y de la [referencia de la CLI](https://code.claude.com/docs/en/cli-reference):

- **Directorio equivocado.** `--continue` (o `-c`) solo mira las sesiones del directorio en el que estás.
- **Tu última ejecución fue un script.** `--continue` omite las sesiones creadas con `claude -p` o con el Agent SDK. Para esas, usa `claude --resume <session-id>`.
- **Ya estás dentro de Claude Code.** Escribe `/resume` (alias `/continue`) para cambiar de sesión sin salir.
- **La transcripción ya no está.** Las transcripciones viven en `~/.claude/projects/<project>/<session-id>.jsonl` y se borran pasados `cleanupPeriodDays`, 30 días por defecto ([detalles](https://code.claude.com/docs/en/sessions#where-transcripts-are-stored)). Después de eso no hay nada que retomar. Subir ese ajuste es un cambio de una línea ([cómo impedir el borrado](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/)).

Para que mañana sea más fácil, ponle nombre a la sesión. Empiézala con `claude -n auth-refactor`, o ejecuta `/rename auth-refactor` en mitad de la sesión ([referencia de comandos](https://code.claude.com/docs/en/commands)). Después:

```bash
claude --resume auth-refactor
```

Si quieres probar otro enfoque sin tocar la conversación original, `claude --continue --fork-session` la retoma con un ID de sesión nuevo.

## Qué vuelve y qué no

Al retomar se cargan el historial de la conversación (mensajes, llamadas a herramientas y sus resultados), el modelo y, en la mayoría de los casos en la terminal, el modo de permisos ([qué restaura una sesión retomada](https://code.claude.com/docs/en/sessions#what-a-resumed-session-restores)).

No restaura algunas opciones de arranque, como `--mcp-config`, `--add-dir`, `--settings` y `--allowedTools`. Pásalas otra vez. Las tareas de Bash en segundo plano y las de monitoreo tampoco vuelven.

Y si la sesión se compactó, se abre a partir de una línea `Conversation compacted`. Lo que quedó resumido no se vuelve a cargar. En ese resumen suele haber ido a parar la parte útil: qué probaste, qué falló, por qué elegiste un camino y no otro ([cómo desactivar auto-compact](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/)).

## Por qué reabrir una sesión larga es un mal punto de partida

Una sesión que terminó cerca del tope de su ventana de contexto vuelve cerca del tope de su ventana de contexto. Pagas por recargarlo todo y después te queda poco espacio para la tarea de hoy. La documentación incluso menciona un diálogo "Resume this conversation?" (¿retomar esta conversación?) que puede aparecer en los planes Pro, Max y Ultra cuando retomas una conversación larga después de una pausa larga, con una estimación de cuánto de tu límite de uso de 5 horas consumiría.

Así que retoma la sesión vieja cuando quieras preguntarle algo ("¿por qué descartamos el enfoque de la cola?"). Para trabajo nuevo, empieza una sesión limpia y dale un resumen corto por escrito de cómo están las cosas.

## Los dos archivos que llevan el contexto de un día a otro

Cada sesión empieza con la ventana de contexto vacía. La [documentación sobre memoria](https://code.claude.com/docs/en/memory) señala `CLAUDE.md` para lo que debe pasar de una a otra. Divide lo que sabes en dos tipos:

**Los datos que seguirán siendo ciertos el mes que viene** van en `CLAUDE.md` (en `./CLAUDE.md` o `./.claude/CLAUDE.md`): comandos de compilación y de pruebas, convenciones, decisiones de arquitectura. La documentación sugiere mantenerlo por debajo de unas 200 líneas. `/init` crea uno y `/memory` lo edita.

**El estado del trabajo de hoy** va en una nota fechada, por ejemplo `docs/handoff/2026-12-03_retry-logic.md`. "La migración está a medio escribir, el test de reintentos sigue fallando y el enfoque de la cola queda descartado por el orden" es cierto hoy y será falso la semana que viene. En `CLAUDE.md` se cargaría en todas las sesiones futuras.

Haz commit de los handoffs. Así viajan con el código y no dependen de lo que pase con `~/.claude`. No sobrescribas los viejos; por el más nuevo se empieza, y el resto es historia.

## Qué poner en el handoff

Escríbelo antes de cerrar la sesión, mientras Claude todavía tiene todo cargado. Pídele que cubra:

1. En qué consiste el trabajo y por qué, en dos o tres frases.
2. Qué se hizo, con los hashes de los commits, para que la sesión siguiente lo compare con `git log` en vez de fiarse de la nota.
3. Qué archivos se tocaron.
4. Las lecciones que costaron un esfuerzo real, y solo esas.
5. El trabajo pendiente, con el próximo paso primero.
6. Por qué sigue abierto cada punto pendiente.
7. Todo lo que git no muestra: servicios en ejecución, cuál es el entorno de referencia, tareas largas que se pueden reanudar.

El punto 6 es el que más tiempo ahorra. "Arreglo de reintentos pendiente" no le dice nada a la sesión siguiente. "El arreglo obvio rompe la idempotencia porque el webhook puede llegar dos veces" le evita redescubrirlo a los golpes. Releer un archivo es barato; redescubrir tres caminos sin salida, no.

A la mañana siguiente, abre una sesión nueva y que el primer mensaje sea: "lee el último handoff de `docs/handoff/` antes de tocar código". La conversación de ayer sigue ahí para consultarla con `claude --resume`.

Al momento de escribir esto no existe una función de handoff incorporada. El pedido es [anthropics/claude-code#11455](https://github.com/anthropics/claude-code/issues/11455), "Session Handoff / Continuity Support", abierto en noviembre de 2025.

## Si prefieres no hacerlo a mano

Creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito y de código abierto para Claude Code, para que esta rutina sea automática. Qué hace:

- Le dice al agente cuán llena está su ventana de contexto, en tokens, más o menos cada 10%, y al 80% le da la lista de pasos para cerrar la sesión con un handoff.
- Escribe los handoffs en `docs/handoff/YYYY-MM-DD_<short-title>.md` y arma un índice de todos.
- `/relevio:kickoff` abre una sesión a partir del último handoff de tu rama; `/relevio:handoff` escribe uno.
- Cada handoff registra el comando `claude --resume <session-id>` de su conversación, y `/relevio:revisit <topic>` te encuentra una sesión vieja.
- Hace que el agente detenga sus subagentes, temporizadores y tareas en segundo plano antes de cerrar, o que anote en el handoff los que quieres mantener. En Linux además nombra cualquier proceso que una sesión cerrada haya dejado corriendo.
- Desactiva las tres compactaciones automáticas de Claude Code, sube `cleanupPeriodDays` a 36500 y, opcionalmente, guarda una copia cifrada de cada conversación.

No cambia lo que restaura `--resume`, y el handoff lo sigue escribiendo el agente, así que solo es tan bueno como lo que sabía la sesión. Lo que relevio agrega es el momento justo y la rutina: el aviso llega cuando todavía hay espacio para escribirlo.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
