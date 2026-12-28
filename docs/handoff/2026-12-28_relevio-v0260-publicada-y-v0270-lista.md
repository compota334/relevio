Session: 28-12-26 relevio v0.26.0 publicada y v0.27.0 lista
Date: 2026-12-28
Dev: NICO
Branch: close-agents-first
Commits: 08709e1..7e9ebd6
Areas: commands/handoff.md, docs/teams.md, internal/handoff, internal/hooks, templates/handoff.md, tests/install.sh
Resume: claude --resume 256e2403-d3fa-4b3c-b4ba-d3e340c068e0
Topics: relevio, v0.26.0, v0.27.0, windows, zcode, codex, recap, archivo-cifrado, go, subagentes, cierre, release, marketing
Summary: v0.26.0 publicada para Linux, Mac y Windows con el plugin instalable de nuevo; v0.27.0 (ZCode bien medido y "como venimos") lista en borrador a falta de la prueba de Mac; Codex, nombre corto, cierre de agentes y archivo cifrado en Go escritos y subidos, cada uno en su rama

## Where it stands

La v0.26.0 está publicada y en `main` (`5d61529`), con los tres sistemas en verde. La **v0.27.0 está lista pero sin publicar**: PR 28, el
release en borrador con sus seis archivos verificados, Linux, Windows y `program` en verde, y la prueba de Mac en la cola de GitHub.
Encima hay tres ramas apiladas y una aparte, todas subidas y sin nada sin guardar. No quedó ningún agente, vigía ni reloj corriendo.

## Pending, in order

1. **Publicar la v0.27.0.** NICO ya lo autorizó con los tres sistemas en verde.
   a. `gh pr checks 28`: si la Mac dio `cancelled`, GitHub no tenía máquinas; relanzar con `gh run rerun 52347937848 --failed`. Un `failure`
      sí se mira.
   b. En verde: publicar el borrador (`gh api -X PATCH repos/compota334/relevio/releases/501224526 -F draft=false -f make_latest=true`),
      probar la descarga con `scripts/relevio.sh version` y un `XDG_CACHE_HOME` nuevo, y recién después mergear el PR 28 sobre `87efa69`.
   c. Cerrar los PR 26 y 27, que van adentro, si GitHub no los marca solos.
   d. Instalar el plugin en un `CLAUDE_CONFIG_DIR` limpio, como se hizo con la 0.26.0.
2. **Terminar `close-agents-first`** (esta rama, `7e9ebd6`): faltan las tres revisiones y el PR. Los textos están aprobados por NICO y la
   batería pasa.
3. **El aviso al escribir un mensaje** (UserPromptSubmit): propuesto a NICO junto con los textos. Contestó "si" sin separar las dos cosas y
   pidió cerrar, así que no se empezó. Confirmarlo en una línea. Hay que registrar un hook más en `hooks/hooks.json` y en `install.sh`.
4. **Revisar `archive-go`** (`1ece106`, 10 commits, sale de `main` y no de la pila): las tres revisiones, mirando sobre todo claves,
   `pull` y borrado; probar en Windows y Mac en GitHub; abrir el PR. Va a chocar con la pila en `internal/hooks/hooks.go`, `start.go`,
   `end.go`, `install.sh` y `tests/install.sh`.
5. **v0.28.0** con la pila (`codex-host` PR 29, `close-unattended` PR 30, `close-agents-first`) y después el archivo. Cada versión lleva
   número y huellas nuevas en el mismo PR (ver "Do not try again").
6. **Llave en el llavero del sistema** y archivo activo desde la instalación (blueprint 10.9). Sin contestar por NICO: construirlo apagado.
7. **Actualizar relevio en los otros proyectos de NICO** (Agrotrack 0.24.8, Sistema de molinos 0.25.3, universe 0.24.8, Cleaning agrotrack
   0.25.2, entre otros). Antes de la 0.25.4 los avisos se los llevan los subagentes. Preguntar proyecto por proyecto.
