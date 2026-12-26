# 设置默认目标
.DEFAULT_GOAL := setup

# 环境变量优先级高于 .env：include 的赋值会覆盖环境值，先暂存一份
ifeq ($(origin GIT_REMOTE),environment)
    GIT_REMOTE_ENV := $(GIT_REMOTE)
endif

# 加载 .env 文件（如果存在）
ifneq (,$(wildcard ./.env))
    include .env
    export
endif

ifneq ($(GIT_REMOTE_ENV),)
    GIT_REMOTE := $(GIT_REMOTE_ENV)
endif

# 同步/推送目标远程，逗号分隔：GIT_REMOTE=origin,github,gitlab
# 可通过 .env / 环境变量 / 命令行覆盖，未配置时默认 origin。
GIT_REMOTE ?= origin
export GIT_REMOTE

#####################
## 变量定义
#####################

# 二进制文件名
BINARY_NAME := dtskills

# 构建目录
BUILD_DIR := dist

# 工作目录（配置文件和统计数据都存储在这里）
DTSKILLS_WORK_DIR = .

# 一键设置项目（默认执行）
setup: deps
	@echo "🎉 Project setup completed!"

# 安装全部依赖
.PHONY: deps
deps: deps-go
	@echo "[Deps] 完成。"

# 安装全部 Go 依赖
.PHONY: deps-go
deps-go:
	@echo "[Deps] 安装 Go 模块依赖..."
	go mod tidy
	go mod download

# 更新全部 Go 依赖
.PHONY: update-deps-go
update-deps-go:
	@echo "[Deps] 更新 Go 模块依赖..."
	go get -u ./...
	go mod tidy

#####################
## 开发工具
#####################

# 生成技能包
# make generate
.PHONY: generate
generate:
	@echo "[生成] 生成技能包..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . generate

#####################

# 获取 配置文件路径
# make config-list
.PHONY: config-list
config-list:
	@echo "[配置] 获取配置文件列表..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . config list

# 获取 配置文件路径
# make config-path
.PHONY: config-path
config-path:
	@echo "[配置] 获取配置文件路径..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . config path

# 交互删除 配置文件项
# make config-remove
.PHONY: config-remove
config-remove:
	@echo "[配置] 交互删除配置文件项..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . config remove

#####################

# 获取 统计数据
# make stats-list
.PHONY: stats-list
stats-list:
	@echo "[统计] 获取统计数据..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . stats list

# 获取 统计数据路径
# make stats-path
.PHONY: stats-path
stats-path:
	@echo "[统计] 获取统计数据路径..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . stats path

#####################

# 获取 百度搜索
# make baidu-search QUERY="人工智能" COUNT=10
# make baidu-search QUERY="人工智能" COUNT=10 MINIFY="--minify"
.PHONY: baidu-search
baidu-search:
	@echo "[获取] 百度搜索..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . baidu-search search --query "$(QUERY)" --count $(COUNT) $(MINIFY)

#####################

# 获取 百度百科
# make baidu-baike KEYWORD="北京"
# make baidu-baike KEYWORD="北京" MINIFY="--minify"
.PHONY: baidu-baike
baidu-baike:
	@echo "[获取] 百度百科..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . baidu-baike search --key "$(KEYWORD)" $(MINIFY)

#####################

# 获取 腾讯新闻（搜索）
# make tencent-news-search QUERY="人工智能"
# make tencent-news-search QUERY="人工智能" MINIFY="--minify"
.PHONY: tencent-news-search
tencent-news-search:
	@echo "[获取] 腾讯新闻（搜索）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-news search --query "$(QUERY)" $(MINIFY)

# 获取 腾讯新闻（热点）
# make tencent-news-hot
# make tencent-news-hot MINIFY="--minify"
.PHONY: tencent-news-hot
tencent-news-hot:
	@echo "[获取] 腾讯新闻（热点）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-news hot $(MINIFY)

# 获取 腾讯新闻（早报）
# make tencent-news-morning
# make tencent-news-morning MINIFY="--minify"
.PHONY: tencent-news-morning
tencent-news-morning:
	@echo "[获取] 腾讯新闻（早报）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-news morning $(MINIFY)

# 获取 腾讯新闻（晚报）
# make tencent-news-evening
# make tencent-news-evening MINIFY="--minify"
.PHONY: tencent-news-evening
tencent-news-evening:
	@echo "[获取] 腾讯新闻（晚报）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-news evening $(MINIFY)

#####################

# 获取 腾讯天气（当前）
# make tencent-weather-current ADCODE=110000
# make tencent-weather-current ADCODE=110000 MINIFY="--minify"
.PHONY: tencent-weather-current
tencent-weather-current:
	@echo "[获取] 腾讯天气（当前）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-weather current --adcode "$(ADCODE)" $(MINIFY)

