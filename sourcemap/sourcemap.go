package sourcemap

import (
	"errors"
	"fmt"

	"github.com/dop251/goja"
	gsm "github.com/go-sourcemap/sourcemap"
)

type Mapper struct {
	consumer *gsm.Consumer
}

func NewMapper(consumer *gsm.Consumer) *Mapper {
	return &Mapper{consumer: consumer}
}

func (m *Mapper) ExtractError(err error) error {
	if m.consumer == nil {
		return err
	}

	var exception *goja.Exception
	if !errors.As(err, &exception) {
		return err
	}

	stack := exception.Stack()
	if len(stack) == 0 {
		return err
	}

	position := stack[0].Position()
	_, _, line, column, _ := m.consumer.Source(position.Line, position.Column)

	return fmt.Errorf("%s; (origin:%d:%d)", err.Error(), line, column)
}
