#!/usr/bin/env bash
# Check host assumptions behind two Nectere runtime tests before the cold builds.
set -euo pipefail
dir=$(cd "${TMPDIR:-/tmp}" && pwd -P)
while [[ "$dir" != / ]]; do
    if [[ -e "$dir/.git" ]]; then
        echo "Nectere's non-repository fixture would inherit $dir/.git. Choose a temporary directory outside Git." >&2
        exit 1
    fi
    dir=$(dirname "$dir")
done
if command -v gjs >/dev/null; then
    # Gjs can report a version even when its timer support fails to initialize.
    gjs -c 'clearInterval(setInterval(() => {}, 50))' || {
        echo 'Check GI_TYPELIB_PATH for a GjsPrivate typelib matching the installed Gjs.' >&2
        exit 1
    }
elif command -v node >/dev/null; then
    node -e 'clearInterval(setInterval(() => {}, 50))'
    echo 'Using Node for the mesh card. Gjs-only tests can skip.' >&2
else
    echo 'Neither Gjs nor Node is available. Mesh runtime tests can skip.' >&2
fi
