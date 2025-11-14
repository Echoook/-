#!/bin/bash

mkdir -p tmp

# Initial build
go build -o tmp/main ./cmd
./tmp/main &
SERVER_PID=$!

echo "Waiting for changes..."

# Store last modified times
declare -A files

while true; do
    changed=false
    for f in $(find ./cmd ./internal ./bootstrap -name '*.go'); do
        mtime=$(stat -c %Y "$f" 2>/dev/null || stat -f %m "$f" 2>/dev/null)
        if [ "${files[$f]}" != "$mtime" ]; then
            files[$f]=$mtime
            changed=true
        fi
    done

    if [ "$changed" = true ]; then
        echo "🔄 Changes detected, rebuilding..."
        kill $SERVER_PID
        go build -o tmp/main ./cmd
        ./tmp/main &
        SERVER_PID=$!
    fi

    sleep 1
done
