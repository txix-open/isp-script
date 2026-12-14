package typescript

import (
	"fmt"
	"strings"

	"github.com/go-sourcemap/sourcemap"
	"github.com/txix-open/esbuild/pkg/api"
)

type ScriptModule struct {
	Script    string
	Sourcemap *sourcemap.Consumer
}

type ModuleOption func(*scriptModuleOptions)

type scriptModuleOptions struct {
	transform api.TransformOptions
}

func WithCJSModuleFormat() ModuleOption {
	return func(options *scriptModuleOptions) {
		options.transform.Format = api.FormatCommonJS
	}
}

func WithES2016ModuleTarget() ModuleOption {
	return func(options *scriptModuleOptions) {
		options.transform.Target = api.ES2016
	}
}

func NewTypeScriptModule(expression string, opts ...ModuleOption) (ScriptModule, error) {
	options := scriptModuleOptions{
		transform: api.TransformOptions{
			Loader:    api.LoaderTS,
			Sourcemap: api.SourceMapExternal,
		},
	}

	if !cjsScriptRegex.MatchString(expression) {
		for _, opt := range opts {
			opt(&options)
		}
	}

	tsScript := api.Transform(expression, options.transform)
	if len(tsScript.Errors) > 0 && len(tsScript.Code) == 0 {
		errList := make([]string, 0, len(tsScript.Errors))

		for _, transformError := range tsScript.Errors {
			errList = append(errList, transformError.Text)
		}

		return ScriptModule{}, fmt.Errorf("transform typescript expression: %s", strings.Join(errList, "; "))
	}

	sMap, err := sourcemap.Parse("file://script.map.js", tsScript.Map)
	if err != nil {
		return ScriptModule{}, fmt.Errorf("parse javascript sourcemap: %w", err)
	}

	return ScriptModule{
		Script:    string(tsScript.Code),
		Sourcemap: sMap,
	}, nil
}
