//go:build dtskills_release && linux

package updater

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"cnb.cool/dtapp/skills/types"
)

// InstallType 安装类型
type InstallType int

const (
	InstallTypeBinary InstallType = iota // 二进制安装
	InstallTypeDeb                       // deb 包安装
	InstallTypeRpm                       // rpm 包安装
	InstallTypeApk                       // apk 包安装（Alpine）
	InstallTypePacman                    // pkg.tar.zst 安装（Arch Linux）
)

// binaryExt 返回二进制文件扩展名
func binaryExt() string {
	return ""
}

// archiveExt 返回压缩包扩展名
func archiveExt() string {
	return ".tar.gz"
}

// updateWithPlatform Linux 平台特定的更新逻辑
func (u *Updater) updateWithPlatform(binaryURL, targetPath string) error {
	// 检测安装类型
	installType := detectInstallType(targetPath)

	// 如果是包管理器安装，使用包升级
	if installType != InstallTypeBinary {
		return u.updateWithPackage(targetPath, installType)
	}

	// 二进制安装，使用标准升级流程
	return u.updateBinary(binaryURL, targetPath)
}

// detectInstallType 检测安装类型
func detectInstallType(targetPath string) InstallType {
	// 检查是否在系统目录
	if !strings.HasPrefix(targetPath, "/usr/bin/") && !strings.HasPrefix(targetPath, "/usr/local/bin/") {
		return InstallTypeBinary
	}

	// 检查是否有 dpkg（Debian/Ubuntu）
	if _, err := exec.LookPath("dpkg"); err == nil {
		// 检查当前包是否通过 dpkg 安装
		// #nosec G204 G702 - dpkg 是系统命令，targetPath 经过验证
		cmd := exec.Command("dpkg", "-S", targetPath)
		if err := cmd.Run(); err == nil {
			return InstallTypeDeb
		}
	}

	// 检查是否有 rpm（RHEL/CentOS/Fedora）
	if _, err := exec.LookPath("rpm"); err == nil {
		// 检查当前包是否通过 rpm 安装
		// #nosec G204 G702 - rpm 是系统命令，targetPath 经过验证
		cmd := exec.Command("rpm", "-qf", targetPath)
		if err := cmd.Run(); err == nil {
			return InstallTypeRpm
		}
	}

	// 检查是否有 apk（Alpine）
	if _, err := exec.LookPath("apk"); err == nil {
		// 检查当前文件是否由 apk 安装（apk info -W 输出归属包）
		// #nosec G204 G702 - apk 是系统命令，targetPath 经过验证
		cmd := exec.Command("apk", "info", "-W", targetPath)
		if err := cmd.Run(); err == nil {
			return InstallTypeApk
		}
	}

	// 检查是否有 pacman（Arch Linux）
	if _, err := exec.LookPath("pacman"); err == nil {
		// 检查当前文件是否由 pacman 安装（pacman -Qo 输出归属包）
		// #nosec G204 G702 - pacman 是系统命令，targetPath 经过验证
		cmd := exec.Command("pacman", "-Qo", targetPath)
		if err := cmd.Run(); err == nil {
			return InstallTypePacman
		}
	}

	return InstallTypeBinary
}

// buildPackageURL 按打包来源构建安装包下载地址。
// 命名与 .goreleaser.yaml 的 nfpms 模板一致（spec §3.2/§4.1）：deb / rpm 文件名
// 版本把 - 换成 .；apk 用 _rc1 / _pre20260101；pkg.tar.zst 用粘连形式。
func (u *Updater) buildPackageURL(version string, installType InstallType) string {
	arch := runtime.GOARCH
	switch installType {
	case InstallTypeDeb:
		return u.releaseDownloadURL(version, fmt.Sprintf("%s-%s-linux-%s.deb", types.ProjectName, debVersion(version), arch))
	case InstallTypeRpm:
		return u.releaseDownloadURL(version, fmt.Sprintf("%s-%s-linux-%s.rpm", types.ProjectName, debVersion(version), arch))
	case InstallTypeApk:
		return u.releaseDownloadURL(version, fmt.Sprintf("%s-%s-linux-%s.apk", types.ProjectName, apkVersion(version), arch))
	case InstallTypePacman:
		return u.releaseDownloadURL(version, fmt.Sprintf("%s-%s-linux-%s.pkg.tar.zst", types.ProjectName, pacmanVersion(version), arch))
	default:
		return u.releaseDownloadURL(version, fmt.Sprintf("%s-%s-linux-%s%s", types.ProjectName, rawVersion(version), arch, binaryExt()))
	}
}

// needElevation 检查是否需要提升权限
func needElevation(targetPath string) bool {
	// 检查文件是否可写
	// #nosec G304 G703 - targetPath 经过验证的系统路径
	if _, err := os.OpenFile(targetPath, os.O_WRONLY, 0); err != nil {
		return true
	}
	// 检查所在目录是否可写
	dir := filepath.Dir(targetPath)
	testFile := filepath.Join(dir, fmt.Sprintf(".write_test_%d", time.Now().UnixNano()))
	// #nosec G304 G703 - testFile 是程序内部生成的临时测试文件路径
	if f, err := os.Create(testFile); err != nil {
		return true
	} else {
		_ = f.Close()
		// #nosec G703 - testFile 是程序内部生成的临时测试文件路径
		_ = os.Remove(testFile)
	}
	return false
}