# 获取 腾讯天气（预报）
# make tencent-weather-forecast ADCODE=110000 TYPE=forecast_24h
# make tencent-weather-forecast ADCODE=110000 TYPE=forecast_24h MINIFY="--minify"
.PHONY: tencent-weather-forecast
tencent-weather-forecast:
	@echo "[获取] 腾讯天气（预报）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-weather forecast --adcode "$(ADCODE)" --type "$(TYPE)" $(MINIFY)

# 获取 腾讯天气（空气质量）
# make tencent-weather-air-quality ADCODE=110000 
# make tencent-weather-air-quality ADCODE=110000 MINIFY="--minify"
.PHONY: tencent-weather-airquality
tencent-weather-air-quality:
	@echo "[获取] 腾讯天气（空气质量）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-weather air-quality --adcode "$(ADCODE)" $(MINIFY)

# 获取 腾讯天气（IP定位获取城市）
# make tencent-weather-ip2city
# make tencent-weather-ip2city MINIFY="--minify"
.PHONY: tencent-weather-ip2city
tencent-weather-ip2city:
	@echo "[获取] 腾讯天气（IP定位获取城市）..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-weather ip2city $(MINIFY)

#####################

# 腾讯较真事实查证
# make jiaozhen-factcheck-check QUERY="喝柠檬水能抗癌是真的吗"
# make jiaozhen-factcheck-check QUERY="喝柠檬水能抗癌是真的吗" MINIFY="--minify"
.PHONY: jiaozhen-factcheck-check
jiaozhen-factcheck-check:
	@echo "[查证] 腾讯较真事实查证..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . jiaozhen-factcheck check --query "$(QUERY)" $(MINIFY)

#####################

# 微博搜索 获取微博热搜榜
# make weibo-search-hot-search CATEGORY="主榜"
# make weibo-search-hot-search CATEGORY="主榜" MINIFY="--minify"
.PHONY: weibo-search-hot-search
weibo-search-hot-search:
	@echo "[微博搜索] 获取微博热搜榜..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . weibo-search hot-search --category "$(CATEGORY)" $(MINIFY)

# 微博搜索 执行微博智搜
# make weibo-search-smart-search QUERY="小米"
# make weibo-search-smart-search QUERY="小米" MINIFY="--minify"
.PHONY: weibo-search-smart-search
weibo-search-smart-search:
	@echo "[微博搜索] 执行微博智搜..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . weibo-search smart-search --query "$(QUERY)" $(MINIFY)

#####################

# 和风天气 获取当前天气
# make hefeng-weather-current LOCATION=101280601
# make hefeng-weather-current LOCATION=101280601 MINIFY="--minify"
.PHONY: hefeng-weather-current
hefeng-weather-current:
	@echo "[和风天气] 获取当前天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . hefeng-weather current --location "$(LOCATION)" $(MINIFY)

# 和风天气 获取每日天气预报
# make hefeng-weather-forecast LOCATION=101280601
# make hefeng-weather-forecast LOCATION=101280601 MINIFY="--minify"
.PHONY: hefeng-weather-forecast
hefeng-weather-forecast:
	@echo "[和风天气] 获取每日天气预报..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . hefeng-weather forecast --location "$(LOCATION)" $(MINIFY)

# 和风天气 获取天气指数
# make hefeng-weather-indices LOCATION=101280601
# make hefeng-weather-indices LOCATION=101280601 MINIFY="--minify"
.PHONY: hefeng-weather-indices
hefeng-weather-indices:
	@echo "[和风天气] 获取天气指数..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . hefeng-weather indices --location "$(LOCATION)" $(MINIFY)

# 和风天气 获取日出日落
# make hefeng-weather-sunrise-sunset LOCATION=101280601
# make hefeng-weather-sunrise-sunset LOCATION=101280601 MINIFY="--minify"
.PHONY: hefeng-weather-sunrise-sunset
hefeng-weather-sunrise-sunset:
	@echo "[和风天气] 获取日出日落..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . hefeng-weather sunrise-sunset --location "$(LOCATION)" $(MINIFY)

# 和风天气 获取月升月落和月相
# make hefeng-weather-moon-phase LOCATION=101280601
# make hefeng-weather-moon-phase LOCATION=101280601 MINIFY="--minify"
.PHONY: hefeng-weather-moon-phase
hefeng-weather-moon-phase:
	@echo "[和风天气] 获取月升月落和月相..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . hefeng-weather moon-phase --location "$(LOCATION)" $(MINIFY)

#####################

# 百度地图 获取天气
# make baidu-map-weather DISTRICT_ID=440300
# make baidu-map-weather DISTRICT_ID=440300 MINIFY="--minify"
.PHONY: baidu-map-weather
baidu-map-weather:
	@echo "[百度地图] 获取天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . baidu-map weather --district_id "$(DISTRICT_ID)" $(MINIFY)

# 百度地图 获取IP定位
# make baidu-map-ip-location
# make baidu-map-ip-location MINIFY="--minify"
.PHONY: baidu-map-ip-location
baidu-map-ip-location:
	@echo "[百度地图] 获取IP定位..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . baidu-map ip-location $(MINIFY)

