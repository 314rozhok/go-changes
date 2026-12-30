// Demo for Go 1.26: new() accepts an expression and initializes the variable.
package main

import "fmt"

func main() {
	p := new(int64(7))
	q := new("hello")
	fmt.Println(*p, *q)
}
