#!/bin/sh
# 一键安装 dtskills：自动识别 macOS/Linux 与 CPU 架构，下载发布包。
# 下载源自动选择：中文环境或北京时区走 CNB，其余走 GitHub；
# 设置 DTSKILLS_REPO_URL 可显式指定仓库地址。
#
# 用法：
#   curl -fsSL .../install.sh | sh                    # 最新版本（latest）
#   curl -fsSL .../install.sh | sh -s -- v1.0.21      # 指定版本
#   curl -fsSL .../install.sh | DTSKILLS_VERSION=v1.0.21 sh  # 指定版本（环境变量）
set -eu

PROJECT="dtskills"

# 下载源自动选择：显式设置 DTSKILLS_REPO_URL 时以它为准；
# 否则按系统语言 / 时区判断——中文环境或北京时区走 CNB，其余走 GitHub。
CNB_REPO_URL="https://cnb.cool/dtapp/skills"
GITHUB_REPO_URL="https://github.com/dtapps/skills"

# 中国时区的取值集合：IANA 名称（macOS/Linux）与 TZ 环境变量通用。
is_cn_timezone() {
  case "$1" in
    Asia/Shanghai | Asia/Chongqing | Asia/Chungking | Asia/Harbin | Asia/Urumqi) return 0 ;;
  esac
  return 1
}

detect_repo_url() {
  # 1) 语言：LANG / LC_ALL / LC_MESSAGES 以 zh 开头
  for var in "${LC_ALL:-}" "${LC_MESSAGES:-}" "${LANG:-}"; do
    case "$var" in
      zh*)
        echo "$CNB_REPO_URL"
        return
        ;;
    esac
  done
  # 2) 时区：TZ 环境变量
  if is_cn_timezone "${TZ:-}"; then
    echo "$CNB_REPO_URL"
    return
  fi
  # 3) 时区：/etc/localtime 链接（macOS / Linux）
  if [ -r /etc/localtime ]; then
    if is_cn_timezone "$(readlink /etc/localtime 2>/dev/null)"; then
      echo "$CNB_REPO_URL"
      return
    fi
  fi
  # 4) 时区：/etc/timezone（Debian 系）
  if [ -r /etc/timezone ]; then
    if is_cn_timezone "$(cat /etc/timezone 2>/dev/null)"; then
      echo "$CNB_REPO_URL"
      return
    fi
  fi
  # 5) macOS：全局语言偏好含 zh（AppleLocale / AppleLanguages）
  if command -v defaults >/dev/null 2>&1; then
    case "$(defaults read -g AppleLocale 2>/dev/null)" in
      zh*)
        echo "$CNB_REPO_URL"
        return
        ;;
    esac
    if defaults read -g AppleLanguages 2>/dev/null | grep -q zh; then
      echo "$CNB_REPO_URL"
      return
    fi
  fi
  # 6) Linux：locale.conf 的 LANG
  if [ -r /etc/locale.conf ]; then
    case "$(grep -E '^LANG=' /etc/locale.conf 2>/dev/null | cut -d= -f2)" in
      zh*)
        echo "$CNB_REPO_URL"
        return
        ;;
    esac
  fi
  echo "$GITHUB_REPO_URL"
}

REPO_URL="${DTSKILLS_REPO_URL:-$(detect_repo_url)}"

# 按仓库主机区分路径风格：CNB 是 /-/releases/...，GitHub 是 /releases/...。
releases_latest_url() {
  case "$REPO_URL" in
    https://github.com/*) echo "$REPO_URL/releases/latest" ;;
    *) echo "$REPO_URL/-/releases/latest" ;;
  esac
}

releases_download_url() {
  case "$REPO_URL" in
    https://github.com/*) echo "$REPO_URL/releases/download" ;;
    *) echo "$REPO_URL/-/releases/download" ;;
  esac
}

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

# 版本优先级：命令行参数 > DTSKILLS_VERSION；为空时走 latest。
# 指定版本后直接使用该版本的下载地址，不再经过 latest。
VERSION="${1:-${DTSKILLS_VERSION:-}}"
if [ -n "$VERSION" ]; then
  case "$VERSION" in
    v*) ;;
    *) VERSION="v$VERSION" ;;
  esac
  case "$VERSION" in
    *[!A-Za-z0-9._-]*)
      echo "版本号无效: $VERSION" >&2
      exit 1
      ;;
  esac
  BASE_URL="${DTSKILLS_BASE_URL:-$(releases_download_url)/$VERSION}"
else
  # latest 模式：/releases/latest 会 307 到 /releases/tag/<tag>，
  # 先解析出最新 tag（产物文件名带版本号，必须先知道 tag 才能拼出下载地址）。
  if [ -n "${DTSKILLS_BASE_URL:-}" ]; then
    BASE_URL="$DTSKILLS_BASE_URL"
  else
    redirect=$(curl -fsS -o /dev/null -w '%{redirect_url}' "$(releases_latest_url)") || {
      echo "无法获取最新版本号: $(releases_latest_url)" >&2
      exit 1
    }
    VERSION=${redirect##*/tag/}
    [ -n "$VERSION" ] || {
      echo "无法从跳转地址解析最新版本号: $redirect" >&2
      echo "请显式指定版本，例如：install.sh v1.0.21" >&2
      exit 1
    }
    echo "最新版本: $VERSION"
    BASE_URL="$(releases_download_url)/$VERSION"
  fi
fi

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

# 产物命名（与 .goreleaser.yaml 的 archives 模板一致）：
# dtskills-<RawVersion>-<os>-<arch>.tar.gz，RawVersion 为 tag 去掉 v 前缀、连字符保留。
# 归档扩展名按 spec §4 分平台：linux 用 tar.gz，darwin / windows 用 zip。
raw_version=${VERSION#v}
case "$os" in
  linux) ext="tar.gz" ;;
  darwin) ext="zip" ;;
esac
asset="${PROJECT}-${raw_version}-${os}-${arch}.${ext}"
url="${BASE_URL}/${asset}"
tmp_dir=$(mktemp -d "${TMPDIR:-/tmp}/dtskills-install.XXXXXX")
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

echo "版本: ${VERSION:-latest}"
echo "下载: $url"
if ! curl -fsSL "$url" -o "$tmp_dir/$asset"; then
  echo "下载失败: $url" >&2
  echo "请确认版本 ${VERSION:-latest} 存在，且包含 $os/$arch 的发布包" >&2
  exit 1
fi
case "$ext" in
  zip)
    require_cmd unzip
    unzip -q "$tmp_dir/$asset" -d "$tmp_dir"
    ;;
  *)
    tar -xzf "$tmp_dir/$asset" -C "$tmp_dir"
    ;;
esac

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
