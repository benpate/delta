package delta

// Transition is the move a value has made since it was loaded: From its original value, To
// its current one. Two Transitions compare with ==, so one can be a case in a switch.
type Transition[T comparable] struct {
	From T // The value as it was loaded
	To   T // The value as it is now
}

// NewTransition returns the Transition from one value to another, for comparing with the
// Transition that a wrapper reports
func NewTransition[T comparable](from T, to T) Transition[T] {
	return Transition[T]{From: from, To: to}
}

// IsChanged returns TRUE if the value has moved, which is when From and To differ
func (transition Transition[T]) IsChanged() bool {
	return transition.From != transition.To
}
