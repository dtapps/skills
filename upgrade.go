//go:build dtskills_release

package main

import (
	"cnb.cool/dtapp/skills/ui"
	"cnb.cool/dtapp/skills/updater"
	"github.com/spf13/cobra"
)

var upgradeCmd = &cobra.Command{
	Use:     "upgrade",
	Aliases: []string{"u", "up"},
	Short:   "检查并更新到最新版本",
	Long:    "检查是否有新版本可用，并下载更新",
	Run: func(cmd *cobra.Command, args []string) {
		p := ui.NewPrinter(cmd.OutOrStdout())

		repoURL, _ := cmd.Flags().GetString("repo")
		force, _ := cmd.Flags().GetBool("force")

		u := updater.New(Version, GitCommit, repoURL)

		p.Title("🔍 检查更新")
		p.Printf("当前版本: %s\n", Version)
		if GitCommit != "unknown" {
			p.Printf("当前 Commit: %s\n", GitCommit)
		}
		p.Printf("平台: %s\n", updater.GetPlatformInfo())
		p.Println()

		hasUpdate, latestVersion, latestCommit, downloadURL, err := u.Check(force)
		if err != nil {
			p.Printf("检查更新失败: %v\n", err)
			return
		}

		if !hasUpdate {
			p.Title("✅ 已是最新版本")
			return
		}

		p.Printf("发现新版本: %s\n", latestVersion)
		if latestCommit != "" {
			p.Printf("最新 Commit: %s\n", latestCommit)
		}
		p.Printf("下载地址: %s\n", downloadURL)
		p.Println()

		if !ui.RunConfirm("是否立即更新？", true) {
			p.Println("已取消更新")
			return
		}

		p.Println()
		p.Title("⬇️ 正在下载更新...")

		if err := u.Update(downloadURL); err != nil {
			p.Printf("更新失败: %v\n", err)
			return
		}

		p.Println()
		p.Title("✅ 更新成功！")
		p.Println("请重新运行程序以使用新版本。")
	},
}

func init() {
	upgradeCmd.Flags().String("repo", "", "仓库地址（可选，默认: https://cnb.cool/dtapp/skills）")
	upgradeCmd.Flags().Bool("force", false, "强制升级，即使版本号相同")
	rootCmd.AddCommand(upgradeCmd)
}
