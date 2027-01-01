<!-- Translated from site/articles/leave-claude-code-working-alone.md 8d620e15f896. If they differ, the English one is right. -->
---
title: "Cómo dejar a Claude Code trabajando solo y que no se trabe"
published: false
description: "Por qué una sesión de Claude Code sin supervisión se frena poco después de que te vas, qué decirle antes de irte y qué revisar al volver."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/leave-claude-code-working-alone/
---

Antes de irte, envía esto y espera la respuesta:

```text
Me voy por unas horas. Antes de irme, hazme todas las preguntas que puedas prever.
Después, trabaja por tu cuenta hasta terminar el plan:
- Si surge una duda, toma el camino que se pueda deshacer, anota la pregunta con
  lo que harías tú y sigue.
- No hagas push a main, no despliegues ni borres nada que no se pueda recuperar.
- Haz commit después de cada paso que pase las pruebas.
- Termina con una nota: qué está hecho, qué no comprobaste y todas tus preguntas.
```

La primera línea es la que más importa: una pregunta que hace ahora no lo frena después. Luego comprueba que no vaya a quedarse esperando un permiso y que la computadora no se suspenda. Las dos cosas se explican abajo.

## Por qué se detiene cuando te vas

Hay cuatro razones habituales:

1. **Te preguntó algo.** Para eso es el mensaje de arriba.
2. **Espera un permiso.** Mira la sección siguiente.
3. **Terminó su turno.** Claude completó un paso, escribió un resumen y se detuvo, como hace cuando estás presente. Ayuda un plan numerado con un final claro: "terminas cuando pasen todas estas".
4. **La computadora se suspendió.** Una sesión en tu terminal necesita la máquina encendida y despierta. Desactiva la suspensión durante la noche, o usa una [tarea en la nube](https://code.claude.com/docs/en/routines) (una vista previa de investigación), que se ejecuta sin tu computadora sobre un clon de tu repo.

## Permisos, sin abrirle la puerta a todo

En el [modo automático](https://code.claude.com/docs/en/permission-modes), un segundo modelo revisa las acciones en tu lugar, así que Claude te pregunta mucho menos. Desde la versión 2.1.283, las sesiones en la terminal y en VS Code arrancan en ese modo salvo que tu configuración diga otra cosa. Antes de confiarle una noche entera:

- **Igual puede detenerse.** Tras 3 acciones bloqueadas seguidas, o 20 en total, vuelve a preguntarte.
- **Deja que Claude haga push.** Por defecto, un push a cualquier rama del repo en el que estás normalmente pasa sin preguntar.
- **Lo que dices cuenta.** "No hagas push" en la conversación funciona como un límite.
- **Lo que dices se puede perder.** El límite se lee de la conversación cada vez. Si una sesión larga se resume y ese mensaje desaparece, el límite puede desaparecer también. Pon además lo importante en una regla de denegación, en `.claude/settings.json`:

```json
{
  "permissions": {
    "deny": ["Bash(git push *)", "Bash(npm publish *)"]
  }
}
```

Esto frena un comando escrito como `git push`, a cualquier rama, también dentro de uno más largo como `npm test && git push`. Compara el texto, así que `git -C . push` se cuela ([documentación](https://code.claude.com/docs/en/permissions)). Para un push que no debe ocurrir nunca, protege la rama en el servidor o deja la máquina sin las credenciales.

No uses `bypassPermissions` en tu propia máquina para esto. La documentación lo reserva para contenedores aislados y máquinas virtuales.

## Dale una forma de saber que va bien

No hay nadie que le diga "eso no se ve bien". Algo tiene que hacerlo: pruebas, un verificador de tipos, un script que cargue la página. Si la tarea no tiene nada de eso, que crearlo sea su primer paso. Sin una comprobación, puede pasar horas avanzando en la dirección equivocada.

Además, mantén el trabajo en una rama propia. Si la noche salió mal, puedes descartar la rama.

## Empieza con espacio en la ventana de contexto

Una sesión que ya es larga puede llegar a su límite mientras duermes. Claude Code reemplaza entonces la conversación por un resumen, y se pueden perder detalles del principio. `/context` muestra cuán llena está. Empieza los trabajos largos en una sesión nueva. Si estás a mitad de algo, haz que escriba un [handoff](https://compota334.github.io/relevio/es/articles/claude-code-handoff-template/) y abre una nueva desde ahí.

## Cuando vuelvas

En este orden:

1. Lee sus preguntas antes que el código. Te dicen dónde tuvo que adivinar.
2. Lee lo que dice que no comprobó.
3. Ejecuta las pruebas tú, sobre el último commit.
4. `git log --stat main..` muestra lo que incluyó en commits, y `git status`, lo que no. Busca archivos que no esperabas.

Si al final no hay ninguna nota, da el trabajo por sin terminar y parte del último commit que pasa las pruebas.

## Si esto lo haces seguido

[relevio](https://compota334.github.io/relevio/es/), un plugin gratuito para Claude Code que desarrollo yo, tiene un modo para esto. Dices "me voy, sigue por tu cuenta", y al agente se le indica que pregunte lo que pueda prever y que te anote las preguntas que surjan después. Si un turno termina sin nada en marcha que vaya a despertar al agente y la sesión no se cerró, relevio lo manda de vuelta, una vez por turno. Si insiste en parar, para. relevio no marca la sesión como terminada hasta que hay en un commit un handoff que la nombre. Con la regla de denegación de arriba, ese handoff se queda en tu computadora hasta que tú hagas push. El modo no le da permisos nuevos al agente, no puede despertar una computadora que se suspendió y solo funciona en Claude Code.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
