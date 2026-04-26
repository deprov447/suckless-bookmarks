#! /usr/bin/env bash

set -xe

BIN_NAME="bookmark-min-server"
GO_PATH="./cmd/server"
SERVER_USERNAME="dietpi"
SERVER_NAME="dietpi"
SERVER_SERVICE_NAME="bookmark-min.service"
SERVER_BIN_DIR="/opt/bookmark-min"

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o $BIN_NAME $GO_PATH
ssh $SERVER_USERNAME@$SERVER_NAME "sudo systemctl stop $SERVER_SERVICE_NAME"
ssh $SERVER_USERNAME@$SERVER_NAME "mv $SERVER_BIN_DIR/$BIN_NAME $SERVER_BIN_DIR/$BIN_NAME.old"
tar -c ./$BIN_NAME | ssh $SERVER_USERNAME@$SERVER_NAME "tar -x -C $SERVER_BIN_DIR"
ssh $SERVER_USERNAME@$SERVER_NAME "sudo systemctl start $SERVER_SERVICE_NAME"
ssh $SERVER_USERNAME@$SERVER_NAME "sudo systemctl status $SERVER_SERVICE_NAME"