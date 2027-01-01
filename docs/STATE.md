# State
<!-- relevio:state v1. Only what is true now, and only the session in charge writes here. How it works: relevio-state.sh -h -->

## Now

Updated: 2027-01-01
Project: relevio hace que el trabajo con agentes siga de una sesión a la otra. Qué es y cómo se usa: `README.md`
Goal: la 0.34.0 de seguridad, confianza y trabajo con varias sesiones, publicada. Después, los niveles de autonomía y el panel
In charge: 01-01-27 relevio 0340 relevo entre sesiones y publicacion (claude --resume 47506619-9784-4148-ab71-25742ee3a7b1)
Read first: 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md
Taken in: b7a4f7319bde8603f6e2318cf7dfd15d7fa7b3e5, 2027-01-01_relevio-idiomas-confianza-y-seguridad.md@7d955cae6a7b, 2027-01-01_relevio-0340-tres-ataques-y-el-relevo.md@d2aa2d5b43a7, 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md@1f7a2747285f

## Open work

| ID | What | Owner | Branch | Next step | Due | Read |
|---|---|---|---|---|---|---|
| R-31 | Proteger el repo: reglas para `main` y versiones inmutables | quien tenga el mando | - | Pedir el OK. NICO confirma la verificación en dos pasos | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-32 | Difundir: dev.to, awesome-claude-code y Hacker News | NICO, con textos del agente | - | Ya se puede: la 0.34.0 existe | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-25 | Entrar al directorio de plugins de Claude. Primero, retirar el envío viejo de julio y usar "Validate" en el portal, que no envía nada | quien tenga el mando | - | Poner los textos al día con la 0.34.0. Después, NICO abre el portal | - | 2027-01-01_relevio-idiomas-confianza-y-seguridad.md |
| R-21 | Codex y ZCode: probarlos de verdad y achicar lo que falta ahí; un modo básico para cualquier agente con AGENTS.md | nadie | - | Codex primero. Diseño en el handoff | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-16 | Avisar antes de borrar algo que el proyecto usa, `relevio check` para el CI, e índice publicado en todo el equipo | nadie | - | Diseño en la sección 4 del blueprint | - | 2026-12-31_relevio-0311-0320-y-bienvenida-listas.md |
| R-02 | Panel en el chat y al costado, con datos medidos | quien tenga el mando | panel | Hecho, revisado y subido. Traerle la 0.34.0. Falta que NICO lo pruebe. | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-03 | Sueño chico: rescatar pendientes, marcar contradicciones y podar, solo con handoffs nuevos | orquestador | - | Después de R-02 | - | - |
| R-04 | Línea de la computadora en macOS y Windows | nadie | - | Ver qué se puede leer sin permisos de administrador | - | - |
| R-05 | GIF nuevo del README: la bienvenida y el modo equipo | NICO | - | Abrir `claude` una vez en `tools/demo/shop-api`; después `tools/demo/make-gif.sh` | - | 2026-12-31_relevio-0330-lista-panel-idiomas-y-articulos.md |
| R-06 | Una noche entera de trabajo solo, con varias sesiones | NICO | - | El pase entre dos orquestadores ya se probó en la app. Falta una noche con la 0.34.0 | - | 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md |
| R-11 | Cerrar la etapa 0: una sesión larga con subagentes de varios modelos que llegue al 80% | nadie | - | Esta llegó al 70% con porcentajes sin saltos, y subagentes de un solo modelo | - | - |
| R-35 | Niveles de autonomía (prudente, normal, amplio), para que alcance con "me voy, seguí solo" | quien tenga el mando | - | Una propuesta corta, sin código | - | 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md |
| R-36 | Cinco límites conocidos de la 0.34.0 con varias sesiones | nadie | - | Están en Detail del handoff. Ninguno pierde trabajo | - | 2027-01-01_relevio-0340-relevo-entre-sesiones-y-publicacion.md |

## Waiting for the user

| ID | Question | Recommended | Meanwhile | Since |
|---|---|---|---|---|
| R-33 | ¿Unimos en un solo lugar dónde se guarda que el usuario se fue? Hoy son dos, el repo y la carpeta de Claude | No por ahora: la prueba independiente no encontró fallas por eso | Quedan los dos, y andan | 2027-01-01 |
| R-18 | ¿Agrego un comando `/relevio`, además de poder preguntar "¿qué es relevio?"? | Sí | Sin comando | 2026-12-31 |
| R-19 | ¿Te gusta el panel, probado con datos reales? ¿Se abre solo cuando hay un orquestador? | Sí a todo | Está en la rama panel | 2026-12-31 |
| R-22 | ¿Alguien que hable chino, japonés, coreano, ruso o ucraniano puede leer su traducción? | Sí, antes de difundirla | Revisadas por otro agente, no por una persona | 2026-12-31 |
| R-28 | ¿Cuándo sube el agente los handoffs a internet? | Guarda siempre; sube solo a ramas propias, y para la principal o un repo público pregunta una vez | Sube con el trabajo, como hoy | 2027-01-01 |
| R-29 | ¿El mensaje principal empieza por los chats que se borran a los 30 días? | Sí, con la memoria compartida en segundo lugar | Queda como está | 2027-01-01 |
| R-24 | ¿Hacemos que un equipo comparta conversaciones cifradas? Hoy no existe: `pull` se niega si la computadora ya tiene su archivo | Sí, eligiendo cuál y para quién, nunca todas solas | El sitio dice que no se comparten | 2026-12-31 |
| R-26 | ¿Cambio el nombre "modo equipo"? Confunde: "equipo" suena a personas y es de agentes | Sí, "modo orquestador", junto con el panel | La página ya lo separa y lo aclara | 2026-12-31 |
| R-07 | ¿Borro las 44 ramas de GitHub que ya están en main? | Sí: no se pierde ningún cambio. Quedarían main, positioning, panel y ci-probe, que tiene 2 commits propios | Quedan | 2026-12-30 |
| R-08 | Un proyecto sin remoto y con varias ramas propone como principal la rama en la que uno está, aunque exista `main`. ¿Tomo `main`? | Sí | Queda como está | 2026-12-30 |
| R-37 | ¿Activo en la app "Archivar sesiones inactivas"? Vale para todos los proyectos, y puede borrar de las carpetas de trabajo lo que git ignora | Sí, a los 14 días | Está en "Nunca" | 2027-01-01 |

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
