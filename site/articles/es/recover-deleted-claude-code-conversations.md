<!-- Translated from site/articles/recover-deleted-claude-code-conversations.md d141cad0a356. If they differ, the English one is right. -->
---
title: "Cómo recuperar conversaciones borradas de Claude Code"
published: false
description: "¿claude --resume no encuentra una sesión vieja? Qué se puede recuperar tras la limpieza de Claude Code, dónde buscar una copia y cómo volver a ponerla."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/recover-deleted-claude-code-conversations/
---

Respuesta corta: solo si existe una copia del archivo en otro lado. Claude Code no tiene papelera ni forma de deshacer el borrado de las transcripciones que elimina su limpieza. Si una copia de seguridad, una instantánea del sistema de archivos o una carpeta sincronizada atraparon el archivo antes del borrado, puedes volver a ponerlo y `claude --resume` lo abrirá. Si nada lo hizo, la conversación se perdió, aunque alguna lista todavía la muestre.

Antes de ponerte a buscar, evita que la limpieza se lleve más. Agrega esto a `~/.claude/settings.json` (crea el archivo si no existe):

```json
{
  "cleanupPeriodDays": 36500
}
```

Son 100 años. Tiene que ser en tu configuración de usuario, no en el `.claude/settings.json` de un proyecto, porque la limpieza recorre todos los proyectos de la máquina. Si tu organización fija `cleanupPeriodDays` en la configuración administrada, manda la suya.

## Por qué desapareció la conversación

Claude Code guarda cada conversación como un archivo sin cifrar, `~/.claude/projects/<project>/<session>.jsonl`, con el ID de la sesión como nombre. Una carpeta `<session>/` a su lado contiene los `subagents/` y los `tool-results/` de la sesión.

