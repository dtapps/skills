# 一键卸载 dtskills：删除安装目录下的二进制文件，并从用户 PATH 中移除安装目录。
# 与 install.ps1 的安装位置对应：DTSKILLS_INSTALL_DIR > %LOCALAPPDATA%\Programs\dtskills。
#
# 用法：
#   .\scripts\uninstall.ps1                  # 从默认位置卸载
#   $env:DTSKILLS_INSTALL_DIR = 'D:\bin'; .\scripts\uninstall.ps1  # 指定安装目录
$ErrorActionPreference = 'Stop'

$project = 'dtskills'
$installDir = if ($env:DTSKILLS_INSTALL_DIR) { $env:DTSKILLS_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\dtskills' }
$target = Join-Path $installDir ($project + '.exe')

if (-not (Test-Path $target)) {
    Write-Host "未找到 $target"
    Write-Host "安装在其他目录时用 DTSKILLS_INSTALL_DIR 指定，例如: `$env:DTSKILLS_INSTALL_DIR='D:\bin'"
    exit 1
}

Remove-Item $target -Force
Write-Host "✓ 已删除: $target"

# 从用户 PATH 中移除安装目录（目录为空时一并删除）
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($userPath) {
    $entries = $userPath -split ';' | Where-Object { $_ -and ($_ -ne $installDir) }
    if ($entries.Count -ne ($userPath -split ';' | Where-Object { $_ }).Count) {
        [Environment]::SetEnvironmentVariable('Path', ($entries -join ';'), 'User')
        Write-Host "✓ 已从用户 PATH 移除: $installDir"
        Write-Host '重新打开 PowerShell 后生效'
    }
}

if ((Test-Path $installDir) -and -not (Get-ChildItem $installDir)) {
    Remove-Item $installDir -Force
    Write-Host "✓ 已删除空目录: $installDir"
}
