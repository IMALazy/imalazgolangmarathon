package main

import "fmt"

func getCompleteName() (firstName string, lastName string) {
	firstName = "Farel"
	lastName = "Ferdiansyah"

	return firstName, lastName
}

func main() {
	a, b := getCompleteName()
	fmt.Println(a,b)
}