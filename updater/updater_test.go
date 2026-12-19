//go:build dtskills_release

package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestNew(t *testing.T) {
	tests := []struct {
		name           string
		currentVersion string
		currentCommit  string
		repoURL        string
		wantRepoURL    string
	}{
		{
			name:           "默认仓库地址",
			currentVersion: "v1.0.0",
			currentCommit:  "abc123",
			repoURL:        "",
			wantRepoURL:    "https://cnb.cool/dtapp/skills",
		},
		{
			name:           "自定义仓库地址",
			currentVersion: "v1.0.0",
			currentCommit:  "abc123",
			repoURL:        "https://example.com/repo",
			wantRepoURL:    "https://example.com/repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := New(tt.currentVersion, tt.currentCommit, tt.repoURL)
			if u.repoURL != tt.wantRepoURL {
				t.Errorf("New() repoURL = %v, want %v", u.repoURL, tt.wantRepoURL)
			}
			if u.currentVersion != tt.currentVersion {
				t.Errorf("New() currentVersion = %v, want %v", u.currentVersion, tt.currentVersion)
			}
		})
	}
}

func TestNewUsesBuildSource(t *testing.T) {
	oldBuildSource := BuildSource
	defer func() { BuildSource = oldBuildSource }()

	t.Run("github 构建使用 GitHub 文件", func(t *testing.T) {
		BuildSource = "github"
		u := New("v1.0.0", "abc123", "")
		if u.source != SourceGitHub {
			t.Fatalf("source = %v, want %v", u.source, SourceGitHub)
		}
		if u.repoURL != "https://github.com/dtapps/skills" {
			t.Errorf("repoURL = %v, want GitHub 仓库", u.repoURL)
		}
		want := "https://github.com/dtapps/skills/releases/download/v1.0.1/dtskills-darwin-arm64.zip"
		if got := u.releaseDownloadURL("v1.0.1", "dtskills-darwin-arm64.zip"); got != want {
			t.Errorf("releaseDownloadURL() = %v, want %v", got, want)
		}
	})

	t.Run("cnb 构建使用 CNB 文件", func(t *testing.T) {
		BuildSource = "cnb"
		u := New("v1.0.0", "abc123", "")
		if u.source != SourceCNB {
			t.Fatalf("source = %v, want %v", u.source, SourceCNB)
		}
		if u.repoURL != "https://cnb.cool/dtapp/skills" {
			t.Errorf("repoURL = %v, want CNB 仓库", u.repoURL)
		}
		want := "https://cnb.cool/dtapp/skills/-/releases/download/v1.0.1/dtskills-darwin-arm64.zip"
		if got := u.releaseDownloadURL("v1.0.1", "dtskills-darwin-arm64.zip"); got != want {
			t.Errorf("releaseDownloadURL() = %v, want %v", got, want)
		}
	})

	t.Run("显式 repo 覆盖打包来源", func(t *testing.T) {
		BuildSource = "github"
		u := New("v1.0.0", "abc123", "https://cnb.cool/dtapp/skills")
		if u.source != SourceCNB {
			t.Errorf("source = %v, want %v", u.source, SourceCNB)
		}
	})
}

