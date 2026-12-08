# 一键安装 dtskills：自动识别架构，下载发布包并安装到用户目录。
# 下载源自动选择：中文环境或北京时区走 CNB，其余走 GitHub；
# 设置 DTSKILLS_REPO_URL 可显式指定仓库地址。
#
# 用法：
#   irm .../install.ps1 | iex                                     # 最新版本（latest）
#   & ([scriptblock]::Create((irm .../install.ps1))) v1.0.21      # 指定版本
#   $env:DTSKILLS_VERSION = 'v1.0.21'; irm .../install.ps1 | iex   # 指定版本（环境变量）
param(
    [string]$Version = $env:DTSKILLS_VERSION
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$project = 'dtskills'

# 下载源自动选择：显式设置 DTSKILLS_REPO_URL 时以它为准；
# 否则按系统语言 / 时区判断——中文环境或北京时区走 CNB，其余走 GitHub。
$cnbRepoUrl = 'https://cnb.cool/dtapp/skills'
$githubRepoUrl = 'https://github.com/dtapps/skills'

# 中国时区的取值集合：Windows 时区 Id 与 IANA 名称（PowerShell Core 的 TZ 变量）通用。
$cnTimezones = @('China Standard Time', 'Asia/Shanghai', 'Asia/Chongqing', 'Asia/Harbin', 'Asia/Urumqi', 'Asia/Chungking')

function Get-DefaultRepoUrl {
    # 1) 语言：当前 UI / 区域文化以 zh 开头
    try {
        if ([System.Globalization.CultureInfo]::CurrentUICulture.Name -like 'zh*' -or
            [System.Globalization.CultureInfo]::CurrentCulture.Name -like 'zh*') {
            return $cnbRepoUrl
        }
    } catch {}
    # 2) 时区：系统时区或 TZ 环境变量
    try {
        if ($cnTimezones -contains (Get-TimeZone).Id) { return $cnbRepoUrl }
    } catch {}
    if ($cnTimezones -contains $env:TZ) { return $cnbRepoUrl }
    return $githubRepoUrl
}

$repoUrl = if ($env:DTSKILLS_REPO_URL) { $env:DTSKILLS_REPO_URL } else { Get-DefaultRepoUrl }

# 按仓库主机区分路径风格：CNB 是 /-/releases/...，GitHub 是 /releases/...。
function Get-ReleasesLatestUrl {
    if ($repoUrl -like 'https://github.com/*') { "$repoUrl/releases/latest" } else { "$repoUrl/-/releases/latest" }
}

function Get-ReleasesDownloadUrl {
    if ($repoUrl -like 'https://github.com/*') { "$repoUrl/releases/download" } else { "$repoUrl/-/releases/download" }
}

# 版本优先级：参数 > DTSKILLS_VERSION；为空时走 latest。
# 指定版本后直接使用该版本的下载地址，不再经过 latest。
if (-not $Version) {
    # latest 模式：/releases/latest 会 307 到 /releases/tag/<tag>，
    # 先解析出最新 tag（产物文件名带版本号，必须先知道 tag 才能拼出下载地址）。
    if ($env:DTSKILLS_BASE_URL) {
        $Version = $null
    } else {
        try {
            $resp = Invoke-WebRequest -Uri (Get-ReleasesLatestUrl) -Method Head -MaximumRedirection 0 -ErrorAction SilentlyContinue
        } catch {
            $resp = $_.Exception.Response
        }
        $location = if ($resp) { $resp.Headers['Location'] } else { $null }
        if (-not $location) {
            throw "无法获取最新版本号: $(Get-ReleasesLatestUrl)（请显式指定版本，例如 v1.0.21）"
        }
        $Version = ($location -split '/tag/')[-1]
        Write-Host "最新版本: $Version"
    }
}

if ($Version) {
    $Version = $Version.Trim()
    if (-not $Version.StartsWith('v')) {
        $Version = "v$Version"
    }
    if ($Version -notmatch '^v[A-Za-z0-9._-]+$') {
        throw "版本号无效: $Version"
    }
    $baseUrl = if ($env:DTSKILLS_BASE_URL) { $env:DTSKILLS_BASE_URL } else { "$(Get-ReleasesDownloadUrl)/$Version" }
} else {
    $baseUrl = $env:DTSKILLS_BASE_URL
}

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
# 产物命名（与 .goreleaser.yaml 的 archives 模板一致）：
# dtskills-<RawVersion>-windows-<arch>.zip，RawVersion 为 tag 去掉 v 前缀、连字符保留。
$rawVersion = if ($Version) { $Version.TrimStart('v') } else { '' }
if (-not $rawVersion) {
    throw "无法确定版本号（latest 模式需要能解析最新 tag，或用 DTSKILLS_VERSION 显式指定）"
}
$asset = "$project-$rawVersion-windows-$arch.zip"
$url = "$baseUrl/$asset"
$label = if ($Version) { $Version } else { 'latest' }

$tmpDir = Join-Path ([IO.Path]::GetTempPath()) ("dtskills-install-" + [guid]::NewGuid().ToString('N'))
$installDir = if ($env:DTSKILLS_INSTALL_DIR) { $env:DTSKILLS_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\dtskills' }

try {
    New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

    Write-Host "版本: $label"
    Write-Host "下载: $url"
    try {
        Invoke-WebRequest -Uri $url -OutFile (Join-Path $tmpDir $asset)
    } catch {
        throw "下载失败: $url（请确认版本 $label 存在，且包含 windows/$arch 的发布包）: $($_.Exception.Message)"
    }
    Expand-Archive -Path (Join-Path $tmpDir $asset) -DestinationPath $tmpDir -Force

    $source = Join-Path $tmpDir "$project-windows-$arch.exe"
    if (-not (Test-Path $source)) {
        throw "压缩包中未找到 $project-windows-$arch.exe"
    }

    $target = Join-Path $installDir ($project + '.exe')

    New-Item -ItemType Directory -Force -Path $installDir | Out-Null
    Copy-Item $source $target -Force

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not $userPath) {
        [Environment]::SetEnvironmentVariable('Path', $installDir, 'User')
    } elseif ($userPath -notlike "*$installDir*") {
        [Environment]::SetEnvironmentVariable('Path', "$userPath;$installDir", 'User')
    }

    Write-Host "✓ 已安装: $target"
    & $target version
    Write-Host '重新打开 PowerShell 后运行: dtskills version'
} finally {
    if (Test-Path $tmpDir) {
        Remove-Item -Recurse -Force $tmpDir
    }
}
