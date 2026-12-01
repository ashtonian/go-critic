package linter

import "github.com/go-toolsmith/astfmt"

// NewCheckerWithWalker creates a checker with the caller's walker constructor.
// The checker retains the registered checker's identity and warning handling.
func NewCheckerWithWalker(ctx *Context, info *CheckerInfo, constructor func(*CheckerContext) (FileWalker, error)) (*Checker, error) {
	checker := &Checker{Info: info}
	checker.ctx.Context = ctx
	checker.ctx.printer = astfmt.NewPrinter(ctx.FileSet)
	walker, err := constructor(&checker.ctx)
	checker.fileWalker = walker
	return checker, err
}
