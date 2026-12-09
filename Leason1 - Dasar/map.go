package main

import "fmt"

func main() {
	// var person map[string]string = map[string]string{}
	// person["Nama"] = "Farel"
	// person["Alamat"] = "Bandar Lampung"

	person := map[string]string{
		"Nama":   "Farel",
		"Alamat": "Bandar Lampung",
	}

	fmt.Println(person["Nama"])
	fmt.Println(person["Alamat"])
	fmt.Println(person)

	person["Nama"] = "Ferdiansyah"
	fmt.Println(person["Nama"])
	fmt.Println(person["Alamat"])
	fmt.Println(person)

	buku := make(map[string]string)
	buku["Judul"] = "Belajar Golang"
	buku["Penulis"] = "Farel Ferdiansyah"
	buku["ups"] = "Upss"

	delete(buku, "ups")

	fmt.Println(buku)

}
