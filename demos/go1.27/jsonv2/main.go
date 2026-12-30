// Demo for Go 1.27: the new encoding/json/v2 package.
package main

import (
	json "encoding/json/v2"
	"fmt"
)

func main() {
	b, err := json.Marshal(map[string]int{"a": 1})
	fmt.Println(string(b), err)
}
