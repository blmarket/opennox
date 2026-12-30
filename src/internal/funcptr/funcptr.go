package funcptr

// Callback is an immutable descriptor for a named top-level callback function.
// Each distinct callback is allocated once and identified by descriptor pointer.
type Callback[F any] struct {
	name string
	fn   F
}

func New[F any](name string, fn F) *Callback[F] {
	return &Callback[F]{name: name, fn: fn}
}

func (c *Callback[F]) Name() string { return c.name }
func (c *Callback[F]) Func() F      { return c.fn }
