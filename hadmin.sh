#!/bin/sh

[ -z "${HAPPYDOMAIN_ADMIN_BIND}" ] &&
    DEST="./happydomain.sock" ||
        DEST="${HAPPYDOMAIN_ADMIN_BIND}"

if [ -S "${DEST}" ]; then
    DEST="--unix-socket $DEST http://localhost"
elif echo "$DEST" | grep -q ":"; then
    case "$DEST" in
        :*)          DEST="http://localhost${DEST}" ;;
        0.0.0.0:*)   DEST="http://localhost${DEST#0.0.0.0}" ;;
        \[::\]:*)    DEST="http://localhost:${DEST##*:}" ;;
        *)           DEST="http://${DEST}" ;;
    esac
fi

# When the admin interface is password-protected, exchange the password for a
# short-lived session token and carry it on the actual request.
#
# The variable is deliberately not named HAPPYDOMAIN_*: the server maps every
# HAPPYDOMAIN_* variable to a command line flag and refuses to start when no
# such flag exists, so it could not be shared with the server's environment.
if [ -n "${HADMIN_PASSWORD}" ]; then
    LOGIN=$(curl -s ${DEST}/api/admin-login \
        -H "Content-Type: application/json" \
        -d "{\"password\":$(printf '%s' "${HADMIN_PASSWORD}" | sed 's/\\/\\\\/g; s/"/\\"/g; s/^/"/; s/$/"/')}")

    TOKEN=$(printf '%s' "${LOGIN}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

    if [ -z "${TOKEN}" ]; then
        # Report the server message: login may also have been refused because
        # too many attempts were made, in which case the password is fine and
        # the right move is to wait.
        ERRMSG=$(printf '%s' "${LOGIN}" | sed -n 's/.*"errmsg":"\([^"]*\)".*/\1/p')
        echo "hadmin: admin login failed: ${ERRMSG:-check HADMIN_PASSWORD}" >&2
        exit 1
    fi
fi

# Wrapped in a function so the session token, when there is one, is added
# without having to build a word-split-safe argument list.
hadmin_curl() {
    if [ -n "${TOKEN}" ]; then
        curl -s -H "Authorization: Bearer ${TOKEN}" ${DEST}"$@"
    else
        curl -s ${DEST}"$@"
    fi
}

if [ -t 1 ] && which jq > /dev/null 2> /dev/null
then
    # Output goes to a terminal, so buffering it is fine. This keeps curl's
    # exit status and shows the raw response when it is not JSON.
    RET=$(hadmin_curl "$@")
    CODE=$?
    printf '%s\n' "${RET}" | jq . 2> /dev/null ||
        printf '%s\n' "${RET}"
else
    hadmin_curl "$@"
    CODE=$?
fi

exit $CODE
