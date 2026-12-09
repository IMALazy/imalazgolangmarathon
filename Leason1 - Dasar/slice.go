package main

import "fmt"

func main() {
	food := [...]string{"Nasi Goreng", "Mie Goreng", "Sate Ayam", "Bakso"}
	slice1 := food[2:3]
	fmt.Println(slice1)

	slice2 := food[:2]
	fmt.Println(slice2)

	slice3 := food[1:]
	fmt.Println(slice3)

	slice4 := food[:]
	fmt.Println(slice4)

	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	daysSlice1 := days[5:]
	daysSlice1[0] = "Sabtu Baru"
	daysSlice1[1] = "Minggu Baru"
	fmt.Println(daysSlice1)
	fmt.Println(days)

	daysSlice2 := append(daysSlice1, "Weekend")
	daysSlice2[0] = "Sabtu Lagi"
	fmt.Println(daysSlice2)
	fmt.Println(daysSlice1)

	newSlice := make([]string, 2, 5)
	newSlice[0] = "Farel"
	newSlice[1] = "Ferdiansyah"
	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "Farel Ferdiansyah")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2[0] = "Budi"
	fmt.Println(newSlice2)
	fmt.Println(newSlice)

	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	copy(toSlice, fromSlice)
	fmt.Println(toSlice)
	fmt.Println(fromSlice)

	iniArray := [...]int{1, 2, 3, 4, 5}
	iniSlice := []int{1, 2, 3, 4, 5}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}
