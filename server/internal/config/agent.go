package config

import (
	"github.com/spf13/viper"
)

type AgentConfig struct {
	Token         string `yaml:"token"`
	MaxConcurrent int    `yaml:"maxConcurrent"`
	MaxMinutes    int    `yaml:"maxMinutes"`
	MaxExamCalls  int    `yaml:"maxExamCalls"`
	MaxModelCalls int    `yaml:"maxModelCalls"`
	MaxToolCalls  int    `yaml:"maxToolCalls"`
	MaxTokens     int    `yaml:"maxTokens"`
	MaxPages      int    `yaml:"maxPages"`
	WorkspaceMiB  int    `yaml:"workspaceMiB"`
}

func bindAgent(v *viper.Viper) {
	v.SetDefault("agent.token", "")
	_ = v.BindEnv("agent.token", "AGENT_TOKEN")
	for name, env := range map[string]string{
		"maxConcurrent": "MAX_CONCURRENT",
		"maxMinutes":    "MAX_MINUTES",
		"maxExamCalls":  "MAX_EXAM_CALLS",
		"maxModelCalls": "MAX_MODEL_CALLS",
		"maxToolCalls":  "MAX_TOOL_CALLS",
		"maxTokens":     "MAX_TOKENS",
		"maxPages":      "MAX_PAGES",
		"workspaceMiB":  "WORKSPACE_MIB",
	} {
		key := "agent." + name
		v.SetDefault(key, 0)
		_ = v.BindEnv(key, "AI_AGENT_"+env)
	}
}

// Limits remain finite for missing or invalid settings, including in tests and
// embedded consumers that build Config directly.
func (c AgentConfig) Limits() AgentConfig {
	if c.MaxConcurrent <= 0 {
		c.MaxConcurrent = 1
	}
	if c.MaxMinutes <= 0 {
		c.MaxMinutes = 45
	}
	if c.MaxExamCalls <= 0 {
		c.MaxExamCalls = 5000
	}
	if c.MaxModelCalls <= 0 {
		c.MaxModelCalls = 240
	}
	if c.MaxToolCalls <= 0 {
		c.MaxToolCalls = 360
	}
	if c.MaxTokens <= 0 {
		c.MaxTokens = 1500000
	}
	if c.MaxPages <= 0 {
		c.MaxPages = 200
	}
	if c.WorkspaceMiB <= 0 {
		c.WorkspaceMiB = 128
	}
	return c
}
