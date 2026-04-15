package main

import (
	"context"
	"fmt"
	"os"

	"github.com/smilepy/agent-architecture/internal/api"
	"github.com/smilepy/agent-architecture/internal/commands"
	"github.com/smilepy/agent-architecture/internal/repl"
	"github.com/smilepy/agent-architecture/internal/runtime"
	"github.com/smilepy/agent-architecture/internal/tools"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "claw",
		Short: "claw - AI agent CLI powered by Claude",
	}

	var (
		flagModel     string
		flagSessionID string
		flagNoSave    bool
	)

	promptCmd := &cobra.Command{
		Use:   "prompt <message>",
		Short: "Send a single prompt and print the response",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runPrompt(cmd.Context(), args, flagModel, flagSessionID, flagNoSave)
		},
	}
	promptCmd.Flags().StringVarP(&flagModel, "model", "m", "", "Model alias or ID")
	promptCmd.Flags().StringVarP(&flagSessionID, "session", "s", "", "Session ID to resume")
	promptCmd.Flags().BoolVar(&flagNoSave, "no-save", false, "Do not persist session")

	replCmd := &cobra.Command{
		Use:   "repl",
		Short: "Start an interactive REPL session",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runREPL(cmd.Context(), flagModel, flagSessionID)
		},
	}
	replCmd.Flags().StringVarP(&flagModel, "model", "m", "", "Model alias or ID")
	replCmd.Flags().StringVarP(&flagSessionID, "session", "s", "", "Session ID to resume (or 'latest')")

	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a .claw/settings.json in the current directory",
		RunE: func(cmd *cobra.Command, args []string) error {
			wd, _ := os.Getwd()
			return runtime.Bootstrap(wd)
		},
	}

	root.AddCommand(promptCmd, replCmd, initCmd)

	if err := root.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func buildRuntime(ctx context.Context, model, sessionID string, noSave bool) (*runtime.ConversationRuntime, error) {
	wd, _ := os.Getwd()
	cfg, err := runtime.NewConfigLoader(wd).Load()
	if err != nil {
		cfg = runtime.DefaultConfig()
	}
	if model != "" {
		cfg.Model = model
	}

	client := api.NewAnthropicClient("", "", "")

	var store runtime.SessionStore
	if noSave {
		store = runtime.NopSessionStore{}
	} else {
		store, err = runtime.NewSessionStoreFromConfig(cfg)
		if err != nil {
			return nil, fmt.Errorf("session store: %w", err)
		}
	}

	ctrl := runtime.NewSessionControl(store)
	var session *runtime.Session
	switch sessionID {
	case "latest":
		session, err = ctrl.Resume(ctx, "latest")
		if err != nil || session == nil {
			session = runtime.NewSession(cfg.Model, wd)
		}
	case "":
		session = runtime.NewSession(cfg.Model, wd)
	default:
		session, err = ctrl.Resume(ctx, sessionID)
		if err != nil || session == nil {
			session = runtime.NewSession(cfg.Model, wd)
		}
	}

	bashTimeout := int(cfg.BashTimeoutDuration().Seconds())
	executor := tools.NewDefaultExecutor(wd, bashTimeout)
	systemPrompts := runtime.BuildSystemPrompts(wd)

	rt := runtime.NewConversationRuntime(runtime.Options{
		Session:       session,
		APIClient:     client,
		ToolExecutor:  executor,
		SessionStore:  store,
		Config:        cfg,
		WorkspaceRoot: wd,
	})
	rt.SetSystemPrompts(systemPrompts...)
	return rt, nil
}

func runPrompt(ctx context.Context, args []string, model, sessionID string, noSave bool) error {
	prompt := ""
	for i, a := range args {
		if i > 0 {
			prompt += " "
		}
		prompt += a
	}

	rt, err := buildRuntime(ctx, model, sessionID, noSave)
	if err != nil {
		return err
	}

	summary, err := rt.RunTurn(ctx, prompt)
	if err != nil {
		return err
	}

	fmt.Println(summary.FinalText)
	fmt.Fprintf(os.Stderr, "[tokens: %d in / %d out | cost: $%.4f]\n",
		summary.InputTokens, summary.OutputTokens, summary.EstimatedCostUSD)
	return nil
}

func runREPL(ctx context.Context, model, sessionID string) error {
	rt, err := buildRuntime(ctx, model, sessionID, false)
	if err != nil {
		return err
	}

	cmdRegistry := commands.NewDefaultRegistry()
	renderer := repl.NewRenderer(os.Stdout)

	handler := func(ctx context.Context, line string) (bool, error) {
		if len(line) > 0 && line[0] == '/' {
			parts := splitArgs(line[1:])
			if len(parts) == 0 {
				return false, nil
			}
			cmdName := parts[0]
			if cmdName == "exit" || cmdName == "quit" {
				return true, nil
			}
			cmd, ok := cmdRegistry.Get(cmdName)
			if !ok {
				fmt.Fprintf(os.Stdout, "Unknown command: /%s\n", cmdName)
				return false, nil
			}
			env := commands.CommandEnv{
				Args:      parts[1:],
				SessionID: rt.SessionID(),
				Out:       os.Stdout,
			}
			return false, cmd.Handle(ctx, env)
		}

		summary, err := rt.RunTurn(ctx, line)
		if err != nil {
			renderer.RenderError(err)
			return false, nil
		}
		renderer.RenderText(summary.FinalText)
		renderer.RenderUsage(int64(summary.InputTokens), int64(summary.OutputTokens), summary.EstimatedCostUSD)
		return false, nil
	}

	r := repl.New(os.Stdin, os.Stdout, repl.DefaultPrompt, handler)
	return r.Run(ctx)
}

func splitArgs(s string) []string {
	var parts []string
	current := ""
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
