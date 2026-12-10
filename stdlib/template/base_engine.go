package template

import "io"

type (
	Renderer interface {
		Render(io.Writer) error
	}

	LayoutFn[T Renderer, U any] func(T, U) T

	BaseEngine[T Renderer, U any] struct {
		layout LayoutFn[T, U]
	}
)

func NewBaseEngine[T Renderer, U any](layout LayoutFn[T, U]) *BaseEngine[T, U] {
	return &BaseEngine[T, U]{
		layout: layout,
	}
}

func (b *BaseEngine[T, U]) Render(w io.Writer, template T, meta U) error {
	return b.layout(template, meta).Render(w)
}

func (b *BaseEngine[T, U]) Renderer(template T, meta U) T {
	return b.layout(template, meta)
}
