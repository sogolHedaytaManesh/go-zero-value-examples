package main

import (
	"encoding/json"
	"fmt"
)

type Config struct {
	Timeout *int `json:"timeout,omitempty"`
}

func main() {
	c1 := Config{}
	c2 := Config{}

	t := 0
	c2.Timeout = &t

	b1, _ := json.Marshal(c1)
	b2, _ := json.Marshal(c2)

	fmt.Println("Unset Timeout JSON:", string(b1))
	fmt.Println("Zero Timeout JSON:", string(b2))
}
