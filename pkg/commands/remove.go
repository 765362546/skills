package commands

import (
	"os"
	"path/filepath"

	"github.com/fatih/color"

	"skills/pkg/types"
	"skills/pkg/utils"
)

// AddSkill 将指定的全局技能添加到当前项目
func AddSkill(skillName string) {
	// 检查技能是否存在于全局
	globalSkills := utils.FindGlobalSkills()
	var foundSkill *types.SkillLocation
	for _, skill := range globalSkills {
		if skill.Name == skillName {
			// 查找技能的实际路径
			foundSkill = utils.FindSkill(skillName)
			break
		}
	}

	if foundSkill == nil {
		color.Red("错误: 全局技能 '%s' 不存在\n", skillName)
		os.Exit(1)
	}

	// 获取当前项目的技能目录
	projectSkillsDir := utils.GetSkillsDir(true, false)
	err := os.MkdirAll(projectSkillsDir, 0755)
	if err != nil {
		color.Red("错误: 无法创建项目技能目录: %v\n", err)
		os.Exit(1)
	}

	// 目标路径
	targetPath := filepath.Join(projectSkillsDir, skillName)

	// 检查目标路径是否已存在
	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		color.Red("错误: 技能 '%s' 已存在于当前项目中\n", skillName)
		os.Exit(1)
	}

	// 拷贝技能目录
	err = copyDirWithPermissions(foundSkill.BaseDir, targetPath)
	if err != nil {
		color.Red("错误: 无法拷贝技能 '%s': %v\n", skillName, err)
		os.Exit(1)
	}

	color.Green("成功将技能添加到项目: %s\n", skillName)
}

// RemoveSkill 从当前项目删除指定的技能
func RemoveSkill(skillName string) {
	// 获取当前项目的技能目录
	projectSkillsDir := utils.GetSkillsDir(true, false)
	skillPath := filepath.Join(projectSkillsDir, skillName)

	// 检查技能是否存在
	if _, err := os.Stat(skillPath); os.IsNotExist(err) {
		color.Red("错误: 项目技能 '%s' 不存在\n", skillName)
		os.Exit(1)
	}

	// 删除技能目录
	err := os.RemoveAll(skillPath)
	if err != nil {
		color.Red("错误: 无法删除技能 '%s': %v\n", skillName, err)
		os.Exit(1)
	}

	color.Green("成功从项目中删除技能: %s\n", skillName)
}

// copyDirWithPermissions 复制目录并确保文件有正确的权限
func copyDirWithPermissions(src, dst string) error {
	// 创建目标目录
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	// 读取源目录内容
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	// 复制每个文件和子目录
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := copyDirWithPermissions(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// 复制文件
			content, err := os.ReadFile(srcPath)
			if err != nil {
				return err
			}
			// 确保文件有读取权限
			perm := entry.Type().Perm()
			if perm&0444 == 0 {
				perm |= 0444
			}
			if err := os.WriteFile(dstPath, content, perm); err != nil {
				return err
			}
		}
	}

	return nil
}
