# BiliNote (MVP)

[![Go Report Card](https://goreportcard.com/badge/github.com/your-username/bilinote)](https://goreportcard.com/report/github.com/your-username/bilinote)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> **BiliNote** 是一个基于命令行的 AI Agent，旨在帮助开发者快速消化 Bilibili 上的技术教程。它不仅仅是总结，更是你的“AI 课代表”。

---

## ✨ 核心特性

- **🧠 AI 驱动**：支持 **DeepSeek-V3** (推荐) 和 **OpenAI (GPT-4o)**，将冗长的字幕转换为包含代码块、核心概念和学习建议的结构化 Markdown 笔记。
- **🛡️ B站数据接入**：内置 **Wbi 签名算法** 和 **Cookie 注入机制**，能够稳定获取视频元数据和字幕（CC）。
- **🎨 优雅的 CLI 体验**：使用 **Cobra** 构建命令行，采用 **Spinner** 实现 Loading 动画与进度展示。
- **🔌 可插拔设计**：业务逻辑与底层实现分离，未来可轻松扩展支持 YouTube 或本地 Whisper 模型。

## 🛠️ 技术栈

- **Language**: Golang 1.21+
- **CLI Framework**: [Cobra](https://github.com/spf13/cobra)
- **HTTP Client**: [Resty](https://github.com/go-resty/resty)
- **JSON Parsing**: [GJSON](https://github.com/tidwall/gjson)
- **LLM SDK**: [go-openai](https://github.com/sashabaranov/go-openai)
- **UI/Spinner**: [go-spinner](https://github.com/briandowns/spinner)

## 📦 安装说明

### 源码编译

确保你已安装 Go 环境：

```bash
git clone https://github.com/your-username/bilinote.git
cd bilinote
go mod tidy
go build -o bilinote cmd/bilinote/main.go
```

## ⚙️ 配置指南

在项目根目录创建 `.env` 文件（或设置系统环境变量）：

```ini
# --- AI 模型配置 (推荐 DeepSeek，性价比极高) ---
LLM_API_KEY=sk-xxxxxxxxxxxxxxxx
LLM_BASE_URL=https://api.deepseek.com
LLM_MODEL=deepseek-chat

# --- B站身份配置 (可选，但推荐) ---
# 获取方式：登录 B站 -> F12 -> Application -> Cookies -> SESSDATA
#如果不填，将以游客模式运行，部分视频可能无法获取字幕
BILIBILI_SESSDATA=xxxxxx,xxxxx
```

## 🚀 使用方法

```bash
# 基础用法 (默认输出到当前目录)
./bilinote -b BV1fD4y1m7TD

# 指定输出文件名
./bilinote -b BV1fD4y1m7TD -o ./notes/Go_Concurrency.md

# 查看帮助
./bilinote --help
```

## 🗺️ Roadmap

当前版本为 **MVP (v0.1.0)**，我们正朝着终极的多模态 AI Agent 演进：

- [x] **v0.1 (MVP)**: 字幕抓取 + LLM 文本总结 + 工业级 CLI 架构
- [ ] **v0.2**: 支持 RAG (检索增强生成)，允许针对视频内容提问
- [ ] **v0.3**: 集成 **Whisper**，支持无字幕视频 (Audio -> Text)
- [ ] **v0.4 (Ultimate)**: 集成 **Vision Model** (GPT-4o/Qwen-VL)，识别视频关键帧代码与图表

## 🤝 贡献与协议

欢迎提交 Issue 和 PR！本项目仅供学习交流使用，请勿用于非法爬取或商业用途。

License: MIT