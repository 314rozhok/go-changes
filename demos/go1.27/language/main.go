// Demo for Go 1.27: methods may declare their own type parameters.
package main

import "fmt"

type Pair[A, B any] struct {
	A A
	B B
}

func (p Pair[A, B]) Swap[C, D any](f func(A) C, g func(B) D) Pair[C, D] {
	return Pair[C, D]{f(p.A), g(p.B)}
}

func main() {
	p := Pair[int, string]{1, "one"}
	q := p.Swap(func(i int) string { return fmt.Sprint(i) }, func(s string) int { return len(s) })
	fmt.Println(q.A, q.B)
}
