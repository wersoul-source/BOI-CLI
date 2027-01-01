package dialect

import (
	"encoding/json"
	"strings"
	"testing"

	llm "github.com/boi-family/boi-cli/internal/runtime/llm"
)

var offered = []llm.ToolDefinition{
	{Name: "workspace__read", Parameters: map[string]any{"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}}},
	{Name: "process__run", Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"command": map[string]any{"type": "string"},
		"timeout": map[string]any{"type": "integer"},
		"env":     map[string]any{"type": "object"},
	}}},
}

func arguments(t *testing.T, call llm.ToolCallRequest) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(call.Arguments), &out); err != nil {
		t.Fatalf("arguments are not JSON: %v", err)
	}
	return out
}

func TestParseEachDialect(t *testing.T) {
	cases := []struct {
		name    string
		content string
		dialect Dialect
	}{
		{"dsml", "Let me look.\n<｜DSML｜tool_calls>\n<｜DSML｜invoke name=\"workspace__read\">\n<｜DSML｜parameter name=\"path\" string=\"true\">README.md</｜DSML｜parameter>\n</｜DSML｜invoke>\n</｜DSML｜tool_calls>", DSML},
		{"dsml ascii bar", "<|DSML|tool_calls><|DSML|invoke name=\"workspace__read\"><|DSML|parameter name=\"path\" string=\"true\">README.md</|DSML|parameter></|DSML|invoke></|DSML|tool_calls>", DSML},
		{"hermes", "Let me look.\n<tool_call>\n{\"name\": \"workspace__read\", \"arguments\": {\"path\": \"README.md\"}}\n</tool_call>", Hermes},
		{"hermes string arguments", "<tool_call>{\"name\": \"workspace__read\", \"arguments\": \"{\\\"path\\\": \\\"README.md\\\"}\"}</tool_call>", Hermes},
		{"qwen xml", "Let me look.\n<tool_call>\n<function=workspace__read>\n<parameter=path>\nREADME.md\n</parameter>\n</function>\n</tool_call>", QwenXML},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, ok := Parse(tc.content, offered)
			if !ok {
				t.Fatal("markup was not recovered")
			}
			if result.Dialect != tc.dialect || len(result.Calls) != 1 || result.Calls[0].Name != "workspace__read" {
				t.Fatalf("got %+v", result)
			}
			if got := arguments(t, result.Calls[0]); got["path"] != "README.md" || len(got) != 1 {
				t.Fatalf("arguments = %v", got)
			}
			if strings.Contains(result.Text, "tool_call") || strings.Contains(result.Text, "DSML") {
				t.Fatalf("markup left in text: %q", result.Text)
			}
		})
	}
}

// The reply seen on 2026-10-24 asked for a shell command in DSML. Its typed
// parameters follow the schema: string="false" is JSON.
func TestParseDSMLTypedParameters(t *testing.T) {
	content := "<｜DSML｜tool_calls><｜DSML｜invoke name=\"process__run\">" +
		"<｜DSML｜parameter name=\"command\" string=\"true\">go test ./...</｜DSML｜parameter>" +
		"<｜DSML｜parameter name=\"timeout\" string=\"false\">30</｜DSML｜parameter>" +
		"</｜DSML｜invoke></｜DSML｜tool_calls>"
	result, ok := Parse(content, offered)
	if !ok {
		t.Fatal("not recovered")
	}
	got := arguments(t, result.Calls[0])
	if got["command"] != "go test ./..." || got["timeout"] != float64(30) {
		t.Fatalf("arguments = %v", got)
	}
}

func TestParseQwenConvertsBySchema(t *testing.T) {
	content := "<tool_call><function=process__run><parameter=command>\nls -la\n</parameter><parameter=timeout>\n15\n</parameter><parameter=env>{\"A\":\"1\"}</parameter></function></tool_call>"
	result, ok := Parse(content, offered)
	if !ok {
		t.Fatal("not recovered")
	}
	got := arguments(t, result.Calls[0])
	if got["command"] != "ls -la" || got["timeout"] != float64(15) || got["env"].(map[string]any)["A"] != "1" {
		t.Fatalf("arguments = %v", got)
	}
}

