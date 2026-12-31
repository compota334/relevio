Session: 31-12-26 relevio 0311 0320 y bienvenida listas
Date: 2026-12-31
Dev: NICO
Branch: welcome
Commits: e5cf1b8..d6dcdec
Areas: .claude-plugin, README.md, VERSION, cmd, commands, docs, hooks, install.sh, internal, scripts, templates
Resume: claude --resume 90a43159-d389-4296-98a1-cc39192629f6
Topics: relevio, v0.31.1, v0.32.0, v0.33.0, indice, state, bienvenida, novedades, panel, blueprint, release
Summary: Tres versiones listas y subidas en ramas apiladas, sin PR ni publicar: 0.31.1 (handoffs escondidos), 0.32.0 (estado del proyecto) y 0.33.0 (bienvenida en el chat). Blueprint del panel escrito, con un prototipo

## Where it stands

Hay **tres versiones listas, sin publicar**, cada una sobre la anterior: la **0.31.1** (`hidden-handoffs`, `4a333a2`), la **0.32.0** (`agentic-state`,
`f74b359`) y la **0.33.0** (`welcome`). Las tres están subidas, con la batería completa en verde sobre su código final y revisadas por alguien que no
las escribió. No hay ningún PR abierto. El blueprint de la bienvenida y del panel está escrito, y el panel tiene un prototipo que nadie vio dibujado
todavía. No quedó ningún agente, reloj ni proceso corriendo.

## Pending, in order

1. R-12: publicar la 0.31.1, con el OK de NICO. PR de `hidden-handoffs` a `main` (dispara una corrida en los tres sistemas), release en borrador con los
   seis archivos, comprobarlos bajándolos, publicar y recién entonces mergear. Los programas se arman con `tools/release/build.sh --check <carpeta>`.
2. R-13: publicar la 0.32.0, después de la 0.31.1 y con su propio OK. Traer `main` a la rama antes del PR.
3. R-14: publicar la 0.33.0, después de la 0.32.0 y con su propio OK.
4. R-19: que NICO pruebe el prototipo del panel en una sesión real y diga si le gusta.
5. R-02: el panel, según el blueprint: primero en el chat, después como extensión. Espera R-19.
6. R-18: decidir si hay un comando `/relevio`. Mientras tanto, la bienvenida sale preguntando "¿qué es relevio?".
7. R-16: avisar antes de borrar un archivo que el proyecto usa, `relevio check` para el CI, y publicar el índice en todo el equipo.
8. R-03: el sueño chico, después del panel.
9. R-07: las ramas y carpetas ya mergeadas. Se suman `welcome` y `hidden-handoffs` cuando se publiquen.
10. R-08, la rama principal en un proyecto sin remoto; R-09, la sección repetida del README. Esperan a NICO.
11. R-10: NICO tiene que rotar la clave de Twilio. No confirmó haberlo hecho.
12. R-05: el GIF. R-06: cómo anduvo el trabajo solo en sus proyectos. R-04: la línea de la computadora en macOS y Windows. R-11: cerrar la etapa 0.

## Decided by the user

Todo de NICO, 31 de diciembre.

- "arranca por le arrelo chico, luego escribi un blueprint para lo demas": en ese orden. El arreglo chico es la 0.31.1.
- Sobre la bienvenida: "no quieor una pagina hatmla en local host ni nada de eso, quiero uno en el propio chat [...] que sea lindo y amigable [...]
  deberia ser combocable por el agnete si un dia le pregunto a cluade que es relevio". Y "hagamos uno".
- Sobre el panel: "un panel que se peuda ver en el propio chatdel orquetsaodr [...] lagoa si peor mas sencillo [...] y que el orquestador peuda
  actualizar y redise;ar mas o menos a gusto".
- Sobre los nombres: "la seisones normamnlemente son renombradas cuando son cerradas, no antes".
- Sobre cerrar: "una sesion cerrada cerrada es una sesion sin subagenets a su cargo, ni tareas corriendo en el background, ni reloj depertador y con
  handoff hecho.. o sea relamente sin nada mas para hacer o contorlar". Desde el 70% de la ventana se empieza a cerrar, o se pasa el control.
- **Nadie dio el OK para publicar** ninguna de las tres. Las decisiones del handoff anterior siguen valiendo.

## Do not try again, and why

