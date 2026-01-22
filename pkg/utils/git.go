package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CloneGitRepo 克隆Git仓库到指定目录
func CloneGitRepo(repoURL, destDir string) error {
	// 确保目标目录不存在
	if _, err := os.Stat(destDir); !os.IsNotExist(err) {
		if err := os.RemoveAll(destDir); err != nil {
			return err
		}
	}

	// 确保父目录存在
	parentDir := filepath.Dir(destDir)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return err
	}

	// 执行git clone命令
	cmd := exec.Command("git", "clone", repoURL, destDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// UpdateGitRepo 更新Git仓库
func UpdateGitRepo(repoDir string) error {
	cmd := exec.Command("git", "pull")
	cmd.Dir = repoDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// IsGitRepo 检查目录是否是Git仓库
func IsGitRepo(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// ParseGitHubURL 解析GitHub URL，返回owner和repo
func ParseGitHubURL(url string) (owner, repo string) {
	// 处理HTTPS URL
	if strings.HasPrefix(url, "https://github.com/") {
		path := strings.TrimPrefix(url, "https://github.com/")
		parts := strings.Split(path, "/")
		if len(parts) >= 2 {
			owner = parts[0]
			repo = strings.TrimSuffix(parts[1], ".git")
		}
	}
	// 处理SSH URL
	if strings.HasPrefix(url, "git@github.com:") {
		path := strings.TrimPrefix(url, "git@github.com:")
		parts := strings.Split(path, "/")
		if len(parts) >= 2 {
			owner = parts[0]
			repo = strings.TrimSuffix(parts[1], ".git")
		}
	}
	return
}