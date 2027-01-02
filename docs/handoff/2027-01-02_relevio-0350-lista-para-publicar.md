Session: 02-01-27 relevio 0350 lista para publicar
Date: 2027-01-02
Dev: NICO
Branch: trust
Commits: none
Areas: none
Resume: claude --resume d7093fe2-2367-43c9-b15e-81da4d0f78ac
Topics: relevio, 0.35.0, panel, tablero, logo, sitio, video, archivado, publicar
Summary: La 0.35.0 con el panel como tablero, la oferta de archivar, el logo y el sitio ancho, lista para publicar en el PR 42

## Where it stands

La 0.35.0 está terminada en la rama `release-0.35.0`, que junta `panel` y `tidy-sessions`, y este handoff viaja en su PR, el 42. NICO dio el OK para subir,
unir y publicar. La batería completa pasó en Linux. GitHub la prueba en los tres sistemas antes de publicar. Si alguien lee esto en `main`, el PR ya se unió.

## Pending, in order

1. R-02: comprobar que la 0.35.0 quedó publicada: `gh release view v0.35.0` con sus seis programas, el PR 42 unido, y el sitio con los colores nuevos. Si falta
   algo, terminarlo en ese orden: la versión primero, porque quien instala desde `main` baja el programa de ahí. Después, borrar la fila R-02 del estado.
2. R-38: probar con NICO la oferta de archivar y los pedidos hablados. No se archivó ninguna sesión. Recomendación: que diga "no" una vez, para comprobar que
   relevio no insiste.
3. R-47: que la copia cifrada venga prendida. Próxima versión. Falta el diseño: aviso en la primera sesión, cómo apagarla, espacio en disco, y qué pasa en una
   computadora sin llavero. Cuando esté, cambiar la frase de la portada, que hoy dice que "puede" hacerla.
4. R-21: Cursor primero, y probar de verdad en ZCode (el de NICO tiene la 0.25.3) y en Codex.
5. R-19: NICO todavía no contestó esta pregunta ni las otras que esperan en `docs/STATE.md`. Dijo que lo hace en el tablero, una por una.
6. R-46: que una fila de preguntas traiga sus propias respuestas en `docs/STATE.md`. Hoy se deduce la contraria solo si la recomendación empieza con sí o no.
7. R-43 y R-41: mejoras de estructura del panel, y la bienvenida que no sale sola si quedó una marca vieja de "trabajando solo".
8. R-35: niveles de autonomía. NICO aprobó cuatro; falta la propuesta exacta y el código.

## Decided by the user

Todo de NICO, 1 y 2 de enero de 2027.

- Logo, entre tres variantes de la v: "Logo: 3A, Limpia". Es la palabra en minúsculas, con la v en dos trazos y el segundo de color.
- Publicar: "la subimos y publicamos pero priemor psame el link de la pagina y la miro aca". Después de verla: "luego hace push y hagamos el pr el merge y el
  release".
- Sobre el sitio, después de mirarlo: "aun no. la pagina ets a bien epro su ancho no coincide con mi navegador se ve como una cosa fina en el emdio".
- Mayúscula al empezar una frase: "it start a new farse with relevio withn no capitla lettre at the begining".
- Copia cifrada: "i wnat it to be unabled by default".
- Cursor y otras plataformas: "in the future. probably in next relase".
- Video: "podrias grabar el mensaje de bienvenida y el kcikoff" y "garab algo lindo y que meustre cosas".
- Panel de la terminal: una pregunta por vez, flechas para pasar, y una tecla que acepte todo: "mi intuicion fu usar las fljas para iz y derecha" y "poner
  una letra facil para un si a todo".
- Las preguntas pendientes: "las contestare en el mimso una por una", en el tablero.
- Si una prueba de GitHub falla en el PR 42: "Sí, corregilo", o sea arreglar y volver a subir.

## Do not try again, and why

- **Auto-fix de la app en el PR 42.** No se puede: exige que la cuenta activa de `gh` sea la que abrió el PR. La activa es AIDeepEconomics y el PR es de
  compota334. No cambiar la cuenta activa, que comparten otras sesiones. Alcanza con esperar con `gh run view` en segundo plano, tolerando cortes de red.
