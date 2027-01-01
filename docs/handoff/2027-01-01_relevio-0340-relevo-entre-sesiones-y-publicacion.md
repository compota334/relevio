Session: 01-01-27 relevio 0340 relevo entre sesiones y publicacion
Date: 2027-01-01
Dev: NICO
Branch: trust
Commits: 1367a19..4aec2bd
Areas: .claude-plugin, .github, VERSION, commands, docs, hooks, install.sh, internal, scripts, templates, tests
Resume: claude --resume 47506619-9784-4148-ab71-25742ee3a7b1
Topics: relevio, v0.34.0, relevo, orquestador, sesiones hijas, seguridad, release, autonomia
Summary: La 0.34.0 completa, con el traspaso entre sesiones probado de verdad en la app. Va en un solo PR con el sitio en ocho idiomas, con OK de NICO para publicar y mergear si el CI da verde

## Where it stands
La **0.34.0 está terminada** en `trust` y va en un solo PR a `main`, que incluye el PR 40 (el sitio en ocho idiomas). NICO dio el OK para publicar y mergear si el CI da verde. Si `main` tiene este archivo, ya se mergeó; que el release esté afuera se comprueba con `gh release view v0.34.0 --repo compota334/relevio`.
El traspaso entre sesiones se probó con tres sesiones reales de la aplicación y salió entero, sin que nadie lo dirigiera. La prueba independiente, en cuatro vueltas, terminó sin nada crítico ni serio.

## Pending, in order
1. R-06: una noche entera de trabajo solo con varias sesiones, con la 0.34.0. El traspaso real se probó con alguien que no había dicho "me voy" en esa conversación, así que `relevio-alone.sh on` no se vio en sesiones reales.
2. R-35: niveles de autonomía (prudente, normal, amplio). NICO quiere dejar de pegar un prompt largo: que alcance con "me voy, seguí solo". Primero una propuesta corta, sin código.
3. R-36: límites conocidos que dejó la prueba independiente, en Detail.
4. R-37, pregunta a NICO: activar en la app "Archivar sesiones inactivas". Recomendado: 14 días.
5. R-25: el directorio de Claude. Textos en `docs/blueprints/2026-12-31_directorio-de-claude/envio.md` (local), a poner al día con la 0.34.0. NICO no quiere escribir todavía.
6. R-32: difundir, ahora que la 0.34.0 existe. R-31: proteger el repo, con su OK. R-02 y R-19: el panel, al que le falta traer la 0.34.0.
7. R-28, R-29, R-33, R-18, R-22, R-24, R-26, R-07 y R-08: preguntas abiertas, en `docs/STATE.md`.
8. R-21, R-16, R-03, R-04, R-05 y R-11: sin cambios.

## Decided by the user
Todo de NICO, 1 de enero de 2027, en esta sesión.
- Sobre una sesión cerrada: "quiero poder habalr con unsa sesion ya cerrada", "ese 15% o 20% restante sirven por si lagun dia debe preguntarle a ese agente". La marca de cerrada nunca le impide contestar al usuario.
- Sobre lo escondido: "no me gusta esas cosas ais,, donde el suario no ve o no peude etenr el control". Un trabajo propio va en una sesión de la lista, no en un subagente.
- Sobre el alcance: "ten cuidado de algun overshoot que pueda haber".
- Sobre los once huecos y publicar: "vayamos por las 4 pimeras y luego por toda slas demas hasta la 11. luego testea que todo funcione [...] y por ultimo si tdoo esta bien publicalo como un release".
- A "El PR 40 sale todo junto en un solo PR, por defecto": "si. has como te paresca mejor".
- Sobre la autonomía: "la idea e sque no necesite drate un prmpot com estos y que enteinda sen palabars sencilla sy puesdas trabajar autonomamenet como orquetador".
- Sobre las sesiones viejas: "pongamos alguna forma de archivarla sautomaticamente depues de x cantidad de dias". La app ya lo hace, así que relevio solo lo ofrece.

