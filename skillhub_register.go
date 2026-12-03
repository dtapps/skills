//go:build dtskills_skillhub

package main

import "cnb.cool/dtapp/skills/skillhub"

func init() {
	rootCmd.AddCommand(skillhub.NewCommand())
}
