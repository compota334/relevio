Session: 31-12-26 relevio modo agentico y state
Date: 2026-12-31
Dev: NICO
Branch: agentic-state
Commits: 980beff..0d651b8
Areas: README.md, cmd/relevio, commands/handoff.md, commands/kickoff.md, docs/STATE.md, docs/reference.md, install.sh, internal/handoff, scripts/relevio-state.sh, templates/handoff.md, templates/kickoff.md, tests/install.sh
Resume: claude --resume a05337c1-b59c-4ec7-9772-75ad9b5e5aa9
Topics: relevio, v0.30.0, v0.31.0, v0.32.0, agentico, state, orquestador, trabajar-solo, computadora, revisiones, release
Summary: v0.30.0 y v0.31.0 publicadas (línea de la computadora y trabajo solo). El STATE.md del modo agéntico está construido en agentic-state, con cuatro bloqueantes de la última revisión por corregir antes de la 0.32.0

## Where it stands

La **v0.30.0** (PR 36) y la **v0.31.0** (PR 37, `d3b8d36`) están publicadas y mergeadas, con los tres sistemas en verde. La 0.31.0 trae la línea de la
computadora en los avisos (Linux), el aviso de reinicio y el modo para trabajar solo (`relevio-alone.sh`).

El **modo agéntico** va por su primer paso: `docs/STATE.md`, en `agentic-state` (`0d651b8`), subido, sin PR. Funciona y relevio ya usa el suyo, pero la
última revisión independiente encontró **cuatro problemas que bloquean la 0.32.0**. No quedó ningún agente, reloj ni proceso corriendo.

## Pending, in order

1. R-01: corregir los cuatro bloqueantes de `internal/handoff/state.go`, cada uno con su prueba. El detalle de cada caso está en Detail.
   A: un handoff con dos contenidos bajo un nombre no se puede marcar nunca con `taken`, y el agente queda en un bucle.
   B: después de un squash, relevio llama vieja a la versión nueva, y obedecerlo la pisa.
   C: una viñeta anidada en los pendientes se toma por otro pendiente.
   D: nadie avisa que la sesión a cargo ya se fue, y la que sigue no sabe que tiene que tomar el mando.
2. R-01: después E, F y los menores. Volver a pasar los tres controles sobre lo nuevo (revisor independiente), batería completa, y otra vez imitando a
   GitHub. Subir la versión a 0.32.0, rearmar los programas y pedirle el OK a NICO.
3. R-02: el panel en el chat, sobre `relevio-recap.sh`: contesta "¿cómo va todo?" con el estado y git, y dice qué edad tiene lo que muestra.
4. R-03: el sueño chico. Corre al tomar el mando y solo si hay handoffs nuevos; propone quitar o corregir filas y no crea archivos.
5. R-07: preguntarle a NICO si borro las ramas y carpetas ya mergeadas. Hoy sobran también `pc-in-reports`, `articles-0.30` y `release-0.30.0`.
6. R-08: la rama principal en un proyecto sin remoto. Espera a NICO.
7. R-09: la sección repetida del README. Espera a NICO.
8. R-05: el GIF. Espera que NICO abra `claude` una vez en la carpeta de la demo.
9. R-10: NICO tiene que rotar la clave de Twilio. No confirmó haberlo hecho.
10. R-06: NICO va a usar el trabajo solo en sus proyectos. Preguntarle cómo anduvo.
11. R-04: la línea de la computadora en macOS y Windows.
12. R-11: cerrar la etapa 0 del plan.

## Decided by the user

Todo de NICO, 30 y 31 de diciembre.

- Sobre publicar: "Sí, publicala" (0.30.0); "dale, seguí y publicala cuando pase todo" (0.31.0). **No vale para la 0.32.0.**
- "paso los 3 gates? simplify, sec review code review etc???" y "sí, hacé la revisión independiente antes de publicar": los tres controles van antes de
  pedir el OK, y la revisión de código no la hace quien escribió el código.
- "Sí, relanzala", sobre la prueba de Mac de la 0.30.0: una vez, para esa versión.
- "yo los actualizare por mi cuneta uuno por uno. no los acrulices tu. sigue con relevio que es lo que te concierne": no tocar sus otros proyectos.
- "tal vez dejar el relvio basico y una opcion para el relvio agentico [...] un state.md, el panel, los sueños": el básico no cambia.
- "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria [...] un agente luego del kickoff debe seaber donde esta
  parado que es el proyetco que debe hacr etcetera... y que hanoff leer". Las reglas del proyecto van en `CLAUDE.md` o `AGENTS.md`.
- "Sí, construilo", sobre ese diseño del estado.
- "si a todo lo que propone.s lets do it": el agente puede cerrar solo con el modo prendido, y relevio comprueba y anota pero no lanza agentes.

## Do not try again, and why

- **Deducir desde afuera si algo se hizo.** Falló dos veces por lo mismo: si una sesión había entregado su trabajo (0.31.0) y si un handoff ya estaba en el
  estado (0.32.0). Siempre queda un caso mal leído. Lo que funciona es que el agente lo declare con un comando que comprueba y se niega.
- **Confiar en la revisión propia.** La mía dio dos problemas en la 0.31.0; el revisor independiente encontró nueve más, varios graves.
- **Tomar por calor cualquier prueba roja.** Dos lo eran, por las pausas del corredor. La de Windows y la de Linux en GitHub eran defectos reales.
- **Probar solo en esta PC.** Git acá completa la identidad solo y en GitHub no. Correr también con `GIT_CONFIG_GLOBAL=/dev/null` y
  `user.useConfigOnly=true`.
