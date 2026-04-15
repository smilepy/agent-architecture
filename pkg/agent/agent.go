package agent

import (
	"context"
	"fmt"
	"os"

	"github.com/smilepy/agent-architecture/internal/api"
	"github.com/smilepy/agent-architecture/internal/runtime"
	"github.com/smilepy/agent-architecture/internal/tools"
)

// Agent is the public-facing agent runner used by the HTTP server and workers.
type Agent struct {
	client api.ApiClient
	store  runtime.SessionStore
	cfg    *runtime.RuntimeConfig
	wd     string
}

// New creates an Agent using the given API client, session store, and config.
func New(client api.ApiClient, store runtime.SessionStore, cfg *runtime.RuntimeConfig) *Agent {
	wd, _ := os.Getwd()
	return &Agent{client: client, store: store, cfg: cfg, wd: wd}
}

// NewDefault creates an Agent with default (file-backed) settings.
func NewDefault() (*Agent, error) {
	wd, _ := os.Getwd()
	cfg, err := runtime.NewConfigLoader(wd).Load()
	if err != nil {
		cfg = runtime.DefaultConfig()
	}

	client := api.NewAnthropicClient("", "", "")
	store, err := runtime.NewSessionStoreFromConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("session store: %w", err)
	}
	return &Agent{client: client, store: store, cfg: cfg, wd: wd}, nil
}

// Run executes a single agent turn and returns the full response.
func (a *Agent) Run(ctx context.Context, req RunRequest) (*RunResponse, error) {
	session, err := a.resolveSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	cfg := a.cfg
	if req.Model != "" {
		c := *a.cfg
		c.Model = req.Model
		cfg = &c
	}
	if req.MaxIterations > 0 {
		c := *cfg
		c.Feature.MaxIterations = req.MaxIterations
		cfg = &c
	}

	bashTimeout := int(cfg.BashTimeoutDuration().Seconds())
	executor := tools.NewDefaultExecutor(a.wd, bashTimeout)

	rt := runtime.NewConversationRuntime(runtime.Options{
		Session:       session,
		APIClient:     a.client,
		ToolExecutor:  executor,
		SessionStore:  a.store,
		Config:        cfg,
		WorkspaceRoot: a.wd,
	})

	summary, err := rt.RunTurn(ctx, req.Prompt)
	if err != nil {
		return nil, err
	}

	return &RunResponse{
		SessionID:  summary.SessionID,
		Text:       summary.FinalText,
		StopReason: summary.StopReason,
		Usage: RunUsage{
			InputTokens:      int64(summary.InputTokens),
			OutputTokens:     int64(summary.OutputTokens),
			EstimatedCostUSD: summary.EstimatedCostUSD,
		},
	}, nil
}

func (a *Agent) resolveSession(ctx context.Context, sessionID string) (*runtime.Session, error) {
	ctrl := runtime.NewSessionControl(a.store)
	switch sessionID {
	case "", "new":
		return runtime.NewSession(a.cfg.Model, a.wd), nil
	case "latest":
		sess, err := a.store.LoadLatest(ctx)
		if err != nil || sess == nil {
			return runtime.NewSession(a.cfg.Model, a.wd), nil
		}
		return sess, nil
	default:
		sess, err := ctrl.Resume(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		if sess == nil {
			return nil, fmt.Errorf("session not found: %s", sessionID)
		}
		return sess, nil
	}
}
