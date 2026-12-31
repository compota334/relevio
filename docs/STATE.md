# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2026-12-31
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: publicar la 0.33.0 (PR 38), después el README en ocho idiomas y los artículos, y después el panel en la 0.34.0. Publicada la 0.31.0
In charge: 31-12-26 relevio 0330 lista, panel, idiomas y articulos (claude --resume 0d07b417-a30a-4a89-8350-556109f44ec4)
Read first: 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md
Taken in: d3b8d3692ae20510d4b6619a61065221020b928a, 2026-12-31_relevio-modo-agentico-y-state.md@2f299f90ae02, 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md@335dffa5af98

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-14 | Publicar la 0.33.0 | quien tenga el mando | welcome | PR 38: con Windows y Mac en verde, subir los seis programas al borrador, publicar y recién entonces mergear. NICO ya dio el OK si da verde | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-20 | README y sitio en ocho idiomas, y tres artículos sobre varios agentes | quien tenga el mando | languages | Después de la 0.33.0: PR propio con la cuenta compota334 | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-21 | Codex y ZCode: probarlos de verdad y achicar lo que falta ahí; un modo básico para cualquier agente con AGENTS.md | nadie | - | Codex primero. Diseño en el handoff | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-16 | Avisar antes de borrar algo que el proyecto usa, `relevio check` para el CI, e índice publicado en todo el equipo | nadie | - | Diseño en la sección 4 del blueprint | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-02 | Panel en el chat y al costado, con datos medidos | quien tenga el mando | panel | Hecho y revisado, sin subir. Traerle welcome. Falta que NICO lo pruebe. Iría en la 0.34.0 | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-05 | GIF nuevo del README: la bienvenida y el modo equipo | NICO | - | Abrir `claude` una vez en `tools/demo/shop-api`; después `tools/demo/make-gif.sh` | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-06 | Probar de verdad el trabajo solo: una noche, y un pase entre dos orquestadores | NICO | - | Usarlo en un proyecto y contar qué pasó | - | - |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-18 | ¿Agrego un comando `/relevio`, además de poder preguntar "¿qué es relevio?"? | Sí | Sin comando | 2026-12-31 |
| R-19 | ¿Te gusta el panel, probado con datos reales? ¿Se abre solo cuando hay un orquestador? | Sí a todo | Está en la rama panel | 2026-12-31 |
| R-22 | ¿Alguien que hable chino, japonés, coreano, ruso o ucraniano puede leer su traducción? | Sí, antes de difundirla | Revisadas por otro agente, no por una persona | 2026-12-31 |
| R-07 | ¿Borro las ramas y carpetas de trabajo ya mergeadas? | Sí, mostrando la lista antes | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |

## In force

| What | Since | Source |
|---|---|---|
| Las tres versiones listas salen juntas como una sola 0.33.0, con la cuenta compota334. Publicar y mergear espera otro OK | 2026-12-31 | A "¿Preparo la 0.33.0 como una sola versión, con la cuenta compota334?", NICO: "Sí, preparala" |
| relevio se presenta como "la memoria compartida de tu equipo de agentes", y no como un framework | 2026-12-31 | A esa pregunta, NICO: "Sí, con esa idea" |
| La 0.33.0 se publica y se mergea si el PR da verde en los tres sistemas | 2026-12-31 | NICO: "si da verde, sí, pero antes de eso hagamos mas mejoras" |
| El panel usa piezas de tamaño fijo, con estilo de cajas, y se conecta a datos medidos | 2026-12-31 | NICO: "Sí, piezas fijas", "b- cajas." y "Sí, conectalo" |
| No se publica, mergea ni abre un PR sin el OK de NICO, versión por versión | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| NICO actualiza relevio en sus proyectos, uno por uno. Desde acá no se tocan | 2026-12-31 | NICO: "yo los actualizare por mi cuneta uuno por uno" |
| Usar la nube de GitHub lo mínimo posible, y no relanzar corridas sin preguntar | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| Antes de pedir el OK pasan los tres controles, y la revisión de código la hace alguien que no escribió el código | 2026-12-31 | NICO: "paso los 3 gates?" y "hacé la revisión independiente antes de publicar" |
| El estado tiene que estar al día y no contradecirse. No hay un tope de tamaño | 2026-12-31 | NICO: "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria" |
| relevio comprueba y anota, y no lanza ni vigila agentes | 2026-12-30 | NICO: "si a todo lo que propone.s" |
| El relevio básico no cambia: el agéntico se prende por proyecto | 2026-12-30 | NICO: "tal vez dejar el relvio basico y una opcion para el relvio agentico" |
| El nombre con fecha se pone recién al cerrar, sin agentes, tareas ni reloj, y con el handoff hecho | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| Bienvenida y panel van dentro del chat, sin página ni localhost | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
