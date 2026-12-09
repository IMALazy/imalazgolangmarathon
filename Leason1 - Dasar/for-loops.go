package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println("Ningga ke", i)
	}

	fmt.Println()
	fmt.Println()

	nama := []string{"Budi", "Eko", "Joko"}
	for i := 0; i < len(nama); i++ {
		fmt.Println(nama[i])
	}

	for index, name := range nama{
		fmt.Println("Index", index, "=", name)
	}

	for _, name := range nama{
		fmt.Println(name)
	}
}
