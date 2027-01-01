package acceptance_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/boi-family/boi-cli/internal/acceptance/modelzoo"
	llm "github.com/boi-family/boi-cli/internal/runtime/llm"
	"github.com/boi-family/boi-cli/internal/service/provider/adapters"
)

const fencedRead = "```xml\n<tool_call>\n{\"name\": \"workspace__read\", \"arguments\": {\"path\": \"README.md\"}}\n</tool_call>\n```"

// fencedModel answers first with reply, then, once it has a Tool result, with
// the README marker.
func fencedModel(t *testing.T, reply string) llm.Provider {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		content := reply
		if strings.Contains(string(body), `"role":"tool"`) {
			content = "The first line is " + modelzoo.Marker
		}
		encoded, _ := json.Marshal(content)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%s},"finish_reason":"stop"}]}`, encoded)
	}))
	t.Cleanup(server.Close)
	return adapters.NewOpenAIProvider("zoo-fenced", "fixture-key", server.URL, "zoo-model")
}

// TestQuotedToolCallIsNotRun: a model explaining the format in a code block
// calls no Tool, and the person sees the explanation whole (audit M6). Reads
// need no approval, so nothing else would stop this one.
func TestQuotedToolCallIsNotRun(t *testing.T) {
	reply := "A tool call looks like this:\n\n" + fencedRead + "\n\nThe host then runs it."
	result, _ := runZooTask(t, []llm.Provider{fencedModel(t, reply)})
	if result == nil || result.Usage.ToolCalls != 0 {
		t.Fatalf("a quoted example ran a Tool: %s", describeResult(result))
	}
	if result.Response != reply {
		t.Fatalf("the explanation was altered: %q", result.Response)
	}
}

// TestFencedToolCallIsRun: a model that wraps its real call in a code block,
// and says nothing else, still does the work.
func TestFencedToolCallIsRun(t *testing.T) {
	result, err := runZooTask(t, []llm.Provider{fencedModel(t, fencedRead)})
	if err != nil || result == nil || result.Usage.ToolCalls != 1 || !strings.Contains(result.Response, modelzoo.Marker) {
		t.Fatalf("a fenced call was not run: err=%v %s", err, describeResult(result))
	}
}
