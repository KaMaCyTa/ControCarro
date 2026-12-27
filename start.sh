#!/bin/bash
#   _____            _             _____
#  / ____|          | |           / ____|
# | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
# | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
# | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
#  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
# author: vk.com/kamacyta

cd "$(dirname "$0")"

BINARY="./ControCarro"

if [ ! -f "$BINARY" ]; then
    if ! command -v go >/dev/null 2>&1 && [ -x /usr/local/go/bin/go ]; then
        export PATH="/usr/local/go/bin:$PATH"
    fi
    echo "Building ControCarro..."
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$BINARY" . || exit 1
fi

exec "$BINARY"
