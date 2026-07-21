#!/bin/bash

set -euo pipefail

TRACKPAD_MAC="${TRACKPAD_MAC}"

echo "正在断开妙控板..."
blueutil --disconnect "$TRACKPAD_MAC"

sleep 1.5

echo "正在重新连接妙控板..."
blueutil --connect "$TRACKPAD_MAC"
echo "重连指令已下发！"
