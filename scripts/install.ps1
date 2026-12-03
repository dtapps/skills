# 一键安装 dtskills：自动识别架构，下载 CNB 发布包并安装到用户目录。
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
$repoUrl = if ($env:DTSKILLS_REPO_URL) { $env:DTSKILLS_REPO_URL } else { 'https://cnb.cool/dtapp/skills' }

# 版本优先级：参数 > DTSKILLS_VERSION；为空时走 latest。
# 指定版本后直接使用该版本的下载地址，不再经过 latest。
if ($Version) {
    $Version = $Version.Trim()
    if (-not $Version.StartsWith('v')) {
        $Version = "v$Version"
    }
    if ($Version -notmatch '^v[A-Za-z0-9._-]+$') {
        throw "版本号无效: $Version"
    }
    $baseUrl = if ($env:DTSKILLS_BASE_URL) { $env:DTSKILLS_BASE_URL } else { "$repoUrl/-/releases/download/$Version" }
} else {
    $baseUrl = if ($env:DTSKILLS_BASE_URL) { $env:DTSKILLS_BASE_URL } else { "$repoUrl/-/releases/latest/download" }
}

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "$project-windows-$arch.zip"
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
