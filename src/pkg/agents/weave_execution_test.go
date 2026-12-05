// SPDX-License-Identifier: MIT
// Copyright (c) 2026 dr.max
package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/maximilien/weave-cli/src/pkg/mcp"
)

func TestMain(m *testing.M) {
	if os.Getenv("WEAVE_AGENT_PROTOCOL_HELPER") == "1" {
		scanner := bufio.NewScanner(os.Stdin)
		calls := 0
		for scanner.Scan() {
			var request struct {
				ID     *int   `json:"id"`
				Method string `json:"method"`
			}
			if json.Unmarshal(scanner.Bytes(), &request) != nil || request.ID == nil {
				continue
			}
			response := map[string]interface{}{"jsonrpc": "2.0", "id": *request.ID, "result": map[string]interface{}{"content": []interface{}{map[string]string{"type": "text", "text": "fixture result"}}}}
			if request.Method == "tools/call" {
				calls++
				mode := os.Getenv("WEAVE_AGENT_PROTOCOL_MODE")
				if mode == "failure" || (mode == "retry" && calls == 1) {
					delete(response, "result")
					response["error"] = map[string]interface{}{"code": -1, "message": "fixture rejected"}
				}
			}
			_ = json.NewEncoder(os.Stdout).Encode(response)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestWeaveAgentProtocolExecution(t *testing.T) {
	for _, mode := range []string{"success", "retry", "failure"} {
		t.Run(mode, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("WEAVE_AGENT_PROTOCOL_HELPER", "1")
			t.Setenv("WEAVE_AGENT_PROTOCOL_MODE", mode)
			client, err := mcp.NewClient(os.Args[0])
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			a := NewWeaveAgent(client)
			a.SetVerbose(true)
			result, err := a.Execute(context.Background(), &WeaveAgentCommand{Tool: "echo", Arguments: map[string]interface{}{"value": "fixture"}, Timeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			got := result.(*WeaveAgentResult)
			wantRetries := 0
			if mode == "retry" {
				wantRetries = 1
			}
			if mode == "failure" {
				wantRetries = 4
			}
			if got.Success != (mode != "failure") || got.Retries != wantRetries {
				t.Fatalf("result=%+v", got)
			}
			if mode == "failure" && got.Error == "" {
				t.Fatal("missing failure diagnostic")
			}
			if mode != "failure" && got.Output == nil {
				t.Fatal("missing output")
			}
		})
	}
}
