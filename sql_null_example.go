package main

import (
	"database/sql"
	"fmt"
)

type Product struct {
	Price sql.NullFloat64
}

func main() {
	p := Product{}

	// Price unset
	fmt.Println("Price unset:", p.Price.Valid)

	// Set Price to 0
	p.Price = sql.NullFloat64{Float64: 0, Valid: true}
	fmt.Println("Price set to zero:", p.Price)

	// Set Price to 19.99
	p.Price = sql.NullFloat64{Float64: 19.99, Valid: true}
	fmt.Println("Price set to 19.99:", p.Price)
}
