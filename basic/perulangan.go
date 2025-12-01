package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Printf("Perulangan ke-%d\n", i)
	}

	bilangan := 0

	for bilangan < 5 {
		fmt.Println("Angka", bilangan)
		bilangan++
	}

	var ab = "123" // string
	for a, b := range ab {
		//  dalam tabel ASCII.
		fmt.Println("Index=", a, "Value=", b)
	}
	for a, b := range ab {
		fmt.Printf("Index= %d Value= %c\n", a, b)
	}
}
