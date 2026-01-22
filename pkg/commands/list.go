package commands

import (
	"fmt"
	"sort"

	"github.com/fatih/color"

	"skills/pkg/types"
	"skills/pkg/utils"
)

// ListSkills 列出已安装的技能
func ListSkills(showGlobal bool, showAll bool, showLong bool) {
	// 根据参数组合显示不同的标题
	if showAll {
		color.Blue("可用技能列表:\n")
	} else if showGlobal {
		color.Blue("可用技能列表(全局):\n")
	} else {
		color.Blue("可用技能列表(项目):\n")
	}

	var skills []types.Skill

	// 根据标志选择不同的函数来获取技能列表
	if showAll {
		skills = utils.FindAllSkills()
	} else if showGlobal {
		skills = utils.FindGlobalSkills()
	} else {
		skills = utils.FindLocalSkills()
	}

	if len(skills) == 0 {
		if showGlobal {
			fmt.Println("没有安装全局技能。\n")
		} else if showAll {
			fmt.Println("没有安装任何技能。\n")
		} else {
			fmt.Println("没有安装项目技能。\n")
		}

		fmt.Println("安装技能:")
		color.Cyan("  openskills install anthropics/skills")
		fmt.Println("         # 项目安装 (默认)")
		color.Cyan("  openskills install owner/skill --global")
		fmt.Println("     # 全局安装 (高级)")
		return
	}

	// 排序：项目技能在前，全局技能在后，每个类别内按字母顺序排序
	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Location != skills[j].Location {
			return skills[i].Location == "project"
		}
		return skills[i].Name < skills[j].Name
	})

	// 显示技能
	for _, skill := range skills {
		fmt.Printf("  %s\n", color.BlueString(skill.Name))
		if showLong && skill.Description != "" {
			fmt.Printf("    %s\n\n", skill.Description)
		} else if showLong {
			fmt.Printf("    无描述可用\n\n")
		}
	}

	// 摘要：根据过滤条件显示相应的统计信息
	projectCount := 0
	globalCount := 0

	for _, skill := range skills {
		if skill.Location == "project" {
			projectCount++
		} else {
			globalCount++
		}
	}

	if showAll {
		fmt.Printf("\n摘要: %d 个项目技能, %d 个全局技能 (%d 个总计)\n",
			projectCount, globalCount, len(skills))
	} else if showGlobal {
		fmt.Printf("\n摘要: %d 个全局技能\n", globalCount)
	} else {
		fmt.Printf("\n摘要: %d 个项目技能\n", projectCount)
	}
}
