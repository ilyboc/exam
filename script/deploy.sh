#!/usr/bin/env bash

# Variables
BINARY_NAME="server"
REMOTE_USER="admin"
REMOTE_HOST="${HOST:-AP}" # Add your remote host here
REMOTE_PATH="${ROOT_DIR:-/var/www/html/ilyes}"

# Build the Go project
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PARENT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PARENT_DIR" || exit 1

# scp "build/$BINARY_NAME" "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r data "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r handlers "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r models "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r logger "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r public "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp -r services "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp go.mod "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp go.sum "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp main.go "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp ./.env "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp conf/server.conf "${REMOTE_USER}@${REMOTE_HOST}:/etc/nginx/conf.d/ilyes.exam.bonp.me.conf"

# build
ssh "${REMOTE_USER}@${REMOTE_HOST}" "cd ${REMOTE_PATH} && sudo /usr/local/go/bin/go build -o ${BINARY_NAME} main.go"

# Remove unnecessary files from remote server
ssh "${REMOTE_USER}@${REMOTE_HOST}" "cd ${REMOTE_PATH} && rm -rf data handlers models logger services go.mod go.sum main.go"

scp script/generate-logs.sh "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
scp script/run.sh "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_PATH}"
ssh "${REMOTE_USER}@${REMOTE_HOST}" "cd ${REMOTE_PATH} && bash run.sh"