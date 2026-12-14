package typescript

import (
	"fmt"
	"strings"

	"github.com/txix-open/esbuild/pkg/api"
)

func TransformModule(src string) ([]byte, error) {
	tsScript := api.Transform(src, api.TransformOptions{
		Loader:    api.LoaderTS,
		Sourcemap: api.SourceMapExternal,
		Format:    api.FormatCommonJS,
		Target:    api.ES2016,
	})

	if len(tsScript.Errors) > 0 && len(tsScript.Code) == 0 {
		errList := make([]string, 0, len(tsScript.Errors))

		for _, transformError := range tsScript.Errors {
			errList = append(errList, transformError.Text)
		}

		return nil, fmt.Errorf("transform typescript expression: %s", strings.Join(errList, "; "))
	}

	return tsScript.Code, nil
}
