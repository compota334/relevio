Session: 31-12-26 relevio 0330 lista, panel, idiomas y articulos
Date: 2026-12-31
Dev: NICO
Branch: languages
Commits: 6fe6a5f..562af58
Areas: .claude-plugin, .github, README.md, commands, docs, internal, panel, scripts, site, templates, tests
Resume: claude --resume 0d07b417-a30a-4a89-8350-556109f44ec4
Topics: relevio, v0.33.0, release, modo equipo, readme, idiomas, articulos, panel, windows, zcode, codex
Summary: La 0.33.0 junta tres versiones y está en el PR 38 con el borrador del release. README corto con la idea nueva, ocho idiomas y tres artículos en la rama languages. Panel con datos reales en la rama panel

## Where it stands

La **0.33.0** junta las tres versiones que estaban listas y suma el modo equipo recomendado, el README corto y un aviso de choques que ve ramas sin handoff.
Está en `welcome` (`a5b698c`), con el [PR 38](https://github.com/compota334/relevio/pull/38) abierto y el release v0.33.0 en borrador. El último arreglo
(el mensaje de inicio pasaba el tope en Windows) **está en la rama local y todavía hay que subirlo**, si el cierre de esta sesión no llegó a hacerlo.

Encima hay dos ramas sin PR: **`languages`**, con el README y el sitio en ocho idiomas y tres artículos, y **`panel`**, con el panel conectado a datos
medidos. Las dos salieron de `welcome`.

## Pending, in order

1. R-14: publicar la 0.33.0. NICO ya dio el OK si da verde. Comprobar que `origin/welcome` sea `a5b698c`; que el PR dé verde en Windows y Mac (Mac se cayó
   una vez por falta de máquinas de GitHub); que los seis archivos del borrador coincidan con `scripts/relevio-checksums.txt` de esa rama. Entonces publicar
   el release y recién después mergear. Todo con la cuenta compota334.
2. R-20: PR de `languages` a `main`, después de la 0.33.0. No toca el programa: solo documentos, sitio y pruebas.
3. R-02: el panel. NICO todavía no lo probó. Traer `welcome` a la rama: chocan `welcome.go` (los textos van por `say`), `news.md` (hay que pasar al español
   la 0.33.0 unida y el modo equipo), `language.go` ("Project state" ahora es "Team mode"), el README y las sumas. El panel pinta en español e inglés.
4. R-19: que NICO diga si le gusta el panel y si se abre solo cuando hay un orquestador.
5. R-22: que una persona nativa lea chino, japonés, coreano, ruso y ucraniano antes de difundirlos.
6. R-05: el GIF nuevo, con la bienvenida y el modo equipo. El que está es de la 0.25.
7. R-21: Codex y ZCode. Codex primero. Un modo básico con unas líneas en `AGENTS.md` serviría en cualquier herramienta.
8. R-18: decidir si hay un comando `/relevio`.
9. R-16: avisar antes de borrar un archivo que el proyecto usa, `relevio check` para el CI, y publicar el índice en todo el equipo.
10. R-07: las ramas y carpetas ya mergeadas, con la lista antes.
11. R-08, la rama principal en un proyecto sin remoto; R-03, la limpieza del estado; R-04, la computadora en macOS y Windows; R-06, cómo anduvo el trabajo
    solo; R-11, cerrar la etapa 0.

## Decided by the user

Todo de NICO, 31 de diciembre.

- A "¿Preparo la 0.33.0 como una sola versión, con la cuenta compota334?": "Sí, preparala".
- "si da verde, sí, pero antes de eso hagamos mas mejoras. sobre todo en el readme la presnetacion los articulos etcetera".
- A "¿Presento relevio como la memoria compartida de tu equipo de agentes?": "Sí, con esa idea". No como framework: relevio no lanza ni dirige agentes.
- Sobre idiomas: "un selector de idioma: español, portugues, ingles, chino, ruso, ucraniano, y algun otro". Se sumaron japonés y coreano.
- Sobre el panel: "Sí, piezas fijas" (antes que mermaid), "b- cajas." y "Sí, conectalo".
- Cuando propuse construir sin preguntar: "te estoy preguntando si tiene sentido y como lo harias o que me des alternativas primero". Si pregunta, primero
  opinión y alternativas.

## Do not try again, and why

- **Dejar abierto el proceso de git de un comando.** En Windows traba la carpeta y no se puede borrar. Cada comando nuevo que llama a `openRepo` lleva
  `defer r.close()`.
- **Medir todas las ramas para una pantalla.** Con 200 ramas viejas tardaba 16 segundos. `recent` mira primero la fecha de la última.
- **Usar `Progress` o `Box mono` en el panel.** Están en los tipos de Claude Code 2.1.354 y no existen en la 2.1.316.
- **Poner el título de una caja antes del marco.** El borde lo tapa, y la prueba oficial no lo ve porque mira el contenido y no el dibujo.
- **Aceptar por el usuario la pantalla de "¿confiás en esta carpeta?".** Para dibujar el panel se usa esta carpeta, donde ya se trabaja.
- **Correr la batería y dar por buena una falla de velocidad.** El caso "returns at once" falla si la computadora se frena por calor: se repite esa parte sola.

## Not verified

- Windows y Mac con el último arreglo.
- El panel en la app de escritorio, y por NICO en la terminal.
- Las traducciones, por una persona nativa.
- En los artículos: `comm` en macOS y zsh, y las reglas `deny` en una sesión real.
- El modo equipo durante días, con dos orquestadores de verdad.
- ZCode desde agosto, y Codex en uso diario.

## Detail

### Cómo se prueba más rápido

La batería se puede partir en cinco partes independientes que corren a la vez: tarda un minuto en vez de 25. Las dependencias entre casos son pocas
constantes y funciones de una línea. El guion que la parte está en `docs/blueprints/2026-12-31_herramientas-de-prueba/` (local): `split.py` y `run.sh`, que
frena todo si la computadora pasa de 85 grados. Go está en `~/.local/share/go1.26.12/bin`.

### Qué quedó en cada rama

| Rama | Qué | Estado |
|---|---|---|
| `welcome` | 0.33.0 | PR 38 |
| `languages` | `docs/i18n/`, `site/i18n.json`, `site/translations.py`, tres artículos | Local. Sale de `welcome` |
| `panel` | `relevio-panel.sh`, `internal/handoff/panel.go`, la extensión en `panel/` | Local. Sale de `51c4c27` |

Al cambiar `README.md` o `docs/faq.md` hay que poner al día las traducciones y marcarlas con `site/translations.py stamp <idioma>`: si no, el sitio no se
arma. Los revisores independientes encontraron fallas reales en las cinco pasadas, con la batería en verde: conviene mantenerlos.

### Quedó a mano

El programa del panel está en `~/.cache/relevio/bin` y `.git/relevio/scripts` apunta a `scripts/` de esta carpeta: así NICO lo puede probar parado en la
rama `panel`, con `CLAUDE_CODE_NO_FLICKER=1 claude --plugin-dir panel`.
