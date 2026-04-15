package runtime

// PolicyAction is the decision made by the policy engine.
type PolicyAction string

const (
	PolicyAllow PolicyAction = "allow"
	PolicyDeny  PolicyAction = "deny"
	PolicyDefer PolicyAction = "defer"
)

// PolicyRule describes a single lane policy rule.
type PolicyRule struct {
	ToolName   string       `json:"tool_name,omitempty"`
	TaskType   string       `json:"task_type,omitempty"`
	Action     PolicyAction `json:"action"`
	Reason     string       `json:"reason,omitempty"`
}

// LaneContext provides context for policy evaluation.
type LaneContext struct {
	LaneID   string
	ToolName string
	TaskType string
}

// PolicyEngine evaluates lane policy rules.
type PolicyEngine struct {
	rules []PolicyRule
}

// NewPolicyEngine creates a policy engine with the given rules.
func NewPolicyEngine(rules []PolicyRule) *PolicyEngine {
	return &PolicyEngine{rules: rules}
}

// Evaluate returns the policy decision for the given context.
func (e *PolicyEngine) Evaluate(ctx *LaneContext) (PolicyAction, string) {
	for _, rule := range e.rules {
		if rule.ToolName != "" && rule.ToolName != ctx.ToolName {
			continue
		}
		if rule.TaskType != "" && rule.TaskType != ctx.TaskType {
			continue
		}
		return rule.Action, rule.Reason
	}
	return PolicyAllow, ""
}
