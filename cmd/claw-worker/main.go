package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/smilepy/agent-architecture/internal/api"
	"github.com/smilepy/agent-architecture/internal/runtime"
	"github.com/smilepy/agent-architecture/internal/tools"
)

// workerTask is read from CLAW_TASK_JSON env var or stdin.
type workerTask struct {
	Prompt        string `json:"prompt"`
	SessionID     string `json:"session_id,omitempty"`
	Model         string `json:"model,omitempty"`
	MaxIterations int    `json:"max_iterations,omitempty"`
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		cancel()
	}()

	task, err := loadTask()
	if err != nil {
		log.Fatalf("load task: %v", err)
	}

	if err := runTask(ctx, task); err != nil {
		log.Fatalf("task failed: %v", err)
	}
}

func loadTask() (*workerTask, error) {
	if raw := os.Getenv("CLAW_TASK_JSON"); raw != "" {
		var t workerTask
		if err := json.Unmarshal([]byte(raw), &t); err != nil {
			return nil, fmt.Errorf("parse CLAW_TASK_JSON: %w", err)
		}
		return &t, nil
	}

	if len(os.Args) > 1 {
		prompt := ""
		for i, a := range os.Args[1:] {
			if i > 0 {
				prompt += " "
			}
			prompt += a
		}
		return &workerTask{Prompt: prompt}, nil
	}

	var t workerTask
	if err := json.NewDecoder(os.Stdin).Decode(&t); err != nil {
		return nil, fmt.Errorf("read task from stdin: %w", err)
	}
	return &t, nil
}

func runTask(ctx context.Context, task *workerTask) error {
	wd, _ := os.Getwd()
	cfg, err := runtime.NewConfigLoader(wd).Load()
	if err != nil {
		cfg = runtime.DefaultConfig()
	}

	if task.Model != "" {
		cfg.Model = task.Model
	}
	if task.MaxIterations > 0 {
		cfg.Feature.MaxIterations = task.MaxIterations
	}

	apiClient := api.NewAnthropicClient("", "", "")
	store, err := runtime.NewSessionStoreFromConfig(cfg)
	if err != nil {
		return fmt.Errorf("session store: %w", err)
	}

	ctrl := runtime.NewSessionControl(store)
	var session *runtime.Session
	switch task.SessionID {
	case "", "new":
		session = runtime.NewSession(cfg.Model, wd)
	default:
		session, err = ctrl.Resume(ctx, task.SessionID)
		if err != nil || session == nil {
			return fmt.Errorf("session not found: %s", task.SessionID)
		}
	}

	bashTimeout := int(cfg.BashTimeoutDuration().Seconds())
	executor := tools.NewDefaultExecutor(wd, bashTimeout)
	systemPrompts := runtime.BuildSystemPrompts(wd)

	rt := runtime.NewConversationRuntime(runtime.Options{
		Session:       session,
		APIClient:     apiClient,
		ToolExecutor:  executor,
		SessionStore:  store,
		Config:        cfg,
		WorkspaceRoot: wd,
	})
	rt.SetSystemPrompts(systemPrompts...)

	summary, err := rt.RunTurn(ctx, task.Prompt)
	if err != nil {
		return err
	}

	fmt.Println(summary.FinalText)
	log.Printf("session=%s tokens=%d+%d cost=$%.4f",
		summary.SessionID, summary.InputTokens, summary.OutputTokens, summary.EstimatedCostUSD)
	return nil
}
