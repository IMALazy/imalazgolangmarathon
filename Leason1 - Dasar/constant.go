package main

import "fmt"

func main() {
	const firstName string = "Farel"
	const lastName string = "Ferdiansyah"
	const age int = 17

	const (
		country string = "Indonesia"
		city    string = "Bandar Lampung"
	)
	fmt.Println(firstName)
	fmt.Println(lastName)
	fmt.Println(age)
	fmt.Println(country)
	fmt.Println(city)
}
