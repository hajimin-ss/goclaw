// Package qq connects the agent engine to the QQ Bot Gateway WebSocket API.
package qq

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	ctxpkg "github.com/hajimin-ss/internal/context"
	"github.com/hajimin-ss/internal/engine"
	"github.com/hajimin-ss/internal/schema"
	"github.com/tencent-connect/botgo"
	"github.com/tencent-connect/botgo/dto"
	qqmessage "github.com/tencent-connect/botgo/dto/message"
	"github.com/tencent-connect/botgo/event"
	"github.com/tencent-connect/botgo/openapi"
	"github.com/tencent-connect/botgo/token"
	"golang.org/x/oauth2"
)

// Bot owns QQ credentials, the QQ OpenAPI client, and the shared agent engine.
type Bot struct {
	api         openapi.OpenAPI
	engine      *engine.AgentEngine
	tokenSource oauth2.TokenSource
	intents     dto.Intent
	reporterMu  sync.RWMutex
	r           *Reporter
}

// NewBot initializes the QQ access-token source and registers Gateway handlers.
func NewBot(eng *engine.AgentEngine) (*Bot, error) {
	credentials := &token.QQBotCredentials{
		//AppID:     strings.TrimSpace(os.Getenv("QQBOT_APP_ID")),
		AppID:     strings.TrimSpace("1905369678"),
		AppSecret: strings.TrimSpace(os.Getenv("QQBOT_APP_SECRET")),
	}
	if credentials.AppID == "" || credentials.AppSecret == "" {
		return nil, fmt.Errorf("请设置 QQBOT_APP_ID 和 QQBOT_APP_SECRET")
	}

	tokenSource := token.NewQQBotTokenSource(credentials)
	if err := token.StartRefreshAccessToken(context.Background(), tokenSource); err != nil {
		return nil, fmt.Errorf("获取 QQ Bot access token: %w", err)
	}

	b := &Bot{
		api:         botgo.NewOpenAPI(credentials.AppID, tokenSource).WithTimeout(10 * time.Second),
		engine:      eng,
		tokenSource: tokenSource,
	}

	// RegisterHandlers is process-global in the official SDK, so one QQ bot is
	// supported per process. The returned intent is sent during Gateway identify.
	b.intents = event.RegisterHandlers(
		event.GroupATMessageEventHandler(b.handleGroupATMessage),
		event.C2CMessageEventHandler(b.handleC2CMessage),
	)

	return b, nil
}

// Start opens and maintains the outbound Gateway WebSocket connection.
// It blocks while the bot is running and reconnects through the SDK's manager.
func (b *Bot) Start(ctx context.Context) error {
	endpoint, err := b.api.WS(ctx, nil, "")
	if err != nil {
		return fmt.Errorf("获取 QQ Gateway 地址: %w", err)
	}
	return botgo.NewSessionManager().Start(endpoint, b.tokenSource, &b.intents)
}

func (b *Bot) handleGroupATMessage(_ *dto.WSPayload, data *dto.WSGroupATMessageData) error {
	prompt := strings.TrimSpace(qqmessage.ETLInput(data.Content))
	if prompt == "" {
		return nil
	}
	if b.resolveApprovalCommand(prompt) {
		return nil
	}

	log.Printf("[QQ] 收到群 %s 的 @ 消息", data.GroupID)
	reporter := newGroupReporter(b.api, data.GroupID, data.ID)
	go b.runAgent(b.getSession("qq:group:"+data.GroupID, prompt), reporter)
	return nil
}

func (b *Bot) handleC2CMessage(_ *dto.WSPayload, data *dto.WSC2CMessageData) error {
	if data.Author == nil || data.Author.ID == "" {
		return fmt.Errorf("QQ 私聊消息缺少发送者 ID")
	}

	prompt := strings.TrimSpace(data.Content)
	if prompt == "" {
		return nil
	}
	if b.resolveApprovalCommand(prompt) {
		return nil
	}

	log.Printf("[QQ] 收到用户 %s 的私聊消息", data.Author.ID)
	reporter := newC2CReporter(b.api, data.Author.ID, data.ID)
	go b.runAgent(b.getSession("qq:c2c:"+data.Author.ID, prompt), reporter)
	return nil
}

