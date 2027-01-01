<!-- Translated from site/articles/run-several-claude-code-sessions.md 38f16e84b925. If they differ, the English one is right. -->
---
title: "Varias sesiones de Claude Code en un proyecto sin perder el hilo"
published: false
description: "Qué forma de trabajar en paralelo con Claude Code usar, cómo separar cada sesión y un archivo que dice en qué estado está todo el proyecto."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/run-several-claude-code-sessions/
---

Dale a cada sesión su propia copia del repo y una tarea que pueda terminar sola:

```bash
claude --worktree login
```

Ejecútalo otra vez en otra terminal con otro nombre. Cada sesión tiene su propia carpeta en `.claude/worktrees/` y su propia rama, que en este caso se llama `worktree-login` ([documentación](https://code.claude.com/docs/en/worktrees)). Dos sesiones ya no editan el mismo archivo en disco. La rama nueva parte de tu rama principal tal como está en el remoto, así que antes haz push de lo que la sesión necesite ver.

Eso mantiene separados los archivos. No te dice en qué estado está el proyecto después de un día con cuatro sesiones. Para eso, guarda en el repo un archivo corto que solo edite una sesión. Abajo están las dos mitades.

## Elige la forma que encaje con el trabajo

Estas son las principales. La [comparación del propio Claude Code](https://code.claude.com/docs/en/agents) tiene dos más, los proyectos y los flujos de trabajo dinámicos, para tareas más grandes.

- **Los subagentes** trabajan dentro de una sesión y devuelven un resumen. Úsalos cuando solo importe el resultado.
- **La vista de agentes**, que se abre con `claude agents`, es una sola pantalla para lanzar y vigilar sesiones en segundo plano. Por defecto, cada una se pasa a su propio worktree antes de editar. Es una vista previa de investigación.
- **Los equipos de agentes** tienen una sesión líder que reparte tareas a otras. Son experimentales, vienen desactivados y no ponen a cada miembro en su propio worktree.
- **Sesiones que manejas tú**, una por terminal o ventana, cada una en un worktree. La coordinación corre por tu cuenta.

Todas gastan más tokens que una sola sesión. Eso compensa en tareas independientes, y rara vez en una sola tarea enredada.

## Divide el trabajo para que las sesiones no se esperen entre sí

Una tarea sirve para una sesión propia cuando puedes decir estas tres cosas sobre ella:

- Qué significa que esté terminada, de una forma que se pueda comprobar: una prueba que pasa, una página que carga.
- Qué carpetas puede modificar.
- Qué no debe tocar, o sobre qué debe preguntar primero.

Si dos tareas necesitan el mismo archivo, son una sola tarea, o una va después de la otra. Si una sesión necesita saber lo que averiguó otra, dale a eso un lugar donde quedar escrito.

## Anota en un solo archivo en qué estado está el proyecto

Una sesión nueva no sabe lo que aprendieron las otras. Puedes reabrir una conversación vieja, pero nadie va a leer cuatro para saber qué falta. Pega esto en `docs/STATE.md`, haz commit y mantenlo corto:

```text
## Now
Objetivo: <qué estamos haciendo esta semana>
Al mando: <la única sesión que edita este archivo>

## Open work
| ID | Qué | Rama | Próximo paso |
|---|---|---|---|

## Waiting for me
| ID | Pregunta | Qué harías tú |
|---|---|---|

## Decided
| Qué | Cuándo | Por qué |
|---|---|---|
```

Tres reglas lo mantienen útil:

1. **Lo escribe una sola sesión.** Las demás anotan lo que haya que cambiar en la nota que dejan al terminar. Con dos autores tienes dos versiones, y ninguna es la correcta.
2. **Solo lo que es cierto ahora.** Lo que ya está hecho se borra. Git y las notas guardan la historia.
3. **No escribas lo que git ya sabe.** "Todavía no se hizo el merge" puede ser falso una hora después. Pregúntale a git.

Luego empieza cada sesión con: "Lee docs/STATE.md y la última nota de tu rama antes de empezar". Cada worktree tiene su propia copia del archivo, tan antigua como su rama, así que la que vale es la de main.

El punto débil es la regla 2. Un archivo así envejece sin que nadie lo note: una fila cuya rama se integró con un merge la semana pasada, una pregunta que ya respondiste. Un agente la lee y se la cree. Revísalo cada vez que lo abras.

## Junta las preguntas

Con varias sesiones, todas terminan esperándote. Dile a cada una que no se detenga ante la primera duda: que tome el camino que se pueda deshacer, anote la pregunta con una recomendación y siga. Después las respondes todas juntas, en vez de saltar entre ventanas.

## Antes de hacer merge

Haz merge de una rama por vez y ejecuta las pruebas después de cada una. Dos ramas pueden pasar por separado y fallar juntas sin un solo conflicto: una renombra una función y la otra agrega una llamada nueva al nombre viejo.

Si quieres que la sesión siguiente arranque bien, haz que cada una termine con una [nota de handoff](https://compota334.github.io/relevio/es/articles/claude-code-handoff-template/) antes de cerrarla.

## Si prefieres no hacerlo a mano

Creé [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito para Claude Code, porque mis propios archivos de estado se me quedaban viejos todo el tiempo. Cuando cierras una sesión, el agente escribe un handoff y hace commit en el repo. El modo equipo agrega un `docs/STATE.md` como el de arriba. Cuando una sesión se abre con `/relevio:kickoff`, relevio dice qué quedó atrasado en él: una rama que ya tiene merge, una fecha que pasó, un handoff que la sesión al mando todavía no incorporó. No ve que dos decisiones se contradicen, ni lanza ni dirige agentes: para eso, usa cualquiera de las opciones de arriba.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```

Luego abre una sesión nueva y di "activa el modo equipo". Si ya creaste el `docs/STATE.md` de arriba, cámbiale el nombre antes, por ejemplo a `docs/STATE-old.md`, y pide al agente que copie sus filas al nuevo: relevio no toca un archivo que no haya escrito él.