#####################

# 高德地图 获取天气
# make amap-map-weather CITY=440300
# make amap-map-weather CITY=440300 MINIFY="--minify"
.PHONY: amap-map-weather
amap-map-weather:
	@echo "[高德地图] 获取天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . amap-map weather --city "$(CITY)" $(MINIFY)

# 高德地图 获取IP定位
# make amap-map-ip-location IP=114.247.50.2
# make amap-map-ip-location IP=114.247.50.2 MINIFY="--minify"
.PHONY: amap-map-ip-location
amap-map-ip-location:
	@echo "[高德地图] 获取IP定位..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . amap-map ip-location --ip "$(IP)" $(MINIFY)

#####################

# 腾讯地图 获取当前天气
# make tencent-map-current-weather ADCODE=440300
.PHONY: tencent-map-current-weather
tencent-map-current-weather:
	@echo "[腾讯地图] 获取当前天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-map current-weather --adcode "$(ADCODE)"

# 腾讯地图 获取天气预报
# make tencent-map-forecast-weather ADCODE=440300
.PHONY: tencent-map-forecast-weather
tencent-map-forecast-weather:
	@echo "[腾讯地图] 获取天气预报..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-map forecast-weather --adcode "$(ADCODE)"

# 腾讯地图 获取IP定位
# make tencent-map-ip-location
.PHONY: tencent-map-ip-location
tencent-map-ip-location:
	@echo "[腾讯地图] 获取IP定位..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . tencent-map ip-location

#####################

# 中国气象局天气 获取实时天气
# make cma-weather-current-now CITY=59493
# make cma-weather-current-now CITY=59493 MINIFY="--minify"
.PHONY: cma-weather-current-now
cma-weather-current-now:
	@echo "[中国气象局天气] 获取实时天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . cma-weather now --city "$(CITY)" $(MINIFY)

#####################

# SoJSON 获取实时天气
# make sojson-weather CITY=101030100
# make sojson-weather CITY=101030100 MINIFY="--minify"
.PHONY: sojson-weather
sojson-weather:
	@echo "[SoJSON] 获取实时天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . sojson weather --city "$(CITY)" $(MINIFY)

#####################

# UAPI 获取实时天气
# make uapi-weather ADCODE=440300
# make uapi-weather ADCODE=440300 MINIFY="--minify"
.PHONY: uapi-weather
uapi-weather:
	@echo "[UAPI] 获取实时天气..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . uapi weather --adcode "$(ADCODE)" $(MINIFY)

#####################

# 爬虫 获取黄金价格全部数据
# make crawler-gold-price-data DATE=2026-05-22
# make crawler-gold-price-data DATE=2026-05-22 MINIFY="--minify"
.PHONY: crawler-gold-price-data
crawler-gold-price-data:
	@echo "[爬虫] 获取黄金价格全部数据..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . crawler gold-price-data --date "$(DATE)" $(MINIFY)

# 爬虫 获取最新黄金价格
# make crawler-latest-gold-price DATE=2026-05-22
# make crawler-latest-gold-price DATE=2026-05-22 MINIFY="--minify"
.PHONY: crawler-latest-gold-price
crawler-latest-gold-price:
	@echo "[爬虫] 获取最新黄金价格..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . crawler latest-gold-price --date "$(DATE)" $(MINIFY)

# 爬虫 获取京东金融黄金市场状态
# make crawler-jd-finance-gold-status
# make crawler-jd-finance-gold-status FORMAT="--format is_open"
# make crawler-jd-finance-gold-status MINIFY="--minify"
.PHONY: crawler-jd-finance-gold-status
crawler-jd-finance-gold-status:
	@echo "[爬虫] 获取京东金融黄金市场状态..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . crawler jd-finance-gold-status $(FORMAT) $(MINIFY)

# 爬虫 获取热搜数据
# make crawler-hot-data DATE=2026-05-22
# make crawler-hot-data DATE=2026-05-22 MINIFY="--minify"
.PHONY: crawler-hot-data
crawler-hot-data:
	@echo "[爬虫] 获取热搜数据..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . crawler hot-data --date "$(DATE)" $(MINIFY)

# 爬虫 获取天气数据
# make crawler-weather-data CITY=广州 DATE=2026-05-22
# make crawler-weather-data CITY=广州 DATE=2026-05-22 MINIFY="--minify"
.PHONY: crawler-weather-data
crawler-weather-data:
	@echo "[爬虫] 获取天气数据..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run . crawler weather-data --city "$(CITY)" --date "$(DATE)" $(MINIFY)

#####################

