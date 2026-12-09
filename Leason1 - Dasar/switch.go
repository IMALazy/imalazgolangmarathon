package main

import "fmt"

func main() {
	name := "Farel"

	// or switch name := "Farel" {true/false}
	
	switch name {
		case "Farel":
			fmt.Println("Hello Farel")
		case "Nigna":
			fmt.Println("Hello Nigna")
		default :
			fmt.Println("Lau sape anj")

	}
}
