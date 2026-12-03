# 一键安装 dtskills：自动识别架构，下载 CNB 最新发布包并安装到用户目录。
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$project = 'dtskills'
$baseUrl = if ($env:DTSKILLS_BASE_URL) { $env:DTSKILLS_BASE_URL } else { 'https://cnb.cool/dtapp/skills/-/releases/latest/download' }
$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "$project-windows-$arch.zip"
$url = "$baseUrl/$asset"

$tmpDir = Join-Path ([IO.Path]::GetTempPath()) ("dtskills-install-" + [guid]::NewGuid().ToString('N'))
$installDir = if ($env:DTSKILLS_INSTALL_DIR) { $env:DTSKILLS_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\dtskills' }

try {
    New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

    Write-Host "下载: $url"
    Invoke-WebRequest -Uri $url -OutFile (Join-Path $tmpDir $asset)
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
