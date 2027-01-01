<!-- Translated from site/articles/claude-code-disable-auto-compact.md ca74cc852bbd. If they differ, the English one is right. -->
---
title: "Cómo desactivar auto-compact en Claude Code (los tres ajustes)"
published: false
description: "Claude Code compacta de tres formas, no de una. Los ajustes que desactivan las tres, dónde ponerlos y qué deja de funcionar cuando lo haces."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/
---

Pon esto en `~/.claude/settings.json`, junto a las claves que ya tengas:

```json
{
  "autoCompactEnabled": false,
  "precomputeCompactionEnabled": false,
  "idleCompaction": false
}
```

Ese archivo vale para todos los proyectos de tu máquina. Si solo lo quieres para un repositorio, usa en su lugar el `.claude/settings.json` de ese proyecto; si haces commit de ese archivo, todos los que clonen el repo tendrán el mismo comportamiento.

Escribir `/compact` tú mismo sigue funcionando. Estas claves solo impiden que Claude Code lo haga por su cuenta.

## Por qué tres claves y no una

La mayoría de las respuestas que vas a encontrar mencionan `autoCompactEnabled` y ahí se quedan. En las versiones actuales con esa alcanza: si está desactivada, Claude Code no hace ninguna de las tres (lo comprobé en la v2.1.316). Yo desactivo también las otras dos, para que sigan así si alguien vuelve a activar la primera. Las tres vienen activadas por defecto:

- `autoCompactEnabled` resume la conversación cuando se llena la ventana de contexto.
- `precomputeCompactionEnabled` escribe ese resumen en segundo plano, antes de que haga falta. Si viste "Compacted using a summary written while you were away" (compactado con un resumen escrito mientras no estabas), es esta.
- `idleCompaction` (desde v2.1.290) compacta una conversación larga que dejaste inactiva cerca de una hora, poco antes de que venza su caché de prompts. Aparece como "Compacted while idle" (compactado estando inactivo).

Si tu versión de Claude Code es anterior y no conoce alguna de estas claves, agrégala igual. Las versiones viejas ignoran las claves que no reconocen, y tenerla puesta evita que una actualización posterior vuelva a compactar sin que te enteres.

## A qué renuncias

Con la compactación desactivada, una sesión que llena su ventana de contexto se detiene con un error. Nada la resume para seguir adelante. Ese es el trato: conservas la conversación completa y también pierdes la red de seguridad.

El problema es que el modelo no puede ver qué tan llena está su propia ventana. Tú sí, en tu línea de estado. Él no, así que empieza tan tranquilo una refactorización grande al 85% y se queda sin espacio por la mitad, con un cambio a medio aplicar como última cosa de la sesión.

Desactivar estas claves tampoco garantiza que una sesión larga conserve todos los detalles. Hay reportes de resultados viejos de herramientas que se borran en sesiones largas por un mecanismo que estos ajustes no controlan ([anthropics/claude-code#42542](https://github.com/anthropics/claude-code/issues/42542)).

## Terminar las sesiones tú

Así que el reemplazo de auto-compact es detenerte antes del límite y dejar una nota para la sesión siguiente:

1. Con la ventana cerca del 80%, deja de empezar trabajo nuevo y lleva lo que esté abierto hasta un punto que tenga sentido.
2. Pide al agente un handoff: qué se hizo (con los hashes de los commits), qué falta y en qué orden, y por qué quedó algo abierto. Guárdalo como un archivo fechado en el repositorio, para que viaje con el código.
3. Abre la sesión siguiente haciendo que el agente lea ese archivo antes de tocar código.

La conversación anterior queda entera en el disco, así que puedes reabrirla con `claude --resume` y preguntar por qué se hizo algo. Eso funciona hasta que Claude Code la borra: por defecto elimina las conversaciones de más de 30 días, según `cleanupPeriodDays` ([cómo impedirlo](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/)).

## Si quieres que te lo dejen configurado

Creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito y de código abierto para Claude Code, para que los pasos de arriba sean lo normal. Si le dices que sí, pone las tres claves en `false` y sube `cleanupPeriodDays`, y puede devolver los valores que tenían antes. Le informa al agente el uso del contexto en tokens más o menos cada 10% y, al 80%, le da la lista de pasos para cerrar con un handoff. `/relevio:handoff` escribe uno y `/relevio:kickoff` empieza la sesión siguiente a partir del más reciente. Hay además una copia cifrada opcional, que conserva cada conversación fuera de `~/.claude`.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

No agranda la ventana: si el agente sigue de largo pese a los avisos, la sesión igual termina en error. Lo que cambia es que detenerse a tiempo pasa a ser la rutina y deja de ser algo que tienes que recordar.
