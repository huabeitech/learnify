package config

type AgentConfig struct {
	Token         string `yaml:"token"         env:"AGENT_TOKEN"`
	MaxConcurrent int    `yaml:"maxConcurrent" env:"AI_AGENT_MAX_CONCURRENT"`
	MaxMinutes    int    `yaml:"maxMinutes"    env:"AI_AGENT_MAX_MINUTES"`
	MaxExamCalls  int    `yaml:"maxExamCalls"  env:"AI_AGENT_MAX_EXAM_CALLS"`
	MaxModelCalls int    `yaml:"maxModelCalls" env:"AI_AGENT_MAX_MODEL_CALLS"`
	MaxToolCalls  int    `yaml:"maxToolCalls"  env:"AI_AGENT_MAX_TOOL_CALLS"`
	MaxTokens     int    `yaml:"maxTokens"     env:"AI_AGENT_MAX_TOKENS"`
	MaxPages      int    `yaml:"maxPages"      env:"AI_AGENT_MAX_PAGES"`
	WorkspaceMiB  int    `yaml:"workspaceMiB"  env:"AI_AGENT_WORKSPACE_MIB"`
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
