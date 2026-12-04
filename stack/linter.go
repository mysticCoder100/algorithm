package stack

import (
	"errors"
	"fmt"
	"slices"
)

type Linter struct {
	stack []byte
}

func (l *Linter) Lint(text []byte) error {

	clear(l.stack)
	l.stack = l.stack[:0]

	for _, val := range text {
		if l.isOpening(val) {
			l.stack = append(l.stack, val)
		} else if l.isClosing(val) {

			if len(l.stack) <= 0 {
				return errors.New(fmt.Sprintf("%c doesn't have an opening brace.", val))
			}

			lastIndex := len(l.stack) - 1
			top := l.stack[lastIndex]
			l.stack = l.stack[:lastIndex]

			if !l.match(top, val) {
				return errors.New(fmt.Sprintf("%c has mismatched opening brace.", val))
			}

		}
	}

	if len(l.stack) > 0 {
		return errors.New(fmt.Sprintf("%s has no closing brace.", l.stack))
	}

	return nil
}

func (l *Linter) isOpening(char byte) bool {
	return slices.Contains([]byte("([{"), char)
}

func (l *Linter) isClosing(char byte) bool {
	return slices.Contains([]byte(")]}"), char)
}

func (l *Linter) match(opening byte, closing byte) bool {
	braceMap := map[byte]byte{
		'(': ')',
		'{': '}',
		'[': ']',
	}

	if v, ok := braceMap[opening]; ok && v == closing {
		return true
	}

	return false
}
