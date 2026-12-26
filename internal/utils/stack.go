package utils

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T

	if len(s.items) == 0 {
		return zero, false
	}

	index := len(s.items) - 1
	item := s.items[index]

	s.items = s.items[:index]

	return item, true
}

func (s *Stack[T]) Peek() T {
	var zero T

	if len(s.items) == 0 {
		return zero
	}

	return s.items[len(s.items)-1]
}

// Vérifier si la pile est vide
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) ListToStack(list []T) bool {
	if len(s.items) != 0 {
		return false
	}

	s.items = make([]T, len(list))

	for i, x := range list {
		s.items[len(list)-1-i] = x // Il faut inverser la liste pour que ce soit dans le bon ordre
	}

	return true
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}