# SkillHub 下载技能（命令只在发布构建启用，这里显式带 dtskills_skillhub 标签）
# make skillhub
# make skillhub ADDR=https://skillhub.cn/user/user_9ffb774f
# make skillhub ADDR=@indiv-liguangchun/use-cnb-release-version
.PHONY: skillhub
skillhub:
	@echo "[SkillHub] 下载技能..."
	@mkdir -p $(DTSKILLS_WORK_DIR)
	DTSKILLS_WORK_DIR=$(DTSKILLS_WORK_DIR) go run -tags=dtskills_skillhub . skillhub $(if $(ADDR),"$(ADDR)",)

#####################
## 构建 / 打包 相关
#####################

# ===== §3.4 版本变量块（按 goreleaser-packaging-spec 原样复制，不要改）=====

# 版本信息（支持外部传入）
# 注意：若本地存在形如 refs/tags/vX.Y.Z 的异常标签，git describe 会返回带路径前缀的
# 版本号（如 refs/tags/v0.0.32-...），此处统一剥离该前缀，避免污染包版本号与 sed 替换。
VERSION ?= $(shell v=$$(git describe --tags --always --dirty 2>/dev/null | sed 's|^refs/tags/||'); [ -n "$$v" ] && echo "$$v" || echo "dev")

# 构建时注入的版本名：流水线在 tag 创建前构建，用 GORELEASER_CURRENT_TAG 覆盖当前 tag；
# 本仓库的 tag 可能被 git describe 识别成 refs/tags/...，这里统一剥掉前缀。
GORELEASER_CURRENT_TAG = $(patsubst refs/tags/%,%,$(VERSION))

# RawVersion：去掉 tag 的 v 前缀，连字符原样保留。六种 tag 形态都在这里：
#   1.2.3 / 1.2.3-rc.1 / 1.2.3-beta.1 / 1.2.3-alpha.1 / 1.2.3-nightly.20260101 / 20260101123456
# 二进制的 buildinfo、前端 package.json、以及按 RawVersion 命名的产物都用它。
GORELEASER_RAW_VERSION = $(shell printf '%s' '$(GORELEASER_CURRENT_TAG)' | sed -E 's/^[vV]//')

# 各格式的包版本，规则集中写在这里，下游直接用变量：
#   deb / rpm   ：- 换成 .。1.2.3-rc.1 → 1.2.3.rc.1，1.2.3-nightly.20260101 → 1.2.3.nightly.20260101
#                 包内字段的 ~ 由 nfpm 从 .Version 自己转，这里只给文件名用的写法
#   apk         ：_ 后缀只能是字母词 + 数字，点号只能跟在数字后。1.2.3-rc.1 → 1.2.3_rc1；
#                 nightly 用预发布词 pre 承接日期，1.2.3-nightly.20260101 → 1.2.3_pre20260101
#   pkg.tar.zst ：文件名版本不能有 -，也不能带点号后缀，写成粘连形式 1.2.3rc1 / 1.2.3nightly20260101
# 时间戳版（v20260101123456）没有连字符，上面三条规则都不会改它，各格式原样透传 20260101123456
# LINUX_PACMAN_VERSION 供 archlinux（pkg.tar.zst）用（架构范围见 spec §4.1）。
GORELEASER_LINUX_DEB_VERSION = $(shell printf '%s' '$(GORELEASER_RAW_VERSION)' | sed -E 's/-/./g')
GORELEASER_LINUX_RPM_VERSION = $(GORELEASER_LINUX_DEB_VERSION)
GORELEASER_LINUX_APK_VERSION = $(shell printf '%s' '$(GORELEASER_RAW_VERSION)' | sed -E -e 's/-nightly\.([0-9]+)$$/_pre\1/' -e 's/-(alpha|beta|rc)\.([0-9]+)$$/_\1\2/')
GORELEASER_LINUX_PACMAN_VERSION = $(shell printf '%s' '$(GORELEASER_RAW_VERSION)' | sed -E -e 's/-([A-Za-z]+)\.([0-9]+)$$/\1\2/' -e 's/-([A-Za-z]+)$$/\1/')

# 传给 goreleaser 及其 before hook 的版本变量。
# §7.4：UPX 各平台等级由 Makefile 计算后注入 GORELEASER_ENV（去掉 GORELEASER_ 前缀），
# .goreleaser.yaml 的 upx.enabled 模板只引用 UPX_LINUX_ENABLED / UPX_LEVEL /
# UPX_WINDOWS_ENABLED / UPX_WINDOWS_LEVEL / UPX_DARWIN_ENABLED / UPX_DARWIN_LEVEL。
GORELEASER_ENV = GORELEASER_CURRENT_TAG='$(GORELEASER_CURRENT_TAG)' RAW_VERSION='$(GORELEASER_RAW_VERSION)' LINUX_DEB_VERSION='$(GORELEASER_LINUX_DEB_VERSION)' LINUX_RPM_VERSION='$(GORELEASER_LINUX_RPM_VERSION)' LINUX_APK_VERSION='$(GORELEASER_LINUX_APK_VERSION)' LINUX_PACMAN_VERSION='$(GORELEASER_LINUX_PACMAN_VERSION)' UPX_LINUX_ENABLED='$(GORELEASER_UPX_LINUX_ENABLED)' UPX_LEVEL='$(GORELEASER_UPX_LEVEL)' UPX_WINDOWS_ENABLED='$(GORELEASER_UPX_WINDOWS_ENABLED)' UPX_WINDOWS_LEVEL='$(GORELEASER_UPX_WINDOWS_LEVEL)' UPX_DARWIN_ENABLED='$(GORELEASER_UPX_DARWIN_ENABLED)' UPX_DARWIN_LEVEL='$(GORELEASER_UPX_DARWIN_LEVEL)'

