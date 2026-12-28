#!/usr/bin/env bash
# relevio: how the project is going, from git and the handoffs of every branch.
# Usage: relevio-recap.sh [--since <date>] [--main <ref>] [--offline]
exec bash "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/relevio.sh" recap "$@"
