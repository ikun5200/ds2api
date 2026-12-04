package config

import "testing"

type mockModelAliasReader map[string]string

func (m mockModelAliasReader) ModelAliases() map[string]string { return m }

func TestResolveModelDirectDeepSeek(t *testing.T) {
	got, ok := ResolveModel(nil, "deepseek-v4-flash")
	if !ok || got != "deepseek-v4-flash" {
		t.Fatalf("expected deepseek-v4-flash, got ok=%v model=%q", ok, got)
	}
}

func TestResolveModelFlashAndCustomAlias(t *testing.T) {
	for _, requested := range []string{"deepseek-flash", "DeepSeek-Flash", "my-flash"} {
		got, ok := ResolveModel(mockModelAliasReader{"my-flash": "deepseek-flash"}, requested)
		if !ok || got != "deepseek-flash" {
			t.Fatalf("ResolveModel(%q) = (%q, %v), want (deepseek-flash, true)", requested, got, ok)
		}
	}
	if thinking, search, ok := GetModelConfig("deepseek-flash"); !ok || !thinking || search {
		t.Fatalf("unexpected flash defaults: thinking=%v search=%v ok=%v", thinking, search, ok)
	}
}

func TestResolveModelDirectDeepSeekNoThinking(t *testing.T) {
	got, ok := ResolveModel(nil, "deepseek-v4-flash-nothinking")
	if !ok || got != "deepseek-v4-flash-nothinking" {
		t.Fatalf("expected deepseek-v4-flash-nothinking, got ok=%v model=%q", ok, got)
	}
}

func TestResolveSearchModelAndCustomAlias(t *testing.T) {
	store := mockModelAliasReader{"my-search": "deepseek-flash-search"}
	for _, tc := range []struct {
		requested string
		resolved  string
		thinking  bool
	}{
		{"deepseek-flash-search", "deepseek-flash-search", true},
		{"DeepSeek-Flash-Search", "deepseek-flash-search", true},
		{"my-search", "deepseek-flash-search", true},
		{"deepseek-flash-search-nothinking", "deepseek-flash-search-nothinking", false},
		{"my-search-nothinking", "deepseek-flash-search-nothinking", false},
	} {
		t.Run(tc.requested, func(t *testing.T) {
			resolved, ok := ResolveModel(store, tc.requested)
			if !ok || resolved != tc.resolved {
				t.Fatalf("ResolveModel(%q) = (%q, %v)", tc.requested, resolved, ok)
			}
			if thinking, search, ok := GetModelConfig(resolved); !ok || thinking != tc.thinking || !search {
				t.Fatalf("unexpected mode defaults: thinking=%v search=%v ok=%v", thinking, search, ok)
			}
			if model, ok := OpenAIModelByID(store, tc.requested); !ok || model.ID != "deepseek-flash-search" {
				t.Fatalf("unexpected model metadata: %#v, ok=%v", model, ok)
			}
			if model, ok := OllamaModelByID(store, tc.requested); !ok || model.ID != "deepseek-flash-search" {
				t.Fatalf("unexpected Ollama model metadata: %#v, ok=%v", model, ok)
			}
		})
	}
}

func TestResolveModelAlias(t *testing.T) {
	got, ok := ResolveModel(nil, "gpt-4.1")
	if !ok || got != "deepseek-v4-flash" {
		t.Fatalf("expected alias gpt-4.1 -> deepseek-v4-flash, got ok=%v model=%q", ok, got)
	}
}

func TestResolveLatestOpenAIAlias(t *testing.T) {
	got, ok := ResolveModel(nil, "gpt-5.5")
	if !ok || got != "deepseek-v4-flash" {
		t.Fatalf("expected alias gpt-5.5 -> deepseek-v4-flash, got ok=%v model=%q", ok, got)
	}
}

