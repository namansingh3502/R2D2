package prompt

import (
	"github.com/naman/r2d2/utils"
)

type PromptManager struct {
}

func (pm *PromptManager) Build(message string) string {
	// todo: add msgs history and their summary step for long prompt

	prompt := utils.SystemPrompt + "\n"
	prompt += message
	return prompt
}