# ===== UPX 压缩（默认关闭）=====
# GORELEASER_UPX_LINUX_ENABLED / GORELEASER_UPX_WINDOWS_ENABLED / GORELEASER_UPX_DARWIN_ENABLED
# 分别控制三个平台：linux / windows / darwin 均默认关闭；开启任一平台用
# GORELEASER_UPX_<PLATFORM>_ENABLED=true（如 make goreleaser-release GORELEASER_UPX_LINUX_ENABLED=true）。GoReleaser 在 PATH 中找不到 upx 时会自动
# 跳过（不算失败）；开启前必须验证压缩后的二进制在目标系统可运行。
# GORELEASER_UPX_COMPRESS=auto|default|1|9|best（默认 auto）：auto 下 snapshot 目标与
# tag 含 -nightly. 的版本用 1（快），其余用 default（UPX 官方默认，省略 compress）；
# 显式赋值优先，snapshot 目标也不覆盖显式值。
GORELEASER_UPX_LINUX_ENABLED ?= false
GORELEASER_UPX_WINDOWS_ENABLED ?= false
GORELEASER_UPX_DARWIN_ENABLED ?= false
GORELEASER_UPX_COMPRESS ?= auto
GORELEASER_UPX_AUTO_LEVEL = $(if $(findstring -nightly.,$(GORELEASER_RAW_VERSION)),1,default)
GORELEASER_UPX_LEVEL = $(if $(filter auto,$(GORELEASER_UPX_COMPRESS)),$(GORELEASER_UPX_AUTO_LEVEL),$(GORELEASER_UPX_COMPRESS))
GORELEASER_UPX_WINDOWS_LEVEL = $(GORELEASER_UPX_LEVEL)
GORELEASER_UPX_DARWIN_LEVEL = $(GORELEASER_UPX_LEVEL)

# ===== 版本变量块结束 =====

# 非 CI（本地）快照只编当前平台：`--single-target` 是 `goreleaser build` 的参数，
# `goreleaser release` 没有（传了会直接报 unknown flag），所以本地走 build，只产出
# 当前平台的三个二进制，不生成压缩包 / Linux 系统包；CI 走 release 出全平台产物。
# 本地要全平台产物（含系统包）：CI=true make goreleaser-snapshot
GORELEASER_SNAPSHOT_CMD ?= $(if $(filter true,$(CI)),release --snapshot,build --snapshot --single-target)

# DTSKILLS_BUILD_SOURCE 决定自升级从哪个平台取文件：CNB 流水线用 cnb，GitHub 流水线用 github。
# UPDATE_TOKEN 是只读令牌，由 CI 环境注入后写进二进制；本地构建未配置时为空。
# 用环境变量传给 GoReleaser，不写进命令行，避免 CNB/GitHub 日志打印真实 token。
DTSKILLS_BUILD_SOURCE ?= cnb
UPDATE_TOKEN ?=
export UPDATE_TOKEN

# 扩展点：GORELEASER_EXTRA_ENV 以 KEY='value' 形式注入额外环境变量，
# GORELEASER_EXTRA_ARGS 追加 goreleaser CLI 参数（如 --parallelism 4、额外 --skip）。
GORELEASER_EXTRA_ENV ?=
GORELEASER_EXTRA_ARGS ?=

# 同时编译/链接的目标数。默认按 CPU 数并发，CI 容器内存有限时容易在链接阶段被
# OOM Killer 杀掉（`link: signal: killed`）。本地默认 1，CI 环境（CI=true）默认 2，
# 两者都可显式覆盖：make goreleaser-snapshot GORELEASER_PARALLELISM=4
GORELEASER_PARALLELISM ?= $(if $(filter true,$(CI)),2,1)

# 校验 .goreleaser.yaml
.PHONY: goreleaser-check
goreleaser-check:
	goreleaser check

# 快照构建（无需 tag）：产物在 dist/。本地非 CI 只编当前平台。
# target-specific 变量：snapshot 目标的 UPX auto 等级固定为 1（快），显式 compress 不受影响。
.PHONY: goreleaser-snapshot
goreleaser-snapshot: GORELEASER_UPX_AUTO_LEVEL = 1
goreleaser-snapshot:
	$(GORELEASER_ENV) DTSKILLS_BUILD_SOURCE='$(DTSKILLS_BUILD_SOURCE)' $(GORELEASER_EXTRA_ENV) goreleaser $(GORELEASER_SNAPSHOT_CMD) --clean --parallelism $(GORELEASER_PARALLELISM) $(GORELEASER_EXTRA_ARGS)

