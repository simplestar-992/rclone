#!/bin/bash
# RClone - rsync for cloud storage
# Wrapper for rclone with common operations

set -e

COMMAND="$1"
SRC="$2"
DST="$3"

usage() {
    cat << EOF
RClone - Cloud storage sync tool
Usage: rclone <command> <source> <dest>

Commands:
  copy     Copy files
  sync     Sync directories
  list     List remote contents
  mount    Mount as filesystem
  cleanup  Clean remote
  size     Show size of remote

Examples:
  rclone copy local:/tmp/documents gdrive:/backups
  rclone sync ./data s3:/mybucket
  rclone list gdrive:
EOF
    exit 1
}

case "$COMMAND" in
    copy)   rclone copy "$SRC" "$DST" -v ;;
    sync)   rclone sync "$SRC" "$DST" -v ;;
    list)   rclone listremotes ;;
    mount)  
        DEST="${3:-./mnt}"
        rclone mount "$SRC" "$DEST" --daemon ;;
    cleanup) rclone cleanup "$SRC" ;;
    size)   rclone size "$SRC" ;;
    *)      usage ;;
esac
