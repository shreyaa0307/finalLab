package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - (b.Price * percent / 100)
}

func main() {
	// Creating two Book values
	book1 := Book{Title: "Go Programming", Price: 100, Copies: 3}
	book2 := Book{Title: "Data Structures", Price: 200, Copies: 4}

	// Printing total value of both books
	fmt.Println("Book 1 Total Value:", book1.TotalValue())
	fmt.Println("Book 2 Total Value:", book2.TotalValue())

	//10% discount to the first book
	book1.ApplyDiscount(10)

	//updated price and total value
	fmt.Println("\nAfter 10% Discount on Book 1:")
	fmt.Println("New Price:", book1.Price)
	fmt.Println("New Total Value:", book1.TotalValue())
}
