//go:build dtskills_skillhub

package skillhub

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRef(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Ref
	}{
		{"default user", "", Ref{UserID: DefaultUserID}},
		{"user page", "https://skillhub.cn/user/user_9ffb774f", Ref{UserID: "user_9ffb774f"}},
		{"user page trailing", "https://skillhub.cn/user/user_9ffb774f/", Ref{UserID: "user_9ffb774f"}},
		{"user id", "user_9ffb774f", Ref{UserID: "user_9ffb774f"}},
		{"skill page", "https://skillhub.cn/indiv-liguangchun/use-cnb-release-version", Ref{Namespace: "indiv-liguangchun", Slug: "use-cnb-release-version"}},
		{"skills page", "https://skillhub.cn/skills/indiv-liguangchun/use-cnb-release-version", Ref{Namespace: "indiv-liguangchun", Slug: "use-cnb-release-version"}},
		{"at form", "@indiv-liguangchun/use-cnb-release-version", Ref{Namespace: "indiv-liguangchun", Slug: "use-cnb-release-version"}},
		{"bare slug", "use-cnb-release-version", Ref{Slug: "use-cnb-release-version"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRef(tt.in)
			if err != nil {
				t.Fatalf("ParseRef(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("ParseRef(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseRefInvalid(t *testing.T) {
	for _, in := range []string{
		"https://skillhub.cn/",
		"https://skillhub.cn/unknown/path/x",
		"@only-handle",
		"bad name",
	} {
		if _, err := ParseRef(in); err == nil {
			t.Fatalf("ParseRef(%q) should fail", in)
		}
	}
}

func TestUserSkillsPagination(t *testing.T) {
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v1/users/user_9ffb774f/skills" {
			t.Errorf("unexpected path: %s", got)
		}
		if got := r.URL.Query().Get("sortBy"); got != "downloads" {
			t.Errorf("sortBy = %q, want downloads", got)
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)

		skills := []Skill{{Slug: "a", Downloads: 2}, {Slug: "b", Downloads: 1}}
		if page == "2" {
			skills = []Skill{{Slug: "c"}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"count":  3,
			"page":   page,
			"skills": skills,
		})
	}))
	defer server.Close()

	client := newClient(server.URL)
	client.http = server.Client()

	// pageSize 固定 100，两页数据都小于 100，第一页就会停止；这里校验排序与解析。
	skills, err := client.UserSkills(context.Background(), "user_9ffb774f")
	if err != nil {
		t.Fatalf("UserSkills error: %v", err)
	}
	if len(skills) != 2 || skills[0].Slug != "a" {
		t.Fatalf("unexpected skills: %+v", skills)
	}
	if len(pages) != 1 || pages[0] != "1" {
		t.Fatalf("unexpected pages: %v", pages)
	}
}

func TestTargetDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cases := map[string][]string{
		"trae":        {".trae", "skills"},
		"trae-cn":     {".trae-cn", "skills"},
		"qoder-cn":    {".qoder-cn", "skills"},
		"qoderwork":   {".qoderwork", "skills"},
		"workbuddy":   {".workbuddy", "skills"},
		"windsurf":    {".codeium", "windsurf", "skills"},
		"codex":       {".agents", "skills"},
		"antigravity": {".gemini", "config", "skills"},
		"copilot":     {".copilot", "skills"},
		"openclaw":    {".openclaw", "skills"},
	}
	for value, dirs := range cases {
		dest, err := TargetDir(value, "demo-skill")
		if err != nil {
			t.Fatalf("TargetDir(%q) error: %v", value, err)
		}
		want := filepath.Join(append(append([]string{home}, dirs...), "demo-skill")...)
		if dest != want {
			t.Fatalf("TargetDir(%q) = %q, want %q", value, dest, want)
		}
	}

	if _, err := TargetDir("unknown", "demo-skill"); err == nil {
		t.Fatal("unknown target should fail")
	}
	if _, err := TargetDir("codebuddy", "../escape"); err == nil {
		t.Fatal("path traversal slug should fail")
	}
}

func buildZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	buf := &bytes.Buffer{}
	writer := zip.NewWriter(buf)
	for name, content := range files {
		f, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
		if _, err := f.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return buf.Bytes()
}

func TestExtractSkillZipNested(t *testing.T) {
	data := buildZip(t, map[string]string{
		"pkg-1.0.0/SKILL.md":       "# demo",
		"pkg-1.0.0/scripts/run.sh": "echo hi",
	})

	dest := t.TempDir()
	if err := ExtractSkillZip(data, dest); err != nil {
		t.Fatalf("ExtractSkillZip error: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "SKILL.md")) //nolint:gosec // 测试用临时目录
	if err != nil {
		t.Fatalf("read SKILL.md: %v", err)
	}
	if string(got) != "# demo" {
		t.Fatalf("SKILL.md = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "scripts", "run.sh")); err != nil {
		t.Fatalf("scripts/run.sh missing: %v", err)
	}
}

func TestExtractSkillZipRejectsTraversal(t *testing.T) {
	data := buildZip(t, map[string]string{
		"../evil.txt":  "evil",
		"SKILL.md":     "# demo",
		"../../escape": "evil",
	})

	parent := t.TempDir()
	dest := filepath.Join(parent, "target")
	if err := os.MkdirAll(dest, 0750); err != nil {
		t.Fatal(err)
	}
	if err := ExtractSkillZip(data, dest); err != nil {
		t.Fatalf("ExtractSkillZip error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "evil.txt")); err == nil {
		t.Fatal("zip traversal wrote outside destination")
	}
	if _, err := os.Stat(filepath.Join(dest, "SKILL.md")); err != nil {
		t.Fatalf("SKILL.md missing: %v", err)
	}
}

func TestExtractSkillZipRequiresSkillMD(t *testing.T) {
	data := buildZip(t, map[string]string{"readme.md": "no skill"})
	err := ExtractSkillZip(data, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "SKILL.md") {
		t.Fatalf("expected missing SKILL.md error, got %v", err)
	}
}

func TestLiveUserSkillsAndDownload(t *testing.T) {
	if os.Getenv("DTSKILLS_SKILLHUB_LIVE") != "1" {
		t.Skip("set DTSKILLS_SKILLHUB_LIVE=1 to hit api.skillhub.cn")
	}
	ctx := context.Background()
	client := NewClient()

	skills, err := client.UserSkills(ctx, DefaultUserID)
	if err != nil {
		t.Fatalf("UserSkills error: %v", err)
	}
	if len(skills) == 0 {
		t.Fatal("no skills returned")
	}
	if skills[0].Slug == "" {
		t.Fatalf("empty slug: %+v", skills[0])
	}

	data, err := client.Download(ctx, skills[0].Slug)
	if err != nil {
		t.Fatalf("Download error: %v", err)
	}
	dest := t.TempDir()
	if err := ExtractSkillZip(data, dest); err != nil {
		t.Fatalf("ExtractSkillZip error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "SKILL.md")); err != nil {
		t.Fatalf("SKILL.md missing: %v", err)
	}
}

func TestInstallZipCreatesDestination(t *testing.T) {
	data := buildZip(t, map[string]string{
		"SKILL.md":       "# demo",
		"scripts/run.sh": "echo hi",
	})
	dest := filepath.Join(t.TempDir(), "nested", "demo")
	if err := InstallZip(data, dest); err != nil {
		t.Fatalf("InstallZip error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "SKILL.md")); err != nil {
		t.Fatalf("SKILL.md missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "scripts", "run.sh")); err != nil {
		t.Fatalf("scripts/run.sh missing: %v", err)
	}
}

func TestTargetOptionsFiltersMissingClients(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	for _, dir := range []string{".codebuddy/skills", ".codeium/windsurf"} {
		if err := os.MkdirAll(filepath.Join(home, filepath.FromSlash(dir)), 0750); err != nil {
			t.Fatal(err)
		}
	}

	got := make(map[string]bool)
	for _, opt := range TargetOptions(false) {
		got[opt.Value] = true
	}
	if !got["codebuddy"] || !got["windsurf"] {
		t.Fatalf("expected detected targets, got %v", got)
	}
	if got["trae"] || got["qoder"] {
		t.Fatalf("unexpected undetected targets: %v", got)
	}

	if all := TargetOptions(true); len(all) != len(targets) {
		t.Fatalf("TargetOptions(true) = %d, want %d", len(all), len(targets))
	}
}

func TestInstalledVersion(t *testing.T) {
	dest := t.TempDir()
	if _, installed := InstalledVersion(dest); installed {
		t.Fatal("empty dir should not be treated as installed")
	}

	skillMD := filepath.Join(dest, "SKILL.md")
	content := "---\nname: demo\nversion: \"1.0.4\"\n---\n\n# demo\n"
	if err := os.WriteFile(skillMD, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	version, installed := InstalledVersion(dest)
	if !installed || version != "1.0.4" {
		t.Fatalf("InstalledVersion = (%q, %v), want (1.0.4, true)", version, installed)
	}

	if err := os.WriteFile(filepath.Join(dest, "_meta.json"), []byte(`{"version":"1.0.5"}`), 0600); err != nil {
		t.Fatal(err)
	}
	version, installed = InstalledVersion(dest)
	if !installed || version != "1.0.5" {
		t.Fatalf("InstalledVersion with meta = (%q, %v), want (1.0.5, true)", version, installed)
	}
}
