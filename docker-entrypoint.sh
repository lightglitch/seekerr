#!/bin/sh
# Runs Seekerr as the user of PUID and PGID, when they are set. It is also the "seekerr" command of
# the container, so that a command in its console does not create files for another user.
set -e
umask "${UMASK:-022}"
program=/usr/lib/seekerr/seekerr
if [ "$(id -u)" = 0 ] && [ -n "$PUID" ]; then
    user="$PUID:${PGID:-$PUID}"
    # Such as the files of a version that ran as root.
    find /config -xdev \( ! -user "$PUID" -o ! -group "${PGID:-$PUID}" \) -exec chown -h "$user" {} +
    exec su-exec "$user" "$program" "$@"
fi
exec "$program" "$@"
