package external

import (
	"fmt"

	scripts "github.com/txix-open/isp-script"
)

func NewJavaScript(expression string) (Script, error) {
	expression = "(function() { " + expression + " })();"
	script, err := scripts.NewScript([]byte(expression))
	if err != nil {
		return Script{}, fmt.Errorf("compile javascript expression: %w", err)
	}

	return Script{
		Script: script,
	}, nil
}
