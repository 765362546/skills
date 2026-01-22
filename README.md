# Skills

trae项目技能加载器，参考 OpenSkills 项目，用于管理 trae 项目的技能。

## ✨ 什么是 Skills？

Skills 是一个 trae 项目技能加载器，允许您从各种来源安装、管理和使用技能。它与 trae IDE 的技能系统兼容，并且可以在 trae IDE 中无缝使用。

## 🚀 快速开始

```bash

./skills install anthropics/skills -g # 安装全局技能
./skills install anthropics/skills   # 安装项目技能
anthropics/skills 可以替换成任何 trae 项目的技能仓库，例如：
- anthropics/skills
- trae-community/skills
- your-org/skills

./skills list # 列出项目本地技能
./skills list -g # 列出全局技能
./skills list -a # 列出所有技能（包括全局）
./skills list -l # 列出技能并显示描述,可以结合-g和-a选项

./skills add <skill-name> # 添加技能到项目本地
./skills remove <skill-name> # 从项目本地移除技能
./skills manage # 交互式管理（添加/删除）全局技能到当前项目

./skills read <skill-name> --global # 读取全局技能内容
```

默认情况下，skill安装到 ./.trae/skills 下，使用 --global 选项会安装到~/.trae/skills 下

## ✅ 为什么选择 Skills？

- **与 trae IDE 完全兼容** - 为 trae 项目量身定制的技能管理工具
- **通用性** - 支持从多种来源安装技能
- **便捷管理** - 提供完整的技能管理命令集
- **项目友好** - 技能存在于您的项目中，可以进行版本控制
- **隐私友好** - 可以从本地路径或私有 git 仓库安装

## 🧠 工作原理

Skills 允许您从各种来源（如 GitHub 仓库、本地路径等）安装技能，并将它们组织到适当的目录结构中。当您需要使用特定技能时，可以通过 `read` 命令加载技能内容。

## 🔧 安装技能

### 从 GitHub 仓库安装
```bash
./skills install anthropics/skills
```

### 从本地路径安装
```bash
./skills install ./local-skills/my-skill
```

### 从私有 Git 仓库安装
```bash
./skills install git@github.com:your-org/private-skills.git
```

