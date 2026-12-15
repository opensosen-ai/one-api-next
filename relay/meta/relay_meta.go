package meta

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/perryles/one-api-next/common/ctxkey"
	"github.com/perryles/one-api-next/model"
	"github.com/perryles/one-api-next/relay/relaymode"
)

type Meta struct {
	Mode         int
	ChannelType  int
	ChannelID    string
	ChannelId    int
	TokenId      int
	TokenName    string
	UserId       int
	Group        string
	ModelMapping map[string]string
	// BaseURL is the proxy url set in the channel config
	BaseURL  string
	APIKey   string
	Config   model.ChannelConfig
	IsStream bool
	// OriginModelName is the model name from the raw user request
	OriginModelName string
	// ActualModelName is the model name after mapping
	ActualModelName    string
	RequestURLPath     string
	PromptTokens       int // only for DoResponse
	ForcedSystemPrompt string
	StartTime          time.Time
	PlanId              int    // UserPlan.Id if using subscription, 0 if using quota
	BillingType         string // "request" or "token"
	SessionKey          string
	// Protocol 是原始入站协议名（如 chat.completions / responses / messages），用于日志。
	// Protocol is the original inbound protocol name (for logs).
	// 版本: v0.0.25
	// 日期: 2026-12-15
	Protocol string
	// ClientIP 是请求来源客户端 IP，用于日志。
	// ClientIP is the client IP of the request, for logs.
	// 版本: v0.0.25
	// 日期: 2026-12-15
	ClientIP string
}

func GetByContext(c *gin.Context) *Meta {
	meta := Meta{
		Mode:               relaymode.GetByPath(c.Request.URL.Path),
		ChannelType:        c.GetInt(ctxkey.Channel),
		ChannelId:          c.GetInt(ctxkey.ChannelId),
		TokenId:            c.GetInt(ctxkey.TokenId),
		TokenName:          c.GetString(ctxkey.TokenName),
		UserId:             c.GetInt(ctxkey.Id),
		Group:              c.GetString(ctxkey.Group),
		ModelMapping:       c.GetStringMapString(ctxkey.ModelMapping),
		OriginModelName:    c.GetString(ctxkey.RequestModel),
		BaseURL:            c.GetString(ctxkey.BaseURL),
		APIKey:             strings.TrimPrefix(c.Request.Header.Get("Authorization"), "Bearer "),
		RequestURLPath:     c.Request.URL.String(),
		ForcedSystemPrompt: c.GetString(ctxkey.SystemPrompt),
		StartTime:          time.Now(),
		PlanId:            c.GetInt(ctxkey.PlanId),
		BillingType:       c.GetString(ctxkey.BillingType),
		SessionKey:        c.GetString(ctxkey.SessionKey),
		Protocol:          c.GetString(ctxkey.InboundProtocol),
		ClientIP:          c.ClientIP(),
	}
	cfg, ok := c.Get(ctxkey.Config)
	if ok {
		meta.Config = cfg.(model.ChannelConfig)
	}
	meta.ChannelID = c.GetString(ctxkey.ChannelID)
	return &meta
}
