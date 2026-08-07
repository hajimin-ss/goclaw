package main

import (
	"context"
	"log"
	"os"

	"github.com/hajimin-ss/internal/engine"
	"github.com/hajimin-ss/internal/provider"
	"github.com/hajimin-ss/internal/tools"
)

func main() {
	// 确保已设置 ZHIPU_API_KEY
	if os.Getenv("OPENAI_KEY") == "" {
		log.Fatal("请先导出 OPENAI_KEY 环境变量")
	}

	workDir, _ := os.Getwd()

	// 1. 初始化真实的 Provider大脑 (指向智谱 GLM-4.5)
	// 这里你可以任意切换 NewZhipuClaudeProvider 或 NewZhipuOpenAIProvider，效果完全一致！
	llmProvider := provider.NewOpenAIProvider("gpt-5.4")

	registry := tools.NewRegistry()

	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))

	// 实例化核心引擎，关闭慢思考阶段，享受 YOLO 急速模式
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, false)

	// 发起一个需要连贯物理动作的任务
	prompt := `
    请帮我执行以下操作：
    1. 在powershell中用 bash 查看一下当前文件夹都有什么文件，返回内容。
    2. 帮我写一个简单的 helloworld.txt 文件,使用UTF-8编码格式输出 "其实我喜欢你，张佳谊"。
    3. 用 bash 查看这个 txt 文件，并解释内容表达了什么意思。
    `

	err := eng.Run(context.Background(), prompt)
	if err != nil {
		log.Fatalf("引擎运行崩溃: %v", err)
	}

}
