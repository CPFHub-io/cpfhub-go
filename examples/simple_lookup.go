//go:build ignore

// Usage: CPFHUB_API_KEY=your_key go run examples/simple_lookup.go 12345678909
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/cpfhub/cpfhub-go"
)

func main() {
	client := cpfhub.New(os.Getenv("CPFHUB_API_KEY"))

	cpf := "12345678909"
	if len(os.Args) > 1 {
		cpf = os.Args[1]
	}

	person, err := client.Lookup(context.Background(), cpf) // 1 credit if found
	if errors.Is(err, cpfhub.ErrNotFound) {
		fmt.Println("CPF not found (not billed)")
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Name:", person.Name)
	fmt.Println("Gender:", person.Gender)
	fmt.Println("Birth date:", person.BirthDate)
}
