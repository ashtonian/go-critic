package checkers

import (
	"go/token"
	"testing"

	"github.com/go-critic/go-critic/checkers/rulesdata"
	"github.com/go-critic/go-critic/linter"

	"github.com/google/go-cmp/cmp"
	"github.com/quasilyte/go-ruleguard/ruleguard"
)

// The checkers are registered from the precompiled rules.
// An engine that loads those rules must describe the same groups.
func TestEmbeddedRulesMatchEngine(t *testing.T) {
	engine := ruleguard.NewEngine()
	engine.InferBuildContext()
	loadContext := &ruleguard.LoadContext{Fset: token.NewFileSet()}
	err := engine.LoadFromIR(loadContext, "rules/rules.go", rulesdata.PrecompiledRules)
	if err != nil {
		t.Fatal(err)
	}
	var want []linter.CheckerInfo
	for _, group := range engine.LoadedGroups() {
		want = append(want, linter.CheckerInfo{
			Name:              group.Name,
			Summary:           group.DocSummary,
			Before:            group.DocBefore,
			After:             group.DocAfter,
			Note:              group.DocNote,
			Tags:              group.DocTags,
			EmbeddedRuleguard: true,
			Collection:        collection,
		})
	}

	var have []linter.CheckerInfo
	for _, info := range linter.GetCheckersInfo() {
		if info.EmbeddedRuleguard {
			have = append(have, *info)
		}
	}

	if diff := cmp.Diff(want, have); diff != "" {
		t.Errorf("registered checkers (-engine +registered):\n%s", diff)
	}
}
