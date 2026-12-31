# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2026-12-31
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: publicar las tres versiones que están listas, una por vez y cada una con el OK de NICO. Publicada la 0.31.0
In charge: 31-12-26 relevio 0311 0320 y bienvenida listas (claude --resume 90a43159-d389-4296-98a1-cc39192629f6)
Read first: 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md
Taken in: d3b8d3692ae20510d4b6619a61065221020b928a, 2026-12-31_relevio-modo-agentico-y-state.md@2f299f90ae02

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-12 | Publicar la 0.31.1: los handoffs que el índice escondía, los nombres y el traspaso | quien tenga el mando | hidden-handoffs | Con el OK: PR, release en borrador, comprobar, publicar y mergear | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-13 | Publicar la 0.32.0: el estado del proyecto | quien tenga el mando | agentic-state | Después de la 0.31.1, con su propio OK | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-14 | Publicar la 0.33.0: la bienvenida, las novedades y la ayuda en el chat | quien tenga el mando | welcome | Después de la 0.32.0, con su propio OK | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-16 | Avisar antes de borrar algo que el proyecto usa, `relevio check` para el CI, e índice publicado en todo el equipo | nadie | - | Diseño en la sección 4 del blueprint | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-02 | Panel en el chat, que el orquestador actualiza y reordena | orquestador | - | Espera R-19. Primero en el chat, después como extensión | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-05 | Regrabar el GIF del README | NICO | - | Abrir `claude` una vez en `tools/demo/shop-api`; después `tools/demo/make-gif.sh` | - | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| R-06 | Probar de verdad el trabajo solo: una noche, y un pase entre dos orquestadores | NICO | - | Usarlo en un proyecto y contar qué pasó | - | - |
| R-10 | Rotar la clave de API de Twilio que quedó a la vista el 30 de diciembre | NICO | - | Cambiarla en la cuenta de Twilio | - | - |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-12 | ¿Publico la 0.31.1? | Sí | Subida, sin PR | 2026-12-31 |
| R-13 | ¿Publico la 0.32.0, después de la 0.31.1? | Sí | Subida, sin PR | 2026-12-31 |
| R-14 | ¿Publico la 0.33.0, después de la 0.32.0? | Sí | Subida, sin PR | 2026-12-31 |
| R-18 | ¿Agrego un comando `/relevio`, además de poder preguntar "¿qué es relevio?"? | Sí | Sin comando | 2026-12-31 |
| R-19 | ¿Probás el prototipo del panel en una sesión real? ¿Va como extensión aparte, y se abre solo cuando hay un orquestador? | Sí a todo | Sin construir | 2026-12-31 |
| R-07 | ¿Borro las ramas y carpetas de trabajo ya mergeadas? | Sí, mostrando la lista antes | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |
| R-09 | ¿Saco del README "What the methodology makes your agent do"? | Sí, repite otras partes | Queda | 2026-12-30 |

## In force

| What | Since | Source |
|---|---|---|
| No se publica, mergea ni abre un PR sin el OK de NICO, versión por versión | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| NICO actualiza relevio en sus proyectos, uno por uno. Desde acá no se tocan | 2026-12-31 | NICO: "yo los actualizare por mi cuneta uuno por uno" |
| Usar la nube de GitHub lo mínimo posible, y no relanzar corridas sin preguntar | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| Antes de pedir el OK pasan los tres controles, y la revisión de código la hace alguien que no escribió el código | 2026-12-31 | NICO: "paso los 3 gates?" y "hacé la revisión independiente antes de publicar" |
| El estado tiene que estar al día y no contradecirse. No hay un tope de tamaño | 2026-12-31 | NICO: "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria" |
| relevio comprueba y anota, y no lanza ni vigila agentes | 2026-12-30 | NICO: "si a todo lo que propone.s" |
| El relevio básico no cambia: el agéntico se prende por proyecto | 2026-12-30 | NICO: "tal vez dejar el relvio basico y una opcion para el relvio agentico" |
| El nombre con fecha se pone recién al cerrar, sin agentes, tareas ni reloj, y con el handoff hecho | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| Bienvenida y panel van dentro del chat, sin página ni localhost | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