func (b *Bot) getSession(id, prompt string) *ctxpkg.Session {
	workDir, err := os.Getwd()
	if err != nil {
		workDir = "."
	}
	session := ctxpkg.GlobalSessionMgr.GetOrCreate(id, workDir)
	session.Append(schema.Message{Role: schema.RoleUser, Content: prompt})
	return session
}

func (b *Bot) runAgent(session *ctxpkg.Session, reporter *Reporter) {
	b.reporterMu.Lock()
	b.r = reporter
	b.reporterMu.Unlock()

	if err := b.engine.Run(context.Background(), session, reporter); err != nil {
		reporter.send(fmt.Sprintf("Agent 运行失败: %v", err))
	}
}

// Reporter returns the conversation reporter used to request dangerous-action approval.
func (b *Bot) Reporter() *Reporter {
	b.reporterMu.RLock()
	defer b.reporterMu.RUnlock()
	return b.r
}

func (b *Bot) resolveApprovalCommand(prompt string) bool {
	fields := strings.Fields(prompt)
	if len(fields) != 2 {
		return false
	}

	switch strings.ToLower(fields[0]) {
	case "approve":
		GlobalApprovalMgr.ResolveApproval(fields[1], true, "人类管理员已批准操作")
		log.Printf("[QQ] 已批准任务 %s", fields[1])
		return true
	case "reject":
		GlobalApprovalMgr.ResolveApproval(fields[1], false, "人类管理员认为该操作存在极高风险，已拒绝")
		log.Printf("[QQ] 已拒绝任务 %s", fields[1])
		return true
	default:
		return false
	}
}

type conversationKind int

const (
	conversationGroup conversationKind = iota
	conversationC2C
)

// Reporter forwards engine progress to the matching QQ group or C2C conversation.
// QQ deduplicates passive replies by message ID and sequence, so sends are serialized.
type Reporter struct {
	api       openapi.OpenAPI
	kind      conversationKind
	targetID  string
	messageID string

	mu      sync.Mutex
	nextSeq uint32
}

func newGroupReporter(api openapi.OpenAPI, groupID, messageID string) *Reporter {
	return &Reporter{api: api, kind: conversationGroup, targetID: groupID, messageID: messageID}
}

func newC2CReporter(api openapi.OpenAPI, userID, messageID string) *Reporter {
	return &Reporter{api: api, kind: conversationC2C, targetID: userID, messageID: messageID}
}

func (r *Reporter) send(content string) {
	content = strings.TrimSpace(content)
	if content == "" {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextSeq++
	message := &dto.MessageToCreate{
		Content: content,
		MsgID:   r.messageID,
		MsgSeq:  r.nextSeq,
	}

	var err error
	if r.kind == conversationGroup {
		_, err = r.api.PostGroupMessage(context.Background(), r.targetID, message)
	} else {
		_, err = r.api.PostC2CMessage(context.Background(), r.targetID, message)
	}
	if err != nil {
		log.Printf("[QQ] 发送消息失败: %v", err)
	}
}

func (r *Reporter) OnThinking(context.Context) {
	r.send("正在思考...")
}

func (r *Reporter) OnToolCall(_ context.Context, toolName, _ string) {
	r.send(fmt.Sprintf("正在执行工具：%s", toolName))
}

func (r *Reporter) OnToolResult(_ context.Context, toolName, result string, isError bool) {
	if isError {
		r.send(fmt.Sprintf("工具执行失败（%s）：%s", toolName, result))
		return
	}
	r.send(fmt.Sprintf("工具执行完成：%s", toolName))
}

func (r *Reporter) OnMessage(_ context.Context, content string) {
	r.send(content)
}

var _ engine.Reporter = (*Reporter)(nil)
