#!/bin/sh
# dtskills 安装后脚本 (postinstall)
# 由 nfpm 在 deb 安装后自动执行（.goreleaser.yaml 的 nfpms.scripts 直接引用本文件）。
#
# dtskills 是纯 CLI 工具，不注册 systemd 服务；配置按 DTSKILLS_WORK_DIR /
# 用户配置目录在首次运行时自动生成，这里只做安装提示。
set -e

BINARY="/usr/bin/dtskills"
NAME="dtskills"

# 确保二进制可执行
[ -f "$BINARY" ] && chmod 0755 "$BINARY" 2>/dev/null || true

cat <<EOF
${NAME} 安装完成！

常用命令：
  ${NAME} --help        查看全部命令行参数
  ${NAME} version       查看版本、Git 提交与构建时间

卸载：
  sudo apt remove ${NAME}          # deb 系（Debian/Ubuntu）
  # 连配置一起删除：sudo apt purge ${NAME}

配置文件：首次运行时按 DTSKILLS_WORK_DIR / 用户配置目录自动生成
EOF

exit 0
