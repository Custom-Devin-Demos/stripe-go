//go:build go1.23

package pageiter

import "iter"

// AllSeq returns the same sequence as All, typed as the standard library's
// iter.Seq so that it can be handed to functions and helpers that expect one.
// It is only available when building with Go 1.23 or later.
func (it *Iterator[T]) AllSeq() iter.Seq[T] {
	return iter.Seq[T](it.All())
}
