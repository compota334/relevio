#!/usr/bin/env bash
# relevio: convert handoff headers written before v0.22 to the parseable form.
# Usage: relevio-migrate.sh [--dry-run]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" migrate "$@"
