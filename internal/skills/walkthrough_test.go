package skills

import (
	"strings"
	"testing"

	"github.com/madeintandem/tiller/internal/gen"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestWalkthroughSkillCatalog(t *testing.T) {
	names := Names()
	require.Len(t, names, 12)
	codeReviewIdx := -1
	walkthroughIdx := -1
	upgradeIdx := -1
	for i, name := range names {
		switch name {
		case "code-review":
			codeReviewIdx = i
		case "walkthrough":
			walkthroughIdx = i
		case "upgrade":
			upgradeIdx = i
		}
	}
	require.Greater(t, codeReviewIdx, -1)
	require.Equal(t, codeReviewIdx+1, walkthroughIdx, "walkthrough sits right after code-review")
	require.Equal(t, walkthroughIdx+1, upgradeIdx, "walkthrough sits right before upgrade")

	text, ok := Lookup("walkthrough")
	require.True(t, ok)

	headings := []string{"## Trigger", "## Reasoning", "## Choreography", "## Recovery", "## Hand-off"}
	prev := -1
	for _, h := range headings {
		idx := strings.Index(text, "\n"+h+"\n")
		require.Greaterf(t, idx, prev, "walkthrough carries %s in order", h)
		prev = idx
	}
	require.NotContains(t, text, "## Readout", "walkthrough is not a lifecycle seam")

	desc, ok := Description("walkthrough")
	require.True(t, ok)
	require.True(t, strings.HasPrefix(desc, "Use only when the developer explicitly asks"))

	shim := gen.SkillShim("walkthrough", desc)
	require.True(t, gen.OwnsSkillShim("tiller-walkthrough", shim))
	parts := strings.SplitN(shim, "---\n", 3)
	require.Len(t, parts, 3, "shim carries valid YAML frontmatter delimiters")
	var fm struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(parts[1]), &fm))
	require.Equal(t, "tiller-walkthrough", fm.Name)
	require.Equal(t, desc, fm.Description)
}

func TestWalkthroughSkillRules(t *testing.T) {
	text, ok := Lookup("walkthrough")
	require.True(t, ok)

	for _, want := range []string{
		// Refusal without a valid declaration.
		"If `walkthrough` is absent, or `valid` is `false`, refuse immediately",
		// Accepted and refused node kinds.
		"Accept one `feature`, `epic`, `bug`, or `tweak`",
		"`task`: a task is not a review unit",
		"`chore`: a chore has no screen",
		"`batch`: a batch is a container",
		// Isolation to a store the harness created.
		"a scenario writes only to a store the harness created for it",
		// Refusal of production.
		"Production is always refused in any form and can never be declared.",
		// Synthetic data with the single-walkthrough exception.
		"Synthetic data only.",
		"Never read from an existing data store unless the developer explicitly names a specific store and authorizes reading from it for this one walkthrough.",
		// Real sign-in with no bypass.
		"Never add a sign-in bypass to the application",
		// No forced writes.
		"Build records strictly through the application's own write paths with validations enabled.",
		// No recorded state and no attest.
		"writes no Tiller state, records no gate or event, and has no `tiller readout walkthrough`",
		"never run `attest`",
		// Findings through capture.
		"load `tiller guide capture` and capture it as a `bug` or `tweak`",
		// Setup stops before the declaration.
		"Never add the `walkthrough:` block to `.tiller/tiller.yml`.",
		// Covers both web and native/mobile apps (Q-d1afnt).
		"across web, mobile, and native or local desktop applications",
	} {
		require.Containsf(t, text, want, "walkthrough skill pins %q", want)
	}
}
