package main

import "fmt"

// User struct with pointer field
type User struct {
	Age *int
}

func main() {
	var u User

	// Age is unset
	fmt.Println("Age unset:", u.Age == nil)

	// Set Age to 0
	zero := 0
	u.Age = &zero
	fmt.Println("Age set to zero:", *u.Age)

	// Set Age to 25
	twentyFive := 25
	u.Age = &twentyFive
	fmt.Println("Age set to 25:", *u.Age)
}
