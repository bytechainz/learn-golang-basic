package main

import "fmt"

func main() {
	//slice adalah potongan tipe data array
	//slice mirip dengan array, yang membedakan slice dapat diubah'
	//slice dan array selalu terkoneksi, slice adalah data yang mengakses sebagian atau seluruh data di array
	//slice memanage array
	//slice memiliki 3 data, pointer, length, capacity

	// membuat slice dari array

	names := [...]string{"eko", "kurniawan", "kenedi", "joko", "budi", "nugraha"}

	slice1 := names[4:6]
	fmt.Println(slice1)

	slice2 := names[:3]
	fmt.Println(slice2)

	var slice3 []string = names[3:]
	fmt.Println(slice3)

	var slice4 []string = names[:]
	fmt.Println(slice4)

	// function slice
	days := [...]string{"senin", "selasa", "rabu", "kamis", "jumat", "sabtu", "minggu"}

	daySlice1 := days[5:] // sabtu, minggu
	fmt.Println(daySlice1)

	// segala manipulasi yang terjadi di daySlice1 akan berpengaruh pada days

	daySlice1[0] = "sabtu baru"
	daySlice1[1] = "minggu baru"
	fmt.Println(daySlice1)
	fmt.Println(days)

	daySlice2 := append(daySlice1, "libur baru")
	daySlice2[0] = "sabtu lama"
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)

	// membuat slice dari awal
	var newSlice []string = make([]string, 2, 5)
	newSlice[0] = "eko"
	newSlice[1] = "eko"
	// newSlice[2] = "eko" // akan error, harus menggunakan append

	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "eko")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	newSlice2[0] = "budi"
	fmt.Println(newSlice2)
	fmt.Println(newSlice) // akan ikut berubah pada element [0] karena masih dalam satu array

	// copy slice
	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	copy(toSlice, fromSlice)

	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	// array vs slice
	iniArray := [...]int{1, 2, 3, 4, 5}
	iniSlice := []int{1, 2, 3, 4, 5}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}
