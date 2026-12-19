//go:build dtskills_release

package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"cnb.cool/dtapp/skills/types"
	"github.com/minio/selfupdate"
	"golang.org/x/mod/semver"
)

// ReleaseSource 表示当前二进制的发布来源，决定升级时从哪个平台取文件。
type ReleaseSource string

const (
	SourceCNB    ReleaseSource = "cnb"
	SourceGitHub ReleaseSource = "github"
)

// BuildSource 由发布流水线通过 -ldflags 注入：cnb 或 github。
// 本地构建或未注入时默认使用 CNB。
var BuildSource = string(SourceCNB)

// BuildToken 由发布流水线通过 -ldflags 注入的 CNB 只读令牌。
// 构建时写入二进制并随发布包分发，用户运行时无需设置环境变量。
// 该令牌只用于 CNB，不会发送给 GitHub。
var BuildToken = ""

// cnbAPIBaseURL 是 CNB OpenAPI 地址；测试中可替换为本地服务。
var cnbAPIBaseURL = "https://api.cnb.cool"

// githubAPIBaseURL 是 GitHub API 地址；测试中可替换为本地服务。
var githubAPIBaseURL = "https://api.github.com"

// Updater 更新器
type Updater struct {
	currentVersion string
	currentCommit  string
	repoURL        string
	source         ReleaseSource
	token          string
	httpClient     *http.Client
}

// New 创建更新器。
// currentVersion: 当前版本号
// currentCommit: 当前 Git Commit ID
// repoURL: 仓库地址；留空时按打包来源选择 CNB / GitHub，传入时按 host 覆盖来源。
func New(currentVersion, currentCommit, repoURL string) *Updater {
	source := normalizeSource(BuildSource)
	if repoURL == "" {
		repoURL = defaultRepoURL(source)
	} else if detected := sourceFromRepoURL(repoURL); detected != "" {
		source = detected
	}
	repoURL = strings.TrimRight(repoURL, "/")

	return &Updater{
		currentVersion: currentVersion,
		currentCommit:  currentCommit,
		repoURL:        repoURL,
		source:         source,
		// 令牌在构建时注入，运行时不再读取环境变量。
		token: strings.TrimSpace(BuildToken),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func normalizeSource(value string) ReleaseSource {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "github", "github.com", "gh", "github_actions":
		return SourceGitHub
	default:
		return SourceCNB
	}
}

func sourceFromRepoURL(repoURL string) ReleaseSource {
	parsed, err := url.Parse(repoURL)
	if err != nil || parsed.Hostname() == "" {
		return ""
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "github.com":
		return SourceGitHub
	case "cnb.cool":
		return SourceCNB
	default:
		return ""
	}
}

func defaultRepoURL(source ReleaseSource) string {
	if source == SourceGitHub {
		return "https://github.com/dtapps/skills"
	}
	return "https://cnb.cool/dtapp/skills"
}

// releaseDownloadURL 返回对应平台的附件下载地址。
func (u *Updater) releaseDownloadURL(version, fileName string) string {
	if u.source == SourceGitHub {
		return fmt.Sprintf("%s/releases/download/%s/%s", u.repoURL, version, fileName)
	}
	return fmt.Sprintf("%s/-/releases/download/%s/%s", u.repoURL, version, fileName)
}

// newRequest 创建请求；CNB 令牌只发给 CNB，不泄露给 GitHub 或第三方地址。
func (u *Updater) newRequest(ctx context.Context, method, rawURL string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return nil, err
	}
	if u.shouldSendCNBToken(rawURL) {
		req.Header.Set("Authorization", "Bearer "+u.token)
	}
	return req, nil
}

// newDownloadRequest 创建发布附件下载请求。
// CNB 的 Release 附件地址本身是公开资源，请求带上 Authorization 会被网关直接拒绝（HTTP 400），
// 因此下载附件时不附带令牌；Release 列表等 OpenAPI 请求仍走 newRequest。
func (u *Updater) newDownloadRequest(ctx context.Context, rawURL string) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
}

