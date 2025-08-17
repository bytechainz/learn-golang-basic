package main

import "fmt"

func main() {

	// membuat ulang tipe data baru dari tipe data yang sudah ada
	// digunakan untuk membuat alias terhadap tipe data yang sudah ada dengan tujuan agar mudah dipahami
	type NoKTP string

	var myKtp NoKTP = "1212121221"
	fmt.Println(myKtp)
}
