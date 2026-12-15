package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/turbot/tailpipe-plugin-apache/tables/access_log"
)

// THREAT-MODEL.md is what a reviewer checks a change that moves a trust boundary against. These tests keep it
// honest: it must exist, name every asset and boundary with a control, and each control it names that the repo can
// check must still hold in the code or the config. A change that drops a control fails here until the file says so.

var threatModelBoundaries = []string{
	"### 1. Access log fields, shaped by HTTP clients",
	"### 2. The operator's custom layout",
	"### 3. The go-plugin channel to `tailpipe`",
	"### 4. The tag-triggered publish and the shared Shipyard release workflows",
	"### 5. Agent runs",
}

var threatModelAssets = []string{
	"published plugin binaries",
	"release App's private key",
	"Users' log data",
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err, "reading %s", path)
	return string(b)
}

// threatModelGaps lists what a threat model document lacks: a section for the assets, or for a boundary, or the
// controls under a boundary.
func threatModelGaps(doc string) []string {
	var gaps []string
	if !strings.Contains(doc, "## Assets") {
		gaps = append(gaps, "the Assets section")
	}
	for _, a := range threatModelAssets {
		if !strings.Contains(doc, a) {
			gaps = append(gaps, "asset: "+a)
		}
	}
	for _, heading := range threatModelBoundaries {
		start := strings.Index(doc, heading)
		if start < 0 {
			gaps = append(gaps, "boundary: "+heading)
			continue
		}
		section := doc[start+len(heading):]
		if end := strings.Index(section, "\n#"); end >= 0 {
			section = section[:end]
		}
		if !strings.Contains(section, "**Controls.**") {
			gaps = append(gaps, "controls under: "+heading)
		}
	}
	return gaps
}

func TestThreatModel_NamesEachAssetAndBoundaryWithAControl(t *testing.T) {
	doc := readFile(t, "THREAT-MODEL.md")
	assert.Empty(t, threatModelGaps(doc))
}

func TestThreatModel_GapsAreReported(t *testing.T) {
	doc := readFile(t, "THREAT-MODEL.md")

	// no document at all: every asset and boundary is a gap
	assert.Len(t, threatModelGaps(""), 1+len(threatModelAssets)+len(threatModelBoundaries))

	// a dropped boundary is named
	dropped := strings.Replace(doc, "### 5. Agent runs", "### 5. Something else", 1)
	assert.Equal(t, []string{"boundary: ### 5. Agent runs"}, threatModelGaps(dropped))

	// a boundary that keeps its heading but loses its controls is named
	start := strings.Index(doc, "### 2. The operator's custom layout")
	require.GreaterOrEqual(t, start, 0)
	noControls := doc[:start] + strings.Replace(doc[start:], "**Controls.**", "**Notes.**", 1)
	assert.Equal(t, []string{"controls under: ### 2. The operator's custom layout"}, threatModelGaps(noControls))
}

// Boundary 1 and 2: the layouts are anchored, literal text is quoted and an unknown token is refused.
func TestThreatModel_LayoutControlsHold(t *testing.T) {
	assert.True(t, strings.HasPrefix(access_log.DefaultApacheAccessLogFormat.Layout, "^"), "the default layout is not anchored at the start")
	for _, f := range access_log.AccessLogTableFormatPresets {
		if v, ok := f.(*access_log.AccessLogTableFormat); ok {
			re, err := v.GetRegex()
			require.NoError(t, err, v.Name)
			assert.True(t, strings.HasPrefix(re, "^"), "preset %s is not anchored at the start: %s", v.Name, re)
		}
	}
	assert.True(t, strings.HasSuffix(access_log.DefaultApacheAccessLogFormat.Layout, "$"), "the default layout is not anchored at the end")

	// literal text in a layout is quoted, so it matches itself and is never a pattern
	re, err := (&access_log.AccessLogTableFormat{Layout: `%h (.*)+ %s`}).GetRegex()
	require.NoError(t, err)
	assert.Contains(t, re, `\(\.\*\)\+`)
	compiled := regexp.MustCompile(re)
	assert.True(t, compiled.MatchString(`1.2.3.4 (.*)+ 200`))
	assert.False(t, compiled.MatchString(`1.2.3.4 anything 200`))

	// an unknown token is refused
	_, err = (&access_log.AccessLogTableFormat{Layout: `%h %Z`}).GetRegex()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported token")
}

// Boundary 4: the publish is pinned to a commit and passes no secret; the release workflow names its secrets.
func TestThreatModel_ReleaseControlsHold(t *testing.T) {
	publish := readFile(t, ".github/workflows/registry-publish.yml")
	assert.Regexp(t, `(?m)^\s+uses: turbot/steampipe-workflows/\.github/workflows/registry-publish-ghcr\.yml@[0-9a-f]{40}\b`, publish,
		"the publish workflow is not pinned to a commit")
	assert.NotContains(t, publish, "secrets:", "the publish workflow passes a secret")

	release := readFile(t, ".github/workflows/shipyard-release.yml")
	assert.NotContains(t, release, "secrets: inherit")
	assert.Contains(t, release, "permissions: {}")
	assert.Contains(t, release, "github.actor_id")

	pr := readFile(t, ".github/workflows/test-pr.yml")
	assert.NotContains(t, pr, "secrets.", "test-pr reads a secret")
}

// Boundary 5: the hooks, the never_run list and the person-merge paths are in place.
func TestThreatModel_AgentControlsHold(t *testing.T) {
	settings := readFile(t, ".claude/settings.json")
	assert.Contains(t, settings, "hold-label-guard.sh")
	assert.Contains(t, settings, "checkout-scope-guard.sh")

	gates := readFile(t, ".claude/fleet/gates.yml")
	for _, line := range []string{"gh workflow run", "git tag", "goreleaser", "tailpipe collect*"} {
		assert.Contains(t, gates, "  - "+line, "never_run lost %q", line)
	}

	fleetJSON := readFile(t, ".claude/fleet/fleet.json")
	for _, path := range []string{".github/**", ".claude/**", ".goreleaser.yml"} {
		assert.Contains(t, fleetJSON, `"`+path+`"`, "merge.personPaths lost %q", path)
	}
}