# 发布构建：产物在 dist/。
# GORELEASER_CURRENT_TAG 只提供版本名，validate 仍要求 tag 指向当前提交，
# 因此必须 --skip=validate，否则会报 "git tag ... was not made against commit"。
.PHONY: goreleaser-release
goreleaser-release:
	$(GORELEASER_ENV) DTSKILLS_BUILD_SOURCE='$(DTSKILLS_BUILD_SOURCE)' $(GORELEASER_EXTRA_ENV) goreleaser release --clean --skip=validate --parallelism $(GORELEASER_PARALLELISM) $(GORELEASER_EXTRA_ARGS)

#####################
## 格式化 相关
#####################

# 格式化后端文件
.PHONY: format-go
format-go:
	@echo "[Format] 格式化后端文件 (GO)..."
	gofmt -w -s .
	go fmt ./...
	go fix ./...

# 格式化 YAML 文件
.PHONY: format-yaml
format-yaml:
	@bash scripts/format.sh yaml

# 格式化严格 JSON 文件（gojq）
.PHONY: format-json
format-json:
	@bash scripts/format.sh json

# 格式化 JSON5 文件（jsonfmt，保留注释 / 无引号 key / 尾逗号）
.PHONY: format-json5
format-json5:
	@bash scripts/format.sh json5

# 格式化 SQL 文件
.PHONY: format-sql
format-sql:
	@bash scripts/format.sh sql

# 格式化 Markdown 文件
.PHONY: format-markdown
format-markdown:
	@bash scripts/format.sh markdown

# 格式化 Dockerfile 文件
.PHONY: format-docker
format-docker:
	@bash scripts/format.sh docker

# 格式化 Shell 脚本
.PHONY: format-shell
format-shell:
	@bash scripts/format.sh shell

# 格式化/修复项目
.PHONY: format
format: format-go format-yaml format-json format-json5 format-sql format-markdown format-docker format-shell

#####################
## 检查 / 测试 相关
#####################

# 统一定义构建命令
# CGO_ENABLED=0: 禁用 CGO，实现完全静态链接
# CGO_ENABLED=1: 启用 CGO，实现动态链接
LINT_ENV = CGO_ENABLED=0

# 定义 Lint 过程中需要激活的 Go Build Tags
# dtskills_release：upgrade 等发布包功能
# dtskills_skillhub：skillhub 技能下载命令
LINT_TAGS = purego,dtskills_release,dtskills_skillhub

# Go 静态检查扫描范围：排除 scripts/goreleaser（package-*.go 是三个独立 go run 脚本，
# 同目录都声明 package main，按 ./... 扫描会报 main/repeated 声明）。
GO_CHECK_SCAN = ./...

# Lint 扫描的目标平台，默认当前平台；CI 通过 LINT_PLATFORMS=... 覆盖为全平台
LINT_PLATFORMS ?= $(shell go env GOOS)/$(shell go env GOARCH)

# 逗号分隔 -> 空格分隔，由 make 展开后用 shell 默认 IFS 按词展开
comma := ,
LINT_PLATFORMS_SP = $(subst $(comma), ,$(LINT_PLATFORMS))

# check-go-build 的并发编译数（1 = 串行，>1 时同时编译多个平台）
GO_BUILD_JOBS ?= 1

# 判断 <工具> 是否可执行并把二进制路径写入 shell 变量 BIN（用法：$(call CHECK_GO_TOOL,golangci-lint)）：
# 优先 go tool <工具>，不可用则回退到 PATH 中的 <工具>；都不可用时 BIN 置空并提示跳过。
define CHECK_GO_TOOL
BIN=$$(go tool -n $(1) 2>/dev/null); \
if [ -z "$$BIN" ]; then \
	BIN=$$(command -v $(1) 2>/dev/null); \
fi; \
if [ -z "$$BIN" ]; then \
	echo "  -> $(1) 不可用，跳过"; \
fi
endef

# 校验 $$BIN 指向二进制的 Go 构建版本（用法：$(call CHECK_GO_TOOL_VERSION,golangci-lint)）：
# 低于 go.mod 要求 / 当前 Go 工具链时 BIN 置空并提示跳过；BIN 为空时不做处理。
define CHECK_GO_TOOL_VERSION
if [ -n "$$BIN" ]; then \
	REQ=$$(awk '$$1=="go"{print $$2; exit}' go.mod); \
	GO_VER=$$(go version | awk '{print $$3}' | sed 's/^go//'); \
	BIN_GO=$$(go version "$$BIN" 2>/dev/null | awk '{print $$2}' | sed 's/^go//'); \
	NEED=$$(printf '%s\n%s\n' "$$REQ" "$$GO_VER" | sort -V | tail -1); \
	if [ -z "$$BIN_GO" ] || [ "$$(printf '%s\n%s\n' "$$BIN_GO" "$$NEED" | sort -V | head -1)" != "$$NEED" ]; then \
		echo "  -> $(1) 版本不匹配 (built with go$${BIN_GO:-?}, 需要 go$$NEED)，跳过"; \
		BIN=""; \
	fi; \
