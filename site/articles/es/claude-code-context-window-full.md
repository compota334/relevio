<!-- Translated from site/articles/claude-code-context-window-full.md d7802c929947. If they differ, the English one is right. -->
---
title: "Claude Code: Prompt is too long (límite de contexto). Solución"
published: false
description: "¿Claude Code se detuvo con Prompt is too long o Context limit reached? Usa /compact o /clear. Por qué a veces falla auto-compact y cómo evitarlo."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/claude-code-context-window-full/
---

Escribe `/compact` y vuelve a enviar tu mensaje. Si eso también falla, escribe `/clear` y empieza una conversación nueva (con `/resume` puedes recuperar la anterior más tarde).

Esa es toda la solución. Tu conversación, sumada a lo que adjuntaste, superó la ventana de contexto del modelo, y por eso se rechazó el pedido. El resto de esta página trata de los casos en que esa solución no funciona, de por qué auto-compact no te salvó y de cómo dejar de toparte con esto en medio de una tarea.

## Si /compact no funciona

El error tiene algunas variantes, y el texto te dice en qué situación estás:

- `Context limit reached · /compact or /clear to continue` es el caso normal. Compacta o limpia.
- El mismo mensaje terminado en `auto-compact is off · /config to turn it on` significa que auto-compact está desactivado en tu configuración. Compactar a mano sigue funcionando.
- `Prompt is too long · automatic compaction failed: <some other error>` significa que la compactación se ejecutó y chocó con otra cosa, como un modelo no disponible o un fallo de autenticación. Según la [referencia de errores](https://code.claude.com/docs/en/errors), `/compact` va a seguir fallando con ese mismo error hasta que lo soluciones, así que corrige primero el error que se nombra.
- Un mensaje que dice que la conversación "cannot be compacted" (no se puede compactar) significa que hay un solo intercambio, así que no hay nada anterior que resumir. Usa `/clear` y reenvía con menos texto pegado, adjuntos más pequeños o menos herramientas.
- `Input is too long for requested model` es la versión de Amazon Bedrock del mismo problema.

Si detuviste a Claude mientras compactaba, no se compactó nada. La conversación no cambió y todavía lo necesita.

## Por qué no se activó auto-compact

Auto-compact viene activado por defecto y se supone que resume la conversación antes de que llegues a este punto. A veces no lo hace, y no te lo estás imaginando. Hay reportes públicos:

- [#66144](https://github.com/anthropics/claude-code/issues/66144) (abierto, v2.1.168): el contexto llega al 100%, no hay compactación automática y la sesión queda trabada hasta un `/compact` manual. Quien lo reporta dice que ocurre desde hace unas 12 versiones y que las instrucciones en `CLAUDE.md` no ayudaron.
- [#63015](https://github.com/anthropics/claude-code/issues/63015) (abierto, v2.1.153): la línea de estado decía 100% usado, mientras que la cuenta propia de quien lo reporta, sobre 200K, daba cerca del 90%, y no hubo compactación. El `/compact` manual funcionó.
- [#46348](https://github.com/anthropics/claude-code/issues/46348) (cerrado, v2.1.100): `Prompt is too long` repetido después de un adjunto grande. La teoría de quien lo reporta es que un solo pegado grande saltó por encima del umbral de una vez.

Parte de la confusión viene de que "100%" puede significar dos cosas distintas. En una sesión local, el `used_percentage` de la línea de estado se mide contra la ventana de compactación automática cuando auto-compact está activado, y contra la ventana de contexto completa cuando está desactivado (antes de v2.1.336 siempre era la ventana completa). Así que 100% puede significar "en el punto de compactación" y no "en el límite del modelo". Si dos herramientas te muestran números distintos, fíjate qué mide cada una antes de decidir qué está roto.

El umbral en sí se fija según el modelo. La [página de configuración de modelos](https://code.claude.com/docs/en/model-config) dice que los modelos actuales con ventana nativa de 1M compactan cerca de los 400K tokens, mientras que Sonnet 4.6 y Opus 4.6 sin contexto extendido (y cualquier modelo con `CLAUDE_CODE_DISABLE_1M_CONTEXT=1`) compactan en el límite de 200K. Puedes moverlo con `/autocompact 500k`, con el ajuste `autoCompactWindow`, con `claude --autocompact 500k` para un solo arranque o con `CLAUDE_CODE_AUTO_COMPACT_WINDOW`.

## Mira qué está llenando la ventana

Ejecuta `/context`. Dibuja tu uso actual como una cuadrícula de colores, sugiere qué recortar y, si ya pasaste el límite, dice por cuánto; por ejemplo, `Context exceeds the 200k-token limit by 94k tokens`.

Si quieres tener el número siempre a la vista, configura una línea de estado con `/statusline`. Recibe `context_window.used_percentage` y `context_window.remaining_percentage` en cada actualización ([documentación de la línea de estado](https://code.claude.com/docs/en/statusline)).

## Compactar sin perder lo que necesitas

Un `/compact` sin más deja que el resumidor decida qué importa. Se puede hacer mejor. Estas opciones salen de la [guía de la ventana de contexto](https://code.claude.com/docs/en/context-window):

1. Dile qué conservar: `/compact focus on the auth bug fix`.
2. Resume solo una parte de la conversación: `/rewind`, elige un mensaje y luego **Summarize from here** o **Summarize up to here**.
3. Libera espacio sin resumir nada: desactiva con `/mcp disable <name>` los servidores MCP que no estés usando, y recorta los archivos `CLAUDE.md` demasiado grandes (`/context` muestra cuáles pesan).

Ten claro qué pierdes. Después de compactar, Claude Code vuelve a cargar el `CLAUDE.md` de la raíz del proyecto y la memoria automática, y vuelve a leer hasta cinco archivos modificados recientemente. Todo lo demás, incluido lo que probaste, lo que falló y por qué, se convierte en un resumen. Hay además un reporte de resultados viejos de herramientas que se borran en sesiones largas sin ningún aviso de compactación ([#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Deja de toparte con el límite en mitad de una tarea

Lo molesto es que esto nunca pasa en un buen momento. El modelo no puede ver qué tan lleno está su propio contexto, así que empieza tan tranquilo una refactorización grande al 85% y se queda sin espacio a la mitad.

Lo que funciona es terminar tú la sesión mientras todavía hay espacio. Alrededor del 80%, deja de empezar cosas nuevas y termina lo que está abierto. Luego pide al agente que escriba en el repo un archivo de handoff corto: qué se hizo (con los hashes de los commits), qué queda y en qué orden, y por qué quedó algo abierto. Empieza la sesión siguiente haciendo que lea ese archivo antes de tocar el código. Una sesión nueva con una buena nota suele rendir más que una compactada.

Si además quieres que las conversaciones viejas se puedan reabrir con todo el detalle mediante `claude --resume`, [desactiva auto-compact](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/) e [impide que Claude Code borre las transcripciones a los 30 días](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/).

## Si quieres que eso se haga solo

Me cansé de hacer todo lo anterior a mano, así que creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito y de código abierto para Claude Code. Le dice al agente cuán llena está su ventana, en tokens usados y libres, en su primera llamada a una herramienta y luego más o menos cada 10%. Al 80% le entrega la lista de pasos para cerrar con un handoff fechado, avisa otra vez al 85, 90 y 95%, y al 99% detiene al agente hasta que confirmes. Si le dices que sí, también desactiva las tres compactaciones automáticas de Claude Code y sube `cleanupPeriodDays`, y puede devolver los valores que tenían antes. `/relevio:kickoff` abre la sesión siguiente a partir del último handoff.

Lo que no hace: agrandar la ventana de contexto ni arreglar los errores de auto-compact de arriba. Solo se asegura de que la sesión termine a propósito y no por sorpresa.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
