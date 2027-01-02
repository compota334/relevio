# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2027-01-02
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: publicar la 0.35.0, que está lista. Después, la copia cifrada prendida, Cursor y los niveles de autonomía
In charge: prueba de la 0.35.0 con NICO (claude --resume d7093fe2-2367-43c9-b15e-81da4d0f78ac)
Read first: 2027-01-02_relevio-0350-lista-para-publicar.md
Taken in: 04838ad3f23e78f89f0636dae3ae9b95754de481, 2027-01-01_relevio-panel-tablero-colores-y-archivado.md@ebc3e6159b0e, 2027-01-02_relevio-0350-lista-para-publicar.md@e66c5835b9d5

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-31 | Proteger el repo: reglas para `main` y versiones inmutables | quien tenga el mando | - | Pedir el OK. NICO confirma la verificación en dos pasos | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-21 | Relevio en otras plataformas: Cursor, Codex y ZCode, probado de verdad en cada una; un modo básico para cualquier agente con AGENTS.md | quien tenga el mando | - | Próxima versión. En el ZCode de NICO está instalada una versión vieja, la 0.25.3, así que la 0.35.0 no se probó ahí | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-16 | Avisar antes de borrar algo que el proyecto usa, `relevio check` para el CI, e índice publicado en todo el equipo | nadie | - | Diseño en la sección 4 del blueprint | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-02 | Publicar la 0.35.0: panel como tablero, oferta de archivar, logo, sitio y video | quien tenga el mando | release-0.35.0 | En el PR 42, con el OK de NICO. Comprobar que la versión, el PR y el sitio quedaron publicados, y borrar esta fila | - | 2027-01-02_relevio-0350-lista-para-publicar.md |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-06 | Una noche entera de trabajo solo, con varias sesiones | NICO | - | El pase entre dos orquestadores ya se probó en la app. Falta una noche con la 0.34.0 | - | 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |
| R-35 | Niveles de autonomía, para que alcance con "me voy, seguí solo" | quien tenga el mando | - | NICO aprobó cuatro niveles, ofrecidos en una tabla. Falta la propuesta exacta y el código | - | 2027-01-01_relevio-panel-tablero-colores-y-archivado.md |
| R-36 | Cinco límites conocidos de la 0.34.0 con varias sesiones | nadie | - | Están en Detail del handoff. Ninguno pierde trabajo | - | 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md |
| R-46 | Que una fila de preguntas pueda traer sus propias respuestas en `docs/STATE.md` | nadie | - | Hoy relevio deduce la contraria solo si la recomendación empieza con sí o no | - | 2027-01-01_relevio-panel-tablero-colores-y-archivado.md |
| R-47 | Que la copia cifrada venga prendida, con las claves en el llavero de la computadora | quien tenga el mando | - | Próxima versión. Falta el diseño: avisar en la primera sesión, cómo apagarla, el espacio en disco, y qué pasa sin llavero | - | - |
| R-38 | Probar con NICO la oferta de archivar y los pedidos hablados | quien tenga el mando | - | El tablero y el panel de la terminal ya los probó | - | 2027-01-02_relevio-0350-lista-para-publicar.md |
| R-41 | La bienvenida no sale sola si quedó una marca vieja de "trabajando solo" | nadie | - | El defecto sigue en el código. Se destraba diciendo "volví" | - | 2027-01-01_relevio-panel-tablero-colores-y-archivado.md |
| R-43 | Mejoras de estructura del panel: medir solo la vista que se mira, y traducciones que fallen al faltar | nadie | - | Después de la 0.35.0 | - | 2027-01-01_relevio-panel-tablero-colores-y-archivado.md |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-33 | ¿Unimos en un solo lugar dónde se guarda que el usuario se fue? Hoy son dos, el repo y la carpeta de Claude | No por ahora: la prueba independiente no encontró fallas por eso | Quedan los dos, y andan | 2027-01-01 |
| R-18 | ¿Agrego un comando `/relevio`, además de poder preguntar "¿qué es relevio?"? | Sí | Sin comando | 2026-12-31 |
| R-19 | ¿Te gusta el panel? ¿Se abre solo cuando hay un orquestador? | Sí a todo | NICO vio el de la terminal y dijo que le gustó. Falta su respuesta formal y la segunda pregunta | 2026-12-31 |
| R-22 | ¿Alguien que hable chino, japonés, coreano, ruso o ucraniano puede leer su traducción? | Sí, antes de difundirla | Revisadas por otro agente, no por una persona | 2026-12-31 |
| R-28 | ¿Cuándo sube el agente los handoffs a internet? | Guarda siempre; sube solo a ramas propias, y para la principal o un repo público pregunta una vez | Sube con el trabajo, como hoy | 2027-01-01 |
| R-29 | ¿El mensaje principal empieza por los chats que se borran a los 30 días? | Sí, con la memoria compartida en segundo lugar | Queda como está | 2027-01-01 |
| R-24 | ¿Hacemos que un equipo comparta conversaciones cifradas? Hoy no existe: `pull` se niega si la computadora ya tiene su archivo | Sí, eligiendo cuál y para quién, nunca todas solas | El sitio dice que no se comparten | 2026-12-31 |
| R-26 | ¿Cambio el nombre "modo equipo"? Confunde: "equipo" suena a personas y es de agentes | Sí, "modo orquestador", junto con el panel | La página ya lo separa y lo aclara | 2026-12-31 |
| R-07 | ¿Borro las 44 ramas de GitHub que ya están en main? | Sí: no se pierde ningún cambio. Quedarían main, positioning, panel y ci-probe, que tiene 2 commits propios | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |
| R-44 | Si el panel no encuentra la nota dentro de `.git`, ¿usa el script de la carpeta del proyecto? | - | No lo usa. El control de seguridad lo dejó como decisión de producto | 2027-01-01 |

