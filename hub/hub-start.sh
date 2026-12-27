#!/bin/bash
set -euo pipefail
umask 077
# The systemd credential copy is readable by the service user only.
ITZSTATS_PASSWORD=$(cat "${CREDENTIALS_DIRECTORY:?}/hub-password")
export ITZSTATS_PASSWORD
exec /usr/local/lib/itzstats/itzstats