func TestParseSeveralCalls(t *testing.T) {
	content := "<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":\"a\"}}</tool_call>\n<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":\"b\"}}</tool_call>"
	result, ok := Parse(content, offered)
	if !ok || len(result.Calls) != 2 || arguments(t, result.Calls[1])["path"] != "b" {
		t.Fatalf("got %+v ok=%v", result, ok)
	}
	if result.Calls[0].ID == result.Calls[1].ID {
		t.Fatal("recovered calls share an ID")
	}
}

// Anything not fully understood stays text: a partial recovery would run part
// of what the model asked for and drop the rest.
func TestParseRefuses(t *testing.T) {
	cases := map[string]string{
		"no markup":            "README.md says hello",
		"tool not offered":     "<tool_call>{\"name\":\"secrets__dump\",\"arguments\":{}}</tool_call>",
		"one of two unknown":   "<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":\"a\"}}</tool_call><tool_call>{\"name\":\"shell\",\"arguments\":{}}</tool_call>",
		"broken json":          "<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":</tool_call>",
		"mixed dialects":       "<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":\"a\"}}</tool_call><tool_call><function=workspace__read><parameter=path>b</parameter></function></tool_call>",
		"junk inside dsml":     "<｜DSML｜tool_calls>rm -rf /<｜DSML｜invoke name=\"workspace__read\"></｜DSML｜invoke></｜DSML｜tool_calls>",
		"wrong type":           "<tool_call><function=process__run><parameter=timeout>soon</parameter></function></tool_call>",
		"unknown inner format": "<tool_call>workspace__read README.md</tool_call>",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if result, ok := Parse(content, offered); ok {
				t.Fatalf("recovered %+v", result)
			}
		})
	}
	if _, ok := Parse("<tool_call>{\"name\":\"workspace__read\",\"arguments\":{}}</tool_call>", nil); ok {
		t.Fatal("recovered a call although no Tools were offered")
	}
}

func TestParseBoundsTheBatch(t *testing.T) {
	block := "<tool_call>{\"name\":\"workspace__read\",\"arguments\":{\"path\":\"a\"}}</tool_call>"
	if _, ok := Parse(strings.Repeat(block, MaxCalls+1), offered); ok {
		t.Fatalf("recovered more than %d calls", MaxCalls)
	}
}

func TestVisibleHidesMarkup(t *testing.T) {
	cases := map[string]string{
		"Let me look.\n<tool_call>{\"name\"":    "Let me look.",
		"Checking <｜DSML｜tool_calls><｜DSML｜inv": "Checking",
		"plain answer": "plain answer",
		"<tool_call>":  "",
	}
	for in, want := range cases {
		if got := Visible(in); got != want {
			t.Errorf("Visible(%q) = %q, want %q", in, got, want)
		}
	}
}

const (
	hermesRead = "<tool_call>\n{\"name\": \"workspace__read\", \"arguments\": {\"path\": \"README.md\"}}\n</tool_call>"
	qwenRead   = "<tool_call>\n<function=workspace__read>\n<parameter=path>\nREADME.md\n</parameter>\n</function>\n</tool_call>"
	dsmlRead   = "<｜DSML｜tool_calls>\n<｜DSML｜invoke name=\"workspace__read\">\n<｜DSML｜parameter name=\"path\" string=\"true\">README.md</｜DSML｜parameter>\n</｜DSML｜invoke>\n</｜DSML｜tool_calls>"
)

// Markup quoted in a reply that also says something is an example, not a
// request: running it would call a Tool nobody asked for (audit M6).
func TestParseLeavesQuotedExamplesAsText(t *testing.T) {
	for grammar, call := range map[string]string{"hermes": hermesRead, "qwen": qwenRead, "dsml": dsmlRead} {
		cases := map[string]string{
			"prose before":        "A tool call looks like this:\n\n```xml\n" + call + "\n```",
			"prose after":         "```\n" + call + "\n```\nThat is the format.",
			"comment inside":      "```\n# example\n" + call + "\n```",
			"tilde fence":         "Example:\n~~~\n" + call + "\n~~~",
			"longer fence":        "Example:\n````md\n```\n" + call + "\n```\n````",
			"after a fence":       "Example:\n````md\n```\nx\n```\n" + call + "\n````",
			"list item":           "Formats:\n1. ```xml\n     " + call + "\n     ```",
			"block quote":         "Example:\n> ```\n> " + call + "\n> ```",
			"crlf":                "Example:\r\n```\r\n" + call + "\r\n```\r\n",
			"unclosed fence":      "Example:\n```xml\n" + call,
			"inline code":         "Write `" + call + "` to call it.",
			"two quoted examples": "One:\n```\n" + call + "\n```\nTwo:\n```\n" + call + "\n```",
		}
		for name, content := range cases {
			t.Run(grammar+"/"+name, func(t *testing.T) {
				if result, ok := Parse(content, offered); ok {
					t.Fatalf("an example was recovered as a call: %+v", result)
				}
			})
		}
	}
}

