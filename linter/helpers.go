package linter

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/go-toolsmith/astfmt"
)

type checkerProto struct {
	info        *CheckerInfo
	constructor func(*Context) (*Checker, error)
}

// prototypes is a set of registered checkers that are not yet instantiated.
// Registration should be done with AddChecker function.
// Initialized checkers can be obtained with NewChecker function.
var prototypes = make(map[string]checkerProto)

func getCheckersInfo() []*CheckerInfo {
	infoList := make([]*CheckerInfo, 0, len(prototypes))
	for _, proto := range prototypes {
		infoCopy := *proto.info
		infoList = append(infoList, &infoCopy)
	}
	sort.Slice(infoList, func(i, j int) bool {
		less := infoList[i].Name < infoList[j].Name
		return less
	})
	return infoList
}

func addChecker(info *CheckerInfo, constructor func(*CheckerContext) (FileWalker, error)) {
	_, registered := prototypes[info.Name]
	if registered {
		panic(fmt.Sprintf("checker with name %q already registered", info.Name))
	}

	// Validate param value type.
	for pname, param := range info.Params {
		switch param.Value.(type) {
		case string, int, bool:
			// OK.
		default:
			panic(fmt.Sprintf("unsupported %q param type value: %T",
				pname, param.Value))
		}
	}

	trimDocumentation := func(checker *CheckerInfo) {
		fields := []*string{
			&checker.Summary,
			&checker.Details,
			&checker.Before,
			&checker.After,
			&checker.Note,
		}
		for _, f := range fields {
			*f = strings.TrimSpace(*f)
		}
	}

	trimDocumentation(info)

	validationErr := validateCheckerInfo(info)
	if validationErr != nil {
		panic(validationErr)
	}

	proto := checkerProto{
		info: info,
		constructor: func(ctx *Context) (*Checker, error) {
			c := &Checker{Info: info}
			c.ctx = CheckerContext{
				Context: ctx,
				printer: astfmt.NewPrinter(ctx.FileSet),
			}
			var err error
			c.fileWalker, err = constructor(&c.ctx)
			return c, err
		},
	}

	prototypes[info.Name] = proto
}

func newChecker(ctx *Context, info *CheckerInfo) (*Checker, error) {
	proto, ok := prototypes[info.Name]
	if !ok {
		panic(fmt.Sprintf("checker with name %q not registered", info.Name))
	}
	checker, err := proto.constructor(ctx)
	return checker, err
}

func validateCheckerInfo(info *CheckerInfo) error {
	steps := []func(*CheckerInfo) error{
		validateCheckerName,
		validateCheckerDocumentation,
		validateCheckerTags,
	}

	for _, step := range steps {
		err := step(info)
		if err != nil {
			validationErr := fmt.Errorf("%q validation error: %v", info.Name, err)
			return validationErr
		}
	}
	return nil
}

var validIdentRE = regexp.MustCompile(`^\w+$`)

func validateCheckerName(info *CheckerInfo) error {
	if !validIdentRE.MatchString(info.Name) {
		validationErr := fmt.Errorf("checker name contains illegal chars")
		return validationErr
	}
	return nil
}

func validateCheckerDocumentation(_ *CheckerInfo) error {
	// TODO(quasilyte): validate documentation.
	return nil
}

func validateCheckerTags(info *CheckerInfo) error {
	tagSet := make(map[string]bool)
	for _, tag := range info.Tags {
		if tagSet[tag] {
			validationErr := fmt.Errorf("duplicated tag %q", tag)
			return validationErr
		}
		if !validIdentRE.MatchString(tag) {
			validationErr := fmt.Errorf("checker tag %q contains illegal chars", tag)
			return validationErr
		}
		tagSet[tag] = true
	}
	return nil
}