// updateWithElevation 使用提升的权限更新
func updateWithElevation(reader io.Reader, targetPath string) error {
	// 下载到临时文件
	tmpFile, err := os.CreateTemp("", "dtskills-update-*")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	fmt.Printf("下载位置: %s\n", tmpFile.Name())

	if _, err := io.Copy(tmpFile, reader); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("写入临时文件失败: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}

	// 设置执行权限
	// #nosec G302 - 需要 0755 执行权限用于可执行文件
	if err := os.Chmod(tmpFile.Name(), 0755); err != nil {
		return fmt.Errorf("设置权限失败: %w", err)
	}

	// 使用 sudo 替换系统文件
	fmt.Println("需要 sudo 权限来更新系统安装的二进制文件...")
	// #nosec G204 G702 - sudo cp 是系统命令，路径经过验证
	cmd := exec.Command("sudo", "cp", tmpFile.Name(), targetPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sudo 更新失败: %w", err)
	}
	return nil
}

// updateWithPackage 使用包管理器升级
func (u *Updater) updateWithPackage(targetPath string, installType InstallType) error {
	// 获取最新版本
	latestVersion, _, err := u.getLatestVersionAndCommit()
	if err != nil {
		return fmt.Errorf("获取最新版本失败: %w", err)
	}

	packageURL := u.buildPackageURL(latestVersion, installType)

	fmt.Printf("正在下载 %s 包...\n", map[InstallType]string{
		InstallTypeDeb:    "deb",
		InstallTypeRpm:    "rpm",
		InstallTypeApk:    "apk",
		InstallTypePacman: "pkg.tar.zst",
	}[installType])

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	req, err := u.newDownloadRequest(ctx, packageURL)
	if err != nil {
		return fmt.Errorf("创建下载请求失败: %w", err)
	}

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("下载包失败: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		if detail := responseErrorBody(resp); detail != "" {
			return fmt.Errorf("下载包失败，服务器返回: %d: %s", resp.StatusCode, detail)
		}
		return fmt.Errorf("下载包失败，服务器返回: %d", resp.StatusCode)
	}

	// 下载到临时文件
	tmpFile, err := os.CreateTemp("", "dtskills-update-*."+map[InstallType]string{
		InstallTypeDeb:    "deb",
		InstallTypeRpm:    "rpm",
		InstallTypeApk:    "apk",
		InstallTypePacman: "pkg.tar.zst",
	}[installType])
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	fmt.Printf("下载位置: %s\n", tmpFile.Name())

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("写入临时文件失败: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}

	// 根据安装类型使用不同的升级方式
	switch installType {
	case InstallTypeDeb:
		return updateDeb(tmpFile.Name())
	case InstallTypeRpm:
		return updateRpm(tmpFile.Name())
	case InstallTypeApk:
		return updateApk(tmpFile.Name())
	case InstallTypePacman:
		return updatePacman(tmpFile.Name())
	default:
		return fmt.Errorf("未知的安装类型")
	}
}

// updateDeb 使用 dpkg 升级 deb 包
func updateDeb(packagePath string) error {
	fmt.Println("检测到通过 deb 包安装，使用 dpkg 升级...")
	// #nosec G204 - sudo dpkg 是系统命令，packagePath 经过验证
	cmd := exec.Command("sudo", "dpkg", "-i", packagePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("dpkg 升级失败: %w", err)
	}
	return nil
}

// updateRpm 使用 rpm 升级 rpm 包
func updateRpm(packagePath string) error {
	fmt.Println("检测到通过 rpm 包安装，使用 rpm 升级...")
	// #nosec G204 - sudo rpm 是系统命令，packagePath 经过验证
	cmd := exec.Command("sudo", "rpm", "-U", packagePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rpm 升级失败: %w", err)
	}
	return nil
}

// updateApk 使用 apk 升级 apk 包（本地文件需 --allow-untrusted 跳过签名校验）
func updateApk(packagePath string) error {
	fmt.Println("检测到通过 apk 包安装，使用 apk 升级...")
	// #nosec G204 - sudo apk 是系统命令，packagePath 经过验证
	cmd := exec.Command("sudo", "apk", "add", "--allow-untrusted", packagePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("apk 升级失败: %w", err)
	}
	return nil
}

// updatePacman 使用 pacman 升级 pkg.tar.zst 包
func updatePacman(packagePath string) error {
	fmt.Println("检测到通过 pacman 包安装，使用 pacman 升级...")
	// #nosec G204 - sudo pacman 是系统命令，packagePath 经过验证
	cmd := exec.Command("sudo", "pacman", "-U", "--noconfirm", packagePath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pacman 升级失败: %w", err)
	}
	return nil
}
