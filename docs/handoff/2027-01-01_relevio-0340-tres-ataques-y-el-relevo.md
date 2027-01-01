Session: 01-01-27 relevio 0340 tres ataques y el relevo
Date: 2027-01-01
Dev: NICO
Branch: trust
Commits: 3a6cf81..9386688
Areas: commands, docs, install.sh, internal, site, templates, tests, uninstall.sh
Resume: claude --resume 922afeb0-5f5c-49fc-b983-33f68c143b8e
Topics: seguridad, relevo, ausencia, instalador, handoffs, 0.34.0
Summary: 0.34.0 sin publicar. Cerradas las graves, medias y bajas, y lo de tres ataques de agentes nuevos. Ajustes e instalador resistieron; el relevo de noche tuvo una crítica y dos graves en el último, ya arregladas, y a eso le faltan los tres controles y un cuarto ataque

## Where it stands
La **0.34.0 de seguridad y confianza sigue sin publicarse, y todavía no está lista**. En `trust` (solo en esta computadora) están cerradas las seis fallas graves que dejó la sesión anterior, las medias, las bajas,
y lo que encontraron **tres ataques** de agentes que no escribieron nada. Ajustes, ausencia, instalar y desinstalar volvieron del segundo ataque sin críticas ni graves. **El relevo de noche no**: el tercer ataque, acotado a eso,
encontró una crítica y dos graves. Están arregladas con prueba, pero ese último código (`cdefae2`, `7524f94` y `9386688`) **no pasó los tres controles ni otro ataque**. Nada se subió ni se publicó.

## Pending, in order
1. R-27: pasar los tres controles (`/simplify`, `/code-review`, `/security-review`) a `ae9fabb..9386688`, que es lo último que se escribió, y la batería completa después.
2. R-27: **un cuarto ataque, solo al relevo de noche**, con agentes nuevos, sobre la versión que quede. El criterio que le di a NICO: está lista cuando vuelve sin críticas ni graves. Las instrucciones que sirvieron y los guiones están en Detail.
3. R-06: probar el relevo con dos sesiones reales de la aplicación. Todo lo de arriba se probó haciendo de agente a mano: nadie vio todavía a una sesión real separarse de la que la abrió.
   R-34, pedido de NICO para la próxima sesión: **un comando que el agente corre después del handoff y que comprueba que no quede nada colgado**. Nació de esta sesión: un comando de un subagente (`git shortlog -sn`, que sin rama espera la entrada para siempre) quedó colgado 2 horas y media, la sesión se dio por cerrada y lo encontró NICO.
   Lo que ya hay: la 0.34.0 avisa al armar el encabezado (`warnRunning`, `internal/handoff/running.go`), pero es antes de terminar y solo un aviso; `relevio-alone.sh end` sí frena, y solo a una sesión que trabaja sola. Este repo usa relevio 0.26, que no avisa nunca.
   Propuesta: generalizar esa comprobación de `end` en vez de crear otra, como último paso de `commands/handoff.md`: nombra cada proceso de la sesión y de sus subagentes, y no se da el cierre hasta terminarlo o pasarlo por escrito a la siguiente. Los relojes y los subagentes vivos no son procesos: esos los tiene que listar el agente con las herramientas de la aplicación. Hoy los procesos se ven solo en Linux (`launched_other.go` no devuelve nada).
   Ojo al probarlo: lo que se lanza desde el mismo comando que pregunta se excluye a propósito; hay que lanzarlo en un comando aparte.
4. R-33, pregunta abierta a NICO: la ausencia se guarda en dos lugares, el repo (`.git/relevio/alone/`) y la carpeta de Claude (`relevio-alone/`). ¿Se unen en uno? Conviene antes de publicar, porque después hay que convertir lo de quien ya la usa. Le recomendé decidirlo después del ataque: esa zona volvió sin graves, así que no es urgente, pero dos de sus fallas vinieron de tener dos lugares.
5. R-30: publicar la 0.34.0, con su OK: subir VERSION y los sellos (todo dice 0.33.0 todavía), armar los seis programas y las sumas, y las noticias. Los textos del sitio en `trust` describen la 0.34.0: no publicarlos antes.
6. R-28, pregunta abierta: cuándo sube el agente los handoffs. Recomendado: guarda siempre, sube solo a ramas propias, y para la principal o un repo público pregunta una vez.
7. R-23: el PR 40. NICO lo frenó para mejorar antes. Lo que dice de los ajustes cambia con la 0.34.0.
8. R-31: proteger el repo: reglas para `main` y versiones inmutables, con su OK. NICO tiene que confirmar la verificación en dos pasos de compota334.
9. R-25: el directorio de Claude. NICO no quiere escribir todavía. Textos en `docs/blueprints/2026-12-31_directorio-de-claude/envio.md` (local), a poner al día con la 0.34.0.
10. R-29, pregunta abierta: ¿el mensaje principal empieza por "Claude Code borra tus conversaciones a los 30 días"?
11. R-26, R-07, R-24, R-02, R-19, R-32, R-05, R-22, R-21, R-18, R-16, R-08, R-03, R-04 y R-11: sin cambios, en `docs/STATE.md`.

## Decided by the user
Todo de NICO, 1 de enero de 2027, en esta sesión.
- Al abrir: "Cerrá las seis fallas graves de la 0.34.0 con subagentes, y después que otros distintos vuelvan a atacarla. No publiques ni subas nada sin mi OK."
- Sobre el alcance: "cerrá también las fallas medias, recuerda simrpe que todo lo codeado nuevo debe pasar los 3 gates." y después "cerrá también las fallas bajas".
- Sobre el relevo, por un caso real en otro proyecto con un relevio viejo: "el orquetsador debeia cerrar sesion y pasarle ;la posta a otro orquetsador pero lanzo uno que seguia dependninedo de el". Lo que espera: "la idea era uno totalmente nuevo e independinte. tu sesiond ebe estar terminada for good".

