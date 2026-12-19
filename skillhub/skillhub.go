//go:build dtskills_skillhub

package skillhub

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"cnb.cool/dtapp/skills/ui"
)

const (
	DefaultAPIURL = "https://api.skillhub.cn"
	DefaultUserID = "user_9ffb774f"

	// 解压限制：单个文件与整包解压后的总量，避免压缩炸弹。
	maxExtractFileSize  = int64(64 << 20)
	maxExtractTotalSize = int64(512 << 20)
)

var (
	apiBaseURL  = DefaultAPIURL
	validID     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	maxJSONSize = int64(32 << 20)
	maxZipSize  = int64(200 << 20)
)

type Namespace struct {
	Handle        string `json:"handle"`
	PublicSlug    string `json:"publicSlug"`
	DisplayName   string `json:"displayName"`
	CanonicalName string `json:"canonicalName"`
}

type Skill struct {
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	DescriptionZH string    `json:"description_zh"`
	Version       string    `json:"version"`
	Downloads     int       `json:"downloads"`
	Namespace     Namespace `json:"namespace"`
}

func (s Skill) Display() string {
	name := strings.TrimSpace(s.Name)
	if name == "" {
		name = s.Slug
	}
	desc := strings.TrimSpace(s.DescriptionZH)
	if desc == "" {
		desc = strings.TrimSpace(s.Description)
	}
	desc = strings.Join(strings.Fields(desc), " ")
	runes := []rune(desc)
	if len(runes) > 60 {
		desc = string(runes[:60]) + "…"
	}
	if desc == "" {
		return fmt.Sprintf("%s  %s  v%s  %d 次下载", name, s.Slug, s.Version, s.Downloads)
	}
	return fmt.Sprintf("%s  %s  v%s  %d 次下载  %s", name, s.Slug, s.Version, s.Downloads, desc)
}

type Ref struct {
	UserID    string
	Namespace string
	Slug      string
}

func ParseRef(raw string) (Ref, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Ref{UserID: DefaultUserID}, nil
	}

	if strings.HasPrefix(raw, "@") {
		parts := strings.Split(strings.TrimPrefix(raw, "@"), "/")
		if len(parts) != 2 || !validID.MatchString(parts[0]) || !validID.MatchString(parts[1]) {
			return Ref{}, fmt.Errorf("技能地址无效: %s", raw)
		}
		return Ref{Namespace: parts[0], Slug: parts[1]}, nil
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return Ref{}, fmt.Errorf("技能地址无效: %w", err)
	}
	host := strings.ToLower(parsed.Hostname())
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")

	if host == "skillhub.cn" || host == "www.skillhub.cn" {
		if len(parts) >= 2 && (parts[0] == "user" || parts[0] == "users") {
			if !validID.MatchString(parts[1]) {
				return Ref{}, fmt.Errorf("用户地址无效: %s", raw)
			}
			return Ref{UserID: parts[1]}, nil
		}
		if len(parts) >= 2 && parts[0] == "skills" {
			if len(parts) >= 3 {
				if !validID.MatchString(parts[1]) || !validID.MatchString(parts[2]) {
					return Ref{}, fmt.Errorf("技能地址无效: %s", raw)
				}
				return Ref{Namespace: parts[1], Slug: parts[2]}, nil
			}
			if !validID.MatchString(parts[1]) {
				return Ref{}, fmt.Errorf("技能地址无效: %s", raw)
			}
			return Ref{Slug: parts[1]}, nil
		}
		// 技能详情页形式：https://skillhub.cn/<handle>/<slug>
		if len(parts) == 2 && validID.MatchString(parts[0]) && validID.MatchString(parts[1]) {
			return Ref{Namespace: parts[0], Slug: parts[1]}, nil
		}
		return Ref{}, fmt.Errorf("无法识别的 SkillHub 地址: %s", raw)
	}

	if len(parts) >= 2 && (parts[0] == "user" || parts[0] == "users") {
		if !validID.MatchString(parts[1]) {
			return Ref{}, fmt.Errorf("用户地址无效: %s", raw)
		}
		return Ref{UserID: parts[1]}, nil
	}
	if len(parts) >= 3 && parts[0] == "skills" {
		if !validID.MatchString(parts[1]) || !validID.MatchString(parts[2]) {
			return Ref{}, fmt.Errorf("技能地址无效: %s", raw)
		}
		return Ref{Namespace: parts[1], Slug: parts[2]}, nil
	}
	// 站点技能页形式：<handle>/<slug> 或 /skills/<slug>。
	if len(parts) == 2 && validID.MatchString(parts[0]) && validID.MatchString(parts[1]) {
		return Ref{Namespace: parts[0], Slug: parts[1]}, nil
	}
	if len(parts) == 2 && parts[0] == "skills" && validID.MatchString(parts[1]) {
		return Ref{Slug: parts[1]}, nil
	}
	if strings.HasPrefix(raw, "user_") {
		if !validID.MatchString(raw) {
			return Ref{}, fmt.Errorf("用户地址无效: %s", raw)
		}
		return Ref{UserID: raw}, nil
	}
	if !validID.MatchString(raw) {
		return Ref{}, fmt.Errorf("技能地址无效: %s", raw)
	}
	return Ref{Slug: raw}, nil
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient() *Client {
	return newClient(apiBaseURL)
}

func newClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *Client) ResolveSkills(ctx context.Context, ref Ref) ([]Skill, error) {
	if ref.UserID != "" {
		return c.UserSkills(ctx, ref.UserID)
	}
	if ref.Slug == "" {
		return nil, fmt.Errorf("未提供技能地址")
	}
	skills, err := c.SearchSlug(ctx, ref.Slug)
	if err != nil {
		return nil, err
	}
	if ref.Namespace == "" {
		return skills, nil
	}
	filtered := make([]Skill, 0, len(skills))
	for _, skill := range skills {
		if strings.EqualFold(skill.Namespace.Handle, ref.Namespace) ||
			strings.EqualFold(skill.Namespace.PublicSlug, ref.Namespace) {
			filtered = append(filtered, skill)
		}
	}
	if len(filtered) == 0 {
		return nil, fmt.Errorf("未找到 SkillHub 技能: @%s/%s", ref.Namespace, ref.Slug)
	}
	return filtered, nil
}

func (c *Client) UserSkills(ctx context.Context, userID string) ([]Skill, error) {
	const pageSize = 100
	skills := make([]Skill, 0, pageSize)
	for page := 1; ; page++ {
		var resp struct {
			Count  int     `json:"count"`
			Skills []Skill `json:"skills"`
		}
		query := url.Values{}
		query.Set("page", strconv.Itoa(page))
		query.Set("pageSize", strconv.Itoa(pageSize))
		query.Set("sortBy", "downloads")
		rawURL := fmt.Sprintf("%s/api/v1/users/%s/skills?%s", c.baseURL, url.PathEscape(userID), query.Encode())
		body, err := c.get(ctx, rawURL, "application/json", maxJSONSize)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("解析 SkillHub 响应失败: %w", err)
		}
		skills = append(skills, resp.Skills...)
		if len(resp.Skills) < pageSize || len(skills) >= resp.Count {
			break
		}
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("用户 %s 下没有可用技能", userID)
	}
	return skills, nil
}

func (c *Client) SearchSlug(ctx context.Context, slug string) ([]Skill, error) {
	skills, err := c.search(ctx, "slug", slug)
	if err != nil {
		return nil, err
	}
	if len(skills) > 0 {
		return skills, nil
	}
	return c.search(ctx, "keyword", slug)
}

func (c *Client) search(ctx context.Context, field, value string) ([]Skill, error) {
	query := url.Values{}
	query.Set(field, value)
	query.Set("pageSize", "100")
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Skills []Skill `json:"skills"`
		} `json:"data"`
	}
	rawURL := fmt.Sprintf("%s/api/skills?%s", c.baseURL, query.Encode())
	body, err := c.get(ctx, rawURL, "application/json", maxJSONSize)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("解析 SkillHub 响应失败: %w", err)
	}
	if resp.Code != 0 {
		return nil, fmt.Errorf("SkillHub 返回错误: %s", resp.Message)
	}
	return resp.Data.Skills, nil
}

func (c *Client) Download(ctx context.Context, slug string) ([]byte, error) {
	query := url.Values{}
	query.Set("slug", slug)
	rawURL := fmt.Sprintf("%s/api/v1/download?%s", c.baseURL, query.Encode())
	return c.get(ctx, rawURL, "*/*", maxZipSize)
}

