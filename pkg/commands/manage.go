package commands

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fatih/color"

	"skills/pkg/types"
	"skills/pkg/utils"
)

// skillItem 表示技能项
type skillItem struct {
	name     string
	selected bool
}

// model 表示应用程序状态
type model struct {
	items         []skillItem
	cursor        int
	selected      map[int]struct{}
	globalSkills  []types.Skill
	projectSkills []types.Skill
}

// initModel 初始化模型
func initModel() model {
	globalSkills := utils.FindGlobalSkills()
	projectSkills := utils.FindLocalSkills()

	// 创建技能项列表
	var items []skillItem
	selected := make(map[int]struct{})

	// 检查项目中已有的技能
	projectSkillMap := make(map[string]bool)
	for _, skill := range projectSkills {
		projectSkillMap[skill.Name] = true
	}

	// 添加全局技能到列表
	for i, skill := range globalSkills {
		// 如果技能已在项目中，默认选中
		isSelected := projectSkillMap[skill.Name]
		items = append(items, skillItem{name: skill.Name, selected: isSelected})
		if isSelected {
			selected[i] = struct{}{}
		}
	}

	return model{
		items:         items,
		selected:      selected,
		globalSkills:  globalSkills,
		projectSkills: projectSkills,
	}
}

// Init 初始化应用程序
func (m model) Init() tea.Cmd {
	return nil
}

// Update 更新应用程序状态
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case " ", "enter":
			// 切换选中状态
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
			// 更新项目技能
			m.items[m.cursor].selected = !m.items[m.cursor].selected
		case "s":
			// 保存并退出
			return m, tea.Quit
		}
	}
	return m, nil
}

// View 渲染应用程序界面
func (m model) View() string {
	s := color.BlueString("管理技能 - 从全局添加到项目\n\n")
	s += "使用上下键导航，空格键选择，q 退出，s 保存并退出\n\n"

	for i, item := range m.items {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if item.selected {
			checked = "x"
		}

		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, item.name)
	}

	s += "\n"
	s += fmt.Sprintf("已选择 %d 个技能\n", len(m.selected))
	s += "\n"
	s += color.YellowString("提示：已在项目中的技能默认被选中\n")

	return s
}

// ManageSkills 交互式管理技能
func ManageSkills() {
	p := tea.NewProgram(initModel())

	m, err := p.Run()
	if err != nil {
		color.Red("错误: 无法运行交互式管理: %v\n", err)
		os.Exit(1)
	}

	// 获取最终模型状态
	finalModel, ok := m.(model)
	if !ok {
		return
	}

	// 处理选中的技能
	// 1. 对于勾选的技能，如果不在项目中，添加它
	// 2. 对于未勾选的技能，如果在项目中，删除它

	// 创建项目技能映射，方便快速查找
	projectSkillMap := make(map[string]bool)
	for _, skill := range finalModel.projectSkills {
		projectSkillMap[skill.Name] = true
	}

	// 创建勾选技能映射
	selectedSkillMap := make(map[string]bool)
	for _, item := range finalModel.items {
		if item.selected {
			selectedSkillMap[item.name] = true
		}
	}

	// 处理勾选的技能
	for skillName := range selectedSkillMap {
		if !projectSkillMap[skillName] {
			AddSkill(skillName)
		}
	}

	// 处理未勾选的技能
	for skillName := range projectSkillMap {
		if !selectedSkillMap[skillName] {
			RemoveSkill(skillName)
		}
	}

	color.Green("技能管理完成！\n")
}