8. **Difusión:** `docs/blueprints/2026-12-28_textos-difusion-0.26.md` (local). dev.to listo para pegar; en awesome-claude-code y Hacker
   News escribe NICO. Faltan la imagen social y el GIF.
9. Heredado, para NICO: sacar del README "What the methodology makes your agent do"; borrar ramas remotas viejas (`ci-probe`,
   `opening-facts`, `unfinished-sessions`, `nico/heuristic-wright-9ce60a`); unificar las dos búsquedas de "qué handoff cerró esta sesión"
   (`closedBy` y `namesSession`), cuyas reglas difieren.

## Decided by the user

Todo de NICO, el 28 de diciembre.

- "¿Uso la cuenta compota334 para subir y publicar la 0.26.0?": "Sí, con compota334".
- El arreglo de instalación del plugin: "Sí, subilo y mergealo".
- Actualizar relevio en este proyecto a la 0.26.0: "Sí, actualizalo". Hecho.
- El comentario del issue 11455, con el texto a la vista: "Sí, editalo". Hecho.
- "¿Puedo mergear y publicar solo mientras no estás, con los tres sistemas en verde?": "Sí, publicalas".
- Usar el último nombre de handoff, o el de git, cuando falta el nombre corto: "Sí, sumalo". Reemplaza la regla "nunca se adivina".
- Cerrar primero a los agentes: lo pidió con "Mostrame el texto exacto antes de cambiarlo"; con los textos a la vista contestó "si. ...
  si no es necesario hacerlo en relevio, no hay probelma". Nace de Sistema de molinos: el orquestador cerró y dejó subagentes sin control.
- No contestó, y se usó el valor anunciado: archivo cifrado apagado de fábrica, librerías nuevas solo en la rama, "¿cómo venimos?" sin
  comando.

## Do not try again, and why

- **Mergear a `main` código del programa sin su versión y sus huellas.** El plugin se instala desde `main` y baja el programa que dice
  `relevio-checksums.txt`: con código nuevo y programa viejo, un comando nuevo no existe. El job `program` rojo en una rama es eso.
- **`"commands": "commands"` en `plugin.json`.** Claude Code 2.1.316 rechaza el plugin entero; tiene que ser `./commands`. ZCode acepta las
  dos y necesita la línea.
- **Medir ZCode contra la ventana del modelo.** Le da 500 mil a GLM-5.3 y 5.4 y resume a los 460 mil; contra 1M el 80% no llega nunca.
- **Tomar `PLUGIN_ROOT` como prueba de Codex.** Es un nombre común; solo vale si es igual a `CLAUDE_PLUGIN_ROOT`.
- **Mostrar el campo `Dev` de un handoff fuera de las marcas `  | `.** Es texto libre de otra persona. El índice y el rastreo todavía lo
  muestran en sus tablas: es anterior y está sin resolver.
- **`gh release create` con los seis archivos de una vez.** La red de esta PC corta y falla con 408. Crear el borrador y subir de a uno,
  comparando huellas.
- **Confiar en el despertador (`CronCreate`).** Muere si se cierra la app: se perdieron 11 horas y media. Commitear y subir seguido.
- **Partir la batería en más pedazos** que 1-11, 12a-j, 12k-m, 14-20, 21 y 22-13: los casos dependen del estado de los anteriores.

## Not verified

- El plugin en una sesión real de Claude Code: se instaló de verdad y se corrieron sus hooks a mano. Tampoco en una Windows o Mac reales.
- Codex por dentro. Se escribió desde su código (0.180.0) y con charlas reales; en Windows usa `cmd.exe` y no se espera que arranque.
- ZCode con la 0.27.0. "¿Cómo venimos?" con un agente en trabajo real.
- `archive-go` en Windows y Mac: solo `go vet`. Ni nubes, ni calendarios, ni exploradores reales. Lo que sigue lo informó el agente que
  portó y nadie más lo repitió: 882 casos sin fallas ni salteos, y 30 de 30 al abrir archivos entre la versión en bash y la nueva.
