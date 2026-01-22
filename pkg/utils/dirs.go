package utils

import (
	"os"
	"path/filepath"
)

// GetSkillsDir 获取技能目录路径
func GetSkillsDir(projectLocal bool, universal bool) string {
	folder := ".trae/skills"
	if universal {
		folder = ".agent/skills"
	}

	if projectLocal {
		cwd, err := os.Getwd()
		if err != nil {
			return filepath.Join(getHomeDir(), folder)
		}
		return filepath.Join(cwd, folder)
	}

	return filepath.Join(getHomeDir(), folder)
}

// GetSearchDirs 获取所有可搜索的技能目录，按优先级排序
// 优先级: 项目 .agent > 全局 .agent > 项目 .trae > 全局 .trae
func GetSearchDirs() []string {
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}
	home := getHomeDir()

	return []string{
		filepath.Join(cwd, ".agent/skills"),  // 1. 项目通用 (.agent)
		filepath.Join(home, ".agent/skills"), // 2. 全局通用 (.agent)
		filepath.Join(cwd, ".trae/skills"),   // 3. 项目 trae
		filepath.Join(home, ".trae/skills"),  // 4. 全局 trae
	}
}

// getHomeDir 获取用户主目录
func getHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
