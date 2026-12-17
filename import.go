package main

// Import reads provider info out of other agents' local config files so an
// existing setup can be reused as a freefall profile instead of retyped.
//
// Only formats we can actually parse are claimed: codex's config.toml and
// Claude Code's settings.json env. The remaining harnesses (workbuddy,
// openclaw, deepseek) get a generic base_url/key/model scan of their usual
// config files; a harness that writes nothing recognizable yields nothing.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Imported is one provider candidate found on disk.
type Imported struct {
	Source  string `json:"source"`
	Vendor  string `json:"vendor"`
	Model   string `json:"model"`
	BaseURL string `json:"base_url,omitempty"`
	Key     string `json:"key,omitempty"`
}

func home() string { h, _ := os.UserHomeDir(); return h }

// ImportProviders scans the known agent configs and returns candidates.
func ImportProviders() []Imported {
	var out []Imported
	h := home()
	if h == "" {
		return nil
	}
	out = append(out, importCodex(filepath.Join(h, ".codex", "config.toml"))...)
	out = append(out, importClaude(filepath.Join(h, ".claude", "settings.json"))...)
	for _, p := range []string{
		filepath.Join(h, ".workbuddy", "config.json"),
		filepath.Join(h, ".openclaw", "config.json"),
		filepath.Join(h, ".deepseek", "config.json"),
		filepath.Join(h, ".deepseek", "settings.json"),
	} {
		out = append(out, importGeneric("generic", p)...)
	}
	return out
}

// importCodex reads [model_providers.X] base_url plus the top-level model and
// model_provider from codex's config.toml.
func importCodex(path string) []Imported {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	section := ""
	base := map[string]string{}
	var model, provider string
	for _, line := range strings.Split(string(data), "\n") {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			section = strings.Trim(l, "[]")
			continue
		}
		if i := strings.Index(l, "="); i > 0 {
			k, v := strings.TrimSpace(l[:i]), strings.Trim(strings.TrimSpace(l[i+1:]), "'\"")
			switch {
			case section == "model_providers."+"":
			case strings.HasPrefix(section, "model_providers.") && k == "base_url":
				base[strings.TrimPrefix(section, "model_providers.")] = v
			case section == "" && k == "model":
				model = v
			case section == "" && k == "model_provider":
				provider = v
			}
		}
	}
	var out []Imported
	for name, u := range base {
		out = append(out, Imported{
			Source: "codex:" + name, Vendor: "openai-compatible",
			Model: model, BaseURL: u,
		})
	}
	// model_provider names a section; if it has no base_url of its own the
	// provider still tells us the model is meant for it.
	if provider != "" && model != "" && len(base) == 0 {
		out = append(out, Imported{Source: "codex:" + provider, Vendor: "openai-compatible", Model: model})
	}
	return out
}

// importClaude reads Claude Code's settings.json env block.
func importClaude(path string) []Imported {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var s struct {
		Env map[string]string `json:"env"`
	}
	if json.Unmarshal(data, &s) != nil || s.Env == nil {
		return nil
	}
	im := Imported{Source: "claude", Vendor: "anthropic",
		Model: s.Env["ANTHROPIC_MODEL"], BaseURL: s.Env["ANTHROPIC_BASE_URL"],
		Key: s.Env["ANTHROPIC_AUTH_TOKEN"]}
	if im.Model == "" && im.BaseURL == "" && im.Key == "" {
		return nil
	}
	return []Imported{im}
}

// importGeneric pulls base_url / key / model out of any JSON config, for
// harnesses whose schema we do not pin down.
func importGeneric(source, path string) []Imported {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	im := Imported{Source: source, Vendor: "openai-compatible"}
	find := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	im.BaseURL = find("base_url", "baseUrl", "api_base", "endpoint")
	im.Key = find("api_key", "apiKey", "key", "token")
	im.Model = find("model", "default_model")
	if im.BaseURL == "" && im.Key == "" && im.Model == "" {
		return nil
	}
	return []Imported{im}
}