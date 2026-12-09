package main

import "fmt"

func main() {
	type NoKTP string

	var noKTP NoKTP = "1234567890"
	fmt.Println(noKTP)
	fmt.Printf(NoKTP("2222222222"))
}
