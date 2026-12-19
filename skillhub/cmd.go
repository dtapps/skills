//go:build dtskills_skillhub

package skillhub

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"

	"cnb.cool/dtapp/skills/ui"
	"github.com/spf13/cobra"
)

// NewCommand 创建 skillhub 命令。
func NewCommand() *cobra.Command {
	var showAll bool

	cmd := &cobra.Command{
		Use:   "skillhub [地址]",
		Short: "从 SkillHub 下载技能并安装到客户端全局目录",
		Long: `从 SkillHub 搜索并安装技能。

不传地址时，列出默认用户 https://skillhub.cn/user/` + DefaultUserID + ` 的全部技能；
传入地址时按地址搜索，支持：
  https://skillhub.cn/user/<用户ID>
  https://skillhub.cn/<namespace>/<slug>
  @<namespace>/<slug>
  <slug>

默认只列出本机已存在全局目录的客户端；用 --all 可显示全部安装目标。`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSkillHub(cmd, args, showAll)
		},
	}
	cmd.Flags().BoolVarP(&showAll, "all", "a", false, "显示全部安装目标（默认只显示已安装/目录存在的客户端）")
	cmd.SilenceUsage = true
	return cmd
}

func skillKey(skill Skill) string {
	if handle := skill.Namespace.Handle; handle != "" {
		return handle + "/" + skill.Slug
	}
	return skill.Slug
}

type installPlan struct {
	target     string
	dest       string
	oldVersion string
	installed  bool
}

func runSkillHub(cmd *cobra.Command, args []string, showAll bool) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer stop()

	raw := ""
	if len(args) > 0 {
		raw = args[0]
	}
	ref, err := ParseRef(raw)
	if err != nil {
		return err
	}

	p := ui.NewPrinter(cmd.OutOrStdout())
	client := NewClient()

	p.Subtle("正在获取 SkillHub 技能列表…")
	skills, err := client.ResolveSkills(ctx, ref)
	if err != nil {
		return err
	}

	// 技能清单表格
	p.Println()
	ui.BoxTable(
		[]string{"名称", "标识", "版本", "下载次数", "描述"},
		skillRows(skills),
	)

	var chosen []Skill
	if len(skills) == 1 {
		chosen = skills
	} else {
		options := make([]ui.Option, len(skills))
		for i, skill := range skills {
			options[i] = ui.Option{
				Display: fmt.Sprintf("%s  v%s", skillKey(skill), skill.Version),
				Value:   skillKey(skill),
			}
		}
		values, err := ui.RunMultiSelect("选择要下载的技能", options)
		if err != nil {
			return err
		}
		if len(values) == 0 {
			p.Println("未选择任何技能")
			return nil
		}
		byKey := make(map[string]Skill, len(skills))
		for _, skill := range skills {
			byKey[skillKey(skill)] = skill
		}
		for _, value := range values {
			if skill, ok := byKey[value]; ok {
				chosen = append(chosen, skill)
			}
		}
	}

	targetOptions := TargetOptions(showAll)
	if len(targetOptions) == 0 {
		p.Subtle("未检测到任何客户端的全局目录，先用对应客户端启动一次，或使用 --all 显示全部安装目标。")
		return nil
	}
	targets, err := ui.RunMultiSelectWithLabel("选择安装目标（全局目录）", "[✓ 全选所有目标]", targetOptions)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		p.Println("未选择任何安装目标")
		return nil
	}

	p.Println()
	var failed int
	targetNames := make(map[string]string, len(targetOptions))
	for _, opt := range targetOptions {
		targetNames[opt.Value] = strings.SplitN(opt.Display, "  ", 2)[0]
	}

	var results []installResult
	for _, skill := range chosen {
		var pending []installPlan
		for _, target := range targets {
			dest, err := TargetDir(target, skill.Slug)
			if err != nil {
				results = append(results, installResult{skill: skill.Slug, target: targetNames[target], message: err.Error()})
				failed++
				continue
			}
			oldVersion, installed := InstalledVersion(dest)
			pending = append(pending, installPlan{
				dest:       dest,
				oldVersion: oldVersion,
				installed:  installed,
				target:     targetNames[target],
			})
		}
		if len(pending) == 0 {
			continue
		}

		p.Printf("下载 %s …\n", skill.Slug)
		data, err := client.Download(ctx, skill.Slug)
		if err != nil {
			for _, plan := range pending {
				results = append(results, installResult{skill: skill.Slug, target: plan.target, dest: plan.dest, message: err.Error()})
			}
			failed += len(pending)
			continue
		}
		for _, plan := range pending {
			if err := InstallZip(data, plan.dest); err != nil {
				results = append(results, installResult{
					skill: skill.Slug, target: plan.target, dest: plan.dest,
					version: installSummary(plan, skill.Version), message: err.Error(),
				})
				failed++
				continue
			}
			results = append(results, installResult{
				skill: skill.Slug, target: plan.target, dest: plan.dest,
				version: installSummary(plan, skill.Version), ok: true,
			})
		}
	}

	// 安装结果表格
	p.Println()
	resultRows := make([][]string, 0, len(results))
	for _, r := range results {
		mark := "✗"
		if r.ok {
			mark = "✓"
		}
		resultRows = append(resultRows, []string{r.skill, r.target, r.dest, r.version, mark + " " + r.message})
	}
	ui.BoxTable(
		[]string{"技能", "安装目标", "安装路径", "版本", "结果"},
		resultRows,
	)

	if failed > 0 {
		return fmt.Errorf("%d 个安装任务失败", failed)
	}
	p.Println("\n全部完成")
	return nil
}

type installResult struct {
	skill   string
	target  string
	dest    string
	version string
	ok      bool
	message string
}

// skillRows 生成技能清单表格行。
func skillRows(skills []Skill) [][]string {
	rows := make([][]string, 0, len(skills))
	for _, skill := range skills {
		rows = append(rows, []string{
			skillDisplayName(skill),
			skillKey(skill),
			versionLabel(skill.Version),
			strconv.Itoa(skill.Downloads),
			skillDescription(skill),
		})
	}
	return rows
}

// skillDisplayName 优先显示技能名，为空时回退到 slug。
func skillDisplayName(skill Skill) string {
	name := strings.TrimSpace(skill.Name)
	if name == "" {
		return skill.Slug
	}
	return name
}

// skillDescription 返回压缩空白后的描述，超长时截断。
func skillDescription(skill Skill) string {
	desc := strings.TrimSpace(skill.DescriptionZH)
	if desc == "" {
		desc = strings.TrimSpace(skill.Description)
	}
	desc = strings.Join(strings.Fields(desc), " ")
	runes := []rune(desc)
	if len(runes) > 30 {
		return string(runes[:30]) + "…"
	}
	return desc
}

func installSummary(plan installPlan, newVersion string) string {
	switch {
	case !plan.installed:
		return fmt.Sprintf("（新安装 %s）", versionLabel(newVersion))
	case plan.oldVersion == "":
		return fmt.Sprintf("（旧版本未知 → %s）", versionLabel(newVersion))
	case plan.oldVersion == newVersion:
		return fmt.Sprintf("（%s，已重新安装）", versionLabel(newVersion))
	default:
		return fmt.Sprintf("（%s → %s）", versionLabel(plan.oldVersion), versionLabel(newVersion))
	}
}

func versionLabel(version string) string {
	version = strings.TrimSpace(version)
	if version == "" {
		return "版本未知"
	}
	if strings.HasPrefix(version, "v") {
		return version
	}
	return "v" + version
}
