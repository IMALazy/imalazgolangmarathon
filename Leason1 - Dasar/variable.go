// Variable in Golang
package main

import "fmt"

func main() {
	fmt.Println("Variable Testing")

	var teks string
	var angka int

	angka = 10
	teks = "ini teks"
	name := "Farel Ferdiansyah"
	fmt.Println("Angka", angka)
	fmt.Println("Teks:", teks)
	fmt.Println("Name:", name)

	age := 17
	fmt.Println("Age:", age)

	var (
		firstName string = "Farel"
		lastName  string = "Ferdiansyah"
	)
	fmt.Println("First Name:", firstName)
	fmt.Println("Last Name:", lastName)
}
