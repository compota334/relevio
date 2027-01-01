<!-- Translated from site/articles/stop-parallel-ai-agents-overwriting-work.md 501160545590. If they differ, the English one is right. -->
---
title: "Cómo evitar que agentes de IA en paralelo se pisen el trabajo"
published: false
description: "Dos agentes, un archivo, y uno puede perder su trabajo. Carpetas separadas, una comprobación antes de editar y lo que un merge limpio no dice."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/stop-parallel-ai-agents-overwriting-work/
---

Pon a cada agente en su propio worktree de git. Dos agentes en una misma carpeta comparten los mismos archivos en disco, así que uno puede sobrescribir lo que el otro acaba de escribir:

```bash
git worktree add ../myapp-login -b login
git worktree add ../myapp-payments -b payments
```

Abre un agente en cada carpeta. Claude Code puede hacerlo por ti con `claude --worktree login`, que llama `worktree-login` a la rama ([documentación](https://code.claude.com/docs/en/worktrees)), y los demás agentes de programación trabajan en cualquier carpeta que abras.

Ahora nadie pisa a nadie, pero el choque todavía puede llegar en el merge, cuando los dos hayan terminado. El resto de esta página trata de cómo detectarlo antes.

## Qué archivos cambiaron las dos ramas

Esto lista los archivos que ambas ramas cambiaron desde que se separaron de `main` (en bash o zsh):

```bash
comm -12 \
  <(git diff --name-only main...login | sort) \
  <(git diff --name-only main...payments | sort)
```

Una respuesta vacía significa que ningún archivo fue modificado por las dos. Ejecútalo antes de darle una tarea nueva a un agente, no solo antes del merge. Solo lee commits: pide a cada agente que haga commit seguido, o su trabajo aquí es invisible.

## Pregúntale a git si habría conflicto, sin hacer merge

Con git 2.38 o posterior:

```bash
git merge-tree --write-tree --name-only login payments
```

Intenta el merge sin tocar tus archivos ni tus ramas. La primera línea es siempre el ID del resultado. Si hay conflictos, los archivos aparecen debajo y el código de salida es 1. Si no los hay, esa línea es todo lo que obtienes y el código de salida es 0. También lee solo commits.

## Sin conflictos no quiere decir que funcione

Git compara líneas, no significados. Estos casos pueden pasar el merge sin conflictos y romperse:

- Un agente renombra una función. El otro agrega una llamada nueva al nombre viejo, en otro archivo.
- Los dos agregan una migración de base de datos con el mismo número, en archivos de distinto nombre.
- Uno quita una dependencia que nada usaba. El otro empieza a usarla en un archivo nuevo.
- Uno cambia lo que devuelve una función. El otro construye sobre el comportamiento anterior.

Así que haz merge de una rama por vez y ejecuta las pruebas después de cada una, sobre el código ya integrado. Que las pruebas pasen en cada rama no demuestra que las dos funcionen juntas.

## Asigna un territorio a cada agente

Muchos choques se pueden evitar al repartir el trabajo. Dile a cada agente, en su primer mensaje:

```text
Trabajas en la rama login. Puedes modificar src/auth/ y sus pruebas.
Otro agente está trabajando en src/payments/. Si necesitas cambiar algo
fuera de tus carpetas, detente y dime qué y por qué.
Haz commit después de cada paso que funcione.
```

Algunos archivos atraen a todos: rutas, traducciones, la configuración principal, la lista de paquetes. Dáselos a un solo agente, o que solo se modifiquen al final.

En los equipos de agentes de Claude Code esto importa más, porque sus miembros no se ponen en worktrees separados. La [documentación](https://code.claude.com/docs/en/agent-teams) advierte que si dos de ellos editan un mismo archivo, se producen sobrescrituras.

## Que el agente compruebe antes de su primera edición

Para no tener que acordarte, ponlo en `CLAUDE.md` o `AGENTS.md`:

```text
Antes de tu primera edición, ejecuta `git fetch` y lista las ramas que todavía no
tienen merge en main. Si alguna cambia un archivo que vas a editar, dime qué rama y
qué archivo antes de seguir.
```

Es una instrucción y no un candado, así que un agente puede saltársela. Solo ve lo que tiene commit y, de otras computadoras, solo lo que tiene push.

## Si quieres que esa comprobación se haga por ti

[Relevio](https://compota334.github.io/relevio/es/), un plugin gratuito para Claude Code que desarrollo yo, le da al agente un script para esa comprobación y le indica que lo ejecute antes de la primera edición. Lista las ramas abiertas que tienen commits que cambian los mismos archivos, y quién está en ellas si dejaron un handoff. Compara los cambios y no los ID de los commits, así que una rama integrada con rebase normalmente no da una falsa alarma. Una integrada con squash todavía puede darla. También es una instrucción, así que no bloquea nada, y no puede ver el trabajo sin commit ni a dos agentes en la misma rama.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