func TestNewUsesBuildToken(t *testing.T) {
	oldBuildToken := BuildToken
	defer func() { BuildToken = oldBuildToken }()
	BuildToken = "test-token"

	u := New("v1.0.0", "abc123", "")
	if u.token != "test-token" {
		t.Errorf("token = %q, want %q", u.token, "test-token")
	}

	req, err := u.newRequest(context.Background(), http.MethodGet, "https://cnb.cool/dtapp/skills")
	if err != nil {
		t.Fatalf("newRequest() error: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
	}

	req, err = u.newRequest(context.Background(), http.MethodGet, "https://example.com")
	if err != nil {
		t.Fatalf("newRequest() error: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, CNB 令牌不能发给第三方地址", got)
	}
}

// TestCheckSemverComparison 核对 Check 的升级判定与 spec §7 一致：
// 只在候选版本严格高于当前版本时升级，不做降级，无效版本不参与判断。
func TestCheckSemverComparison(t *testing.T) {
	oldBuildSource, oldBuildToken, oldAPIBase := BuildSource, BuildToken, cnbAPIBaseURL
	defer func() {
		BuildSource = oldBuildSource
		BuildToken = oldBuildToken
		cnbAPIBaseURL = oldAPIBase
	}()
	BuildSource = "cnb"
	BuildToken = "test-token"

	// 直接 stub HTTP 传输层（Updater 用自己的 httpClient），避免为每个用例拼 release JSON：
	// 让 getLatestFromCNB 收到固定 tag（latestTag）的 release 列表。
	latestTag := ""
	u := New("", "", "https://cnb.cool/dtapp/skills")
	u.httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		asset := u.archiveFileName(latestTag)
		body := fmt.Sprintf(`[{"tag_name":%q,"tag_commitish":"deadbeef","assets":[{"name":%q}]}]`,
			latestTag, asset)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	})}

	tests := []struct {
		name       string
		current    string
		latest     string
		force      bool
		wantUpdate bool
	}{
		{name: "版本相同不升级", current: "v1.0.21", latest: "v1.0.21", wantUpdate: false},
		{name: "候选更低不降级", current: "v1.0.21", latest: "v1.0.20", wantUpdate: false},
		{name: "候选更高升级", current: "v1.0.20", latest: "v1.0.21", wantUpdate: true},
		{name: "正式版高于预发布", current: "v1.0.21-rc.1", latest: "v1.0.21", wantUpdate: true},
		{name: "时间戳版高于常规版本", current: "v1.2.3", latest: "v20260101123456", wantUpdate: true},
		{name: "缺省 minor 按 0 处理", current: "v1.0", latest: "v1.0.1", wantUpdate: true},
		{name: "force 强制升级", current: "v1.0.21", latest: "v1.0.21", force: true, wantUpdate: true},
		{name: "dev 允许升级", current: "dev", latest: "v1.0.21", wantUpdate: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			latestTag = tt.latest
			u.currentVersion = tt.current
			u.currentCommit = "deadbeef"
			hasUpdate, _, _, _, err := u.Check(tt.force)
			if err != nil {
				t.Fatalf("Check() error: %v", err)
			}
			if hasUpdate != tt.wantUpdate {
				t.Errorf("Check() hasUpdate = %v, want %v (current=%s latest=%s force=%v)",
					hasUpdate, tt.wantUpdate, tt.current, tt.latest, tt.force)
			}
		})
	}
}

func TestGetLatestFromCNBAPISkipsTagWithoutAsset(t *testing.T) {
	oldBuildSource, oldBuildToken, oldAPIBase := BuildSource, BuildToken, cnbAPIBaseURL
	defer func() {
		BuildSource = oldBuildSource
		BuildToken = oldBuildToken
		cnbAPIBaseURL = oldAPIBase
	}()
	BuildSource = "cnb"
	BuildToken = "test-token"

	// 资产名按 mock 里最新 release 的 tag 现拼（产物文件名带版本号）。
	asset := New("v1.0.20", "abc123", "https://cnb.cool/dtapp/skills").archiveFileName("v1.0.21-rc.1")
	const wantCommit = "8c1b8baf8d81b6f78607bb8c894dfaf34c2e96d9"

	mux := http.NewServeMux()
	mux.HandleFunc("/dtapp/skills/-/releases", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q, want Bearer test-token", got)
		}
		if got := r.Header.Get("Accept"); got != "application/vnd.cnb.api+json" {
			t.Errorf("Accept = %q, want application/vnd.cnb.api+json", got)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Errorf("page = %q, want 1", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "10" {
			t.Errorf("page_size = %q, want 10", got)
		}

		_, _ = fmt.Fprintf(w,
			`[{"tag_name":"v1.0.21","tag_commitish":"deadbeef","assets":[{"name":"other"}]},`+
				`{"tag_name":"v1.0.21-rc.1","tag_commitish":"%s","assets":[{"name":"%s"}]}]`,
			wantCommit, asset)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	cnbAPIBaseURL = srv.URL

	u := New("v1.0.20", "abc123", "https://cnb.cool/dtapp/skills")
	version, commit, err := u.getLatestFromCNB()
	if err != nil {
		t.Fatalf("getLatestFromCNB() error: %v", err)
	}
	if version != "v1.0.21-rc.1" {
		t.Errorf("version = %q, want v1.0.21-rc.1（不能被截成 v1.0.21）", version)
	}
	if commit != wantCommit {
		t.Errorf("commit = %q, want %q", commit, wantCommit)
	}
}

func TestGetLatestFromGitHubSkipsTagWithoutAsset(t *testing.T) {
	oldBuildSource, oldBuildToken, oldAPIBase := BuildSource, BuildToken, githubAPIBaseURL
	defer func() {
		BuildSource = oldBuildSource
		BuildToken = oldBuildToken
		githubAPIBaseURL = oldAPIBase
	}()
	BuildSource = "github"
	BuildToken = "cnb-token"

	// 资产名按 mock 里最新 release 的 tag 现拼（产物文件名带版本号）。
	asset := New("v1.0.20", "abc123", "https://github.com/dtapps/skills").archiveFileName("v1.0.21-rc.1")
	const wantCommit = "c1b2a3d4e5f60718293a4b5c6d7e8f9012345678"

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/dtapps/skills/releases", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("Authorization = %q, CNB 令牌不能发给 GitHub", got)
		}
		if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
			t.Errorf("Accept = %q, want application/vnd.github+json", got)
		}
		if got := r.Header.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
			t.Errorf("X-GitHub-Api-Version = %q, want 2022-11-28", got)
		}
		if got := r.URL.Query().Get("per_page"); got != "10" {
			t.Errorf("per_page = %q, want 10", got)
		}

		_, _ = fmt.Fprintf(w,
			`[{"tag_name":"v1.0.21","target_commitish":"master","assets":[{"name":"other"}]},`+
				`{"tag_name":"v1.0.21-rc.1","target_commitish":"%s","assets":[{"name":"%s"}]}]`,
			wantCommit, asset)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	githubAPIBaseURL = srv.URL

	u := New("v1.0.20", "abc123", "https://github.com/dtapps/skills")
	version, commit, err := u.getLatestVersionAndCommit()
	if err != nil {
		t.Fatalf("getLatestVersionAndCommit() error: %v", err)
	}
	if version != "v1.0.21-rc.1" {
		t.Errorf("version = %q, want v1.0.21-rc.1", version)
	}
	if commit != wantCommit {
		t.Errorf("commit = %q, want %q", commit, wantCommit)
	}
}

