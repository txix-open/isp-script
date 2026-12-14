package typescript

import (
	"fmt"
	"regexp"
	"strings"

	gsm "github.com/go-sourcemap/sourcemap"
	"github.com/txix-open/esbuild/pkg/api"
	scripts "github.com/txix-open/isp-script"
	"github.com/txix-open/isp-script/sourcemap"
)

var cjsScriptRegex = regexp.MustCompile(`^\/\/goja:cjs`)

type Script struct {
	Script         scripts.Script
	PositionMapper scripts.PositionMapper
}

func (s Script) ExtractError(err error) error {
	if s.PositionMapper == nil {
		return err
	}

	return s.PositionMapper.ExtractError(err)
}

type Option func(*scriptOptions)

type scriptOptions struct {
	transform api.TransformOptions
	execMain  bool
}

func WithCJSFormat() Option {
	return func(options *scriptOptions) {
		options.transform.Format = api.FormatCommonJS
	}
}

func WithES2016Target() Option {
	return func(options *scriptOptions) {
		options.transform.Target = api.ES2016
	}
}

func WithMainExec() Option {
	return func(options *scriptOptions) {
		options.execMain = true
	}
}

func NewTypeScript(expression string, opts ...Option) (Script, error) {
	options := scriptOptions{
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

		return Script{}, fmt.Errorf("transform typescript expression: %s", strings.Join(errList, "; "))
	}

	scriptCode := "(function() { " + string(tsScript.Code) + applyExecOptions(options) + "})();"
	script, err := scripts.NewScript([]byte(scriptCode))
	if err != nil {
		return Script{}, fmt.Errorf("compile javascript expression: %w", err)
	}

	sMap, err := gsm.Parse("file://script.map.js", tsScript.Map)
	if err != nil {
		return Script{}, fmt.Errorf("parse javascript sourcemap: %w", err)
	}

	return Script{
		Script:         script,
		PositionMapper: sourcemap.NewMapper(sMap),
	}, nil
}

func applyExecOptions(options scriptOptions) string {
	if options.execMain {
		return "\n\nreturn main(arg) "
	}

	return ""
}
