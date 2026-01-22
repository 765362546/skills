package commands

import (
	"fmt"
	"os"

	"github.com/fatih/color"

	"skills/pkg/utils"
)

// ReadSkill 读取技能内容并输出到标准输出
func ReadSkill(skillNames []string) {
	if len(skillNames) == 0 {
		color.Red("Error: No skill names provided\n")
		os.Exit(1)
	}

	for _, skillName := range skillNames {
		skillLocation := utils.FindSkill(skillName)
		if skillLocation == nil {
			color.Red("Error: Skill '%s' not found\n", skillName)
			continue
		}

		// 读取技能文件内容
		content, err := os.ReadFile(skillLocation.Path)
		if err != nil {
			color.Red("Error: Failed to read skill '%s': %v\n", skillName, err)
			continue
		}

		// 输出技能内容
		fmt.Printf("=== Skill: %s ===\n", skillName)
		fmt.Println(string(content))
		fmt.Println("=== End Skill ===\n")
	}
}