// TestPackageFileNameVersions 核对 apk / pkg.tar.zst 的文件名版本规则
// 与 spec §3.3 的取值表逐字一致。
func TestPackageFileNameVersions(t *testing.T) {
	tests := []struct {
		tag     string
		wantApk string
		wantPac string
	}{
		{"v1.2.3", "1.2.3", "1.2.3"},
		{"v1.2.3-rc.1", "1.2.3_rc1", "1.2.3rc1"},
		{"v1.2.3-beta.1", "1.2.3_beta1", "1.2.3beta1"},
		{"v1.2.3-alpha.1", "1.2.3_alpha1", "1.2.3alpha1"},
		{"v1.2.3-nightly.20260101", "1.2.3_pre20260101", "1.2.3nightly20260101"},
		{"v20260101123456", "20260101123456", "20260101123456"},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			if got := apkVersion(tt.tag); got != tt.wantApk {
				t.Errorf("apkVersion(%q) = %q, want %q", tt.tag, got, tt.wantApk)
			}
			if got := pacmanVersion(tt.tag); got != tt.wantPac {
				t.Errorf("pacmanVersion(%q) = %q, want %q", tt.tag, got, tt.wantPac)
			}
		})
	}
}

func TestGetCurrentVersion(t *testing.T) {
	u := New("v1.2.3", "abc123", "")
	if got := u.GetCurrentVersion(); got != "v1.2.3" {
		t.Errorf("GetCurrentVersion() = %v, want %v", got, "v1.2.3")
	}
}

func TestGetPlatformInfo(t *testing.T) {
	info := GetPlatformInfo()
	if info == "" {
		t.Error("GetPlatformInfo() returned empty string")
	}
	t.Logf("Platform info: %s", info)
}

func TestBuildDownloadURL(t *testing.T) {
	u := New("v1.0.0", "abc123", "https://cnb.cool/dtapp/skills")

	tests := []struct {
		name    string
		version string
		wantExt string
	}{
		{
			name:    "构建下载URL",
			version: "v1.0.1",
			wantExt: binaryExt(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := u.buildDownloadURL(tt.version)
			if url == "" {
				t.Error("buildDownloadURL() returned empty string")
			}
			t.Logf("Download URL: %s", url)
		})
	}
}

func TestBinaryExt(t *testing.T) {
	ext := binaryExt()
	t.Logf("Binary extension: %q", ext)

	// 根据平台验证扩展名
	switch ext {
	case "":
		t.Log("Platform: Linux or macOS")
	case ".exe":
		t.Log("Platform: Windows")
	default:
		t.Errorf("Unexpected binary extension: %q", ext)
	}
}

func TestExtractArchive(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 测试 tar.gz 解压（Linux/macOS）
	if archiveExt() == ".tar.gz" {
		testExtractTarGz(t, tmpDir)
	}

	// 测试 zip 解压（Windows）
	if archiveExt() == ".zip" {
		testExtractZip(t, tmpDir)
	}
}

func testExtractTarGz(t *testing.T, tmpDir string) {
	// 创建一个测试用的 tar.gz 文件
	archivePath := filepath.Join(tmpDir, "test.tar.gz")
	if err := createTestTarGz(archivePath); err != nil {
		t.Fatalf("创建测试 tar.gz 失败: %v", err)
	}

	// 测试解压
	extractedPath, err := extractArchive(archivePath, tmpDir, "testbin")
	if err != nil {
		t.Fatalf("解压 tar.gz 失败: %v", err)
	}

	// 验证文件存在
	if _, err := os.Stat(extractedPath); os.IsNotExist(err) {
		t.Errorf("解压后的文件不存在: %s", extractedPath)
	}

	t.Logf("Successfully extracted tar.gz to: %s", extractedPath)
}

