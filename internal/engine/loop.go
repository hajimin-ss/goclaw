package engine

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/hajimin-ss/internal/provider"
	"github.com/hajimin-ss/internal/schema"
	"github.com/hajimin-ss/internal/tools"
)

type AgentEngine struct {
	provider       provider.LLMProvider
	registry       tools.Registry
	WorkDir        string
	EnableThinking bool //慢思考开关
}

func NewAgentEngine(p provider.LLMProvider, r tools.Registry, workDir string, enableThinking bool) *AgentEngine {
	return &AgentEngine{
		provider:       p,
		registry:       r,
		WorkDir:        workDir,
		EnableThinking: enableThinking,
	}
}

func (e *AgentEngine) Run(ctx context.Context, userPrompt string) error {
	log.Printf("[Engine] 引擎启动，锁定工作区: %s\n", e.WorkDir)

	contextHistory := []schema.Message{
		{
			Role:    schema.RoleSystem,
			Content: "You are go-tiny-claw, an expert coding assistant. You have full access to tools in the workspace.",
		},
		{
			Role:    schema.RoleUser,
			Content: userPrompt,
		},
	}

	turnCount := 0

	for {
		turnCount++
		log.Printf("========== [Turn %d] 开始 ==========\n", turnCount)

		availableTools := e.registry.GetAvailableTools()
		if e.EnableThinking {
			log.Println("[Engine][Phase 1] 剥夺工具访问权，强制进入慢思考与规划阶段...")

			// 慢思考 核心机制：传入的 availableTools 为 nil！
			thinkResp, err := e.provider.Generate(ctx, contextHistory, nil)
			if err != nil {
				return fmt.Errorf("Thinking 阶段生成失败: %w", err)
			}

			// 如果模型输出了思考过程，我们将其作为 Assistant 消息追加到上下文中
			if thinkResp.Content != "" {
				fmt.Printf("🧠 [内部思考 Trace]: %s\n", thinkResp.Content)
				contextHistory = append(contextHistory, *thinkResp)
			}
		}

		log.Println("[Engine][Phase 2] 恢复工具挂载，等待模型采取行动...")

		actionResp, err := e.provider.Generate(ctx, contextHistory, availableTools)
		if err != nil {
			return fmt.Errorf("Action 阶段生成失败: %w", err)
		}

		contextHistory = append(contextHistory, *actionResp)

		if actionResp.Content != "" {
			fmt.Printf("🤖 [对外回复]: %s\n", actionResp.Content)
		}

		if len(actionResp.ToolCalls) == 0 {
			log.Println("[Engine] 任务完成，退出循环。")
			break
		}

		log.Printf("[Engine] 模型请求调用 %d 个工具...\n", len(actionResp.ToolCalls))

		//为工具开辟返回schema空间
		observMsg := make([]schema.Message, len(actionResp.ToolCalls))
		//创建 waitgroup用于阻塞等待所有协程完成
		var wag sync.WaitGroup

		for id, toolCall := range actionResp.ToolCalls {
			wag.Add(1)
			//并发 调用工具
			go func(id int, tool schema.ToolCall) {
				//协程结束就关闭 计数器减一
				defer wag.Done()
				log.Printf("  -> [Go-%d] 🛠️ 触发并行执行: %s\n", id, tool.Name)

				result := e.registry.Execute(ctx, tool)

				if result.IsError {
					log.Printf("  -> ❌ 工具执行报错: %s\n", result.Output)
				} else {
					log.Printf("  -> ✅ 工具执行成功 (返回 %d 字节)\n", len(result.Output))
				}

				observationMsg := schema.Message{
					Role:       schema.RoleUser,
					Content:    result.Output,
					ToolCallID: toolCall.ID,
				}
				observMsg[id] = observationMsg
			}(id, toolCall)
		}

		//等待全部协程结束
		wag.Wait()
		log.Println("[Engine] 所有并发工具执行完毕，开始聚合观察结果 (Observation)...")
		for _, msg := range observMsg {
			contextHistory = append(contextHistory, msg)
		}
	}
	return nil
}
