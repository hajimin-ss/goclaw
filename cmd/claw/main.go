// cmd/claw/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"

	ctxpkg "github.com/hajimin-ss/internal/context"
	"github.com/hajimin-ss/internal/engine"
	"github.com/hajimin-ss/internal/feishu"
	"github.com/hajimin-ss/internal/provider"
	"github.com/hajimin-ss/internal/qq"
	"github.com/hajimin-ss/internal/schema"
	"github.com/hajimin-ss/internal/tools"
	"github.com/larksuite/oapi-sdk-go/v3/core/httpserverext"
)

// cmd/claw/main.go

func main() {
	if os.Getenv("ZHIPU_API_KEY") == "" {
		log.Fatal("请先导出 ZHIPU_API_KEY 环境变量")
	}

	workDir, _ := os.Getwd()
	workDir += "/workspace"

	llmProvider := provider.NewZhipuOpenAIProvider("gpt-5.6-luna")

	registry := tools.NewRegistry()
	registry.Register(tools.NewReadFileTool(workDir))
	registry.Register(tools.NewWriteFileTool(workDir))
	registry.Register(tools.NewBashTool(workDir))
	registry.Register(tools.NewEditFileTool(workDir))

	eng := engine.NewAgentEngine(llmProvider, registry, false, false)

	// 假设一个bot绑定一个session
	sessionID := "test_command_intercept_001"
	sess := ctxpkg.GlobalSessionMgr.GetOrCreate(sessionID, workDir)
	sess.Append(schema.Message{Role: schema.RoleUser, Content: ""})

	platform := strings.ToLower(strings.TrimSpace(os.Getenv("BOT_PLATFORM")))
	switch platform {
	case "", "feishu":
		bot := feishu.NewFeishuBot(eng, sess)
		registry.Use(func(ctx context.Context, call schema.ToolCall) (bool, string) {
			argsStr := string(call.Arguments)
			if !feishu.IsDangerousCommand(call.Name, argsStr) {
				return true, ""
			}
			return feishu.GlobalApprovalMgr.WaitForApproval(call.ID, call.Name, argsStr, bot.Reporter())
		})

		handler := httpserverext.NewEventHandlerFunc(bot.GetEventDispatcher())
		http.HandleFunc("/webhook/event", handler)
		log.Printf("go-tiny-claw 飞书服务端已启动，正在监听 :48080")
		if err := http.ListenAndServe(":48080", nil); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	case "qq":
		bot, err := qq.NewBot(eng)
		if err != nil {
			log.Fatalf("初始化 QQ Bot 失败: %v", err)
		}
		registry.Use(func(ctx context.Context, call schema.ToolCall) (bool, string) {
			argsStr := string(call.Arguments)
			if !qq.IsDangerousCommand(call.Name, argsStr) {
				return true, ""
			}
			return qq.GlobalApprovalMgr.WaitForApproval(call.ID, call.Name, argsStr, bot.Reporter())
		})

		log.Printf("go-tiny-claw 正在连接 QQ Gateway WebSocket")
		if err := bot.Start(context.Background()); err != nil {
			log.Fatalf("QQ Gateway 连接失败: %v", err)
		}
	default:
		log.Fatalf("不支持的 BOT_PLATFORM: %q（可选值：feishu、qq）", platform)
	}
}