fi
endef

# 运行 Go 静态检查
# -printf=false 关闭 printf 分析，避免 i18n.T() 作日志 format 时触发错误
# .PHONY: check-go-vet
# check-go-vet:
# 	@echo "[Check] -> 运行 Go vet 静态检查 (Tags: $(LINT_TAGS))..."
# 	$(LINT_ENV) go vet -tags=$(LINT_TAGS) -printf=false $(GO_CHECK_SCAN)

# 运行 Go 构建检查（按 LINT_PLATFORMS 跨平台编译，不保留产物）
.PHONY: check-go-build
check-go-build:
	@echo "[Check] -> 运行 Go 构建检查 (平台: $(LINT_PLATFORMS), Tags: $(LINT_TAGS), 并发: $(GO_BUILD_JOBS))..."
	@out=$$(mktemp -d); trap 'rm -rf "$$out"' EXIT; \
	printf '%s\n' $(LINT_PLATFORMS_SP) | OUT="$$out" xargs -P $(GO_BUILD_JOBS) -n 1 sh -c ' \
		os=$${1%%/*}; \
		arch=$${1#*/}; \
		echo "  -> $$os 平台 ($$arch)"; \
		mkdir -p "$$OUT/$$os/$$arch"; \
		$(LINT_ENV) GOOS=$$os GOARCH=$$arch go build -tags=$(LINT_TAGS) -o "$$OUT/$$os/$$arch/" $(GO_CHECK_SCAN) || exit 255 \
	' _ || exit 1

# 运行 Go lint 扫描
# 已移除 check-go-vet：go vet 由 golangci-lint 的 govet 覆盖，
# 因此 .golangci.yml 的 linters.enable 必须保留 govet。
.PHONY: check-go-lint
check-go-lint:
	@echo "[Check] -> 运行 Go lint 扫描 (平台: $(LINT_PLATFORMS), Tags: $(LINT_TAGS))..."
	@$(call CHECK_GO_TOOL,golangci-lint); $(call CHECK_GO_TOOL_VERSION,golangci-lint); \
	if [ -z "$$BIN" ]; then exit 0; fi; \
	for os_arch in $(LINT_PLATFORMS_SP); do \
		os=$${os_arch%%/*}; \
		arch=$${os_arch#*/}; \
		echo "  -> $$os 平台 ($$arch)"; \
		$(LINT_ENV) GOOS=$$os GOARCH=$$arch "$$BIN" fmt; \
		$(LINT_ENV) GOOS=$$os GOARCH=$$arch "$$BIN" run --build-tags $(LINT_TAGS) $(GO_CHECK_SCAN); \
	done

# 运行 Go fix 问题
.PHONY: check-go-fix
check-go-fix:
	@echo "[Check] -> 运行 Go fix 问题 (Tags: $(LINT_TAGS))..."
	@$(call CHECK_GO_TOOL,golangci-lint); $(call CHECK_GO_TOOL_VERSION,golangci-lint); \
	if [ -z "$$BIN" ]; then exit 0; fi; \
	$(LINT_ENV) "$$BIN" run --fix --build-tags $(LINT_TAGS) $(GO_CHECK_SCAN)

# 运行 Go 单元测试
.PHONY: check-go-test
check-go-test:
	@echo "[Check] -> 运行 Go 单元测试 (Tags: $(LINT_TAGS))..."
	$(LINT_ENV) go test -tags=$(LINT_TAGS) $(GO_COVER_TEST_FLAGS) $(GO_COVER_SCAN)

# 运行 Go 依赖漏洞检查
.PHONY: check-go-vuln
check-go-vuln:
	@echo "[Check] -> 运行 Go 依赖漏洞检查 (Tags: $(LINT_TAGS))..."
	@$(call CHECK_GO_TOOL,govulncheck); $(call CHECK_GO_TOOL_VERSION,govulncheck); \
	if [ -z "$$BIN" ]; then exit 0; fi; \
	$(LINT_ENV) "$$BIN" -tags=$(LINT_TAGS) -scan=package -show verbose $(GO_CHECK_SCAN)

# 检查后端项目
.PHONY: check-go
check-go: check-go-build check-go-lint check-go-fix check-go-test check-go-vuln

# 检查/测试项目
.PHONY: check
check: check-go 

#####################
## 更新 / 拉取 / 推送 相关
#####################

# 按 GIT_REMOTE 顺序先全部拉取合并，再统一推送（保留本地未提交改动）
.PHONY: sync
sync:
	@IFS=,; for r in $$GIT_REMOTE; do \
		git fetch "$$r" && git merge --ff-only "$$r/master" || exit 1; \
	done
	@IFS=,; for r in $$GIT_REMOTE; do git push "$$r" HEAD || exit 1; done
	@echo "同步完成！"

