// cmd/claw/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/hajimin-ss/internal/engine"
	"github.com/hajimin-ss/internal/feishu"
	"github.com/hajimin-ss/internal/provider"
	"github.com/hajimin-ss/internal/qq"
	"github.com/hajimin-ss/internal/tools"
	"github.com/larksuite/oapi-sdk-go/v3/core/httpserverext"
)

func main() {
	// 1. 初始化引擎依赖
	workDir, _ := os.Getwd()

	// 默认使用智谱 GLM-4
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("请先导出 ZHIPU_API_KEY 环境变量")
	}
	llmProvider := provider.NewZhipuOpenAIProvider("gpt-5.6-luna")

	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))
	registry.Register(tools.NewEditFileTool(workDir))

	// 开启慢思考
	eng := engine.NewAgentEngine(llmProvider, registry, workDir, true)

	//platform := strings.ToLower(strings.TrimSpace(os.Getenv("BOT_PLATFORM")))
	platform := "qq"
	switch platform {
	case "", "feishu":
		bot := feishu.NewFeishuBot(eng)
		handler := httpserverext.NewEventHandlerFunc(bot.GetEventDispatcher())
		http.HandleFunc("/webhook/event", handler)
		log.Printf("go-tiny-claw 飞书回调地址: /webhook/event")
	case "qq":
		bot, err := qq.NewBot(eng)
		if err != nil {
			log.Fatalf("初始化 QQ Bot 失败: %v", err)
		}
		log.Printf("go-tiny-claw 正在连接 QQ Gateway WebSocket")
		if err := bot.Start(context.Background()); err != nil {
			log.Fatalf("QQ Gateway 连接失败: %v", err)
		}
		return
	default:
		log.Fatalf("不支持的 BOT_PLATFORM: %q（可选值：feishu、qq）", platform)
	}

	port := ":48080"
	log.Printf("go-tiny-claw 服务端已启动，正在监听 %s 端口\n", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
