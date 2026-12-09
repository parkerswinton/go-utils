package sets

import (
	"fmt"
	"strings"
)

type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(values ...T) {
	for _, value := range values {
		s[value] = struct{}{}
	}
}

func (s Set[T]) Remove(values ...T) {
	for _, value := range values {
		delete(s, value)
	}
}

func (s Set[T]) Contains(value T) bool {
	_, ok := s[value]
	return ok
}

func New[T comparable](values ...T) Set[T] {
	s := Set[T]{}
	s.Add(values...)
	return s
}

func (s Set[T]) String() string {
	values := []string{}
	for v := range s {
		values = append(values, fmt.Sprint(v))
	}
	return fmt.Sprintf("set[%s]", strings.Join(values, " "))
}
