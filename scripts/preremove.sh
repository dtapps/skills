#!/bin/sh
# dtskills 卸载前脚本 (preremove)
# 由 nfpm 在 deb 卸载前自动执行（.goreleaser.yaml 的 nfpms.scripts 直接引用本文件）。
#
# dtskills 是纯 CLI 工具，不注册 systemd 服务，也没有常驻进程；
# 用户目录下的配置 / 令牌等数据不随包卸载删除，这里无事可做，仅保留钩子。
exit 0
