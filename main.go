package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"skills/pkg/commands"
)

const version = "1.5.0"

func main() {
	var rootCmd = &cobra.Command{
		Use:     "skills",
		Short:   "trae项目技能加载器",
		Long:    `Skills 是一个trae项目技能加载器，允许您从各种来源安装、管理和使用技能。`,
		Version: version,
	}

	// 列出技能命令
	var listGlobal bool
	var listAll bool
	var listLong bool

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "列出已安装的技能 (默认: 项目技能)",
		Run: func(cmd *cobra.Command, args []string) {
			commands.ListSkills(listGlobal, listAll, listLong)
		},
	}

	listCmd.Flags().BoolVarP(&listGlobal, "global", "g", false, "仅显示全局技能")
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "显示所有技能")
	listCmd.Flags().BoolVarP(&listLong, "long", "l", false, "显示技能描述")
	rootCmd.AddCommand(listCmd)

	// 安装技能命令
	var installGlobal bool
	var installUniversal bool
	var installYes bool

	installCmd := &cobra.Command{
		Use:   "install <source>",
		Short: "从 GitHub 或 Git URL 安装技能",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			commands.InstallSkill(args[0], installGlobal, installUniversal, installYes)
		},
	}

	installCmd.Flags().BoolVarP(&installGlobal, "global", "g", false, "全局安装 (默认: 项目安装)")
	installCmd.Flags().BoolVarP(&installUniversal, "universal", "u", false, "安装到 .agent/skills/ (用于通用 AGENTS.md 使用)")
	installCmd.Flags().BoolVarP(&installYes, "yes", "y", false, "跳过交互式选择，安装所有找到的技能")
	rootCmd.AddCommand(installCmd)

	// 读取技能命令
	rootCmd.AddCommand(&cobra.Command{
		Use:   "read <skill-names...>",
		Short: "读取技能到标准输出 (用于 AI 代理)",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			commands.ReadSkill(args)
		},
	})

	// 添加技能命令
	var addCmd = &cobra.Command{
		Use:   "add <skill-name>",
		Short: "将指定的全局技能添加到当前项目",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			commands.AddSkill(args[0])
		},
	}
	rootCmd.AddCommand(addCmd)

	// 管理技能命令
	var manageCmd = &cobra.Command{
		Use:   "manage",
		Short: "交互式管理（添加/删除）全局技能到当前项目",
		Run: func(cmd *cobra.Command, args []string) {
			commands.ManageSkills()
		},
	}
	rootCmd.AddCommand(manageCmd)

	// 删除技能命令
	var removeCmd = &cobra.Command{
		Use:   "remove <skill-name>",
		Short: "从当前项目删除指定的技能",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			commands.RemoveSkill(args[0])
		},
	}
	rootCmd.AddCommand(removeCmd)

	// 执行命令
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
