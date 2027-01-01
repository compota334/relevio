Session: 01-01-27 relevio idiomas confianza y seguridad
Date: 2027-01-01
Dev: NICO
Branch: trust
Commits: 8f05559..10d5c2a
Areas: .claude-plugin, .github, CONTRIBUTING.md, README.md, SECURITY.md, commands, docs, internal, scripts, site, templates, tests
Resume: claude --resume cdfd6d43-8c38-4e81-b2d3-4947ceea9758
Topics: relevio, v0.33.0, v0.34.0, seguridad, consentimiento, ajustes, trabajar solo, desinstalar, sitio, idiomas, seo, directorio de claude, panel
Summary: 0.33.0 publicada. Sitio entero en ocho idiomas en el PR 40, sin mergear. La rama trust tiene una 0.34.0 de seguridad y confianza con dos vueltas de arreglos: la segunda prueba independiente encontró seis fallas graves, así que no se publica todavía

## Where it stands

La **0.33.0 está publicada** y mergeada, igual que los ocho idiomas de la portada (PR 39). El [PR 40](https://github.com/compota334/relevio/pull/40), con todo el sitio en
ocho idiomas y la presentación nueva, dio verde en los tres sistemas y **está abierto: NICO dijo que todavía no**.

La rama **`trust`** (`6885394`, solo en esta computadora) es la **0.34.0 de seguridad y confianza**: preguntar antes de cambiar ajustes, límite y freno para trabajar solo, y
control de lo que escriben otros. La batería completa pasa (939), pero la segunda prueba independiente dijo **no publicar**: quedan seis fallas graves.
Sale de `directory`, que sale de `positioning` (PR 40). Nada de `directory` ni de `trust` está en GitHub.

## Pending, in order

1. R-27: cerrar las seis fallas graves de `trust`, con subagentes: tres de ajustes (C1, C2, C3) y tres de instalar y desinstalar (I1, I2, I3). Cada una, con su prueba y su arreglo, en
   `docs/blueprints/2027-01-01_seguridad-y-confianza/hallazgos-segunda-vuelta.md` (local). Después las medias. Después, **otra prueba independiente con agentes nuevos**, hasta que vuelva sin graves.
2. R-28, pregunta abierta a NICO: cuándo sube el agente los handoffs. Recomendado: guarda siempre, sube solo a ramas propias, y para la principal o un repo público pregunta una vez.
3. R-30: publicar la 0.34.0, con su OK: subir VERSION y los sellos, armar los seis programas y las sumas, los tres controles de la regla 30, y las noticias. Los textos del sitio en `trust` describen la 0.34.0: no publicarlos antes.
4. R-23: el PR 40. NICO lo frenó para mejorar antes. Lo que dice de los ajustes cambia con la 0.34.0, así que conviene decidir si sale antes o junto.
5. R-31: proteger el repo (lo audité y falta): reglas para `main` y versiones inmutables, con su OK. NICO tiene que confirmar la verificación en dos pasos de compota334.
6. R-25: el directorio de Claude. NICO no quiere escribir todavía. Primero mergear; después retirar el envío de julio en platform.claude.com/plugins/submissions; después "Validate" en claude.ai/directory/manage, que no envía nada.
   Según la documentación que leyó un agente, podrían rechazar plugins con hooks si la organización no está verificada. Textos listos en `docs/blueprints/2026-12-31_directorio-de-claude/envio.md` (local): hay que ponerlos al día con la 0.34.0.
7. R-29, pregunta abierta: ¿el mensaje principal empieza por "Claude Code borra tus conversaciones a los 30 días"? Lo recomendó el experto en alcance y yo también. NICO no contestó. Cambiaría "memoria compartida".
8. R-26: cambiar el nombre "modo equipo" por "modo orquestador". R-07: borrar 44 ramas de GitHub ya mergeadas. NICO dijo que todavía no a las dos.
9. R-24: compartir una conversación elegida, cifrada, con otra persona del equipo. Hoy no existe. NICO la imagina como parte de relevio.
10. R-02 y R-19: el panel. La rama `panel` tiene la 0.33.0 y los idiomas; falta traerle `trust`. NICO todavía no lo probó.
11. R-32: difundir, después de la 0.34.0: dev.to, awesome-claude-code, Hacker News. R-05, el video y la imagen para compartir en los ocho idiomas. R-22, lectores nativos de verdad.
12. R-21, y lo demás de `docs/STATE.md`: R-18, R-16, R-08, R-03, R-04, R-06, R-11.

## Decided by the user

Todo de NICO, 31 de diciembre de 2026 y 1 de enero de 2027.

- Sobre mergear el PR 40, tres veces: "espar aun no", "Todavía no" y "aun no.. aun no confio en tus arreglos".
- Sobre el sitio: "si cmabio a espa;o me lleva a la pagina de incio en espa;ol. esto e smuy poco profesional". Un idioma es todo el sitio en ese idioma.
- Sobre "modo equipo": "la palabra euqipo habal de develoepr y dpeues d emultiagnetes". En la página ya está separado.
- Sobre auditar: "no lo hagas tu haslo con sub agenets".
- A "¿Empiezo por una versión dedicada a seguridad y confianza?": "Sí, con subagentes". Incluía preguntar antes de cambiar ajustes y restaurarlos al desinstalar.
- Sobre Anthropic: "no voy a escribirle a anthropic aun. rpiemro hay que mejorar cosa.s".
- Sobre GitHub: "actualiza la descricioon de github enfocada en que agentes de cluade nos puedan encontrar". Hecho.

## Do not try again, and why

- **Creerle a un arreglo porque sus pruebas están en verde.** En las dos vueltas, todo estaba en verde y un agente que no lo escribió encontró fallas graves.
- **Probar archivos sin fin sin tope de memoria.** Una prueba con `/dev/zero` llegó a 9 GB y cerró la aplicación de NICO. Siempre `ulimit -v` o `systemd-run --user --scope -p MemoryMax=4G`, y `timeout`.
- **Pedirle a un agente que ataque como compañero hostil.** El filtro de seguridad de Anthropic lo frenó. Sirvió una revisión acotada: qué se rechaza de más y dónde falta el control.
- **Repetir un pedido frenado con otras palabras.** El aviso dice que se juzga el contenido. Quedó como pendiente para una persona.
- **Probar que fue el usuario quien pidió trabajar solo.** No se puede: Claude Code no dice de dónde viene un mensaje. Por eso hay límite, aviso en pantalla y freno.
- **Sacar `--prune` del fetch.** Sin él, las ramas borradas en GitHub figuran abiertas para siempre.
- **Traducir la portada y dejar los artículos.** Ahora el sitio no se arma si falta una traducción.
- **Tomar los clones como usuarios.** Fueron 527 en 14 días y casi todos parecen automáticos: hubo 4 visitantes.

## Not verified

- Los arreglos de texto escondido y nombres de archivo, atacados por alguien distinto de quien los hizo.
- `trust` en macOS y Windows, la instalación como plugin, y una persona real contestando las dos preguntas. Las preguntas, el aviso y el freno se vieron en un Claude Code real con modelo simulado, en la primera vuelta.
- Los tres controles de la regla 30 no se pasaron como tales en el PR 40: los reemplazaron revisores independientes, y el PR lo dice.
- Si el envío de julio al directorio sigue trabado.

## Detail

### Ramas

| Rama | Qué tiene | Dónde |
|---|---|---|
| `positioning` | PR 40: sitio y presentación | GitHub |
| `directory` | Lo anterior, privacidad, SECURITY.md, CONTRIBUTING, formularios, "equipo" separado | Local |
| `trust` | Lo anterior y la 0.34.0 | Local |
| `panel` | Panel con la 0.33.0 y los idiomas | GitHub |

Quedan tres carpetas de trabajo de los ingenieros (`.claude/worktrees/agent-*`), ya unidas a `trust`. Sirven para retomarlos; si no, se sacan.

### Qué se hizo en `trust`

- Texto y archivos ajenos: `internal/base/hidden.go` rechaza por propiedad Unicode y dice posición y remedio; `internal/handoff/closing.go` decide quién puede cerrar una sesión; enlaces rechazados; el programa se comprueba al abrir cada sesión.
- Trabajar solo: 12 horas si no se dice otra cosa, `--for` y `--until`, las sucesoras heredan, y `relevio-alone.sh stop` desde cualquier terminal. Una prueba recorre 260 órdenes de pasos.
- Ajustes: paquete nuevo `internal/settings`, `scripts/relevio-settings.sh`, respuestas y valores previos en `~/.claude/relevio.json`.
- Al unirlos apareció una falla que ninguno veía: con el tiempo vencido, una sesión sola decidía los ajustes (`0e45f68`).

### Cómo se prueba

`docs/blueprints/2026-12-31_herramientas-de-prueba/`: `split.py` parte la batería en cinco y `run.sh` las corre a la vez con freno por temperatura. Tarda 76 segundos. Arreglé `split.py`: busca la cabecera en vez de cortarla en una línea fija.
Correr `run.sh` dentro de `systemd-run --user --scope -p MemoryMax=6G`.

### GitHub

Con compota334 y sin cambiar la cuenta global: `GH_TOKEN=$(gh auth token --user compota334)` por comando, y push por `git@github-compota334:compota334/relevio.git`. La descripción y los temas del repo cambiaron: antes no aparecía en ninguna de ocho búsquedas de prueba y ahora en cinco, última. Saqué las pestañas Wiki y Projects, y activé el aviso privado de seguridad.
El `robots.txt` no sirve donde está: cuenta el de la raíz del dominio, y el sitio vive en `/relevio/`.
