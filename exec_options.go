package scripts

import (
	"time"

	"github.com/dop251/goja"
)

type ExecOption func(opt *execOptions)

type execOptions struct {
	scriptTimeout   time.Duration
	arg             any
	logger          Logger
	data            map[string]any
	fieldNameMapper goja.FieldNameMapper
}

func WithTimeout(duration time.Duration) ExecOption {
	return func(opt *execOptions) {
		opt.scriptTimeout = duration
	}
}

func WithLogger(logger Logger) ExecOption {
	return func(opt *execOptions) {
		opt.logger = logger
	}
}

func WithSet(name string, f any) ExecOption {
	return func(opt *execOptions) {
		if opt.data == nil {
			opt.data = make(map[string]any)
		}
		opt.data[name] = f
	}
}

func WithDefaultToolkit() ExecOption {
	return WithSet("toolkit", toolkit)
}

func WithFieldNameMapper(fieldNameMapper goja.FieldNameMapper) ExecOption {
	return func(opt *execOptions) {
		opt.fieldNameMapper = fieldNameMapper
	}
}

func (c *execOptions) set(vm *goja.Runtime) {
	if c.fieldNameMapper != nil {
		vm.SetFieldNameMapper(c.fieldNameMapper)
	}
	_ = vm.Set("arg", c.arg)
	console := newConsoleLog(c.logger)
	_ = vm.Set("console", console)
	for name, data := range c.data {
		_ = vm.Set(name, data)
	}
}

func (c *execOptions) reset(vm *goja.Runtime) {
	vm.SetFieldNameMapper(nil)
	_ = vm.Set("arg", goja.Undefined())
	_ = vm.Set("console", goja.Undefined())
	for name := range c.data {
		_ = vm.Set(name, goja.Undefined())
	}
}