- **Usar `claude -p` con la sesión del usuario.** Está vencida, y la clave de API del entorno se cobra aparte. Alcanza con el modelo simulado.
- **Encadenar comandos sin fijar la carpeta.** La app cambia de carpeta sola entre llamadas: una vez commiteé en un proyecto de prueba. Empezar con `cd`.

## Not verified

- El trabajo solo en una noche real, y un pase entre dos orquestadores reales. Se probó con Claude Code real y un modelo simulado.
- La alerta de batería con la computadora desenchufada de verdad.
- La batería completa y `tests/install.sh` enteros sobre `agentic-state`: corrieron las pruebas de Go y el bloque del estado.
- El estado en macOS, en Windows y con git viejo (`merge-tree --write-tree` pide git 2.38; sin eso, la rama cuenta como abierta).

## Detail

### Los bloqueantes, como los reprodujo el revisor

| | Caso | Arreglo propuesto |
|---|---|---|
| A | `main` y la rama tienen contenidos distintos para un mismo nombre de handoff. `takeIn` mueve el commit a `main` y borra el nombre, pero la copia de HEAD sigue distinta | Guardar nombre y contenido (blob), y nombrar las dos copias |
| B | La rama del orquestador entra por squash y sigue. `newerOnMain` ve un commit de `main` que no está en la rama | Si la versión de `main` ya estuvo en la historia de la rama, no es más nueva. Si cambiaron las dos, decir que hay que unirlas |
| C | `point` acepta hasta tres espacios: `   - primer paso` debajo de `1. R-1: x` cuenta como otro pendiente | Solo la sangría del primer punto abre uno nuevo |
| D | La sesión a cargo cerró y la siguiente abre con `/kickoff` | Decir en STATE que ya escribió su handoff, y en `kickoff.md` cuándo se toma el mando: al continuar su BATON o si lo pide el usuario |
| E | Una rama cortada antes de que existiera el estado no lo muestra, y `init` crea un segundo | Mirar la copia de `main`, y negarse |
| F | "2. Nothing was tested on Windows: test it" se descarta como "nada" | Aceptar solo la palabra sola o con un punto |

Menores: un handoff tomado por nombre y cambiado después no vuelve a avisarse (lo cubre A); un acento en el nombre deja `check` en rojo para siempre; si
falta el commit de "Taken in" no hay salida; en ZCode los handoffs propios cuentan como nuevos; los de ramas sin mergear no se nombran aunque la
referencia dice "every handoff"; cada fila abierta lanza dos procesos de git (40 filas, 1,6 s); el texto entre el título y `## Now` no se comprueba; una
celda `main, otra` lee solo la primera rama; un squash de varios commits deja de reconocerse si `main` cambió los mismos archivos; ninguna prueba nota si
`handoffExists` deja de mirar otras ramas; `taken` no comprueba que `docs` sea una carpeta real (`init` sí); falta una línea que diga cómo resolver un
conflicto en "Taken in" (dejar los nombres de los dos lados y correr `check`).

### Cómo está hecho

- `internal/handoff/state.go` es todo el estado. `behind` arma un `review` con lo que está mal (`wrong`) y lo que puede estar bien (`notes`). Ningún texto
  de otros entra ahí si no tiene la forma exacta de un ID, una rama, una fecha o un handoff: era un agujero de seguridad.
- El archivo es el interruptor: sin la marca `<!-- relevio:state`, relevio no lo toca.
- `internal/alone`, `internal/handoff/alone.go` y `internal/hooks/turn.go` son el trabajo solo. `end` exige el estado al día a quien está a cargo.
- El mensaje de inicio tiene un tope de 6.000 caracteres en `tests/install.sh`, y en Windows las rutas ocupan unos 100 más.
- Mejoras que quedaron afuera a propósito: un solo lector de `git worktree list` (hoy hay tres) y menos procesos en `relevio-alone.sh status`.

### Para trabajar

- Diseños, locales: `docs/blueprints/2026-12-30_agentic-relevio-design.md` y `2026-12-30_unattended-orchestrator-design.md`, en la carpeta principal.
- Herramientas, locales: `docs/blueprints/2026-12-31_herramientas-de-prueba/`. `cool.sh` corre algo con dos procesadores y lo pausa con el calor;
  `modelo-simulado.py` hace de modelo para Claude Code real; `subir-release.sh` sube los seis archivos de a uno (cambiar el ID del release y la carpeta);
  `revision-estado/` tiene los casos del revisor.
- Go: `PATH=~/.local/share/go1.26.12/bin:$PATH GOTOOLCHAIN=local`. Los comandos nuevos necesitan el programa de esta rama:
  `go build -o /tmp/relevio-dev ./cmd/relevio` y `RELEVIO_BIN=/tmp/relevio-dev bash scripts/relevio-open.sh`.
- El relevio instalado en esta carpeta es el 0.26.0: su `/kickoff` no muestra el estado. Correr el comando de arriba para verlo.
- Subir como compota334 con el alias `github-compota334` y `GH_TOKEN` por comando. La red corta las subidas y a veces la API: reintentar y comprobar.
- Las pruebas de GitHub corren con el PR, con cada subida a un PR abierto y con el merge.