func testExtractZip(t *testing.T, tmpDir string) {
	// 创建一个测试用的 zip 文件
	archivePath := filepath.Join(tmpDir, "test.zip")
	if err := createTestZip(archivePath); err != nil {
		t.Fatalf("创建测试 zip 失败: %v", err)
	}

	// 测试解压
	extractedPath, err := extractArchive(archivePath, tmpDir, "testbin.exe")
	if err != nil {
		t.Fatalf("解压 zip 失败: %v", err)
	}

	// 验证文件存在
	if _, err := os.Stat(extractedPath); os.IsNotExist(err) {
		t.Errorf("解压后的文件不存在: %s", extractedPath)
	}

	t.Logf("Successfully extracted zip to: %s", extractedPath)
}

// createTestTarGz 创建测试用的 tar.gz 文件
func createTestTarGz(archivePath string) error {
	// #nosec G304 - archivePath 是测试生成的临时文件路径，非用户输入
	file, err := os.Create(archivePath)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	gzWriter := gzip.NewWriter(file)
	defer func() {
		_ = gzWriter.Close()
	}()

	tarWriter := tar.NewWriter(gzWriter)
	defer func() {
		_ = tarWriter.Close()
	}()

	// 添加一个测试文件
	content := []byte("test binary content")
	header := &tar.Header{
		Name: "testbin",
		Mode: 0755,
		Size: int64(len(content)),
	}
	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}
	if _, err := tarWriter.Write(content); err != nil {
		return err
	}

	return nil
}

// createTestZip 创建测试用的 zip 文件
func createTestZip(archivePath string) error {
	// #nosec G304 - archivePath 是测试生成的临时文件路径，非用户输入
	file, err := os.Create(archivePath)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	zipWriter := zip.NewWriter(file)
	defer func() {
		_ = zipWriter.Close()
	}()

	// 添加一个测试文件
	content := []byte("test binary content")
	writer, err := zipWriter.CreateHeader(&zip.FileHeader{
		Name:   "testbin.exe",
		Method: zip.Deflate,
	})
	if err != nil {
		return err
	}
	if _, err := writer.Write(content); err != nil {
		return err
	}

	return nil
}

func TestDownloadRequestOmitsCNBToken(t *testing.T) {
	oldBuildToken := BuildToken
	defer func() { BuildToken = oldBuildToken }()
	BuildToken = "test-token"

	u := New("v1.0.0", "abc123", "")
	downloadURL := "https://cnb.cool/dtapp/skills/-/releases/download/v1.0.1/dtskills-darwin-arm64.zip"
	req, err := u.newDownloadRequest(context.Background(), downloadURL)
	if err != nil {
		t.Fatalf("newDownloadRequest() error: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "" {
		t.Errorf("Authorization = %q, CNB Release 附件不能携带令牌（会返回 400）", got)
	}
}

func TestUpdateBinaryDownloadSendsNoCNBToken(t *testing.T) {
	oldBuildToken := BuildToken
	defer func() { BuildToken = oldBuildToken }()
	BuildToken = "test-token"

	u := New("v1.0.0", "abc123", "")
	var gotAuth string
	u.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			gotAuth = req.Header.Get("Authorization")
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Body:       io.NopCloser(strings.NewReader(`{"message":"bad request"}`)),
				Header:     make(http.Header),
				Request:    req,
			}, nil
		}),
	}

	err := u.updateBinary("https://cnb.cool/dtapp/skills/-/releases/download/v1.0.1/dtskills-darwin-arm64.zip", filepath.Join(t.TempDir(), "dtskills"))
	if err == nil {
		t.Fatal("expected download error")
	}
	if gotAuth != "" {
		t.Errorf("下载附件时携带了 Authorization: %q", gotAuth)
	}
	if !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "bad request") {
		t.Errorf("error = %v, want status and body detail", err)
	}
}

func TestLiveReleaseAssetDownload(t *testing.T) {
	if os.Getenv("DTSKILLS_LIVE_DOWNLOAD") != "1" {
		t.Skip("set DTSKILLS_LIVE_DOWNLOAD=1 to hit cnb.cool")
	}
	u := New("v1.0.0", "abc123", "")
	archiveURL := "https://cnb.cool/dtapp/skills/-/releases/download/v1.0.21-rc.4/dtskills-darwin-arm64.zip"
	req, err := u.newDownloadRequest(context.Background(), archiveURL)
	if err != nil {
		t.Fatalf("newDownloadRequest() error: %v", err)
	}
	resp, err := u.httpClient.Do(req)
	if err != nil {
		t.Fatalf("download error: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}