## Do not try again, and why
- **Cortar con el freno a las sesiones hijas.** No se distinguen de una ventana que abrió el usuario. Se les avisa una vez y el freno las nombra.
- **Tomar el reloj como opcional si hay tareas corriendo.** Un error de red corta el turno y el hook `Stop` no corre: solo vuelve por un reloj que ya estaba.
- **Suponer que la ventana abierta significa que la sesión sigue.** Casi siempre quedan abiertas después de cerrar. Cuenta si escribió su handoff.
- **Preferir siempre la ausencia del mismo proyecto.** Le ganaba una jefa ya cerrada. El orden es: con tiempo, sin cerrar, mismo proyecto, más tiempo.
- **Creerle a la batería si `go vet` falló antes en la misma línea.** El programa no se arma y se prueba el anterior. Pasó en esta sesión.
- **Confiar en "no existe" en Windows.** Responde eso también cuando un archivo ocupa el lugar de la carpeta: relevio creía que nadie se había ido. Lo encontró el CI, y se arregló en `noMarks` (`internal/alone/away.go`).
- **Pasarle a `jq` en Windows un texto con `/.claude/...`.** Git Bash lo toma por una ruta y le antepone `C:/Program Files/Git`. Así quedaban los cuatro hooks al instalar con `install.sh`, desde antes de la 0.34.0, y nunca corrían. Ahora va por `jq_text`, y un `--update` repara los rotos. `tests/install.sh` lo imita en Linux. El plugin no tenía este problema.
- **Partir la batería por cualquier caso.** Cada bloque usa funciones del anterior: cortar en "10d" dio 17 fallas falsas.

## Not verified
- `relevio-alone.sh` en sesiones reales, y una noche entera.
- macOS y Windows, más allá del CI. Codex y ZCode.
- Las traducciones, por una persona nativa.
- Los retoques finales de eficiencia (`privateOf`, `closing`) los cubren las pruebas, sin otra revisión después.

## Detail
### Qué se hizo
- `1367a19` a `7f261f9`: control al final del cierre (`relevio-header.sh --closed`), reloj obligatorio, sesión cortada con la ventana abierta, y trabajos en sesiones visibles.
- `5377b5f`: "Passing the control" en `templates/handoff.md`, el único lugar con los pasos. `whoLeads` ya no dice "ella manda" solo porque la ventana siga abierta.
- `384751d`: los once huecos. `ALSO OPEN` al abrir, `OpenedBy` para la que se abre durante una ausencia, y el resto en los textos.
- `e404e83`: dos fallas de seguridad. El archivo temporal tenía un nombre adivinable y se seguía un enlace (también en la 0.33.0), y un handoff seguido por git en otra carpeta pasaba por privado.
- `ca4e1c8` a este commit: lo que encontró la prueba independiente y los tres controles sobre esos arreglos.

### Límites conocidos (R-36)
- Una sesión cerrada que se despertó, trabajó más y se cortó por un error no aparece en ningún bloque. Sus archivos sin guardar sí.
- Después de un squash, dos handoffs del mismo día empatan y decide el nombre.
- Dos handoffs privados del mismo día en otra carpeta: al retomar puede nombrar el más viejo.
- `on --until` pierde los segundos: solo importa en el último minuto.
- Si A le pasó el mando a B y el usuario volvió a A, el fin del tiempo de B no le llega a una hija que abrió A.

### Cómo se prueba
`docs/blueprints/2026-12-31_herramientas-de-prueba/split.py` (local) parte la batería en cinco. Le faltaba `sum_of`, y diez comprobaciones no comprobaban nada: arreglado. Con la computadora ocupada conviene partir también la parte 1 en los casos 10, 11, 12 y 12k.
Claude Code anota un corte de red como `"isApiErrorMessage":true` con `"error":"server_error"`.

### Estado que git no guarda
Quedan en la aplicación tres sesiones de prueba, cerradas o sin trabajo: "01-01-27 traspaso prueba", "Leads: traspaso de prueba" y "Números: escribir numeros.txt". Un servidor de prueba de una sesión anterior (`python3 -m http.server 18934`) sigue prendido: NICO no dijo si apagarlo.
