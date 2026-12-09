package main

import "fmt"

func main() {
	var tipeint32 int32 = 32768
	var tipeint64 int64 = int64(tipeint32)
	var tipeint16 int16 = int16(tipeint32)

	fmt.Println(tipeint64)
	fmt.Println(tipeint16)
}
