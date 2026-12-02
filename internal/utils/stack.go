package utils

type Stack[T any] struct {
	items []*T
}

func (s *Stack[T]) Push(item *T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (*T, bool) {
	var zero *T

	if len(s.items) == 0 {
		return zero, false
	}

	index := len(s.items) - 1
	item := s.items[index]

	s.items = s.items[:index]

	return item, true
}

func (s *Stack[T]) Peek() (*T, bool) {
	var zero *T

	if len(s.items) == 0 {
		return zero, false
	}

	return s.items[len(s.items)-1], true
}

// Vérifier si la pile est vide
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) ListToStack(list []*T) bool {
	if len(s.items) != 0 {
		return false
	}
	for _, val := range list {
		s.Push(val)
	}
	return true
}