- **Cambiar el programa de la versión instalada en `.claude/` de esta carpeta.** El modo automático lo bloqueó. Para probar otra versión, `RELEVIO_BIN=<programa>`
  delante del comando.
- **Agrandar el tope de 6.000 caracteres del mensaje de inicio.** En Windows las rutas son más largas y queda a unos 43 del tope. Quien sume texto ahí tiene que
  sacar otro. Dos frases están protegidas por pruebas.
- **Dar por lista para archivar una sesión cuando falta un dato.** La primera versión lo hacía de cinco formas. La regla de `tidy.go`: lo que no se pudo ver la
  frena, con el motivo.
- **Números distintos para las respuestas de varias preguntas a la vez en el panel.** NICO no sabía cuál contestaba cada uno.
- **El video hecho desde el GIF.** Por eso se veía viejo: 48 colores y la mitad de tamaño.
- **Medir con `main` local.** Está atrasada. La base es `origin/main`.

## Not verified

- El sitio ancho en macOS y Windows, y en navegadores que no sean Chromium. En el teléfono solo lo vi con una ventana de 500 píxeles.
- Los controles sobre los últimos cambios los hizo un solo revisor, y no los tres por separado. Lo que vino después de esa revisión (`c64b1c6`, `68a6cb1`, `b1b270e`) pasó solo las pruebas.
- El tablero dibujado con la guía nueva, mirado por una persona: un agente sin contexto la siguió y sus 18 dudas están corregidas, pero no se repitió.
- El panel en los colores de una terminal clara, y en la app de escritorio.
- Nada de la 0.35.0 en ZCode ni en Codex reales.

## Detail

### El traspaso de mando, que era parte de la prueba

Funcionó: esta sesión quedó a cargo y la anterior se cerró. Lo que costó, sin arreglar todavía:

- relevio dijo que la sesión vieja "is open on this computer: it leads, and you do not", aunque había cerrado con su handoff. Lo decide por el commit del estado,
  que va después del handoff en un cierre normal (`handedOff` en `internal/handoff/state.go`).
- No hay un comando para quedar a cargo: se edita `docs/STATE.md` a mano.
- "Set a clock of your own" no dice para qué sirve cuando no hay otras sesiones.

### Qué se hizo

- Panel y tablero, en `panel` (`d6a7977` a `d40cba3`): respuestas completas, una pregunta por vez, flechas, guía de dibujo, logo.
- Oferta de archivar, en `tidy-sessions` (`1fe6dc6`, `f87c272`, `2b24df8`, `f9ccdc3`). La prueba `TestOnlyWhatLosesNothingIsReady` cubre nueve casos, y se puso
  en rojo al romper el código en cuatro lugares.
- Versión y unión, en `release-0.35.0`: `ac4ad75`, `8bb51e9`, `30122d6` (el mensaje de inicio en Windows).
- Textos, video y sitio: `08daadb`, `64a6af9`, `a1feec9`, `c64b1c6`, `68a6cb1`, `b1b270e`.

`panel` y `tidy-sessions` tienen commits locales que no están en sus copias de GitHub. Todos están en `release-0.35.0`.

### Dónde vive cada cosa

- El logo: `internal/handoff/text/logo.svg`. Los archivos de `docs/assets/logo-*.svg` se escriben con `RELEVIO_WRITE_LOGO=1 go test ./internal/handoff -run Logo`.
- Los colores: `internal/handoff/panel.go`. `tests/check_site.py` compara los del sitio.
- El video: `tools/demo/make-gif.sh`, con una sesión real. Necesita `claude auth login` al día. La carpeta de la demo ya fue aceptada por NICO en esa ruta.
- Para ver el panel sin ayuda de nadie: `docs/blueprints/2027-01-02_terminal-simulada/drive.py` (local). Abre Claude en una terminal simulada, aprieta teclas y
  muestra la pantalla, sin gastar. Necesita `pyte`.

### Entorno

- Go: `PATH=~/.local/share/go1.26.12/bin:$PATH GOTOOLCHAIN=local`. La batería, con `taskset -c 0,1,2 nice`: la computadora se calienta.
- Subir como compota334 para un solo comando: `GH_TOKEN="$(gh auth token --user compota334)"`. Cada subida se confirma con NICO.