- Al encontrar un comando colgado después del cierre: "si stu sesion esta termianda entonces ese background comand debe termianr o debs pasarselos a unsa sesion nueva", y "debiamos arrgela ren el propio relevio". Y cómo: "deberiamos poenr alguna comando o alguna cosa que el agente corra luego del hanodff para controlar que no queden backgroudn atslk colgadas".

## Do not try again, and why
- **Dar por bueno un arreglo porque la batería está en verde.** Pasó en las tres vueltas: 1005, 1022 y 1034 casos en verde, y un agente nuevo encontró una grave o una crítica. Varias las metió el arreglo de la vuelta anterior.
- **Envolver un guion en `main()` y seguir leyendo `BASH_SOURCE[0]` adentro.** Por un pipe, dentro de una función, bash pone `main` ahí, y la carpeta `scripts/` del proyecto pasaba por la de relevio. Por eso `SELF` se lee afuera.
- **Ordenar los handoffs de un día por nombre.** Era la falla crítica del segundo ataque, y estaba en cuatro lugares. Ahora hay una sola regla, `repo.written` en `internal/handoff/pick.go`. Después de un squash todos tienen la misma hora y decide el nombre: la cura sería una hora en el encabezado, que es un cambio de formato para NICO.
- **Cortar con el hook a las sesiones que se abrieron durante una ausencia cuando el usuario hace `stop`.** No se sabe si la abrió un agente o el usuario, y le cortaría su propia sesión. Solo se niega `on`, y el texto le dice que no haga nada.
- **Borrar temporales por un patrón corto.** `*.relevio.??????` se llevaba `CLAUDE.md.relevio.backup`, del usuario.
- **Correr la batería junto con los atacantes.** El procesador llegó a 97 °C de 100. Uno por vez, `taskset -c 0-1`, y mirar `sensors` antes.
- Siguen en pie las de antes: nunca `/dev/zero` sin tope de memoria, no pedirle a un agente que ataque "como compañero hostil", y no sacar `--prune` del fetch.

## Not verified
- El último arreglo (`7524f94` y `9386688`), por alguien distinto de quien lo escribió.
- Un relevo entre dos sesiones reales, y separar una de la otra con la herramienta de la aplicación.
- Nada se corrió en macOS ni en Windows. De lectura no se encontró nada que rompa bash 3.2.
- La instalación como plugin, y una persona real contestando las dos preguntas.
- Los arreglos de texto escondido y nombres de archivo de la 0.34.0, atacados por alguien distinto de quien los hizo (viene de antes).

## Detail
### Qué se hizo
El trabajo fue en la rama `low-findings`, que quedó unida a `trust` en línea recta. Por tema:
- **Ajustes y ausencia:** `3a6cf81`, `be6d800`, `b3a6534`. La ausencia es del usuario y no de una carpeta: una marca por sesión en `<Claude>/relevio-alone/`. `off` es lo único que la da vuelta.
- **Instalar y desinstalar:** `d9cb4ed`, `d450df7`, `4550e8e`, `54b0860`. Se borra solo lo que tiene la huella de lo instalado, todo se revisa antes del primer cambio, y el desinstalador no corre nada del proyecto.
- **Segunda tanda, del primer ataque:** `239b15e`, `eb41e26`, `aad503e`, `741acc8`.
- **Tercera, del segundo ataque:** `a5e3ac3`, `6fafe9e`, `5de8aa7`, `ae9fabb`.
- **Cuarta, del tercer ataque:** `cdefae2`, `7524f94`, `9386688`. Un salto sobre el 80% ya no pierde el texto de cierre (`internal/hooks/meter.go`), y el último handoff se nombra aunque esté en una rama sin unir o, si es privado, en otra carpeta.
- El artículo sobre auto-compact decía que hacían falta tres claves: con `autoCompactEnabled` alcanza. Lo dice el propio programa (2.1.316) para la segunda, y la documentación para la tercera. Corregido en ocho idiomas.

### Cómo se atacó
Funcionó dar a cada agente un área, los hallazgos anteriores para repetirlos de verdad, la lista de lo ya aceptado, y decirle que muchas fallas vinieron de los arreglos. Los guiones y las salidas están en
`/tmp/claude-1000/s/249170976631/scratchpad/`: `attack-settings`, `attack-install`, `attack-journey`, `attack2-rules`, `attack2-install`, `attack2-night` y `attack3-night`. Se borran al reiniciar.

### Acoples que cuestan
- `install.sh` y `uninstall.sh` repiten a propósito sus funciones comunes, porque se bajan sueltos: una prueba compara las dos copias y cuenta las funciones.
- `alone.Of` solo lee; `alone.Start` es el único que aplica `relevio.alone`, y solo cuando una sesión empieza.
- `end` en un worktree con handoffs privados exige una copia en la carpeta principal: si no, al borrar el worktree se pierden.
- Las pruebas de textos en `tests/install.sh` cuidan decisiones. La de `kickoff` fija que no se cambia de rama sin permiso: el relevo es el único caso, escrito aparte.
- Una prueba que corre dentro de una sesión hereda `DISABLE_COMPACT` y otras: hay que vaciarlas.

### Estado que git no guarda
Quedan worktrees de esta sesión en `.claude/worktrees/`: `agent-aab8c0af292a89e10`, `agent-a6aaa77a308564448` y `low-findings`, con sus ramas ya contenidas en `trust`. No se borraron. No queda ningún proceso corriendo.
