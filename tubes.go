package main

import (
	"fmt"
)

type MenuItem struct {
	nama  string
	harga float64
}

func main() {

	coffeeMenu := []MenuItem{
		{"Americano", 15000},
		{"Cappuccino", 20000},
		{"Latte", 22000},
		{"Arabica", 35000},
		{"Robusta", 30000},
	}

	nonCoffeeMenu := []MenuItem{
		{"Matcha Latte", 25000},
		{"Premium Chocolatte", 18000},
		{"Avocado Milk", 16000},
		{"Lemon Tea", 15000},
	}

	promo := []MenuItem{
		{"Caramel Macchiatuy + Mochi Oreo", 15000},
	}

	var total float64
	var kategori int
	var pilih int
	var jumlah int
	var ukuran string

	for {
		fmt.Println("===== Kopi Huy =====")
		fmt.Println("Kategori:")
		fmt.Println("1. Coffee")
		fmt.Println("2. Non Coffee")
		fmt.Println("3. Promo!!")
		fmt.Println("4. Bayar")
		fmt.Println("=======================")
		fmt.Print("Pilih kategori (1-4): ")
		fmt.Scanln(&kategori)

		if kategori == 4 {
			break
		}

		var selectedMenu []MenuItem
		if kategori == 1 {
			selectedMenu = coffeeMenu
		} else if kategori == 2 {
			selectedMenu = nonCoffeeMenu
		} else if kategori == 3 {
			selectedMenu = promo
		} else {
			fmt.Println("Kategori tidak valid!\n")
			continue
		}

		fmt.Println("\nMenu:")
		for i, item := range selectedMenu {
			fmt.Printf("%d. %s - Rp %.0f\n", i+1, item.nama, item.harga)
		}
		fmt.Println("0. Kembali")
		fmt.Print("Pilih menu: ")
		fmt.Scanln(&pilih)

		if pilih == 0 {
			continue
		}

		if pilih < 1 || pilih > len(selectedMenu) {
			fmt.Println("Menu tidak valid!\n")
			continue
		}

		fmt.Print("Jumlah pesanan: ")
		fmt.Scanln(&jumlah)
		if jumlah <= 0 {
			fmt.Println("Jumlah tidak valid!\n")
			continue
		}

		fmt.Print("Pilih ukuran (S/M/L): ")
		fmt.Scanln(&ukuran)

		if len(ukuran) < 1 {
			fmt.Println("Ukuran tidak valid!\n")
			continue
		}

		u := ukuran[0]
		var tambahan float64

		if u == 'S' || u == 's' {
			tambahan = 0
		} else if u == 'M' || u == 'm' {
			tambahan = 3000
		} else if u == 'L' || u == 'l' {
			tambahan = 5000
		} else {
			fmt.Println("Ukuran tidak valid!\n")
			continue
		}

		hargaAkhir := (selectedMenu[pilih-1].harga + tambahan) * float64(jumlah)
		total += hargaAkhir

		fmt.Printf("\nDitambahkan: %s (%c) x %d = Rp %.0f\n\n",
			selectedMenu[pilih-1].nama, u, jumlah, hargaAkhir)
	}

	fmt.Println("\n===== STRUK =====")
	fmt.Printf("Total: Rp %.0f\n", total)
	fmt.Println("Terima kasih!")
}
