#!/usr/bin/env bash
# Thin wrapper — delegates to scripts/build-linux.sh
exec bash "$(dirname "$0")/scripts/build-linux.sh" "$@"
