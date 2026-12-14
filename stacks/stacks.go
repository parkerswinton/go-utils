package stacks

import (
	"fmt"
	"strings"
)

type Stack[T any] []T

func (s *Stack[T]) Push(values ...T) {
	for _, value := range values {
		*s = append(*s, value)
	}
}

func (s *Stack[T]) Pop() (T, error) {
	var result T
	if len(*s) == 0 {
		return result, fmt.Errorf("stack is empty")
	}
	result = (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	return result, nil
}

func (s Stack[T]) Peek() (T, error) {
	var result T
	if len(s) == 0 {
		return result, fmt.Errorf("stack is empty")
	}
	return s[len(s)-1], nil
}

func (s Stack[T]) String() string {
	values := []string{}
	for _, value := range s {
		values = append(values, fmt.Sprint(value))
	}
	return fmt.Sprintf("stack[%s]", strings.Join(values, " "))
}
