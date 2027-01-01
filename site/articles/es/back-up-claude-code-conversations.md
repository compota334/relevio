<!-- Translated from site/articles/back-up-claude-code-conversations.md c19541150dd9. If they differ, the English one is right. -->
---
title: "Copia de seguridad cifrada de tus conversaciones de Claude Code"
published: false
description: "Claude Code guarda tus chats en archivos sin cifrar y los borra a los 30 días. Haz copias cifradas, a mano o automáticas, y restaura un chat."
tags: claudecode, ai, productivity, devtools
canonical_url: https://compota334.github.io/relevio/es/articles/back-up-claude-code-conversations/
---

Tus conversaciones son archivos sin cifrar en `~/.claude/projects/`. Con [age](https://age-encryption.org), una pequeña herramienta de cifrado, un solo comando hace una copia cifrada de todas (Linux y macOS):

```bash
tar -czf - -C ~/.claude projects | age -p -o claude-chats-$(date +%F).tar.gz.age
```

Te pide una frase de contraseña, o inventa una si presionas Enter. Guárdala en un gestor de contraseñas: sin ella, nadie puede abrir el archivo. Instala age con `sudo apt install age` o `brew install age`.

Esa es una copia de hoy. A continuación: cómo impedir que Claude Code borre los originales, cómo hacer que la copia se haga sola, cómo restaurar una conversación y un plugin que hace todo eso.

## Primero, detén el borrado

Claude Code borra las conversaciones de la terminal y del IDE a los 30 días. Pon esto en `~/.claude/settings.json`:

```json
{
  "cleanupPeriodDays": 36500
}
```

Son 100 años. Nunca uses `0`: no es un valor válido. [Más sobre este ajuste](https://compota334.github.io/relevio/es/articles/claude-code-deletes-conversations/). Con esto eliminas la causa habitual, pero un archivo todavía puede desaparecer por un error del programa, un disco roto o una carpeta borrada. Para eso está la copia.

## Por qué cifrarla

Una conversación contiene lo que Claude leyó: tu código, la salida de los comandos y, a veces, una contraseña que estaba en un archivo. En `~/.claude` todo eso es texto legible. Una copia en Google Drive o en una memoria USB saca ese texto de tu computadora, así que cífralo antes de que salga.

## Que la copia se haga sola

Una frase de contraseña necesita que alguien la escriba. Para una copia sin nadie delante, usa un par de claves. La pública cifra, y solo la privada abre:

```bash
age-keygen -o claude-backup-key.txt
```

Este comando muestra la clave pública, que empieza con `age1`. Hazlo fuera de cualquier carpeta sincronizada o repositorio de git. Pasa `claude-backup-key.txt` a tu gestor de contraseñas y bórralo de la computadora. Después ejecuta esto todos los días, con `cron` o `launchd`, y con tu propia clave pública y tu carpeta:

```bash
mkdir -p ~/Backups
tar -czf - -C ~/.claude projects | age -r age1yourpublickey -o ~/Backups/claude-chats-$(date +%F).tar.gz.age
```

Apunta a una carpeta que Google Drive, Dropbox o Syncthing ya copien, y tendrás además una copia fuera de la computadora. En un crontab, escribe `\%F` en vez de `%F`, porque ahí `%` tiene un significado propio. `cron` y `launchd` no buscan en los lugares donde Homebrew instala los programas, así que escribe la ruta completa que muestra `command -v age`. Después ejecuta una vez la tarea programada y comprueba que el archivo está: una tarea así falla sin avisar a nadie.

El punto débil: cada archivo es una copia completa, así que se van acumulando. Borra las viejas y comprueba que la más reciente de verdad esté ahí.

## Restaurar una conversación

Abre la copia en una carpeta nueva, y no encima de `~/.claude`. Elige un lugar fuera de cualquier carpeta sincronizada o repositorio de git, porque lo que sale es legible:

```bash
mkdir restored
age -d claude-chats-2026-12-31.tar.gz.age | tar -xzf - -C restored
```

Con un par de claves, el comando es `age -d -i claude-backup-key.txt`. Luego copia el archivo `<session-id>.jsonl`, y la carpeta con el mismo nombre si existe, a la misma carpeta de proyecto dentro de `~/.claude/projects/`. Desde la carpeta de ese proyecto, `claude --resume <session-id>` la abre. Si no sabes cuál es, `grep -l 'a phrase you remember' restored/projects/*/*.jsonl` la encuentra.

Borra `restored` cuando termines. Prueba todo esto una vez antes de necesitarlo. Una copia que nadie abrió es una suposición.

## Si prefieres que lo hagan por ti

Yo desarrollo [relevio](https://compota334.github.io/relevio/es/), un plugin gratuito para Claude Code. Si le dices que sí, sube esos 30 días por ti. Si dices "configura la copia cifrada", además:

- empieza con las conversaciones que ya tienes y agrega cada nueva cuando termina su sesión, con age, en tu computadora, incluidos los subagentes y los resultados de las herramientas;
- guarda un archivo por cada conversación, así puedes recuperar solo una;
- envía una copia a tu propio Google Drive, Dropbox, Backblaze B2 o S3 si se lo pides (a través de una carpeta sincronizada, o con `rclone`), con los nombres también cifrados, y comprueba que haya llegado entera;
- trae todo de vuelta en una computadora nueva.

Escribes una sola vez una frase de contraseña y una clave de recuperación, en tu propia terminal, y nadie más las tiene. Si pierdes las dos, la copia no se puede abrir. Los paquetes son archivos age comunes, así que puedes abrirlos sin relevio.

Lo que no hace: buscar dentro de conversaciones viejas, compartirlas con tu equipo ni guardar las de Codex o ZCode. Para el equipo tiene otra cosa, un [handoff](https://compota334.github.io/relevio/es/articles/claude-code-handoff-template/) que cada sesión deja en el repo.

```
/plugin marketplace add compota334/relevio
/plugin install relevio@relevio
```
