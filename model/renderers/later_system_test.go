package renderers

import (
	"reflect"
	"regexp"
	"testing"

	"github.com/ollama/ollama/api"
)

func TestRenderersPreserveLaterSystemTurns(t *testing.T) {
	for _, name := range []string{"qwen3-coder", "olmo3", "olmo3.1", "olmo3-think", "olmo3-32b-think"} {
		t.Run(name, func(t *testing.T) {
			messages := []api.Message{
				{Role: "system", Content: "intro"},
				{Role: "user", Content: "first"},
				{Role: "system", Content: "new context"},
				{Role: "user", Content: "second"},
				{Role: "system", Content: "final context"},
			}
			prompt, err := rendererForName(name).Render(messages, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			turnPattern := regexp.MustCompile(`<\|im_start\|>(system|user)\n([^\n]*)<\|im_end\|>`)
			got := make([]string, 0, len(messages))
			for _, turn := range turnPattern.FindAllStringSubmatch(prompt, -1) {
				got = append(got, turn[1]+":"+turn[2])
			}
			header := "system:intro"
			if name == "olmo3-think" || name == "olmo3-32b-think" {
				header += " You do not currently have access to any functions. <functions></functions>"
			}
			want := []string{header, "user:first", "system:new context", "user:second", "system:final context"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("turns = %q, want %q", got, want)
			}
		})
	}
}