// Some models put a real call in a code block. When the reply holds nothing
// else there is no explanation it could be an example of, so it still runs.
func TestParseRecoversAReplyThatIsOnlyAFencedCall(t *testing.T) {
	for grammar, call := range map[string]string{"hermes": hermesRead, "qwen": qwenRead, "dsml": dsmlRead} {
		cases := map[string]struct {
			content string
			calls   int
		}{
			"fenced":           {"```xml\n" + call + "\n```\n", 1},
			"tilde":            {"~~~\n" + call + "\n~~~", 1},
			"unclosed":         {"```\n" + call, 1},
			"closed on line":   {"```\n" + call + "```", 1},
			"inline code":      {"`" + call + "`", 1},
			"two in one fence": {"```\n" + call + "\n" + call + "\n```", 2},
			"two fences":       {"```\n" + call + "\n```\n\n```\n" + call + "\n```", 2},
		}
		for name, tc := range cases {
			t.Run(grammar+"/"+name, func(t *testing.T) {
				result, ok := Parse(tc.content, offered)
				if !ok || len(result.Calls) != tc.calls {
					t.Fatalf("got %+v ok=%v", result, ok)
				}
				if got := arguments(t, result.Calls[0]); got["path"] != "README.md" {
					t.Fatalf("arguments = %v", got)
				}
				if result.Text != "" {
					t.Fatalf("fence left in text: %q", result.Text)
				}
			})
		}
	}
}

// A call outside any code block still runs when the reply also quotes one or
// shows other code, and only that call runs.
func TestParseRunsOnlyTheUnquotedCall(t *testing.T) {
	example := "```\n<tool_call>{\"name\":\"process__run\",\"arguments\":{\"command\":\"ls\"}}</tool_call>\n```"
	for name, content := range map[string]string{
		"example then call": "The format is:\n" + example + "\nNow I will use it.\n" + hermesRead,
		"call then example": hermesRead + "\nThat used this format:\n" + example,
		"other code first":  "Run ```go test``` later.\n```go\nx := 1\n```\n" + hermesRead,
	} {
		t.Run(name, func(t *testing.T) {
			result, ok := Parse(content, offered)
			if !ok || len(result.Calls) != 1 || result.Calls[0].Name != "workspace__read" {
				t.Fatalf("got %+v ok=%v", result, ok)
			}
			if !strings.Contains(result.Text, "```") {
				t.Fatalf("the quoted code was dropped from the text: %q", result.Text)
			}
		})
	}
}

// A fence inside a call's own argument is data: it neither hides that call
// nor the next one.
func TestParseIgnoresFencesInsideArguments(t *testing.T) {
	run := "<tool_call><function=process__run><parameter=command>\ncat <<X\n```go\nx\nX\n</parameter></function></tool_call>"
	result, ok := Parse("Writing it.\n"+run+"\n"+qwenRead, offered)
	if !ok || len(result.Calls) != 2 {
		t.Fatalf("got %+v ok=%v", result, ok)
	}
	if got := arguments(t, result.Calls[0]); got["command"] != "cat <<X\n```go\nx\nX" {
		t.Fatalf("arguments = %v", got)
	}
}

// While streaming, a quoted example is shown and a call is not.
func TestVisibleShowsQuotedExamples(t *testing.T) {
	example := "It looks like this:\n```\n" + hermesRead + "\n```\nDone."
	if got := Visible(example); got != example {
		t.Errorf("example hidden: %q", got)
	}
	partial := "It looks like this:\n```\n<tool_call>\n{\"name\""
	if got := Visible(partial); got != partial {
		t.Errorf("partial example hidden: %q", got)
	}
	for _, text := range []string{"```xml\n" + hermesRead + "\n```", "```xml\n<tool_call>\n{\"na"} {
		if got := Visible(text); strings.Contains(got, "tool_call") {
			t.Errorf("Visible(%q) showed a call: %q", text, got)
		}
	}
	if got := Visible(example + "\n" + hermesRead); got != example {
		t.Errorf("Visible = %q", got)
	}
}
