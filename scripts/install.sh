#!/bin/sh
# 一键安装 dtskills：自动识别 macOS/Linux 与 CPU 架构，下载 CNB 最新发布包。
set -eu

PROJECT="dtskills"
BASE_URL="${DTSKILLS_BASE_URL:-https://cnb.cool/dtapp/skills/-/releases/latest/download}"

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "缺少命令: $1" >&2
    exit 1
  }
}

require_cmd curl
require_cmd tar
require_cmd mktemp
require_cmd install

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin) os=darwin ;;
  linux) os=linux ;;
  *)
    echo "不支持的系统: $os" >&2
    exit 1
    ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *)
    echo "不支持的架构: $arch" >&2
    exit 1
    ;;
esac

asset="${PROJECT}-${os}-${arch}.tar.gz"
url="${BASE_URL}/${asset}"
tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/dtskills-install.XXXXXX")
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

echo "下载: $url"
curl -fsSL "$url" -o "$tmp_dir/$asset"
tar -xzf "$tmp_dir/$asset" -C "$tmp_dir"

binary="$tmp_dir/${PROJECT}-${os}-${arch}"
if [ ! -f "$binary" ]; then
  echo "压缩包中未找到 ${PROJECT}-${os}-${arch}" >&2
  exit 1
fi

install_dir="${DTSKILLS_INSTALL_DIR:-}"
if [ -z "$install_dir" ]; then
  if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then
    install_dir=/usr/local/bin
  else
    install_dir="$HOME/.local/bin"
  fi
fi
mkdir -p "$install_dir"

if [ -w "$install_dir" ]; then
  install -m 0755 "$binary" "$install_dir/${PROJECT}"
else
  echo "需要 sudo 将 ${PROJECT} 安装到 ${install_dir}"
  sudo install -m 0755 "$binary" "$install_dir/${PROJECT}"
fi

echo "✓ 已安装: $install_dir/${PROJECT}"
"$install_dir/${PROJECT}" version
case ":$PATH:" in
  *":$install_dir:"*) ;;
  *) echo "请将 $install_dir 加入 PATH，然后重新打开终端" ;;
esac
