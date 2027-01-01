#!/usr/bin/env bash
# relevio: the settings of Claude Code that it changes when the user says yes, and how to put them back.
# Usage: relevio-settings.sh [yes|no <name>... [--project] | changed | restore]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" settings "$@"