func TestResolveExpandedHistoricalAliases(t *testing.T) {
	cases := []struct {
		name  string
		model string
		want  string
	}{
		{name: "openai old chatgpt", model: "chatgpt-4o", want: "deepseek-v4-flash"},
		{name: "openai codex max", model: "gpt-5.1-codex-max", want: "deepseek-v4-pro"},
		{name: "openai deep research", model: "o3-deep-research", want: "deepseek-v4-pro-search"},
		{name: "openai historical reasoning", model: "o1-preview", want: "deepseek-v4-pro"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := ResolveModel(nil, tc.model)
			if !ok || got != tc.want {
				t.Fatalf("expected alias %s -> %s, got ok=%v model=%q", tc.model, tc.want, ok, got)
			}
		})
	}
}

func TestResolveModelUnknown(t *testing.T) {
	_, ok := ResolveModel(nil, "totally-custom-model")
	if ok {
		t.Fatal("expected unknown model to fail resolve")
	}
}

func TestResolveModelUnknownKnownFamilyName(t *testing.T) {
	_, ok := ResolveModel(nil, "gpt-5.5-pro-search")
	if ok {
		t.Fatal("expected unknown known-family model to fail resolve without alias")
	}
}

func TestResolveModelLegacyDeepSeekAliases(t *testing.T) {
	cases := []struct {
		model    string
		want     string
		thinking bool
		search   bool
	}{
		{model: "deepseek-chat", want: "deepseek-flash-nothinking", thinking: false, search: false},
		{model: "deepseek-reasoner", want: "deepseek-flash", thinking: true, search: false},
		{model: "deepseek-chat-search", want: "deepseek-flash-search-nothinking", thinking: false, search: true},
		{model: "deepseek-reasoner-search", want: "deepseek-flash-search", thinking: true, search: true},
	}
	for _, tc := range cases {
		t.Run(tc.model, func(t *testing.T) {
			got, ok := ResolveModel(nil, tc.model)
			if !ok || got != tc.want {
				t.Fatalf("ResolveModel(%q) = (%q, %v), want (%q, true)", tc.model, got, ok, tc.want)
			}
			thinking, search, ok := GetModelConfig(got)
			if !ok || thinking != tc.thinking || search != tc.search {
				t.Fatalf("model %q modes: thinking=%v search=%v ok=%v", got, thinking, search, ok)
			}
		})
	}
}

func TestResolveModelRejectsUnsupportedDeepSeekIDs(t *testing.T) {
	legacyModels := []string{
		"deepseek-expert-chat",
		"deepseek-expert-reasoner",
		"deepseek-vision-chat",
	}
	for _, model := range legacyModels {
		if got, ok := ResolveModel(nil, model); ok {
			t.Fatalf("expected legacy model %q to be rejected, got %q", model, got)
		}
	}
}

func TestResolveModelRejectsRetiredHistoricalModels(t *testing.T) {
	retiredModels := []string{
		"claude-sonnet-4-6",
		"gemini-2.5-flash",
		"gpt-3.5-turbo",
	}
	for _, model := range retiredModels {
		if got, ok := ResolveModel(nil, model); ok {
			t.Fatalf("expected retired model %q to be rejected, got %q", model, got)
		}
	}
}

func TestResolveModelDirectDeepSeekExpert(t *testing.T) {
	got, ok := ResolveModel(nil, "deepseek-v4-pro")
	if !ok || got != "deepseek-v4-pro" {
		t.Fatalf("expected deepseek-v4-pro, got ok=%v model=%q", ok, got)
	}
}

func TestResolveModelCustomAliasToExpert(t *testing.T) {
	got, ok := ResolveModel(mockModelAliasReader{
		"my-expert-model": "deepseek-v4-pro-search",
	}, "my-expert-model")
	if !ok || got != "deepseek-v4-pro-search" {
		t.Fatalf("expected alias -> deepseek-v4-pro-search, got ok=%v model=%q", ok, got)
	}
}

func TestResolveModelCustomAliasToVision(t *testing.T) {
	got, ok := ResolveModel(mockModelAliasReader{
		"my-vision-model": "deepseek-v4-vision",
	}, "my-vision-model")
	if !ok || got != "deepseek-v4-vision" {
		t.Fatalf("expected alias -> deepseek-v4-vision, got ok=%v model=%q", ok, got)
	}
}
