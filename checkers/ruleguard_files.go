package checkers

import (
	"bytes"
	"crypto/sha256"
	"errors"

	"github.com/go-critic/go-critic/linter"
	"github.com/quasilyte/go-ruleguard/ruleguard"
	"github.com/quasilyte/go-ruleguard/ruleguard/ir"
)

// CompiledRuleguardFiles associates the SHA-256 of each source file with the
// IR compiled from those exact bytes. Populate it before constructing checkers.
// Files with different contents use the ordinary source loader.
type CompiledRuleguardFiles map[[sha256.Size]byte]*ir.File

// NewChecker constructs the ruleguard checker with the supplied checker
// settings. Group and tag filters apply to compiled and source rules alike.
func (files CompiledRuleguardFiles) NewChecker(ctx *linter.Context, info *linter.CheckerInfo) (*linter.Checker, error) {
	if info == nil || info.Name != "ruleguard" {
		err := errors.New("constructing ruleguard checker requires ruleguard metadata")
		return nil, err
	}
	build := func(local *linter.CheckerContext) (linter.FileWalker, error) {
		checker, err := newRuleguardChecker(info, local, files)
		return checker, err
	}
	checker, err := linter.NewCheckerWithWalker(ctx, info, build)
	return checker, err
}

func (files CompiledRuleguardFiles) load(engine *ruleguard.Engine, ctx *ruleguard.LoadContext, filename string, source []byte) error {
	if len(files) > 0 {
		key := sha256.Sum256(source)
		file := files[key]
		if file != nil {
			err := engine.LoadFromIR(ctx, filename, file)
			return err
		}
	}
	reader := bytes.NewReader(source)
	err := engine.Load(ctx, filename, reader)
	return err
}