- Por qué se cerró Claude Code cerca de las 5:45.
- Un caso del archivo cifrado (pide la clave dos veces en vez de una) falló una vez con la PC cargada y pasó 4 de 4 aislado.

## Detail

### Qué se hizo, en orden

| Qué | Dónde | Estado |
|---|---|---|
| Windows en verde, `/simplify`, `/code-review` y seguridad del PR 24 | PR 24 | Mergeado, v0.26.0 publicada |
| El plugin vuelve a instalarse | PR 25 | Mergeado (`5d61529`) |
| ZCode: GLM-5.4, ventana de 500 mil, llamadas con 0 tokens | PR 26 (`4ee973c`) | Dentro del PR 28 |
| `relevio-recap.sh`, "¿cómo venimos?" | PR 27 (`fca5d02`) | Dentro del PR 28 |
| Versión 0.27.0 | PR 28 (`87efa69`) | Borrador de release 501224526 |
| Codex experimental | PR 29 (`fdf45dc`) | Revisado |
| Nombre corto sin preguntar | PR 30 (`f8e9ea4`), borrador | Revisado y aprobado: sacarlo de borrador |
| Cerrar primero los agentes | `close-agents-first` (`7e9ebd6`) | Sin revisar |
| Archivo cifrado en Go | `archive-go` (`1ece106`) | Sin revisar |

La cabecera cuenta solo los commits de esta rama. La pila es `release-0.27.0`, `codex-host`, `close-unattended`, `close-agents-first`: cada
una contiene a la anterior.

### Lecciones que costaron

1. **Instalar de verdad encontró lo que ninguna prueba veía:** el plugin no se instalaba con este Claude Code, y la 0.25.4 fallaba igual.
2. **De las 20 fallas de Windows, tres eran de relevio:** `base.Safe` borraba los dos puntos de `C:/`, y el mensaje de inicio era largo.
3. **Las pruebas apagaban `core.autocrlf`** y escondían que los scripts llegan rotos con la configuración común de Windows. Lo cubren
   `.gitattributes` acá y la regla que deja `install.sh` en cada proyecto.
4. **Los avisos que se llevan los subagentes** (167 en los registros de esta PC) son todos de proyectos con relevio anterior a la 0.25.4.
   El filtro por `agent_id` funciona. Queda un hueco: la sesión principal se entera cuando ella usa una herramienta.
5. **Un guardia rojo puede proteger otra cosa:** "hard does not ask to commit before the handoff" es sobre el trabajo de la sesión, que
   ahora es el paso 2; se apuntó ahí en vez de aflojarlo.

### Lo que hay que mirar en `archive-go`

Todo está en `internal/archive`; `scripts/relevio-archive.sh` es una puerta. Usa `filippo.io/age` 1.4.0 y `golang.org/x/term` 0.49.0. El
bash y el ayudante en Python se borraron, y `install.sh` los saca de los proyectos al actualizar. Según el agente, corrigió cinco defectos
del bash; el más serio: un `pull` a medias dejaba que se cifrara hacia una lista de llaves que nadie había comprobado. Cambió el workflow:
Ubuntu instala `age` y `rclone`, y sacó el bash de Homebrew en Mac.

### Estado operativo que git no captura

- Go en `~/.local/share/go1.26.12` (`PATH=...:$PATH GOTOOLCHAIN=local`).
- La cuenta activa de `gh` es AIDeepEconomics. Todo se subió como compota334, con el alias `github-compota334` y
  `GH_TOKEN=$(gh auth token --user compota334)` por comando.
- `.claude/` de este proyecto usa la 0.26.0 y no está en git.
- Worktrees en `.claude/worktrees/`, uno por rama, limpios. `close-agents-first` queda en HEAD suelto para liberar la rama; las otras ramas
  siguen tomadas por su worktree. `heuristic-wright-9ce60a` es viejo y se puede sacar.
- Los programas de la 0.27.0 se recompilan con `bash tools/release/build.sh <carpeta>` desde `87efa69`.
- Codex 0.180.0 no está instalado en esta PC, aunque hay charlas viejas en `~/.codex/sessions`.
