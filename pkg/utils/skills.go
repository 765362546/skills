package utils

import (
	"os"
	"path/filepath"
	"strings"

	"skills/pkg/types"
)

// FindAllSkills 查找所有已安装的技能
func FindAllSkills() []types.Skill {
	var skills []types.Skill
	seen := make(map[string]bool)
	dirs := GetSearchDirs()

	// 只获取一次当前工作目录，避免在循环中重复调用
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// 去重：如果已经见过这个技能名称，就跳过
			if seen[entry.Name()] {
				continue
			}

			skillDir := filepath.Join(dir, entry.Name())
			skillPath := filepath.Join(skillDir, "SKILL.md")

			if _, err := os.Stat(skillPath); os.IsNotExist(err) {
				continue
			}

			content, err := os.ReadFile(skillPath)
			if err != nil {
				continue
			}

			isProjectLocal := strings.Contains(dir, cwd)

			skills = append(skills, types.Skill{
				Name:        entry.Name(),
				Description: ExtractYamlField(string(content), "description"),
				Location:    getLocationType(isProjectLocal),
				Path:        skillDir,
			})

			seen[entry.Name()] = true
		}
	}

	return skills
}

// FindGlobalSkills 查找所有全局安装的技能
func FindGlobalSkills() []types.Skill {
	var skills []types.Skill
	seen := make(map[string]bool)
	dirs := GetSearchDirs()

	// 只获取一次当前工作目录，避免在循环中重复调用
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// 去重：如果已经见过这个技能名称，就跳过
			if seen[entry.Name()] {
				continue
			}

			skillDir := filepath.Join(dir, entry.Name())
			skillPath := filepath.Join(skillDir, "SKILL.md")

			if _, err := os.Stat(skillPath); os.IsNotExist(err) {
				continue
			}

			content, err := os.ReadFile(skillPath)
			if err != nil {
				continue
			}

			isProjectLocal := strings.Contains(dir, cwd)
			if isProjectLocal {
				continue // 跳过项目本地技能
			}

			skills = append(skills, types.Skill{
				Name:        entry.Name(),
				Description: ExtractYamlField(string(content), "description"),
				Location:    "global",
				Path:        skillDir,
			})

			seen[entry.Name()] = true
		}
	}

	return skills
}

// FindLocalSkills 查找所有项目本地安装的技能
func FindLocalSkills() []types.Skill {
	var skills []types.Skill
	seen := make(map[string]bool)
	dirs := GetSearchDirs()

	// 只获取一次当前工作目录，避免在循环中重复调用
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}

	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// 去重：如果已经见过这个技能名称，就跳过
			if seen[entry.Name()] {
				continue
			}

			skillDir := filepath.Join(dir, entry.Name())
			skillPath := filepath.Join(skillDir, "SKILL.md")

			if _, err := os.Stat(skillPath); os.IsNotExist(err) {
				continue
			}

			content, err := os.ReadFile(skillPath)
			if err != nil {
				continue
			}

			isProjectLocal := strings.Contains(dir, cwd)
			if !isProjectLocal {
				continue // 跳过全局技能
			}

			skills = append(skills, types.Skill{
				Name:        entry.Name(),
				Description: ExtractYamlField(string(content), "description"),
				Location:    "project",
				Path:        skillDir,
			})

			seen[entry.Name()] = true
		}
	}

	return skills
}

// FindSkill 根据名称查找特定技能
func FindSkill(skillName string) *types.SkillLocation {
	dirs := GetSearchDirs()

	for _, dir := range dirs {
		skillPath := filepath.Join(dir, skillName, "SKILL.md")
		if _, err := os.Stat(skillPath); os.IsNotExist(err) {
			continue
		}

		return &types.SkillLocation{
			Path:    skillPath,
			BaseDir: filepath.Join(dir, skillName),
			Source:  dir,
		}
	}

	return nil
}

// getLocationType 根据是否在项目本地返回位置类型
func getLocationType(isProjectLocal bool) string {
	if isProjectLocal {
		return "project"
	}
	return "global"
}
