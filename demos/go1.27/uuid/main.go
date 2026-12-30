// Demo for Go 1.27: the new uuid package.
package main

import (
	"fmt"
	"uuid"
)

func main() {
	u := uuid.New()
	parsed, err := uuid.Parse(u.String())
	fmt.Println(u)
	fmt.Println(parsed == u, err)
}
