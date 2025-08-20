package main

import "fmt"

// NullableInt separates value from validity
type NullableInt struct {
	Value int
	Valid bool
}

func main() {
	var n NullableInt

	// Not set
	fmt.Println("Unset:", n.Valid)

	// Set to zero
	n = NullableInt{Value: 0, Valid: true}
	fmt.Println("Set to zero:", n)

	// Set to 42
	n = NullableInt{Value: 42, Valid: true}
	fmt.Println("Set to 42:", n)
}
