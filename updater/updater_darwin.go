//go:build dtskills_release && darwin

package updater

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// binaryExt 返回二进制文件扩展名
func binaryExt() string {
	return ""
}

// archiveExt 返回压缩包扩展名（spec §4.2：darwin 归档是 .zip）
func archiveExt() string {
	return ".zip"
}

// updateWithPlatform macOS 平台特定的更新逻辑
func (u *Updater) updateWithPlatform(binaryURL, targetPath string) error {
	// macOS 使用标准二进制升级
	return u.updateBinary(binaryURL, targetPath)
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