- **Adivinar si un handoff es un renombre por las carpetas que comparte.** Escondía handoffs según la rama abierta y tardaba 43 segundos en un caso. Ahora
  se decide con lo que git prueba: el mismo contenido, o un nombre que `main` reemplazó.
- **Usar el aviso directo de Claude Code (`systemMessage`) para la bienvenida.** Hay un reporte de que en la app no se ve. Por eso la escribe el agente.
- **Decir "no tenés que hacer nada" sin medirlo.** La primera bienvenida mostraba sana una copia cifrada que fallaba. Comparte la comprobación del aviso.
- **Dar por buena una batería porque el proceso en segundo plano terminó con código 0.** El código era el del último comando. Leer `rc` y los FAIL: así
  casi se pasa una falla de la 0.33.0.
- **Buscar con expresiones largas adentro del programa de Claude Code.** Tarda minutos.
- Siguen valiendo las del handoff anterior.

## Not verified

- Las tres versiones en macOS y Windows: ahí corren recién con el PR.
- El panel dibujado de verdad. El prototipo pasa la prueba oficial, que comprueba el contenido y no el aspecto.
- La bienvenida con un modelo real, en Codex y en ZCode. En Claude Code real se probó con un modelo simulado: el pedido sale en la terminal y en la app, y
  no en `claude -p`.
- Un traspaso real entre dos orquestadores con el estado puesto.
- Los tres comandos de control: corrió `/simplify` sobre la 0.31.1. La revisión de código y la de seguridad las hicieron revisores independientes, no
  los comandos `/code-review` y `/security-review`. Falta decidir si alcanza antes de cada PR.

## Detail

### Qué trae cada versión

| Versión | Rama | Qué | Notas de la versión (locales) |
|---|---|---|---|
| 0.31.1 | `hidden-handoffs` | El índice no esconde handoffs; el nombre con fecha va al final; las sesiones que siguen se separan antes | `docs/blueprints/2026-12-31_release-notes-v0311.md` |
| 0.32.0 | `agentic-state` | `docs/STATE.md` comprobado: los bloqueantes A a F, y lo que encontraron dos revisiones más | `docs/blueprints/2026-12-31_release-notes-v0320.md` |
| 0.33.0 | `welcome` | Bienvenida, novedades y ayuda en el chat (`relevio-welcome.sh`) | `docs/blueprints/2026-12-31_release-notes-v0330.md` |

Si se mergea con squash, las ramas de arriba necesitan traer `main` y pueden dar conflictos en los archivos de versión y en las sumas: se rearman.

### Cómo está hecho

- `internal/handoff/catalog.go`: `withoutOldNames` decide qué archivo es otro nombre de uno ya listado, `judge` qué copia rota es vieja, y `pastOfMain` lee
  la historia de `main` una sola vez, y solo si hay dudas.
- `internal/handoff/state.go`: `againstMain` compara contenidos y no commits; `whoLeads` dice si alguien está a cargo; `lastOf` elige el último handoff
  de una sesión. "Taken in" guarda cada nombre con su contenido (`nombre@hash`).
- `internal/welcome` sabe qué se mostró y las novedades: cada versión necesita su entrada en `news.md`, y una prueba lo exige. La marca está en
  `.git/relevio/welcomed` y en `~/.cache/relevio/welcomed`. `internal/handoff/welcome.go` arma el texto.
- `internal/archive/status.go`: `ailing` es la única comprobación de la copia cifrada. La usan el aviso y la bienvenida.
- El mensaje de inicio tiene un tope de 6.000 caracteres en la batería. Un plugin, en su primera sesión retomada después de un reinicio, llega a unos
  6.400: ya pasaba antes, y está bajo el límite real de unos 8.000.

### Para seguir

- Blueprint, local: `docs/blueprints/2026-12-31_relevio-visible-blueprint.md`. La sección 6 tiene las cuatro decisiones de NICO.
- Prototipo del panel, local: `docs/blueprints/2026-12-31_panel-prototipo/relevio-panel`. Para verlo, en una terminal de un proyecto con un archivo
  `.relevio-panel.md`: `claude --plugin-dir <esa carpeta>`, y adentro `/relevio-panel`.
- La batería tarda unos 25 minutos en un núcleo. La PC llegó a 97 grados en algún pico, con otras sesiones trabajando a la vez.
- El disco está al 96%.
- El relevio instalado en esta carpeta sigue siendo el 0.26.0.