## In force

| What | Since | Source |
|---|---|---|
| relevio se presenta como memoria compartida, y no como un framework. La primera frase habla del problema que resuelve, y no solo de equipos de agentes | 2026-12-31 | NICO: "relevio es mucho mas de lo que la pagina dice y su descripcion es muy pobre. arregla eso" |
| La seguridad y la confianza van antes que el panel y que difundir. relevio pregunta antes de cambiar ajustes | 2027-01-01 | A "¿Empiezo por una versión dedicada a seguridad y confianza?", NICO: "Sí, con subagentes" |
| Un idioma en el sitio es todo el sitio en ese idioma: el selector lleva a la misma página, y sin una traducción no se publica | 2026-12-31 | NICO: "si cmabio a espa;o me lleva a la pagina de incio en espa;ol. esto e smuy poco profesional" |
| El panel usa piezas de tamaño fijo, con estilo de cajas, y se conecta a datos medidos | 2026-12-31 | NICO: "Sí, piezas fijas", "b- cajas." y "Sí, conectalo" |
| No se publica, mergea ni abre un PR sin el OK de NICO, versión por versión | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| NICO actualiza relevio en sus proyectos, uno por uno. Desde acá no se tocan | 2026-12-31 | NICO: "yo los actualizare por mi cuneta uuno por uno" |
| Usar la nube de GitHub lo mínimo posible, y no relanzar corridas sin preguntar | 2026-12-30 | 2026-12-30_relevio-v0290-publicada-v0300-lista-y-relevo.md |
| Todo código nuevo pasa los tres controles, también el de los subagentes, y la revisión de código la hace alguien que no escribió el código | 2027-01-01 | NICO: "recuerda simrpe que todo lo codeado nuevo debe pasar los 3 gates" y "hacé la revisión independiente antes de publicar" |
| El estado tiene que estar al día y no contradecirse. No hay un tope de tamaño | 2026-12-31 | NICO: "el problema no es que sea largo, el problmea es que tenga informacion vieja o contradictoria" |
| relevio comprueba y anota, y no lanza ni vigila agentes | 2026-12-30 | NICO: "si a todo lo que propone.s" |
| El relevio básico no cambia: el agéntico se prende por proyecto | 2026-12-30 | NICO: "tal vez dejar el relvio basico y una opcion para el relvio agentico" |
| El nombre con fecha se pone recién al cerrar, sin agentes, tareas ni reloj, y con el handoff hecho | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| Una sesión cerrada contesta siempre al usuario: para eso se cierra al 80% | 2027-01-01 | NICO: "quiero poder habalr con unsa sesion ya cerrada" |
| Un trabajo propio va en una sesión que el usuario ve en su lista, no en un subagente escondido | 2027-01-01 | NICO: "no me gusta esas cosas ais,, donde el suario no ve o no peude etenr el control" |
| Bienvenida y panel van dentro del chat, sin página ni localhost | 2026-12-31 | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| El tablero lo dibuja Claude dentro del chat con una guía, ni archivo ni página. Dirección "tablero" | 2027-01-01 | NICO: "Dibujo dentro del chat, se abre dentro dle proio chat y es mas facil de ver" y "A, tablero" |
| Colores propios: oscuro "Grafito y ámbar" por defecto, claro "Papel y tinta" a elección, también en el sitio y los artículos | 2027-01-01 | NICO: "elijo el 4 y el 2. el 2 es dark mode y el otro light" |
| No se activa el archivado automático de la app. relevio ofrece archivar desde 15 conversaciones o 14 días, números que el usuario puede cambiar, y si dice que no, se anota y no se insiste | 2027-01-01 | NICO: "una archivada automatica no es una buena idea" y "las 15 sesione sy los 14 dias dbenes ser el defualt epro ser configurables por el usuario" |
| Todo se puede pedir hablando: el usuario no necesita saber ningún comando. relevio se diseña para el público en general | 2027-01-01 | NICO: "que no necesite saber ningun comando" y "no lo pienses solo para mi" |
| Logo: la palabra en minúsculas, con la v en dos trazos y el segundo de color. | 2027-01-01 | NICO: "Logo: 3A, Limpia" |
| Relevio va con mayúscula cuando empieza una frase, y en minúscula en el logo | 2027-01-01 | NICO: "it start a new farse with relevio withn no capitla lettre at the begining" |
| La copia cifrada tiene que venir prendida | 2027-01-01 | NICO: "i wnat it to be unabled by default" |
| Publicar la 0.35.0: subir, unir el PR 42 y sacar la versión | 2027-01-02 | NICO: "luego hace push y hagamos el pr el merge y el release" |
| Lo de marketing no va a git: se guarda en relevos locales | 2027-01-02 | NICO: "las cosas de amrketing se gith ignoran" |
