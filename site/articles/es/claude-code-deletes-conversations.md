<!-- Translated from site/articles/claude-code-deletes-conversations.md 86c17428e01e. If they differ, the English one is right. -->
---
title: "Claude Code borra conversaciones a los 30 días: cómo evitarlo"
published: false
description: "¿claude --resume no encuentra una sesión vieja? Claude Code borra las transcripciones a los 30 días. Cómo impedirlo y qué no cubre el arreglo."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/
---

Si `claude --resume` ya no muestra una conversación del mes pasado, es que Claude Code la borró. Por defecto elimina toda transcripción con más de 30 días, según el ajuste `cleanupPeriodDays`. Para impedirlo, agrega esto a `~/.claude/settings.json` (crea el archivo si no existe):

```json
{
  "cleanupPeriodDays": 36500
}
```

Son 100 años. Si el archivo ya tiene otras claves, no las toques y agrega esta.

Algunos detalles que suelen generar problemas:

1. **Tiene que ir en tu configuración de usuario**, no en el `.claude/settings.json` de un proyecto. La limpieza recorre todos los proyectos de la máquina, así que un valor puesto en un proyecto deja a los demás sin protección.
2. **Usa un número entero a secas.** Ni `"30"` entre comillas ni un número con decimales. `0` se rechaza por no ser válido.
3. **Si tu empresa administra Claude Code, manda su valor.** Un `cleanupPeriodDays` en `managed-settings.json` o enviado desde la consola de administración pisa lo que pongas en tu archivo.

Desde Claude Code v2.1.248, las sesiones iniciadas o continuadas por última vez en la aplicación de escritorio de Claude se conservan sin importar su antigüedad. Las que corren riesgo son las de la terminal y del IDE.

## Por qué pasa

Cada conversación es un archivo `.jsonl` en `~/.claude/projects/<project>/`. Un paso de limpieza borra los que son más antiguos que `cleanupPeriodDays`. No pregunta, no avisa y no hay papelera. Una vez que el archivo desaparece, `--resume` no tiene nada que abrir.

En una consulta de cinco minutos no importa. En la sesión en la que tú y el agente pasaron una tarde entera averiguando por qué un módulo está hecho como está, significa que ese razonamiento caduca sin ruido un mes después.

Para ver lo que todavía tienes:

```bash
find ~/.claude/projects -name '*.jsonl' | wc -l
du -sh ~/.claude/projects
```

Si no hay nada con mucho más de un mes, la limpieza estuvo haciendo su trabajo.

## Si la conversación ya no está

Cambiar el ajuste no trae nada de vuelta. Tu única posibilidad real es una copia de `~/.claude/projects` anterior al borrado del archivo (Time Machine, una instantánea del disco, una carpeta sincronizada). Expliqué aparte [cómo buscar una y restaurarla](https://compota334.github.io/relevio/es/articles/recover-deleted-claude-code-conversations/).

## El ajuste no es una garantía

El arreglo frena el borrado rutinario de los 30 días. No cubre todo: [anthropics/claude-code#41458](https://github.com/anthropics/claude-code/issues/41458), todavía abierto, reporta transcripciones borradas incluso con el valor en 36500 o más, al parecer alrededor de actualizaciones y reinicios.

Así que, si una conversación de verdad importa, guarda una copia en algún lugar fuera de `~/.claude/projects`. La limpieza de Claude Code nunca mira en otro sitio.

## Una trampa relacionada: auto-compact

Una transcripción conservada solo sirve si todavía tiene el detalle. Cuando una conversación llena la ventana de contexto, el auto-compact de Claude Code la reemplaza por un resumen, y de ahí desaparecen lo que probaste, lo que falló y por qué elegiste un camino. Hay tres compactaciones automáticas (`autoCompactEnabled`, `precomputeCompactionEnabled` e `idleCompaction`), y poner las tres en `false` las desactiva. [Más sobre esto y qué hacer en su lugar](https://compota334.github.io/relevio/es/articles/claude-code-disable-auto-compact/).

## Si prefieres no ocuparte de esto a mano

Perdía sesiones de esta manera una y otra vez, así que creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito y de código abierto para Claude Code. En la primera sesión te pregunta, y si le dices que sí pone `cleanupPeriodDays` en 36500 y desactiva las tres compactaciones. Puede devolver los valores anteriores. Además hace que el agente termine cada sesión con una nota de handoff fechada en tu repo, que la siguiente sesión lee primero, y puede guardar fuera de `~/.claude` una copia cifrada de cada conversación que puedes restaurar para que `claude --resume` la abra de nuevo.

Lo que no puede hacer: pisar un valor que tu organización fije en la configuración administrada, ni recuperar una conversación que se borró antes de que configuraras la copia cifrada.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

De cualquier manera, cambia el ajuste ahora. Para tus conversaciones más antiguas, el plazo de 30 días ya está corriendo.