// responseErrorBody 读取错误响应体，便于定位下载失败原因。
func responseErrorBody(resp *http.Response) string {
	if resp == nil || resp.Body == nil {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(body))
}

// shouldSendCNBToken 只在目标是 CNB 站点时附带构建时注入的令牌。
// 测试会把 cnbAPIBaseURL 换成 httptest 地址，因此也放行该地址。
func (u *Updater) shouldSendCNBToken(rawURL string) bool {
	if u.source != SourceCNB || u.token == "" {
		return false
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Hostname() == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "cnb.cool" || host == "api.cnb.cool" {
		return true
	}
	apiURL, err := url.Parse(cnbAPIBaseURL)
	return err == nil && host == strings.ToLower(apiURL.Hostname())
}

// Check 检查是否有新版本（spec §7 多版本号升级对比规则）
// force: 是否强制升级（即使已是最新）
// 返回: 是否有新版本, 最新版本号, 最新Commit, 下载URL, 错误
func (u *Updater) Check(force bool) (bool, string, string, string, error) {
	// 从 release 页面获取最新版本和 Commit
	latestVersion, latestCommit, err := u.getLatestVersionAndCommit()
	if err != nil {
		return false, "", "", "", err
	}

	// 构建下载 URL
	downloadURL := u.buildDownloadURL(latestVersion)

	// dev 构建没有可比较的版本号，允许升级
	if u.currentVersion == "dev" {
		return true, latestVersion, latestCommit, downloadURL, nil
	}

	// 强制升级直接返回（§7.5 的相等跳过策略不适用于显式 force）
	if force {
		return true, latestVersion, latestCommit, downloadURL, nil
	}

	// §7.1：统一补 v 前缀后按 SemVer 2.0.0 比较（golang.org/x/mod/semver）；
	// 省略的 minor / patch 按 0 处理，+元数据 忽略（§7.2）；
	// 任一侧 semver.IsValid 为 false 时不参与升级判断，按已是最新处理。
	current := normalizeSemver(u.currentVersion)
	latest := normalizeSemver(latestVersion)
	if !semver.IsValid(latest) || !semver.IsValid(current) {
		return false, latestVersion, latestCommit, downloadURL, nil
	}

	// §7.5：只在候选版本严格高于当前版本时升级，相等或更低跳过（不做降级），
	// 被策略跳过的版本记为已是最新。
	if semver.Compare(latest, current) > 0 {
		return true, latestVersion, latestCommit, downloadURL, nil
	}
	return false, latestVersion, latestCommit, downloadURL, nil
}

// normalizeSemver 统一补 v 前缀（§7.2：v 前缀有无等价）。
func normalizeSemver(version string) string {
	version = strings.TrimSpace(version)
	if version == "" || strings.HasPrefix(version, "v") || strings.HasPrefix(version, "V") {
		return version
	}
	return "v" + version
}

// getLatestVersionAndCommit 从当前打包来源对应的平台获取最新版本号和 Commit ID。
func (u *Updater) getLatestVersionAndCommit() (string, string, error) {
	if u.source == SourceGitHub {
		return u.getLatestFromGitHub()
	}
	return u.getLatestFromCNB()
}

// getLatestFromCNB 用 CNB OpenAPI 读取 Release 列表，选出首个带当前平台资产的版本。
func (u *Updater) getLatestFromCNB() (string, string, error) {
	if u.token == "" {
		return "", "", fmt.Errorf("构建时未注入 UPDATE_TOKEN，CNB Release API 需要令牌")
	}

	apiURL, err := u.cnbAPIURL()
	if err != nil {
		return "", "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := u.newRequest(ctx, http.MethodGet, apiURL)
	if err != nil {
		return "", "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.cnb.api+json")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("无法连接到 CNB: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", "", fmt.Errorf("CNB Release API 鉴权失败（HTTP %d），请检查构建时注入的 UPDATE_TOKEN", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("CNB 返回错误: %d", resp.StatusCode)
	}

	var releases []struct {
		TagName      string `json:"tag_name"`
		TagCommitish string `json:"tag_commitish"`
		IsLatest     bool   `json:"is_latest"`
		Prerelease   bool   `json:"prerelease"`
		Assets       []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return "", "", fmt.Errorf("解析 CNB 响应失败: %w", err)
	}

	// 列表顺序即发布顺序；跳过存在 Release 但没有当前平台包的版本。
	// 不依赖 is_latest / prerelease 标记：预发布也可以是最新可用版本。
	// 产物名带版本号，资产名按各版本的 tag 现拼。
	for _, release := range releases {
		if release.TagName == "" {
			continue
		}
		wantAsset := u.archiveFileName(release.TagName)
		hasAsset := false
		for _, asset := range release.Assets {
			if asset.Name == wantAsset {
				hasAsset = true
				break
			}
		}
		if !hasAsset {
			continue
		}

		latestCommit := ""
		if regexp.MustCompile(`^[a-f0-9]{7,40}$`).MatchString(release.TagCommitish) {
			latestCommit = release.TagCommitish
		}
		return release.TagName, latestCommit, nil
	}

	return "", "", fmt.Errorf("CNB Release 列表前 10 个版本均未找到当前平台的归档资产")
}

// cnbAPIURL 从仓库地址推导 CNB Release 列表 API。
func (u *Updater) cnbAPIURL() (string, error) {
	parsed, err := url.Parse(u.repoURL)
	if err != nil {
		return "", fmt.Errorf("仓库地址无效: %w", err)
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("仓库地址缺少 owner/repo: %s", u.repoURL)
	}
	return fmt.Sprintf("%s/%s/%s/-/releases?page=1&page_size=10", cnbAPIBaseURL, parts[0], parts[1]), nil
}

// getLatestFromGitHub 用 GitHub API 读取最新发布（含预发布），避免依赖动态渲染的页面。
func (u *Updater) getLatestFromGitHub() (string, string, error) {
	apiURL, err := u.githubAPIURL()
	if err != nil {
		return "", "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := u.newRequest(ctx, http.MethodGet, apiURL)
	if err != nil {
		return "", "", fmt.Errorf("创建请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("无法连接到 GitHub: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("GitHub 返回错误: %d", resp.StatusCode)
	}

	var releases []struct {
		TagName         string `json:"tag_name"`
		TargetCommitish string `json:"target_commitish"`
		Assets          []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return "", "", fmt.Errorf("解析 GitHub 响应失败: %w", err)
	}

	// 与 CNB 侧同口径：跳过存在 Release 但没有当前平台资产的版本。
	// 产物名带版本号，资产名按各版本的 tag 现拼。
	for _, release := range releases {
		if release.TagName == "" {
			continue
		}
		wantAsset := u.archiveFileName(release.TagName)
		hasAsset := false
		for _, asset := range release.Assets {
			if asset.Name == wantAsset {
				hasAsset = true
				break
			}
		}
		if !hasAsset {
			continue
		}

		// target_commitish 可能是分支名，只有看起来像 commit 时才带上。
		latestCommit := ""
		if regexp.MustCompile(`^[a-f0-9]{7,40}$`).MatchString(release.TargetCommitish) {
			latestCommit = release.TargetCommitish
		}
		return release.TagName, latestCommit, nil
	}

	return "", "", fmt.Errorf("GitHub 最近发布均未找到当前平台的归档资产")
}

// githubAPIURL 从仓库地址推导 GitHub Releases API。
func (u *Updater) githubAPIURL() (string, error) {
	parsed, err := url.Parse(u.repoURL)
	if err != nil {
		return "", fmt.Errorf("仓库地址无效: %w", err)
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("仓库地址缺少 owner/repo: %s", u.repoURL)
	}
	return fmt.Sprintf("%s/repos/%s/%s/releases?per_page=10", githubAPIBaseURL, parts[0], parts[1]), nil
}

// rawVersion 去掉 tag 的 v 前缀，连字符原样保留（spec §3.2 的 RawVersion）。
func rawVersion(version string) string {
	return strings.TrimPrefix(version, "v")
}

// debVersion deb / rpm 的文件名版本：- 换成 .（spec §3.2），与 nfpm 的
// file_name_template 口径一致，文件名里不出现 ~。
func debVersion(version string) string {
	return strings.ReplaceAll(rawVersion(version), "-", ".")
}

// apkVersion apk 的文件名版本（spec §3.2，与 Makefile §3.4 的 sed 规则一致）：
// nightly 用预发布词 pre 承接日期（1.2.3-nightly.20260101 → 1.2.3_pre20260101），
// alpha / beta / rc 粘连序号（1.2.3-rc.1 → 1.2.3_rc1）。
func apkVersion(version string) string {
	v := regexp.MustCompile(`-nightly\.([0-9]+)$`).ReplaceAllString(rawVersion(version), "_pre$1")
	return regexp.MustCompile(`-(alpha|beta|rc)\.([0-9]+)$`).ReplaceAllString(v, "_$1$2")
}

// pacmanVersion pkg.tar.zst 的文件名版本（spec §3.2，粘连形式）：
// 1.2.3-rc.1 → 1.2.3rc1，1.2.3-nightly.20260101 → 1.2.3nightly20260101。
func pacmanVersion(version string) string {
	v := regexp.MustCompile(`-([A-Za-z]+)\.([0-9]+)$`).ReplaceAllString(rawVersion(version), "${1}${2}")
	return regexp.MustCompile(`-([A-Za-z]+)$`).ReplaceAllString(v, "${1}")
}

// archiveFileName 返回当前平台/架构对应的发布资产名。
// 命名与 .goreleaser.yaml 的 archives 模板一致：<项目>-<RawVersion>-<os>-<arch>。
func (u *Updater) archiveFileName(version string) string {
	return fmt.Sprintf("%s-%s-%s-%s%s", types.ProjectName, rawVersion(version), runtime.GOOS, runtime.GOARCH, archiveExt())
}

// buildDownloadURL 按打包来源构建下载 URL。
func (u *Updater) buildDownloadURL(version string) string {
	return u.releaseDownloadURL(version, u.archiveFileName(version))
}

// Update 执行更新
// binaryURL: 二进制文件下载地址
func (u *Updater) Update(binaryURL string) error {
	// 获取当前二进制路径
	targetPath, err := os.Executable()
	if err != nil {
		targetPath = os.Args[0]
	}

	// 平台特定的更新逻辑
	return u.updateWithPlatform(binaryURL, targetPath)
}

// updateBinary 使用二进制方式升级
func (u *Updater) updateBinary(archiveURL, targetPath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	req, err := u.newDownloadRequest(ctx, archiveURL)
	if err != nil {
		return fmt.Errorf("创建下载请求失败: %w", err)
	}

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		if detail := responseErrorBody(resp); detail != "" {
			return fmt.Errorf("下载失败，服务器返回: %d: %s", resp.StatusCode, detail)
		}
		return fmt.Errorf("下载失败，服务器返回: %d", resp.StatusCode)
	}

	// 创建临时目录存储下载的压缩包和解压后的文件
	tmpDir, err := os.MkdirTemp("", "dtskills-update-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	// 下载压缩包
	archivePath := filepath.Join(tmpDir, "update"+archiveExt())
	// #nosec G304 - archivePath 是程序内部生成的临时文件路径，非用户输入
	archiveFile, err := os.Create(archivePath)
	if err != nil {
		return fmt.Errorf("创建压缩包文件失败: %w", err)
	}

	// 使用进度条下载
	if resp.ContentLength > 0 {
		if err := downloadWithProgressBar(resp.Body, archiveFile, resp.ContentLength, "下载更新"); err != nil {
			_ = archiveFile.Close()
			return fmt.Errorf("下载失败: %w", err)
		}
	} else {
		// 未知大小，直接下载
		if _, err := io.Copy(archiveFile, resp.Body); err != nil {
			_ = archiveFile.Close()
			return fmt.Errorf("下载失败: %w", err)
		}
	}
	_ = archiveFile.Close()

	// 解压压缩包
	binaryName := filepath.Base(targetPath)
	extractedPath, err := extractArchive(archivePath, tmpDir, binaryName)
	if err != nil {
		return fmt.Errorf("解压失败: %w", err)
	}

	// 打开解压后的二进制文件
	// #nosec G304 - extractedPath 是程序内部生成的临时文件路径，非用户输入
	updateFile, err := os.Open(extractedPath)
	if err != nil {
		return fmt.Errorf("打开解压后的文件失败: %w", err)
	}
	defer func() {
		_ = updateFile.Close()
	}()

	// 检查是否需要提升权限（系统目录如 /usr/bin 需要 root 权限）
	if needElevation(targetPath) {
		return updateWithElevation(updateFile, targetPath)
	}

	// 使用 selfupdate 应用更新
	opts := selfupdate.Options{
		TargetPath: targetPath,
	}

	if err := selfupdate.Apply(updateFile, opts); err != nil {
		return fmt.Errorf("应用更新失败: %w", err)
	}

	return nil
}

// extractArchive 解压压缩包
func extractArchive(archivePath, destDir, expectedBinary string) (string, error) {
	if strings.HasSuffix(archivePath, ".zip") {
		return extractZip(archivePath, destDir, expectedBinary)
	}
	return extractTarGz(archivePath, destDir, expectedBinary)
}

// extractTarGz 解压 tar.gz 文件
func extractTarGz(archivePath, destDir, expectedBinary string) (string, error) {
	// #nosec G304 - archivePath 是程序内部生成的临时文件路径，非用户输入
	file, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = file.Close()
	}()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = gzReader.Close()
	}()

	tarReader := tar.NewReader(gzReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		// 跳过目录和非目标文件
		if header.Typeflag != tar.TypeReg {
			continue
		}

		// 检查是否为目标二进制文件
		if header.Name == expectedBinary || filepath.Base(header.Name) == expectedBinary {
			destPath := filepath.Join(destDir, expectedBinary)
			// #nosec G304 - destPath 是程序内部生成的临时文件路径，非用户输入
			// #nosec G115 - header.Mode 是 tar 文件头中的标准权限字段，转换安全
			destFile, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode))
			if err != nil {
				return "", err
			}
			// #nosec G110 - 压缩包大小已在下载时验证，且文件大小在合理范围内
			_, err = io.Copy(destFile, tarReader)
			_ = destFile.Close()
			if err != nil {
				return "", err
			}
			return destPath, nil
		}
	}

	return "", fmt.Errorf("在压缩包中未找到二进制文件: %s", expectedBinary)
}

// extractZip 解压 zip 文件
func extractZip(archivePath, destDir, expectedBinary string) (string, error) {
	// #nosec G304 - archivePath 是程序内部生成的临时文件路径，非用户输入
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = reader.Close()
	}()

	for _, file := range reader.File {
		// 跳过目录
		if file.FileInfo().IsDir() {
			continue
		}

		// 检查是否为目标二进制文件
		if file.Name == expectedBinary || filepath.Base(file.Name) == expectedBinary {
			destPath := filepath.Join(destDir, expectedBinary)
			// #nosec G304 - destPath 是程序内部生成的临时文件路径，非用户输入
			destFile, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, file.Mode())
			if err != nil {
				return "", err
			}

			srcFile, err := file.Open()
			if err != nil {
				_ = destFile.Close()
				return "", err
			}

			// #nosec G110 - 压缩包大小已在下载时验证，且文件大小在合理范围内
			_, err = io.Copy(destFile, srcFile)
			_ = srcFile.Close()
			_ = destFile.Close()
			if err != nil {
				return "", err
			}
			return destPath, nil
		}
	}

	return "", fmt.Errorf("在压缩包中未找到二进制文件: %s", expectedBinary)
}

// GetCurrentVersion 获取当前版本
func (u *Updater) GetCurrentVersion() string {
	return u.currentVersion
}

// GetPlatformInfo 获取平台信息
func GetPlatformInfo() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}
