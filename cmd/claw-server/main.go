package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/smilepy/agent-architecture/internal/api"
	"github.com/smilepy/agent-architecture/internal/runtime"
	"github.com/smilepy/agent-architecture/internal/tools"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	wd, _ := os.Getwd()
	cfg, err := runtime.NewConfigLoader(wd).Load()
	if err != nil {
		cfg = runtime.DefaultConfig()
	}

	apiClient := api.NewAnthropicClient("", "", "")
	store, err := runtime.NewSessionStoreFromConfig(cfg)
	if err != nil {
		log.Fatalf("session store: %v", err)
	}

	srv := &server{
		client: apiClient,
		store:  store,
		cfg:    cfg,
		wd:     wd,
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/healthz", srv.healthz)
	r.Post("/v1/run", srv.run)
	r.Post("/v1/run/stream", srv.runStream)

	httpSrv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 600 * time.Second,
	}

	go func() {
		log.Printf("claw-server listening on :%s", port)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	log.Println("server stopped")
}

type server struct {
	client api.ApiClient
	store  runtime.SessionStore
	cfg    *runtime.RuntimeConfig
	wd     string
}

type runRequest struct {
	Prompt        string `json:"prompt"`
	SessionID     string `json:"session_id,omitempty"`
	Model         string `json:"model,omitempty"`
	MaxIterations int    `json:"max_iterations,omitempty"`
}

type runResponse struct {
	SessionID    string  `json:"session_id"`
	Text         string  `json:"text"`
	StopReason   string  `json:"stop_reason"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	CostUSD      float64 `json:"cost_usd"`
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
}

func (s *server) newRuntime(ctx context.Context, req runRequest) (*runtime.ConversationRuntime, error) {
	session, err := s.resolveSession(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	cfg := s.cfg
	if req.Model != "" {
		c := *s.cfg
		c.Model = req.Model
		cfg = &c
	}
	if req.MaxIterations > 0 {
		c := *cfg
		c.Feature.MaxIterations = req.MaxIterations
		cfg = &c
	}

	bashTimeout := int(cfg.BashTimeoutDuration().Seconds())
	executor := tools.NewDefaultExecutor(s.wd, bashTimeout)

	rt := runtime.NewConversationRuntime(runtime.Options{
		Session:       session,
		APIClient:     s.client,
		ToolExecutor:  executor,
		SessionStore:  s.store,
		Config:        cfg,
		WorkspaceRoot: s.wd,
	})
	return rt, nil
}

func (s *server) run(w http.ResponseWriter, r *http.Request) {
	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	rt, err := s.newRuntime(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	summary, err := rt.RunTurn(r.Context(), req.Prompt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(runResponse{
		SessionID:    summary.SessionID,
		Text:         summary.FinalText,
		StopReason:   summary.StopReason,
		InputTokens:  summary.InputTokens,
		OutputTokens: summary.OutputTokens,
		CostUSD:      summary.EstimatedCostUSD,
	})
}

func (s *server) runStream(w http.ResponseWriter, r *http.Request) {
	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	rt, err := s.newRuntime(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	ch, err := rt.RunTurnStream(r.Context(), req.Prompt)
	if err != nil {
		fmt.Fprintf(w, "data: {\"error\":\"%v\"}\n\n", err)
		flusher.Flush()
		return
	}

	for event := range ch {
		if event.Error != nil {
			data, _ := json.Marshal(map[string]string{"type": "error", "error": event.Error.Error()})
			fmt.Fprintf(w, "data: %s\n\n", data)
		} else {
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
		}
		flusher.Flush()
	}
}

func (s *server) resolveSession(ctx context.Context, sessionID string) (*runtime.Session, error) {
	ctrl := runtime.NewSessionControl(s.store)
	switch sessionID {
	case "", "new":
		return runtime.NewSession(s.cfg.Model, s.wd), nil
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