func (c *Client) get(ctx context.Context, rawURL, accept string, limit int64) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", accept)
		req.Header.Set("User-Agent", "dtskills-skillhub")

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if err := backoff(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if int64(len(body)) > limit {
			return nil, fmt.Errorf("SkillHub 响应过大")
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			lastErr = fmt.Errorf("SkillHub 返回 HTTP %d", resp.StatusCode)
			if err := backoff(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}
		if resp.StatusCode != http.StatusOK {
			msg := strings.TrimSpace(string(body))
			if msg == "" {
				msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
			return nil, fmt.Errorf("SkillHub 返回错误: %s", msg)
		}
		return body, nil
	}
	return nil, lastErr
}

func backoff(ctx context.Context, attempt int) error {
	timer := time.NewTimer(time.Duration(attempt+1) * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type target struct {
	Value string
	Name  string
	Dirs  []string // 相对于用户主目录的路径片段
}

// 各客户端的用户级（全局）技能目录，均以用户主目录为基准，
// macOS / Linux 与 Windows 由 os.UserHomeDir + filepath.Join 自动适配。
var targets = []target{
	{Value: "trae", Name: "TRAE IDE（国际版）", Dirs: []string{".trae", "skills"}},
	{Value: "trae-cn", Name: "TRAE 国内版 / TraeCN", Dirs: []string{".trae-cn", "skills"}},
	{Value: "traecli", Name: "TRAE CLI", Dirs: []string{".traecli", "skills"}},
	{Value: "qoder", Name: "Qoder", Dirs: []string{".qoder", "skills"}},
	{Value: "qoder-cn", Name: "Qoder 国内版 / Qoder CN", Dirs: []string{".qoder-cn", "skills"}},
	{Value: "qoderwork", Name: "QoderWork", Dirs: []string{".qoderwork", "skills"}},
	{Value: "codebuddy", Name: "CodeBuddy", Dirs: []string{".codebuddy", "skills"}},
	{Value: "workbuddy", Name: "WorkBuddy 国内版", Dirs: []string{".workbuddy", "skills"}},
	{Value: "workbuddy-ai", Name: "WorkBuddy 国际版", Dirs: []string{".workbuddy-ai", "skills"}},
	{Value: "claude", Name: "Claude Code", Dirs: []string{".claude", "skills"}},
	{Value: "cursor", Name: "Cursor", Dirs: []string{".cursor", "skills"}},
	{Value: "windsurf", Name: "Windsurf", Dirs: []string{".codeium", "windsurf", "skills"}},
	{Value: "codex", Name: "Codex", Dirs: []string{".agents", "skills"}},
	{Value: "gemini", Name: "Gemini CLI", Dirs: []string{".gemini", "skills"}},
	{Value: "antigravity", Name: "Google Antigravity", Dirs: []string{".gemini", "config", "skills"}},
	{Value: "copilot", Name: "GitHub Copilot CLI", Dirs: []string{".copilot", "skills"}},
	{Value: "qwen", Name: "Qwen Code", Dirs: []string{".qwen", "skills"}},
	{Value: "openclaw", Name: "OpenClaw", Dirs: []string{".openclaw", "skills"}},
	{Value: "zcode", Name: "ZCode", Dirs: []string{".zcode", "skills"}},
	{Value: "opencode", Name: "OpenCode", Dirs: []string{".config", "opencode", "skills"}},
	{Value: "roocode", Name: "Roo Code", Dirs: []string{".roo", "skills"}},
	{Value: "kilocode", Name: "Kilo Code", Dirs: []string{".kilocode", "skills"}},
	{Value: "kiro", Name: "Kiro", Dirs: []string{".kiro", "skills"}},
	{Value: "goose", Name: "Goose", Dirs: []string{".config", "goose", "skills"}},
	{Value: "crush", Name: "Crush", Dirs: []string{".config", "crush", "skills"}},
	{Value: "amp", Name: "Amp", Dirs: []string{".config", "agents", "skills"}},
	{Value: "droid", Name: "Factory Droid", Dirs: []string{".factory", "skills"}},
	{Value: "continue", Name: "Continue", Dirs: []string{".continue", "skills"}},
	{Value: "devin", Name: "Devin", Dirs: []string{".config", "devin", "skills"}},
	{Value: "openhands", Name: "OpenHands", Dirs: []string{".openhands", "skills"}},
	{Value: "augment", Name: "Augment", Dirs: []string{".augment", "skills"}},
	{Value: "junie", Name: "Junie", Dirs: []string{".junie", "skills"}},
	{Value: "lingma", Name: "通义灵码 Lingma", Dirs: []string{".lingma", "skills"}},
	{Value: "iflow", Name: "iFlow CLI", Dirs: []string{".iflow", "skills"}},
	{Value: "mimocode", Name: "小米 MiMo Code", Dirs: []string{".config", "mimocode", "skills"}},
	{Value: "kimi", Name: "Kimi Code CLI", Dirs: []string{".kimi-code", "skills"}},
	{Value: "minimax", Name: "MiniMax Code", Dirs: []string{".minimax", "skills"}},
	{Value: "comate", Name: "百度文心快码 Comate", Dirs: []string{".comate", "skills"}},
	{Value: "codexcli", Name: "OpenAI Codex（官方目录）", Dirs: []string{".codex", "skills"}},
	{Value: "hermes", Name: "Hermes Agent", Dirs: []string{".hermes", "skills"}},
	{Value: "vibe", Name: "Mistral Vibe", Dirs: []string{".vibe", "skills"}},
	{Value: "aiderdesk", Name: "AiderDesk", Dirs: []string{".aider-desk", "skills"}},
	{Value: "autohand", Name: "Autohand Code", Dirs: []string{".autohand", "skills"}},
	{Value: "codeartsdoer", Name: "华为 CodeArts Agent", Dirs: []string{".codeartsdoer", "skills"}},
	{Value: "cortex", Name: "Snowflake Cortex", Dirs: []string{".snowflake", "cortex", "skills"}},
	{Value: "deepagents", Name: "DeepAgents", Dirs: []string{".deepagents", "agent", "skills"}},
	{Value: "firebender", Name: "Firebender", Dirs: []string{".firebender", "skills"}},
	{Value: "forge", Name: "ForgeCode", Dirs: []string{".forge", "skills"}},
	{Value: "kode", Name: "Kode", Dirs: []string{".kode", "skills"}},
	{Value: "neovate", Name: "Neovate Code", Dirs: []string{".neovate", "skills"}},
	{Value: "pochi", Name: "Pochi", Dirs: []string{".pochi", "skills"}},
	{Value: "rovodev", Name: "Atlassian Rovo Dev", Dirs: []string{".rovodev", "skills"}},
	{Value: "tabnine", Name: "Tabnine CLI", Dirs: []string{".tabnine", "agent", "skills"}},
	{Value: "zencoder", Name: "Zencoder", Dirs: []string{".zencoder", "skills"}},
	{Value: "antigravity-cli", Name: "Google Antigravity CLI", Dirs: []string{".gemini", "antigravity-cli", "skills"}},
	{Value: "adal", Name: "Adal", Dirs: []string{".adal", "skills"}},
	{Value: "bob", Name: "Bob", Dirs: []string{".bob", "skills"}},
	{Value: "codemaker", Name: "CodeMaker", Dirs: []string{".codemaker", "skills"}},
	{Value: "codestudio", Name: "CodeStudio", Dirs: []string{".codestudio", "skills"}},
	{Value: "commandcode", Name: "Command Code", Dirs: []string{".commandcode", "skills"}},
	{Value: "inferencesh", Name: "inference.sh", Dirs: []string{".inferencesh", "skills"}},
	{Value: "jazz", Name: "Jazz", Dirs: []string{".jazz", "skills"}},
	{Value: "mcpjam", Name: "MCPJam", Dirs: []string{".mcpjam", "skills"}},
	{Value: "moxby", Name: "Moxby", Dirs: []string{".moxby", "skills"}},
	{Value: "mux", Name: "Mux", Dirs: []string{".mux", "skills"}},
	{Value: "ona", Name: "Ona", Dirs: []string{".ona", "skills"}},
	{Value: "pi", Name: "Pi", Dirs: []string{".pi", "agent", "skills"}},
	{Value: "reasonix", Name: "Reasonix", Dirs: []string{".reasonix", "skills"}},
	{Value: "terramind", Name: "TerraMind", Dirs: []string{".terramind", "skills"}},
	{Value: "tinycloud", Name: "TinyCloud", Dirs: []string{".tinycloud", "skills"}},
}

// TargetOptions 返回安装目标。all=false 时只返回客户端目录已存在的目标，
// 避免把技能装到没安装的客户端里。
func TargetOptions(all bool) []ui.Option {
	options := make([]ui.Option, 0, len(targets))
	for _, t := range targets {
		if !all && !detectTarget(t) {
			continue
		}
		options = append(options, ui.Option{
			Display: fmt.Sprintf("%s  %s", t.Name, displayPath(t.Dirs...)),
			Value:   t.Value,
		})
	}
	return options
}

// detectTarget 判断客户端根目录是否存在（如 ~/.trae、~/.codeium/windsurf）。
func detectTarget(t target) bool {
	root, err := targetRoot(t)
	if err != nil {
		return false
	}
	info, err := os.Stat(root)
	return err == nil && info.IsDir()
}

func targetRoot(t target) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户目录失败: %w", err)
	}
	parts := append([]string{home}, t.Dirs[:len(t.Dirs)-1]...)
	return filepath.Join(parts...), nil
}

// InstalledVersion 读取 dest 中已安装技能的版本号。
// 第二个返回值表示该目录是否已安装技能（存在 SKILL.md）；版本号可能为空。
func InstalledVersion(dest string) (string, bool) {
	info, err := os.Stat(dest)
	if err != nil || !info.IsDir() {
		return "", false
	}
	skillMD := filepath.Join(dest, "SKILL.md")
	if _, err := os.Stat(skillMD); err != nil {
		return "", false
	}
	if data, err := os.ReadFile(filepath.Join(dest, "_meta.json")); err == nil { //nolint:gosec // dest 由 Home 与校验过的技能名拼出
		var meta struct {
			Version string `json:"version"`
		}
		if json.Unmarshal(data, &meta) == nil {
			if version := strings.TrimSpace(meta.Version); version != "" {
				return version, true
			}
		}
	}
	if data, err := os.ReadFile(skillMD); err == nil { //nolint:gosec // skillMD 由 dest 拼出，同上
		return frontmatterVersion(data), true
	}
	return "", true
}

// frontmatterVersion 从 SKILL.md 的 YAML frontmatter 中读取 version。
func frontmatterVersion(data []byte) string {
	lines := strings.Split(string(data), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			break
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok || strings.TrimSpace(key) != "version" {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if value != "" {
			return value
		}
	}
	return ""
}

func displayPath(parts ...string) string {
	if runtime.GOOS == "windows" {
		return "%USERPROFILE%\\" + strings.Join(parts, "\\")
	}
	return "~/" + strings.Join(parts, "/")
}

func TargetDir(value, slug string) (string, error) {
	if !validID.MatchString(slug) {
		return "", fmt.Errorf("非法技能名: %s", slug)
	}
	var dirs []string
	for _, t := range targets {
		if t.Value == value {
			dirs = t.Dirs
			break
		}
	}
	if dirs == nil {
		return "", fmt.Errorf("未知安装目标: %s", value)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("获取用户目录失败: %w", err)
	}
	parts := append(append([]string{home}, dirs...), slug)
	return filepath.Join(parts...), nil
}

func InstallZip(data []byte, dest string) error {
	tmpDir, err := os.MkdirTemp("", "dtskills-skillhub-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	if err := ExtractSkillZip(data, tmpDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0750); err != nil {
		return err
	}
	return CopyDir(tmpDir, dest)
}

func ExtractSkillZip(data []byte, dest string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("解析压缩包失败: %w", err)
	}

	prefix := ""
	found := false
	for _, file := range reader.File {
		name := normalizeZipName(file.Name)
		if name == "" {
			continue
		}
		if strings.EqualFold(path.Base(name), "SKILL.md") {
			if dir := path.Dir(name); dir != "." {
				prefix = dir + "/"
			}
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("压缩包中未找到 SKILL.md")
	}

	var total int64
	for _, file := range reader.File {
		name := normalizeZipName(file.Name)
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		rel := strings.TrimPrefix(name, prefix)
		if rel == "" || rel == "." || strings.HasPrefix(rel, "../") {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(rel))
		inside, err := isInside(dest, target)
		if err != nil {
			return err
		}
		if !inside {
			return fmt.Errorf("压缩包路径越界: %s", file.Name)
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0750); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0750); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		// 路径已通过 normalizeZipName 清洗并用 isInside 校验，不会越出 dest。
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, file.Mode().Perm()) //nolint:gosec // 路径已校验在目标目录内
		if err != nil {
			_ = src.Close()
			return err
		}
		written, copyErr := io.Copy(out, io.LimitReader(src, maxExtractFileSize+1))
		closeErr := out.Close()
		_ = src.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if written > maxExtractFileSize {
			return fmt.Errorf("技能文件过大: %s", file.Name)
		}
		total += written
		if total > maxExtractTotalSize {
			return fmt.Errorf("技能包解压后体积过大")
		}
	}
	return nil
}

func normalizeZipName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Clean(name)
	if name == "." || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "../") {
		return ""
	}
	return strings.TrimPrefix(name, "./")
}

func isInside(base, target string) (bool, error) {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false, err
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

func CopyDir(src, dest string) error {
	if err := os.MkdirAll(dest, 0750); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, current)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dest, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0750)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(current) //nolint:gosec // current 来自本地临时目录的 WalkDir
		if err != nil {
			return err
		}
		// target 由 dest 与 WalkDir 的相对路径拼接，不会越出 dest。
		return os.WriteFile(target, data, info.Mode().Perm()) //nolint:gosec // 目标路径由代码拼出，非用户输入
	})
}
