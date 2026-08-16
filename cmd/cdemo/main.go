package main

import (
	"fmt"
	"example.com/errequal/internal/check"
)

func main() { fmt.Println(check.IsNotFound(check.ErrNotFound)) }
