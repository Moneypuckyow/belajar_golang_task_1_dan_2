package main

import (
	"fmt"
	segitiga "task_1_and_2/segitiga_functions"
	sn "task_1_and_2/smallest_number_functions"
)

func choose_task(task_num int) bool {
	switch task_num {
	case 1:
		// buatlah variable untuk menyimpan data alas segitiga
		var alas_segitiga int
		// buatlah variable untuk menyimpan data tinggi segitiga
		var tinggi_segitiga int
		fmt.Print("Masukkan panjang alas segitiga: ")
		fmt.Scanln(&alas_segitiga)
		fmt.Print("Masukkan panjang tinggi segitiga: ")
		fmt.Scanln(&tinggi_segitiga)
		// panggil function untuk menghitung luas segitiga
		var luas_segitiga = segitiga.Luas_segitiga(alas_segitiga, tinggi_segitiga)
		fmt.Printf("Luas segitiga %.2f", luas_segitiga)
		fmt.Scanln()
		fmt.Println()

	case 2:
		var panjang_slice int
		fmt.Print("Masukkan panjang slice: ")
		fmt.Scanln(&panjang_slice)
		numbers := make([]int, panjang_slice)
		//buat ngisi numbernya
		for i := 0; i < panjang_slice; i++ {
			fmt.Printf("Masukkan angka ke-%d: ", i+1)
			fmt.Scanln(&numbers[i])
		}

		fmt.Println(numbers)

		var smallest_number = sn.Find_smallest_number(numbers)
		fmt.Printf("Smallest Number adalah %d", smallest_number)
		fmt.Scanln()
		fmt.Println()

	case 3:
		return false

	default:
		fmt.Println("Nomor yang anda pilih tidak valid, pilih yang benar antara 1-3!")
	}
	return true
}

func main() {
	var task_num int
	var process bool = true
	for process {
		fmt.Println("Pilih nomor task yang ingin anda lakukan:")
		fmt.Println("1. luas segitiga")
		fmt.Println("2. find smallest number")
		fmt.Println("3. exit")
		fmt.Print("Input nomor task: ")
		fmt.Scanln(&task_num)

		process = choose_task(task_num)
	}
}
