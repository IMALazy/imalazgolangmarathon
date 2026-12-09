package main

import "fmt"

func main() {
	// printing
	fmt.Println("Hello World")
	fmt.Println("Nomor ", 1)
	fmt.Println("Nomor ", 2)
	fmt.Println("Nomor ", 2.5)

	// data type
	var name string = "John"
	var age int = 30
	var height float64 = 5.9
	var isStudent bool = true

	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Height:", height)
	fmt.Println("Is Student:", isStudent)

	//string concatenation
	fmt.Println(len("Farel Ferdiansyah"))
	fmt.Println("Farel Ferdiansyah"[0])
	fmt.Println("Farel Ferdiansyah"[1])
}