Un paso de limpieza borra esos archivos cuando superan `cleanupPeriodDays`. El valor por defecto es 30 días. El mínimo es 1, y `0` se rechaza por no ser válido ([documentación de Claude Code: datos de la aplicación](https://code.claude.com/docs/en/claude-directory#application-data)). No hay ningún aviso. En octubre de 2025, Simon Willison lo llamó "un comportamiento por defecto muy feo" ([Don't let Claude Code delete your session logs](https://simonwillison.net/2025/Oct/22/claude-code-logs/)).

Desde Claude Code v2.1.248, las sesiones que empezaste o continuaste por última vez en la aplicación de escritorio de Claude se conservan sin importar su antigüedad, salvo que la configuración administrada fije `cleanupPeriodDays`. Las que se borran son las de la terminal y del IDE.

## Sigue en la lista, pero al retomar dice "session not found"

Una entrada de la lista son solo metadatos. La conversación vivía en el archivo `.jsonl`, y la lista no se entera cuando ese archivo desaparece. Dos reportes muestran hasta dónde llega esto:

- En [anthropics/claude-code#62959](https://github.com/anthropics/claude-code/issues/62959) (Claude Desktop en Windows, Claude Code 2.1.149), la barra lateral seguía mostrando sesiones que la limpieza de 30 días había borrado, y al hacer clic en una aparecía "session not found on disk" (sesión no encontrada en disco). Quien lo reportó contó 26 entradas rotas de 38. Un bot cerró el issue por inactividad; no se corrigió.
- En [#41458](https://github.com/anthropics/claude-code/issues/41458), los archivos `sessions-index.json` todavía listaban 490 sesiones cuyos archivos `.jsonl` faltaban todos.

Si el archivo no está en el disco, la entrada no lo va a traer de vuelta.

## Mira qué queda en el disco

Cuántas transcripciones tienes y cuánto espacio ocupan:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Cada proyecto tiene una carpeta con el nombre de su ruta, con los separadores convertidos en guiones: `/home/user/work/my-repo` pasa a ser `-home-user-work-my-repo`. Para listar las transcripciones de un proyecto, de la más vieja a la más nueva:

```bash
ls -ltr ~/.claude/projects/-home-user-work-my-repo/*.jsonl | head
```

Si la más antigua tiene unos 30 días, la limpieza estuvo corriendo. Para encontrar una conversación por algo que recuerdes de ella:

```bash
grep -l 'a phrase you remember' ~/.claude/projects/*/*.jsonl
```

Hay un archivo que la limpieza no toca: `~/.claude/history.jsonl`. Guarda los prompts que escribiste, con fecha y hora y la ruta del proyecto, hasta que tú lo borres (la documentación menciona una excepción: una configuración HIPAA también lo recorta). No tiene ninguna respuesta de Claude ni salida de herramientas, pero te dice qué sesiones existieron y qué pediste en ellas, lo que ayuda cuando revisas copias de seguridad:

```bash
grep 'my-repo' ~/.claude/history.jsonl | tail -20
```

## Busca una copia en tus respaldos

Cualquier cosa que haya copiado tu carpeta personal antes del borrado puede tenerla:

- Time Machine en macOS, Historial de archivos o Versiones anteriores en Windows, una instantánea del sistema de archivos en Linux.
- Un programa de copias de seguridad que ejecutes tú, o un repositorio de dotfiles.
- Una carpeta sincronizada con la nube, si `~/.claude` o una copia suya estaba dentro.

Lo que buscas es `~/.claude/projects/<project>/` tal como estaba antes de que la conversación cumpliera 30 días (o el valor que tuviera tu `cleanupPeriodDays`). `.claude` es una carpeta oculta, así que primero comprueba que la copia la haya incluido. Restaura en una ubicación temporal, no directamente sobre `~/.claude`.

## Vuelve a poner el archivo para que claude --resume lo abra

1. Antes que nada, asegúrate de haber subido `cleanupPeriodDays` (arriba en esta página). Un archivo viejo que vuelves a poner con el valor por defecto de 30 días queda expuesto a la próxima limpieza.
2. Cópialo a la carpeta de su propio proyecto con su nombre original: `~/.claude/projects/<project>/<session>.jsonl`. Trae también la carpeta `<session>/` si está en la copia.
3. No dejes dos archivos con el mismo ID de sesión; eso rompe `--resume`. Si ya hay ahí otro archivo con ese ID, muévelo a un lado en vez de borrarlo.
4. Retoma desde el directorio del proyecto:

```bash
cd ~/work/my-repo && claude --resume <session-id>
```

## El ajuste no lo garantiza todo

Subir `cleanupPeriodDays` frena el borrado rutinario de los 30 días. No frenó todos los borrados:

- [#41458](https://github.com/anthropics/claude-code/issues/41458), todavía abierto, reporta esas 490 sesiones borradas mientras `cleanupPeriodDays: 99999` estuvo todo el tiempo en `~/.claude/settings.json`, con copias de ese archivo en git cada hora como prueba. Una causa que sugiere quien lo reporta es una actualización de versión que ejecutó la limpieza sin leer la configuración del usuario y cayó en los 30 días. Eso no está confirmado.
- [#62476](https://github.com/anthropics/claude-code/issues/62476), también abierto, pide otro valor por defecto, un aviso antes de borrar y una papelera.

Así que, si una conversación importa, guarda una copia fuera de `~/.claude/projects`, donde la limpieza nunca mira, y haz que la copia se ejecute con más frecuencia que el borrado. Cualquiera de los respaldos de arriba sirve.

Más sobre la limpieza en sí: [Claude Code borra conversaciones a los 30 días: cómo evitarlo](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/). Si lo que perdiste fue el contexto dentro de una sesión que sigue existiendo, eso es auto-compact, un problema distinto: [cómo desactivar auto-compact](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/).

## Si quieres automatizarlo

Aclaración: creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito para Claude Code con licencia MIT, después de perder conversaciones así. Para este problema hace dos cosas.

Si le dices que sí, pone `cleanupPeriodDays` en 36500 en tu configuración de usuario, y puede devolver el valor de antes.

Además ofrece una copia cifrada opcional de todas las conversaciones en `~/.relevio/`, fuera de `~/.claude`, hecha con [age](https://age-encryption.org). Cada sesión se archiva cuando termina, y al empezar cada sesión se buscan las que hayan quedado sin archivar. `restore <id>` comprueba cada archivo antes de mover nada, sigue las reglas de la lista de arriba e imprime la línea `cd ... && claude --resume <id>` para ejecutar ([cómo funciona la copia cifrada](https://github.com/compota334/relevio/blob/main/docs/archive.md)).

Lo que no va a hacer: recuperar algo borrado antes de que la copia existiera. Y la copia está desactivada hasta que la configures, de una de dos maneras. Con una frase de contraseña, la eliges en tu propia terminal y recibes una clave de recuperación que se muestra una sola vez; si pierdes las dos, nadie puede abrir la copia, ni siquiera relevio. Con `setup --keychain` no hay nada que escribir, porque las claves quedan en el llavero de tu computadora; si pierdes la computadora, pierdes la copia, salvo que antes hayas guardado claves propias y configurado una copia en otro lugar.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
