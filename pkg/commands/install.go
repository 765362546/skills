package commands

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatih/color"

	"skills/pkg/utils"
)

// InstallSkill 从GitHub、Git URL或本地目录安装技能
func InstallSkill(source string, global bool, universal bool, yes bool) {
	// 确定安装目录
	installDir := utils.GetSkillsDir(!global, universal)

	// 确保安装目录存在
	if err := os.MkdirAll(installDir, 0755); err != nil {
		color.Red("Error: Failed to create installation directory: %v\n", err)
		os.Exit(1)
	}

	var skillDirs []string

	// 检查source是否为本地目录
	if info, err := os.Stat(source); err == nil && info.IsDir() {
		// 从本地目录安装
		color.Cyan("Installing skill from local directory: %s\n", source)
		skillDirs = findSkillsInDir(source)
	} else {
		// 处理GitHub URL格式 (owner/repo)
		var repoURL string
		if !strings.Contains(source, "://") && !strings.Contains(source, "@") {
			repoURL = "https://github.com/" + source
		} else {
			repoURL = source
		}

		// 创建临时目录
		tempDir := filepath.Join(os.TempDir(), "openskills-temp-"+time.Now().Format("20060102150405"))
		defer os.RemoveAll(tempDir)

		color.Cyan("Installing skill from %s\n", repoURL)

		// 克隆仓库到临时目录
		if err := utils.CloneGitRepo(repoURL, tempDir); err != nil {
			color.Red("Error: Failed to clone repository: %v\n", err)
			os.Exit(1)
		}

		// 检查仓库中的技能
		skillDirs = findSkillsInDir(tempDir)
	}

	if len(skillDirs) == 0 {
		color.Red("Error: No SKILL.md files found in source\n")
		os.Exit(1)
	}

	// 安装找到的技能
	installedCount := 0
	for _, skillDir := range skillDirs {
		skillName := filepath.Base(skillDir)
		targetPath := filepath.Join(installDir, skillName)

		// 检查目标目录是否已存在
		if _, err := os.Stat(targetPath); err == nil {
			if yes {
				// 自动覆盖
				color.Yellow("Overwriting existing skill: %s\n", skillName)
				if err := os.RemoveAll(targetPath); err != nil {
					color.Red("Error: Failed to remove existing skill: %v\n", err)
					continue
				}
			} else {
				color.Yellow("Skill %s already exists. Skipping.\n", skillName)
				continue
			}
		}

		// 复制技能目录
		if err := copyDir(skillDir, targetPath); err != nil {
			color.Red("Error: Failed to install skill %s: %v\n", skillName, err)
			continue
		}

		color.Green("Successfully installed skill: %s\n", skillName)
		installedCount++
	}

	color.Green("Installation complete: %d skill(s) installed\n", installedCount)
}

// findSkillsInDir 查找目录中的所有技能
func findSkillsInDir(dir string) []string {
	var skillDirs []string

	// 遍历目录
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过 .git 目录
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		// 检查是否有 SKILL.md 文件
		if info.IsDir() {
			skillMdPath := filepath.Join(path, "SKILL.md")
			if _, err := os.Stat(skillMdPath); err == nil {
				skillDirs = append(skillDirs, path)
				// 跳过子目录，因为技能是顶级目录
				return filepath.SkipDir
			}
		}

		return nil
	})

	if err != nil {
		color.Red("Error: Failed to search for skills: %v\n", err)
		return nil
	}

	return skillDirs
}

// copyDir 复制目录
func copyDir(src, dst string) error {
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
			if err := copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			// 复制文件
			content, err := os.ReadFile(srcPath)
			if err != nil {
				return err
			}
			// 确保文件有读取权限，使用 0644 作为默认权限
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
