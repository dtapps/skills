#!/bin/sh
# 一键卸载 dtskills：删除安装目录下的二进制文件。
# 与 install.sh 的安装位置对应：DTSKILLS_INSTALL_DIR > /usr/local/bin > ~/.local/bin。
#
# 用法：
#   sh scripts/uninstall.sh                  # 从默认位置卸载
#   DTSKILLS_INSTALL_DIR=/opt/bin sh scripts/uninstall.sh  # 指定安装目录
#
# 通过 deb / rpm / apk / pkg.tar.zst 安装的，请用对应包管理器卸载：
#   sudo apt remove dtskills        # deb 系
#   sudo dnf remove dtskills        # rpm 系
#   sudo apk del dtskills           # Alpine
#   sudo pacman -R dtskills         # Arch 系
set -eu

PROJECT="dtskills"

# 与 install.sh 一致的候选安装目录（DTSKILLS_INSTALL_DIR 显式指定时只查它）。
if [ -n "${DTSKILLS_INSTALL_DIR:-}" ]; then
  candidates="$DTSKILLS_INSTALL_DIR"
else
  candidates="/usr/local/bin $HOME/.local/bin"
fi

found=""
for dir in $candidates; do
  if [ -f "$dir/$PROJECT" ]; then
    found="$dir/$PROJECT"
    break
  fi
done

if [ -z "$found" ]; then
  echo "未找到 $PROJECT（检查过: $candidates）" >&2
  echo "安装在其他目录时用 DTSKILLS_INSTALL_DIR 指定，例如: DTSKILLS_INSTALL_DIR=/opt/bin sh $0" >&2
  exit 1
fi

if [ -w "$found" ]; then
  rm -f "$found"
else
  echo "需要 sudo 删除 $found"
  sudo rm -f "$found"
fi

echo "✓ 已删除: $found"

# PATH 提示：脚本无法可靠地改写用户 shell 配置，只在必要时提醒。
case ":$PATH:" in
  *":$(dirname "$found"):"*)
    echo "提示: $(dirname "$found") 仍在 PATH 中（目录本身未删除，可能存放其他程序）"
    ;;
esac
