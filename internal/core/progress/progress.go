// Package progress lets whoever starts a long job follow it, through the context.
package progress

import "context"

// Reporter receives what a job is doing. Any of its functions can be nil.
type Reporter struct {
	Step func(label string, done, total int)
	Log  func(message string) // a line worth showing: an error, the summary
}

type key struct{}

func With(ctx context.Context, r Reporter) context.Context {
	return context.WithValue(ctx, key{}, r)
}

func Step(ctx context.Context, label string, done, total int) {
	if r, ok := ctx.Value(key{}).(Reporter); ok && r.Step != nil {
		r.Step(label, done, total)
	}
}

func Log(ctx context.Context, message string) {
	if r, ok := ctx.Value(key{}).(Reporter); ok && r.Log != nil {
		r.Log(message)
	}
}
