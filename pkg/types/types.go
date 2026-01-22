package types

// Skill 表示一个技能的信息
type Skill struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Location    string   `json:"location"`
	Path        string   `json:"path"`
}

// SkillLocation 表示技能的位置信息
type SkillLocation struct {
	Path   string `json:"path"`
	BaseDir string `json:"baseDir"`
	Source string `json:"source"`
}