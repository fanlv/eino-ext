/*
 * Copyright 2026 CloudWeGo Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package agenticclaude

import (
	"context"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
)

func TestGetAllowedToolNames(t *testing.T) {
	t.Run("deduplicate function and server tools", func(t *testing.T) {
		got, err := getAllowedToolNames(&schema.AgenticToolChoice{
			Type: schema.ToolChoiceAllowed,
			Allowed: &schema.AgenticAllowedToolChoice{
				Tools: []*schema.AllowedTool{
					{FunctionName: "fn"},
					{FunctionName: "fn"},
					{ServerTool: &schema.AllowedServerTool{Name: string(ServerToolNameWebFetch)}},
					{ServerTool: &schema.AllowedServerTool{Name: string(ServerToolNameWebFetch)}},
				},
			},
		})
		if err != nil {
			t.Fatalf("getAllowedToolNames() error = %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("len(getAllowedToolNames()) = %d, want 2", len(got))
		}
		if got[0] != "fn" || got[1] != string(ServerToolNameWebFetch) {
			t.Fatalf("getAllowedToolNames() = %#v", got)
		}
	})

	t.Run("empty server tool name", func(t *testing.T) {
		_, err := getAllowedToolNames(&schema.AgenticToolChoice{
			Type: schema.ToolChoiceForced,
			Forced: &schema.AgenticForcedToolChoice{
				Tools: []*schema.AllowedTool{
					{ServerTool: &schema.AllowedServerTool{}},
				},
			},
		})
		if err == nil || err.Error() != "server tool name is empty" {
			t.Fatalf("getAllowedToolNames() error = %v", err)
		}
	})

	t.Run("mcp tool unsupported", func(t *testing.T) {
		_, err := getAllowedToolNames(&schema.AgenticToolChoice{
			Type: schema.ToolChoiceAllowed,
			Allowed: &schema.AgenticAllowedToolChoice{
				Tools: []*schema.AllowedTool{
					{MCPTool: &schema.AllowedMCPTool{ServerLabel: "srv", Name: "tool"}},
				},
			},
		})
		if err == nil || err.Error() != "mcp tools are not supported yet" {
			t.Fatalf("getAllowedToolNames() error = %v", err)
		}
	})
}

func TestPopulateToolChoice(t *testing.T) {
	disableParallelToolUse := true
	m := &Model{disableParallelToolUse: &disableParallelToolUse}

	t.Run("forbidden", func(t *testing.T) {
		req := &anthropic.MessageNewParams{}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{Type: schema.ToolChoiceForbidden},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfNone == nil {
			t.Fatalf("populateToolChoice() did not set none tool choice")
		}
	})

	t.Run("allowed with specific tools is unsupported", func(t *testing.T) {
		req := &anthropic.MessageNewParams{}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{
				Type: schema.ToolChoiceAllowed,
				Allowed: &schema.AgenticAllowedToolChoice{
					Tools: []*schema.AllowedTool{{FunctionName: "fn"}},
				},
			},
		})
		if err == nil || err.Error() != "tool choice 'allowed' with specific tools is not supported" {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
	})

	t.Run("forced without tools", func(t *testing.T) {
		req := &anthropic.MessageNewParams{}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{Type: schema.ToolChoiceForced},
		})
		if err == nil || err.Error() != "tool choice is forced but no tools are provided" {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
	})

	t.Run("forced with explicit function name", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn"}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{
				Type: schema.ToolChoiceForced,
				Forced: &schema.AgenticForcedToolChoice{
					Tools: []*schema.AllowedTool{{FunctionName: "fn"}},
				},
			},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfTool == nil {
			t.Fatalf("populateToolChoice() did not set tool choice")
		}
		if req.ToolChoice.OfTool.Name != "fn" {
			t.Fatalf("tool choice name = %q, want %q", req.ToolChoice.OfTool.Name, "fn")
		}
		if !req.ToolChoice.OfTool.DisableParallelToolUse.Valid() || !req.ToolChoice.OfTool.DisableParallelToolUse.Value {
			t.Fatalf("disable_parallel_tool_use = %#v, want true", req.ToolChoice.OfTool.DisableParallelToolUse)
		}
	})

	t.Run("forced with explicit server tool name", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfWebSearchTool20260209: &anthropic.WebSearchTool20260209Param{}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{
				Type: schema.ToolChoiceForced,
				Forced: &schema.AgenticForcedToolChoice{
					Tools: []*schema.AllowedTool{{ServerTool: &schema.AllowedServerTool{Name: string(ServerToolNameWebSearch)}}},
				},
			},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfTool == nil {
			t.Fatalf("populateToolChoice() did not set tool choice")
		}
		if req.ToolChoice.OfTool.Name != string(ServerToolNameWebSearch) {
			t.Fatalf("tool choice name = %q, want %q", req.ToolChoice.OfTool.Name, string(ServerToolNameWebSearch))
		}
	})

	t.Run("forced with expanded code execution tool name", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfCodeExecutionTool20260120: &anthropic.CodeExecutionTool20260120Param{}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{
				Type: schema.ToolChoiceForced,
				Forced: &schema.AgenticForcedToolChoice{
					Tools: []*schema.AllowedTool{{ServerTool: &schema.AllowedServerTool{Name: string(ServerToolNameBashCodeExecution)}}},
				},
			},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfTool == nil {
			t.Fatalf("populateToolChoice() did not set tool choice")
		}
		if req.ToolChoice.OfTool.Name != string(ServerToolNameBashCodeExecution) {
			t.Fatalf("tool choice name = %q, want %q", req.ToolChoice.OfTool.Name, string(ServerToolNameBashCodeExecution))
		}
	})

	t.Run("forced with single tool falls back to tool", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn"}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{Type: schema.ToolChoiceForced},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfTool == nil || req.ToolChoice.OfTool.Name != "fn" {
			t.Fatalf("tool choice = %#v, want tool fn", req.ToolChoice)
		}
	})

	t.Run("forced with multiple tools falls back to any", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn1"}},
				{OfTool: &anthropic.ToolParam{Name: "fn2"}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{Type: schema.ToolChoiceForced},
		})
		if err != nil {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
		if req.ToolChoice.OfAny == nil {
			t.Fatalf("populateToolChoice() did not set any tool choice")
		}
	})

	t.Run("forced tool not found", func(t *testing.T) {
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn"}},
			},
		}
		err := m.populateToolChoice(req, &model.Options{
			AgenticToolChoice: &schema.AgenticToolChoice{
				Type: schema.ToolChoiceForced,
				Forced: &schema.AgenticForcedToolChoice{
					Tools: []*schema.AllowedTool{{FunctionName: "other"}},
				},
			},
		})
		if err == nil || err.Error() != `forced tool "other" is not found in the provided tools` {
			t.Fatalf("populateToolChoice() error = %v", err)
		}
	})
}

func TestPopulateTools(t *testing.T) {
	m := &Model{}
	req := &anthropic.MessageNewParams{}
	options := &model.Options{
		Tools:             []*schema.ToolInfo{testToolInfo("call_tool")},
		DeferredTools:     []*schema.ToolInfo{testToolInfo("deferred_tool")},
		ToolSearchTool:    testToolInfo("client_tool_search"),
		AgenticToolChoice: nil,
	}
	specOptions := &claudeOptions{
		serverTools: []*ServerToolConfig{
			{
				WebFetch20260309: &anthropic.WebFetchTool20260309Param{},
			},
		},
	}

	if err := m.populateTools(req, options, specOptions); err != nil {
		t.Fatalf("populateTools() error = %v", err)
	}
	if len(req.Tools) != 4 {
		t.Fatalf("len(req.Tools) = %d, want 4", len(req.Tools))
	}

	gotByName := make(map[string]anthropic.ToolUnionParam, len(req.Tools))
	foundWebFetch := false
	for _, tool := range req.Tools {
		name := tool.GetName()
		if tool.OfWebFetchTool20260309 != nil {
			foundWebFetch = true
			continue
		}
		if name == nil {
			t.Fatalf("tool name is nil for %#v", tool)
		}
		gotByName[*name] = tool
	}

	if gotByName["call_tool"].OfTool == nil || gotByName["call_tool"].OfTool.DeferLoading.Valid() {
		t.Fatalf("call_tool defer_loading = %#v, want omitted", gotByName["call_tool"].OfTool)
	}
	if gotByName["deferred_tool"].OfTool == nil || !gotByName["deferred_tool"].OfTool.DeferLoading.Valid() || !gotByName["deferred_tool"].OfTool.DeferLoading.Value {
		t.Fatalf("deferred_tool defer_loading = %#v, want true", gotByName["deferred_tool"].OfTool)
	}
	if gotByName["client_tool_search"].OfTool == nil {
		t.Fatalf("client_tool_search tool = %#v, want custom function tool", gotByName["client_tool_search"])
	}
	if !foundWebFetch {
		t.Fatalf("req.Tools = %#v, want one web_fetch server tool", req.Tools)
	}
}

func TestServerToolSelection(t *testing.T) {
	t.Run("toServerTools keeps selected versions", func(t *testing.T) {
		first := &anthropic.WebFetchTool20260309Param{AllowedDomains: []string{"first.example"}}
		second := &anthropic.WebSearchTool20260209Param{AllowedDomains: []string{"search.example"}}
		tools, err := toServerTools([]*ServerToolConfig{
			{WebFetch20260309: first},
			{WebSearch20260209: second},
		})
		if err != nil {
			t.Fatalf("toServerTools() error = %v", err)
		}
		if len(tools) != 2 {
			t.Fatalf("len(tools) = %d, want 2", len(tools))
		}
		if tools[0].OfWebSearchTool20260209 != second {
			t.Fatalf("web search tool = %p, want %p", tools[0].OfWebSearchTool20260209, second)
		}
		if tools[1].OfWebFetchTool20260309 != first {
			t.Fatalf("web fetch tool = %p, want %p", tools[1].OfWebFetchTool20260309, first)
		}
	})

	t.Run("collect beta headers only for web fetch", func(t *testing.T) {
		got := collectServerToolBetaHeaders([]*ServerToolConfig{
			{WebSearch20260209: &anthropic.WebSearchTool20260209Param{}},
			{WebFetch20260309: &anthropic.WebFetchTool20260309Param{}},
			{ToolSearchToolBm25_20251119: &anthropic.ToolSearchToolBm25_20251119Param{}},
		})
		if len(got) != 1 || got[0] != betaHeaderWebFetch20260309 {
			t.Fatalf("collectServerToolBetaHeaders() = %#v", got)
		}
	})

	t.Run("split header values trims blanks", func(t *testing.T) {
		got := splitHeaderValues(" foo , , bar,baz ")
		if len(got) != 3 {
			t.Fatalf("len(splitHeaderValues()) = %d, want 3", len(got))
		}
		for _, key := range []string{"foo", "bar", "baz"} {
			if _, ok := got[key]; !ok {
				t.Fatalf("splitHeaderValues() missing %q", key)
			}
		}
	})
}

func TestGenRequestAndOptions(t *testing.T) {
	temperature := float32(0.4)
	topP := float32(0.8)
	modelName := "claude-opus-4.1"
	maxTokens := 2048
	thinking := &anthropic.ThinkingConfigParamUnion{
		OfEnabled: &anthropic.ThinkingConfigEnabledParam{BudgetTokens: 1024},
	}

	m := &Model{
		thinking: thinking,
	}
	options := &model.Options{
		Model:       &modelName,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
		TopP:        &topP,
		Stop:        []string{"STOP"},
		Tools:       []*schema.ToolInfo{testToolInfo("call_tool")},
	}
	specOptions := &claudeOptions{
		serverTools: []*ServerToolConfig{
			{WebFetch20260309: &anthropic.WebFetchTool20260309Param{}},
		},
		customHeaders: map[string]string{
			headerAnthropicBeta: "custom-beta",
			"x-trace-id":        "trace-1",
		},
		extraFields: map[string]any{
			"extra_body": map[string]any{"enabled": true},
		},
	}

	req, reqOpts, err := m.genRequestAndOptions([]*schema.AgenticMessage{
		schema.SystemAgenticMessage("system prompt"),
		schema.UserAgenticMessage("hello"),
	}, options, specOptions)
	if err != nil {
		t.Fatalf("genRequestAndOptions() error = %v", err)
	}
	if req.Model != anthropic.Model(modelName) || req.MaxTokens != int64(maxTokens) {
		t.Fatalf("request model/max_tokens = (%q, %d)", req.Model, req.MaxTokens)
	}
	if !req.Temperature.Valid() || req.Temperature.Value != float64(temperature) {
		t.Fatalf("temperature = %#v", req.Temperature)
	}
	if !req.TopP.Valid() || req.TopP.Value != float64(topP) {
		t.Fatalf("top_p = %#v", req.TopP)
	}
	if req.Thinking.OfEnabled == nil || req.Thinking.OfEnabled.BudgetTokens != 1024 {
		t.Fatalf("thinking = %#v", req.Thinking)
	}
	if len(req.System) != 1 || req.System[0].Text != "system prompt" {
		t.Fatalf("system = %#v", req.System)
	}
	if len(req.Messages) != 1 || len(req.Tools) != 2 {
		t.Fatalf("messages/tools = (%d, %d)", len(req.Messages), len(req.Tools))
	}
	if len(reqOpts) != 4 {
		t.Fatalf("len(reqOpts) = %d, want 4", len(reqOpts))
	}
}

func TestGetOptions(t *testing.T) {
	m := &Model{
		model:         "claude-sonnet-4",
		maxTokens:     4096,
		stopSequences: []string{"done"},
		serverTools: []*ServerToolConfig{
			{WebSearch20260209: &anthropic.WebSearchTool20260209Param{}},
		},
		customHeaders: map[string]string{"x-default": "1"},
		extraFields:   map[string]any{"foo": "bar"},
	}

	options, specOptions, err := m.getOptions([]model.Option{
		model.WithTemperature(0.2),
		WithCustomHeaders(map[string]string{"x-call": "2"}),
	})
	if err != nil {
		t.Fatalf("getOptions() error = %v", err)
	}
	if options.Model == nil || *options.Model != "claude-sonnet-4" {
		t.Fatalf("options.Model = %#v", options.Model)
	}
	if options.MaxTokens == nil || *options.MaxTokens != 4096 {
		t.Fatalf("options.MaxTokens = %#v", options.MaxTokens)
	}
	if len(specOptions.serverTools) != 1 || specOptions.serverTools[0].WebSearch20260209 == nil {
		t.Fatalf("specOptions.serverTools = %#v", specOptions.serverTools)
	}
	if specOptions.customHeaders["x-call"] != "2" {
		t.Fatalf("specOptions.customHeaders = %#v", specOptions.customHeaders)
	}

	_, _, err = m.getOptions([]model.Option{
		model.WithToolChoice("auto"),
	})
	if err == nil || err.Error() != "'ToolChoice' option is not supported, please use 'AgenticToolChoice'" {
		t.Fatalf("getOptions() error = %v", err)
	}
}

func TestToCallbackConfigAndModelTokenUsage(t *testing.T) {
	req := &anthropic.MessageNewParams{
		Model:       "claude-opus-4",
		MaxTokens:   1024,
		Temperature: anthropic.Float(0.3),
		TopP:        anthropic.Float(0.9),
	}
	config := toCallbackConfig(req)
	if config.Model != "claude-opus-4" || config.MaxTokens != 1024 {
		t.Fatalf("config = %#v", config)
	}
	if config.Temperature != 0.3 || config.TopP != 0.9 {
		t.Fatalf("config = %#v", config)
	}

	usage := toModelTokenUsage(&schema.AgenticResponseMeta{
		TokenUsage: &schema.TokenUsage{
			PromptTokens: 10,
			PromptTokenDetails: schema.PromptTokenDetails{
				CachedTokens: 3,
			},
			CompletionTokens: 5,
			CompletionTokensDetails: schema.CompletionTokensDetails{
				ReasoningTokens: 2,
			},
			TotalTokens: 15,
		},
	})
	if usage == nil || usage.PromptTokens != 10 || usage.CompletionTokensDetails.ReasoningTokens != 2 {
		t.Fatalf("usage = %#v", usage)
	}
	if toModelTokenUsage(nil) != nil {
		t.Fatalf("toModelTokenUsage(nil) should return nil")
	}
}

func TestConfigAndModelBasics(t *testing.T) {
	t.Run("config check", func(t *testing.T) {
		err := (&Config{}).check()
		if err == nil || err.Error() != "model is required" {
			t.Fatalf("check() error = %v", err)
		}

		err = (&Config{Model: "claude-sonnet-4"}).check()
		if err == nil || err.Error() != "api key is required for direct Anthropic API requests" {
			t.Fatalf("check() error = %v", err)
		}

		err = (&Config{Model: "claude-sonnet-4", APIKey: "key"}).check()
		if err == nil || err.Error() != "max_tokens must be positive" {
			t.Fatalf("check() error = %v", err)
		}

		if err := (&Config{Model: "claude-sonnet-4", APIKey: "key", MaxTokens: 1024}).check(); err != nil {
			t.Fatalf("check() error = %v", err)
		}
	})

	t.Run("new and basic methods", func(t *testing.T) {
		disableParallelToolUse := true
		thinking := &anthropic.ThinkingConfigParamUnion{
			OfEnabled: &anthropic.ThinkingConfigEnabledParam{BudgetTokens: 1024},
		}

		m, err := New(context.Background(), &Config{
			APIKey:                 "key",
			BaseURL:                "https://example.com",
			Model:                  "claude-sonnet-4",
			MaxTokens:              1024,
			DisableParallelToolUse: &disableParallelToolUse,
			Thinking:               thinking,
		})
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if m.model != "claude-sonnet-4" || m.maxTokens != 1024 {
			t.Fatalf("model = %#v", m)
		}
		if m.thinking != thinking {
			t.Fatalf("thinking = %#v, want %#v", m.thinking, thinking)
		}
		if m.GetType() != typ {
			t.Fatalf("GetType() = %q, want %q", m.GetType(), typ)
		}
		if !m.IsCallbacksEnabled() {
			t.Fatalf("IsCallbacksEnabled() should return true")
		}
	})

	t.Run("new client direct mode", func(t *testing.T) {
		_, err := newClient(context.Background(), &Config{
			APIKey:  "key",
			BaseURL: "https://example.com",
		})
		if err != nil {
			t.Fatalf("newClient() error = %v", err)
		}
	})
}

func TestOptionAndUtilsHelpers(t *testing.T) {
	t.Run("impl specific options", func(t *testing.T) {
		serverTools := []*ServerToolConfig{
			{WebFetch20260309: &anthropic.WebFetchTool20260309Param{}},
		}
		m := &Model{model: "claude", maxTokens: 100}
		_, specOptions, err := m.getOptions([]model.Option{
			WithServerTools(serverTools),
			WithCustomHeaders(map[string]string{"x-trace-id": "trace-1"}),
			WithExtraFields(map[string]any{"foo": "bar"}),
		})
		if err != nil {
			t.Fatalf("getOptions() error = %v", err)
		}
		if len(specOptions.serverTools) != 1 || specOptions.serverTools[0].WebFetch20260309 == nil {
			t.Fatalf("specOptions.serverTools = %#v", specOptions.serverTools)
		}
		if specOptions.customHeaders["x-trace-id"] != "trace-1" {
			t.Fatalf("specOptions.customHeaders = %#v", specOptions.customHeaders)
		}
		if specOptions.extraFields["foo"] != "bar" {
			t.Fatalf("specOptions.extraFields = %#v", specOptions.extraFields)
		}
	})

	t.Run("env fallbacks", func(t *testing.T) {
		t.Setenv("AGENTIC_CLAUDE_PRIMARY", "")
		t.Setenv("AGENTIC_CLAUDE_SECONDARY", "fallback")
		if got := getEnvWithFallbacks("AGENTIC_CLAUDE_PRIMARY", "AGENTIC_CLAUDE_SECONDARY"); got != "fallback" {
			t.Fatalf("getEnvWithFallbacks() = %q", got)
		}
	})

	t.Run("panic error", func(t *testing.T) {
		err := newPanicErr("boom", []byte("stack"))
		if err == nil || err.Error() != "panic error: boom,\nstack: stack" {
			t.Fatalf("newPanicErr() = %v", err)
		}
	})

	t.Run("newClaudeOpt helpers", func(t *testing.T) {
		value := true
		if !newClaudeOpt(&value).Valid() || !newClaudeOpt(&value).Value {
			t.Fatalf("newClaudeOpt() should keep bool value")
		}
		if newClaudeOpt[bool](nil).Valid() {
			t.Fatalf("newClaudeOpt(nil) should be invalid")
		}
		if !newClaudeStrOpt("name").Valid() || newClaudeStrOpt("name").Value != "name" {
			t.Fatalf("newClaudeStrOpt() should keep string value")
		}
		if newClaudeStrOpt("").Valid() {
			t.Fatalf("newClaudeStrOpt(\"\") should be invalid")
		}
	})
}

func testToolInfo(name string) *schema.ToolInfo {
	return &schema.ToolInfo{
		Name:        name,
		Desc:        name + " desc",
		ParamsOneOf: schema.NewParamsOneOfByJSONSchema(&jsonschema.Schema{Type: "object"}),
	}
}

func TestPopulateCacheControl(t *testing.T) {
	t.Run("disabled when cacheControl is nil", func(t *testing.T) {
		m := &Model{}
		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{{Text: "sys"}},
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn"}},
			},
			Messages: []anthropic.MessageParam{
				{Role: anthropic.MessageParamRoleUser, Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: "hello"}},
				}},
			},
		}
		input := []*schema.AgenticMessage{
			schema.SystemAgenticMessage("sys"),
			schema.UserAgenticMessage("hello"),
		}
		m.populateAutoCacheControl(req, input)

		if req.System[0].CacheControl.Type != "" {
			t.Fatalf("system cache_control should be empty, got %q", req.System[0].CacheControl.Type)
		}
		if req.Tools[0].OfTool.CacheControl.Type != "" {
			t.Fatalf("tool cache_control should be empty")
		}
		if req.Messages[0].Content[0].OfText.CacheControl.Type != "" {
			t.Fatalf("message cache_control should be empty")
		}
	})

	t.Run("disabled when Enable is false", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: false}}
		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{{Text: "sys"}},
		}
		input := []*schema.AgenticMessage{schema.SystemAgenticMessage("sys")}
		m.populateAutoCacheControl(req, input)

		if req.System[0].CacheControl.Type != "" {
			t.Fatalf("system cache_control should be empty when Enable=false")
		}
	})

	t.Run("auto-cache sets cache control on last system, tool, and message", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h}}
		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{
				{Text: "sys1"},
				{Text: "sys2"},
			},
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn1"}},
				{OfTool: &anthropic.ToolParam{Name: "fn2"}},
			},
			Messages: []anthropic.MessageParam{
				{Role: anthropic.MessageParamRoleUser, Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: "hello"}},
					{OfText: &anthropic.TextBlockParam{Text: "world"}},
				}},
			},
		}
		input := []*schema.AgenticMessage{
			{
				Role: schema.AgenticRoleTypeSystem,
				ContentBlocks: []*schema.ContentBlock{
					schema.NewContentBlock(&schema.UserInputText{Text: "sys1"}),
					schema.NewContentBlock(&schema.UserInputText{Text: "sys2"}),
				},
			},
			{
				Role: schema.AgenticRoleTypeUser,
				ContentBlocks: []*schema.ContentBlock{
					schema.NewContentBlock(&schema.UserInputText{Text: "hello"}),
					schema.NewContentBlock(&schema.UserInputText{Text: "world"}),
				},
			},
		}
		m.populateAutoCacheControl(req, input)

		if req.System[0].CacheControl.Type != "" {
			t.Fatalf("first system block should not have cache_control")
		}
		if req.System[1].CacheControl.Type != "ephemeral" {
			t.Fatalf("last system block cache_control.type = %q, want \"ephemeral\"", req.System[1].CacheControl.Type)
		}
		if req.System[1].CacheControl.TTL != "1h" {
			t.Fatalf("last system block cache_control.ttl = %q, want \"1h\"", req.System[1].CacheControl.TTL)
		}

		if req.Tools[0].OfTool.CacheControl.Type != "" {
			t.Fatalf("first tool should not have cache_control")
		}
		if req.Tools[1].OfTool.CacheControl.Type != "ephemeral" {
			t.Fatalf("last tool cache_control.type = %q, want \"ephemeral\"", req.Tools[1].OfTool.CacheControl.Type)
		}

		if req.Messages[0].Content[0].OfText.CacheControl.Type != "" {
			t.Fatalf("first message block should not have cache_control")
		}
		if req.Messages[0].Content[1].OfText.CacheControl.Type != "ephemeral" {
			t.Fatalf("last message block cache_control.type = %q, want \"ephemeral\"", req.Messages[0].Content[1].OfText.CacheControl.Type)
		}
	})

	t.Run("default TTL when TTL is empty", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}
		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{{Text: "sys"}},
		}
		input := []*schema.AgenticMessage{schema.SystemAgenticMessage("sys")}
		m.populateAutoCacheControl(req, input)

		if req.System[0].CacheControl.Type != "ephemeral" {
			t.Fatalf("cache_control.type = %q, want \"ephemeral\"", req.System[0].CacheControl.Type)
		}
		if req.System[0].CacheControl.TTL != "" {
			t.Fatalf("cache_control.ttl = %q, want empty (default)", req.System[0].CacheControl.TTL)
		}
	})

	t.Run("manual cache control on system block prevents auto-cache", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}

		sysBlock := schema.NewContentBlock(&schema.UserInputText{Text: "sys1"})
		sysBlock = SetContentBlockCacheControl(sysBlock, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL5m})
		sysMsg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeSystem,
			ContentBlocks: []*schema.ContentBlock{sysBlock, schema.NewContentBlock(&schema.UserInputText{Text: "sys2"})},
		}

		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{
				{Text: "sys1", CacheControl: newCacheControlParam(&CacheControl{TTL: anthropic.CacheControlEphemeralTTLTTL5m})},
				{Text: "sys2"},
			},
			Messages: []anthropic.MessageParam{
				{Role: anthropic.MessageParamRoleUser, Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: "hello"}},
				}},
			},
		}
		input := []*schema.AgenticMessage{sysMsg, schema.UserAgenticMessage("hello")}
		m.populateAutoCacheControl(req, input)

		if req.System[1].CacheControl.Type != "" {
			t.Fatalf("auto-cache should not set cache control when manual cache control exists in system, got type=%q", req.System[1].CacheControl.Type)
		}
	})

	t.Run("manual cache control on message block prevents auto-cache on messages", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}

		userBlock := schema.NewContentBlock(&schema.UserInputText{Text: "hello"})
		userBlock = SetContentBlockCacheControl(userBlock, &CacheControl{Enable: true})
		userMsg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{userBlock, schema.NewContentBlock(&schema.UserInputText{Text: "world"})},
		}

		req := &anthropic.MessageNewParams{
			System: []anthropic.TextBlockParam{{Text: "sys"}},
			Messages: []anthropic.MessageParam{
				{Role: anthropic.MessageParamRoleUser, Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: "hello"}},
					{OfText: &anthropic.TextBlockParam{Text: "world"}},
				}},
			},
		}
		sysMsg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeSystem,
			ContentBlocks: []*schema.ContentBlock{schema.NewContentBlock(&schema.UserInputText{Text: "sys"})},
		}
		input := []*schema.AgenticMessage{sysMsg, userMsg}
		m.populateAutoCacheControl(req, input)

		if req.Messages[0].Content[1].OfText.CacheControl.Type != "" {
			t.Fatalf("auto-cache should not set cache control on messages when manual cache control exists, got type=%q",
				req.Messages[0].Content[1].OfText.CacheControl.Type)
		}

		if req.System[0].CacheControl.Type != "ephemeral" {
			t.Fatalf("system auto-cache should still work independently, got type=%q", req.System[0].CacheControl.Type)
		}
	})

	t.Run("tools with existing cache_control prevents auto-cache on tools", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn1", CacheControl: anthropic.NewCacheControlEphemeralParam()}},
				{OfTool: &anthropic.ToolParam{Name: "fn2"}},
			},
		}
		m.populateAutoToolsCacheControl(req)

		if req.Tools[1].OfTool.CacheControl.Type != "" {
			t.Fatalf("auto-cache should not set cache control on tools when manual cache control exists")
		}
	})

	t.Run("auto-cache targets last tool regardless of type", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}
		req := &anthropic.MessageNewParams{
			Tools: []anthropic.ToolUnionParam{
				{OfTool: &anthropic.ToolParam{Name: "fn"}},
				{OfWebSearchTool20260209: &anthropic.WebSearchTool20260209Param{}},
			},
		}
		m.populateAutoToolsCacheControl(req)

		if req.Tools[1].OfWebSearchTool20260209.CacheControl.Type != "ephemeral" {
			t.Fatalf("auto-cache should target last tool, got type=%q", req.Tools[1].OfWebSearchTool20260209.CacheControl.Type)
		}
		if req.Tools[0].OfTool.CacheControl.Type != "" {
			t.Fatalf("auto-cache should not set cache control on non-last tool")
		}
	})
}

func TestSetContentBlockCacheControl(t *testing.T) {
	t.Run("set and read", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.UserInputText{Text: "hello"})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h})

		if !hasCacheControlOnContentBlock(block) {
			t.Fatalf("block should have cache control set")
		}
		ctrl := getContentBlockCacheControl(block)
		if ctrl == nil || ctrl.TTL != anthropic.CacheControlEphemeralTTLTTL1h {
			t.Fatalf("getContentBlockCacheControl() = %#v", ctrl)
		}
	})

	t.Run("nil ctrl does nothing", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.UserInputText{Text: "hello"})
		block = SetContentBlockCacheControl(block, nil)

		if hasCacheControlOnContentBlock(block) {
			t.Fatalf("block should not have cache control set with nil ctrl")
		}
	})

	t.Run("disabled ctrl disables cache control", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.UserInputText{Text: "hello"})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: false})

		if hasCacheControlOnContentBlock(block) {
			t.Fatalf("block should not have cache control after disabling")
		}
	})

	t.Run("nil block is safe", func(t *testing.T) {
		SetContentBlockCacheControl(nil, &CacheControl{Enable: true})
	})
}

func TestNewCacheControlParam(t *testing.T) {
	t.Run("nil ctrl", func(t *testing.T) {
		p := newCacheControlParam(nil)
		if p.Type != "ephemeral" {
			t.Fatalf("type = %q, want \"ephemeral\"", p.Type)
		}
		if p.TTL != "" {
			t.Fatalf("ttl = %q, want empty", p.TTL)
		}
	})

	t.Run("with TTL", func(t *testing.T) {
		p := newCacheControlParam(&CacheControl{TTL: anthropic.CacheControlEphemeralTTLTTL1h})
		if p.Type != "ephemeral" {
			t.Fatalf("type = %q, want \"ephemeral\"", p.Type)
		}
		if p.TTL != "1h" {
			t.Fatalf("ttl = %q, want \"1h\"", p.TTL)
		}
	})

	t.Run("empty TTL", func(t *testing.T) {
		p := newCacheControlParam(&CacheControl{TTL: ""})
		if p.TTL != "" {
			t.Fatalf("ttl = %q, want empty", p.TTL)
		}
	})
}

func TestSetToolInfoCacheControl(t *testing.T) {
	t.Run("set and read", func(t *testing.T) {
		toolInfo := &schema.ToolInfo{Name: "fn", Desc: "desc"}
		toolInfo = SetToolInfoCacheControl(toolInfo, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h})

		if !hasCacheControlOnToolInfo(toolInfo) {
			t.Fatalf("tool should have cache control set")
		}
		ctrl := getToolInfoCacheControl(toolInfo)
		if ctrl == nil || ctrl.TTL != anthropic.CacheControlEphemeralTTLTTL1h {
			t.Fatalf("getToolInfoCacheControl() = %#v", ctrl)
		}
	})

	t.Run("nil ctrl does nothing", func(t *testing.T) {
		toolInfo := &schema.ToolInfo{Name: "fn", Desc: "desc"}
		toolInfo = SetToolInfoCacheControl(toolInfo, nil)

		if hasCacheControlOnToolInfo(toolInfo) {
			t.Fatalf("tool should not have cache control set with nil ctrl")
		}
	})

	t.Run("disabled ctrl disables cache control", func(t *testing.T) {
		toolInfo := &schema.ToolInfo{Name: "fn", Desc: "desc"}
		toolInfo = SetToolInfoCacheControl(toolInfo, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h})
		toolInfo = SetToolInfoCacheControl(toolInfo, &CacheControl{Enable: false})

		if hasCacheControlOnToolInfo(toolInfo) {
			t.Fatalf("tool should not have cache control after disabling")
		}
	})

	t.Run("nil toolInfo is safe", func(t *testing.T) {
		SetToolInfoCacheControl(nil, &CacheControl{Enable: true})
	})

	t.Run("propagated to tool param in toFunctionTools", func(t *testing.T) {
		toolInfo := testToolInfo("fn")
		toolInfo = SetToolInfoCacheControl(toolInfo, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL5m})

		tools, err := toFunctionTools([]*schema.ToolInfo{toolInfo})
		if err != nil {
			t.Fatalf("toFunctionTools() error = %v", err)
		}
		if tools[0].OfTool.CacheControl.Type != "ephemeral" {
			t.Fatalf("tool param cache_control.type = %q, want \"ephemeral\"", tools[0].OfTool.CacheControl.Type)
		}
		if tools[0].OfTool.CacheControl.TTL != "5m" {
			t.Fatalf("tool param cache_control.ttl = %q, want \"5m\"", tools[0].OfTool.CacheControl.TTL)
		}
	})

	t.Run("tool without cache control has no cache_control in param", func(t *testing.T) {
		toolInfo := testToolInfo("fn")

		tools, err := toFunctionTools([]*schema.ToolInfo{toolInfo})
		if err != nil {
			t.Fatalf("toFunctionTools() error = %v", err)
		}
		if tools[0].OfTool.CacheControl.Type != "" {
			t.Fatalf("tool param should not have cache_control, got type=%q", tools[0].OfTool.CacheControl.Type)
		}
	})

	t.Run("manual tool cache control prevents auto-cache on tools", func(t *testing.T) {
		m := &Model{cacheControl: &CacheControl{Enable: true}}
		toolInfo := testToolInfo("fn1")
		toolInfo = SetToolInfoCacheControl(toolInfo, &CacheControl{Enable: true})

		tools, _ := toFunctionTools([]*schema.ToolInfo{toolInfo, testToolInfo("fn2")})
		req := &anthropic.MessageNewParams{Tools: tools}
		m.populateAutoToolsCacheControl(req)

		if req.Tools[1].OfTool.CacheControl.Type != "" {
			t.Fatalf("auto-cache should not set cache control when manual exists, got type=%q", req.Tools[1].OfTool.CacheControl.Type)
		}
	})
}

func TestManualCacheControlInConvertors(t *testing.T) {
	t.Run("toSystemBlocks propagates manual cache control", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.UserInputText{Text: "sys"})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL1h})
		msg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeSystem,
			ContentBlocks: []*schema.ContentBlock{block},
		}

		blocks, err := toSystemBlocks(msg)
		if err != nil {
			t.Fatalf("toSystemBlocks() error = %v", err)
		}
		if blocks[0].CacheControl.Type != "ephemeral" {
			t.Fatalf("system block cache_control.type = %q, want \"ephemeral\"", blocks[0].CacheControl.Type)
		}
		if blocks[0].CacheControl.TTL != "1h" {
			t.Fatalf("system block cache_control.ttl = %q, want \"1h\"", blocks[0].CacheControl.TTL)
		}
	})

	t.Run("toUserMessageParam propagates manual cache control", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.UserInputText{Text: "hello"})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: true, TTL: anthropic.CacheControlEphemeralTTLTTL5m})
		msg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{block},
		}

		param, err := toUserMessageParam(msg)
		if err != nil {
			t.Fatalf("toUserMessageParam() error = %v", err)
		}
		if param.Content[0].OfText.CacheControl.Type != "ephemeral" {
			t.Fatalf("user block cache_control.type = %q, want \"ephemeral\"", param.Content[0].OfText.CacheControl.Type)
		}
		if param.Content[0].OfText.CacheControl.TTL != "5m" {
			t.Fatalf("user block cache_control.ttl = %q, want \"5m\"", param.Content[0].OfText.CacheControl.TTL)
		}
	})

	t.Run("toAssistantMessageParam propagates manual cache control", func(t *testing.T) {
		block := schema.NewContentBlock(&schema.AssistantGenText{Text: "hi"})
		block = SetContentBlockCacheControl(block, &CacheControl{Enable: true})
		msg := &schema.AgenticMessage{
			Role:          schema.AgenticRoleTypeAssistant,
			ContentBlocks: []*schema.ContentBlock{block},
		}

		param, err := toAssistantMessageParam(msg)
		if err != nil {
			t.Fatalf("toAssistantMessageParam() error = %v", err)
		}
		if param.Content[0].OfText.CacheControl.Type != "ephemeral" {
			t.Fatalf("assistant block cache_control.type = %q, want \"ephemeral\"", param.Content[0].OfText.CacheControl.Type)
		}
	})

	t.Run("blocks without manual cache control are not affected", func(t *testing.T) {
		msg := &schema.AgenticMessage{
			Role: schema.AgenticRoleTypeUser,
			ContentBlocks: []*schema.ContentBlock{
				schema.NewContentBlock(&schema.UserInputText{Text: "hello"}),
			},
		}

		param, err := toUserMessageParam(msg)
		if err != nil {
			t.Fatalf("toUserMessageParam() error = %v", err)
		}
		if param.Content[0].OfText.CacheControl.Type != "" {
			t.Fatalf("block should not have cache_control, got type=%q", param.Content[0].OfText.CacheControl.Type)
		}
	})
}
