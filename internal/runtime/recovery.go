package runtime

// RecoveryRecipe describes how to recover from a specific error condition.
type RecoveryRecipe struct {
	ErrorPattern string   `json:"error_pattern"`
	Actions      []string `json:"actions"`
	Description  string   `json:"description"`
}

// DefaultRecoveryRecipes returns built-in recovery recipes.
func DefaultRecoveryRecipes() []RecoveryRecipe {
	return []RecoveryRecipe{
		{
			ErrorPattern: "max_iterations",
			Actions:      []string{"compact", "continue"},
			Description:  "Compact conversation and continue when max iterations is reached",
		},
		{
			ErrorPattern: "context_too_long",
			Actions:      []string{"compact"},
			Description:  "Compact conversation when context exceeds limit",
		},
		{
			ErrorPattern: "rate_limit",
			Actions:      []string{"wait", "retry"},
			Description:  "Wait and retry on rate limit errors",
		},
	}
}

// FindRecipe finds a recovery recipe matching an error message.
func FindRecipe(err string, recipes []RecoveryRecipe) *RecoveryRecipe {
	for i, r := range recipes {
		if containsString([]string{err}, r.ErrorPattern) {
			return &recipes[i]
		}
	}
	return nil
}
