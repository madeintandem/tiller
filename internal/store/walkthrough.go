package store

import (
	"fmt"
	"strings"
)

// WalkthroughBlock declares a project's throwaway-store walkthrough harness in
// .tiller/tiller.yml (artifact-schema.md, "The root manifest"). Tiller never
// runs the harness commands itself; it validates the declaration and reports it
// through readiness and status so the walkthrough skill can read it.
type WalkthroughBlock struct {
	Up           string   `yaml:"up"`
	Down         string   `yaml:"down"`
	Environments []string `yaml:"environments,omitempty"`
	SharedStore  bool     `yaml:"shared_store,omitempty"`
}

// Problems reports every validation problem in the walkthrough block in a
// fixed order: blank up, blank down, then each offending environment in list
// order. A nil receiver means no walkthrough block was declared and returns
// nil.
func (b *WalkthroughBlock) Problems() []string {
	if b == nil {
		return nil
	}
	var problems []string
	if strings.TrimSpace(b.Up) == "" {
		problems = append(problems, "walkthrough.up must be non-blank")
	}
	if strings.TrimSpace(b.Down) == "" {
		problems = append(problems, "walkthrough.down must be non-blank")
	}
	for i, env := range b.Environments {
		trimmed := strings.TrimSpace(env)
		if trimmed == "" {
			problems = append(problems, fmt.Sprintf("walkthrough.environments[%d] must be non-blank", i))
			continue
		}
		lower := strings.ToLower(trimmed)
		if lower == "production" || lower == "prod" {
			problems = append(problems, fmt.Sprintf("walkthrough.environments cannot declare %q: production is forbidden", trimmed))
		}
	}
	return problems
}
