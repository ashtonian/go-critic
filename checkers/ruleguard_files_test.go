package checkers

import (
	"crypto/sha256"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/go-critic/go-critic/linter"
	"github.com/google/go-cmp/cmp"
	"github.com/quasilyte/go-ruleguard/ruleguard/ir"
)

func TestCompiledRuleguardFiles(t *testing.T) {
	const rules = "package gorules\nimport \"github.com/quasilyte/go-ruleguard/dsl\"\nfunc addZero(m dsl.Matcher) { m.Match(`$x + 0`).Report(`redundant zero`).Suggest(`$x`) }\n"
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.go")
	source := []byte(rules)
	err := os.WriteFile(path, source, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	compiled := &ir.File{PkgPath: "gorules", RuleGroups: []ir.RuleGroup{{
		Name: "addZero", MatcherName: "m", Rules: []ir.Rule{{
			SyntaxPatterns: []ir.PatternString{{Value: "$x + 0"}},
			ReportTemplate: "redundant zero", SuggestTemplate: "$x",
		}},
	}}}
	key := sha256.Sum256(source)
	files := CompiledRuleguardFiles{key: compiled}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", "package sample\nfunc f(x int) int { return x + 0 }", 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{}
	pkg, err := conf.Check("sample", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	ctx := linter.NewContext(fset, sizes)
	ctx.SetPackageInfo(info, pkg)
	var meta linter.CheckerInfo
	for _, registered := range linter.GetCheckersInfo() {
		if registered.Name == "ruleguard" {
			meta = *registered
		}
	}
	// Each case owns its settings. The registered defaults are shared by the suite.
	params := make(linter.CheckerParams, len(meta.Params))
	for name, value := range meta.Params {
		clone := *value
		params[name] = &clone
	}
	meta.Params = params
	meta.Params["rules"].Value = path
	meta.Params["failOn"].Value = "all"
	dynamic := CompiledRuleguardFiles(nil)
	dynamicChecker, err := dynamic.NewChecker(ctx, &meta)
	if err != nil {
		t.Fatal(err)
	}
	want := dynamicChecker.Check(file)
	if len(want) != 1 || !want[0].HasQuickFix() {
		t.Fatalf("source rule warnings = %+v", want)
	}
	compiledChecker, err := files.NewChecker(ctx, &meta)
	if err != nil {
		t.Fatal(err)
	}
	got := compiledChecker.Check(file)
	diff := cmp.Diff(want, got)
	if diff != "" {
		t.Fatal(diff)
	}
	meta.Params["disable"].Value = "addZero"
	filtered, err := files.NewChecker(ctx, &meta)
	if err != nil {
		t.Fatal(err)
	}
	filteredIssues := filtered.Check(file)
	if len(filteredIssues) != 0 {
		t.Fatalf("disabled group reported %v", filteredIssues)
	}
	// The same path can contain new source. Its old IR must never mask a load error.
	err = os.WriteFile(path, []byte("invalid source file"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, err = files.NewChecker(ctx, &meta)
	if err == nil {
		t.Fatal("expected a parse error from the changed file")
	}
}
