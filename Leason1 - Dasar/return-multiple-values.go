package main

import "fmt"

func getFullName() (string, string) {
	return "Farel", "Ferdiansyah"
}

func main() {
	// All values
	// firstName, lastName := getFullName()
	// fmt.Println(firstName, lastName)


	// Choiceable values
	firstName, _ := getFullName()
	fmt.Println(firstName)
}
