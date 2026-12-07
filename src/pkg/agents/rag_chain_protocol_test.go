package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/llm"
	"github.com/maximilien/weave-cli/src/pkg/vectordb"
	"github.com/stretchr/testify/require"
)

type chainTransport func(*http.Request) (*http.Response, error)

func (f chainTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func protocolRAGChain(t *testing.T, failSecond bool) ([]Agent, func() []string) {
	t.Helper()
	prompts := []string{}
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		prompt := ""
		for _, m := range body.Messages {
			prompt += m.Content
		}
		mu.Lock()
		prompts = append(prompts, prompt)
		count := len(prompts)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if failSecond && count == 2 {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"message":"fixture failure","type":"invalid_request_error"}}`)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"id": "fixture", "object": "chat.completion", "model": "gpt-4o", "choices": []interface{}{map[string]interface{}{"index": 0, "message": map[string]string{"role": "assistant", "content": fmt.Sprintf("answer-%d", count)}, "finish_reason": "stop"}}})
	}))
	t.Cleanup(server.Close)
	base, err := url.Parse(server.URL)
	require.NoError(t, err)
	client, err := llm.NewOpenAIClientWithHTTP("fixture-key", &http.Client{Transport: chainTransport(func(r *http.Request) (*http.Response, error) {
		clone := r.Clone(r.Context())
		u := *r.URL
		u.Scheme = base.Scheme
		u.Host = base.Host
		clone.URL = &u
		return server.Client().Transport.RoundTrip(clone)
	})})
	require.NoError(t, err)
	agents := []Agent{}
	for _, name := range []string{"draft", "review", "summarize"} {
		cfg := &CustomAgentConfig{Name: name, Type: "rag", SystemPrompt: "Answer from the evidence.", LLM: CustomAgentLLMConfig{Model: "gpt-4o", MaxTokens: 100}, Response: CustomAgentResponseConfig{MaxContextChunks: 5}}
		cfg.applyDefaults()
		agent, err := NewRAGAgent(cfg, client)
		require.NoError(t, err)
		agents = append(agents, agent)
	}
	return agents, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), prompts...) }
}
func chainEvidence() *RAGInput {
	return &RAGInput{Query: "What happened?", Results: []*vectordb.QueryResult{{Document: vectordb.Document{ID: "source-1", Content: "source evidence"}, Score: .9}}}
}

func TestRAGChainExecutesEveryCompletionWithEvidence(t *testing.T) {
	agents, prompts := protocolRAGChain(t, false)
	input := chainEvidence()
	response, err := NewAgentChain(agents, nil).Execute(context.Background(), input)
	require.NoError(t, err)
	require.Len(t, prompts(), 3, "all real RAG agents must reach the completion endpoint")
	require.Equal(t, "answer-3", response.FinalOutput.(*RAGOutput).Answer)
	require.Empty(t, input.PreviousAnswer)
	for i, prompt := range prompts() {
		require.Contains(t, prompt, input.Query)
		require.Contains(t, prompt, "source evidence")
		if i > 0 {
			require.Contains(t, prompt, fmt.Sprintf("answer-%d", i))
		}
	}
	for _, output := range response.AllOutputs {
		require.NoError(t, output.Error)
	}
}
func TestRAGChainIndependentInputsAndFailureModes(t *testing.T) {
	t.Run("without context passing", func(t *testing.T) {
		agents, prompts := protocolRAGChain(t, false)
		result, err := NewAgentChain(agents, &ChainConfig{PassContext: false}).Execute(context.Background(), chainEvidence())
		require.NoError(t, err)
		require.Len(t, prompts(), 3)
		require.Equal(t, "answer-3", result.FinalOutput.(*RAGOutput).Answer)
		require.False(t, strings.Contains(prompts()[1], "answer-1"))
	})
	for _, fast := range []bool{false, true} {
		t.Run(fmt.Sprintf("fail fast %t", fast), func(t *testing.T) {
			agents, prompts := protocolRAGChain(t, true)
			response, err := NewAgentChain(agents, &ChainConfig{PassContext: true, FailFast: fast}).Execute(context.Background(), chainEvidence())
			if fast {
				require.ErrorContains(t, err, "review")
				require.Len(t, prompts(), 2)
			} else {
				require.NoError(t, err)
				require.Len(t, prompts(), 3)
				require.Equal(t, "answer-3", response.FinalOutput.(*RAGOutput).Answer)
				require.Contains(t, prompts()[2], "answer-1")
			}
			require.Error(t, response.AllOutputs[1].Error)
		})
	}
	t.Run("cancelled before execution", func(t *testing.T) {
		agents, prompts := protocolRAGChain(t, false)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := NewAgentChain(agents, nil).Execute(ctx, chainEvidence())
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, prompts())
	})
}

type cancellingRAG struct {
	Agent
	cancel context.CancelFunc
}

func (a cancellingRAG) Execute(ctx context.Context, input interface{}) (interface{}, error) {
	output, err := a.Agent.Execute(ctx, input)
	a.cancel()
	return output, err
}
func TestRAGChainCancellationDoesNotReturnStaleSuccess(t *testing.T) {
	agents, prompts := protocolRAGChain(t, false)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	agents[0] = cancellingRAG{Agent: agents[0], cancel: cancel}
	response, err := NewAgentChain(agents, nil).Execute(ctx, chainEvidence())
	require.ErrorIs(t, err, context.Canceled)
	require.Len(t, prompts(), 1)
	require.Equal(t, 1, response.AgentsExecuted)
	ctx, stop := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer stop()
	_, err = NewAgentChain(agents, nil).Execute(ctx, chainEvidence())
	require.ErrorIs(t, err, context.DeadlineExceeded)
}