# 推送到所有远程仓库
.PHONY: push
push:
	@IFS=,; for r in $$GIT_REMOTE; do git push "$$r" HEAD || exit 1; done
	@echo "推送完成！"

# 强制推送到所有远程仓库（忽略冲突）
.PHONY: push-force
push-force:
	@IFS=,; for r in $$GIT_REMOTE; do git push --force "$$r" HEAD || exit 1; done
	@echo "强制推送完成！"

#####################
## 测试覆盖率 相关
#####################

# ── 清单配置：新增目录 / 生成代码只改这里，下面的命令不散落路径 ──────────────
# Go 扫描范围：本仓库没有 internal/，入口 main.go 在根目录、业务在各子包，
# 全量扫 ./... 才不会漏掉主包（覆盖率分母要包含命令行入口）。
GO_COVER_SCAN = ./...
# Go 排除目录（包路径前缀，空格分隔）：当前没有 ent 之类的生成代码目录，留空即可。
# 以后引入生成代码时在这里按 /path 列出，下面的命令不用改。
GO_COVER_EXCLUDE =
# 关闭 vet 检查，加快测试与覆盖率统计速度
GO_COVER_TEST_FLAGS = -vet=off

# -coverpkg 只收「扫描范围内且不在排除列表」的包。用 $$(...) 让 go list 在配方执行时才跑，
# 避免任何 make 目标都触发一次包扫描；grep 参数由排除列表生成，加目录不用改命令。
GO_COVER_EXCLUDE_ARGS = $(foreach d,$(GO_COVER_EXCLUDE),-e '$(d)')
ifeq ($(strip $(GO_COVER_EXCLUDE)),)
GO_COVER_PKGS = $$(go list -tags=$(LINT_TAGS) $(GO_COVER_SCAN) | paste -sd, -)
else
GO_COVER_PKGS = $$(go list -tags=$(LINT_TAGS) $(GO_COVER_SCAN) | grep -v $(GO_COVER_EXCLUDE_ARGS) | paste -sd, -)
endif
GO_COVER_ARGS = $(GO_COVER_TEST_FLAGS) -tags=$(LINT_TAGS) -coverpkg=$(GO_COVER_PKGS) -coverprofile=coverage.out $(GO_COVER_SCAN)

# Go 覆盖率（golang 格式）→ coverage.out；CNB 的 testing:coverage 与 Codecov 都读这份
.PHONY: cover-go
cover-go:
	@echo "[Coverage] Go 测试覆盖率 → coverage.out"
	go test $(GO_COVER_ARGS)
	go tool cover -func=coverage.out

# Go 覆盖率 + JUnit（Codecov Test Analytics 用），依赖 CI 镜像预装的 gotestsum
.PHONY: junit-go
junit-go:
	@echo "[Coverage] Go 测试 → coverage.out + go-test-report.xml"
	gotestsum --junitfile go-test-report.xml -- $(GO_COVER_ARGS)
	go tool cover -func=coverage.out

# Coveralls 的 golang parser 会把包前缀压成 basename，改用 Cobertura 保留完整 filename 路径。
# gocover-cobertura 由统一 CI 镜像预装；-strict 让「包/模块信息缺失被静默跳过」直接失败。
.PHONY: cover-go-cobertura
cover-go-cobertura: cover-go
	@echo "[Coverage] coverage.out → coverage.xml（Cobertura）"
	GOFLAGS="$${GOFLAGS:+$$GOFLAGS }-tags=$(LINT_TAGS)" gocover-cobertura -by-files -strict < coverage.out > coverage.xml

#####################
## 同步 相关
#####################

# 同步 CI 模板脚本（缺失下载，sha256 不同则更新）
.PHONY: fetch-scripts
fetch-scripts:
	@echo "[Scripts] 同步 CI 模板脚本..."
	sh scripts/ci/fetch-scripts.sh

# 更新 fetch-scripts.sh 自身（按 CI 平台自动选源）
.PHONY: update-fetch-scripts
update-fetch-scripts:
	@platform=default; \
	if [ "$${GITHUB_ACTIONS:-}" = "true" ]; then \
		platform=github; \
	elif [ "$${CNB:-}" = "true" ]; then \
		platform=cnb; \
	fi; \
	case "$$platform" in \
		github) url='https://raw.githubusercontent.com/dtapps/ci-templates/main/scripts/ci/fetch-scripts.sh' ;; \
		*) url='https://cnb.cool/dtapp/ci-templates/-/git/raw/main/scripts/ci/fetch-scripts.sh' ;; \
	esac; \
	echo "[Scripts] 更新 fetch-scripts.sh 自身 (platform=$$platform, url=$$url)"; \
	curl -fsSL "$$url" -o scripts/ci/fetch-scripts.sh