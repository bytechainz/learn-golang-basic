package main

import "fmt"

func main() {
	//tipe data yang berisikan kumpulan data dengan tipe data yang sama
	//daya tampung array tidak bisa bertambah
	var names [3]string
	names[0] = "rido"
	names[1] = "rudi"
	names[2] = "hasan"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	// membuat array langsung

	var numbers = [3]int{10, 20, 30}

	fmt.Println(numbers)
	fmt.Println(numbers[0])
	fmt.Println(numbers[1])
	fmt.Println(numbers[2])

	// function array
	var values = [...]int{1, 2, 3, 4, 5} // titik 3 panjang berdasarkan jumlah panjang data

	fmt.Println(values)
	fmt.Println(len(values))

}
