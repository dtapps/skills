//go:build dtskills_skillhub

package skillhub

import (
	"fmt"
	"os"
	"os/signal"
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

	var chosen []Skill
	if len(skills) == 1 {
		chosen = skills
		p.Printf("技能: %s\n", skills[0].Display())
	} else {
		options := make([]ui.Option, len(skills))
		for i, skill := range skills {
			options[i] = ui.Option{Display: skill.Display(), Value: skillKey(skill)}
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
	plans := make(map[string][]installPlan, len(chosen))
	for _, skill := range chosen {
		for _, target := range targets {
			dest, err := TargetDir(target, skill.Slug)
			if err != nil {
				p.Printf("✗ %s: %v\n", target, err)
				failed++
				continue
			}
			oldVersion, installed := InstalledVersion(dest)
			if installed {
				p.Printf("检测到已安装 %s（%s），将覆盖 %s\n", skill.Slug, versionLabel(oldVersion), dest)
			}
			plans[skill.Slug] = append(plans[skill.Slug], installPlan{
				dest:       dest,
				oldVersion: oldVersion,
				installed:  installed,
			})
		}
	}

	for _, skill := range chosen {
		if len(plans[skill.Slug]) == 0 {
			continue
		}
		p.Printf("\n下载 %s …\n", skill.Slug)
		data, err := client.Download(ctx, skill.Slug)
		if err != nil {
			p.Printf("✗ %s: %v\n", skill.Slug, err)
			failed++
			continue
		}
		for _, plan := range plans[skill.Slug] {
			if err := InstallZip(data, plan.dest); err != nil {
				p.Printf("✗ %s: %v\n", plan.dest, err)
				failed++
				continue
			}
			p.Printf("✓ %s%s\n", plan.dest, installSummary(plan, skill.Version))
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d 个安装任务失败", failed)
	}
	p.Println("\n全部完成")
	return nil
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
