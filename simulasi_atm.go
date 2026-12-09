package main

import "fmt"

func main() {
	// PHASE 1 CEK KARTU DAN PIN
	var pelanggan, kartu string
	var chkaccount, chkpin, atm bool
	chkaccount = false
	chkpin = false
	atm = true
	if atm == true {
		if chkaccount == false {
			fmt.Println("===============================")
			fmt.Print("Masukkan kartu anda: ")
			fmt.Scan(&pelanggan, &kartu)
			if kartu == "C" || kartu == "S" || kartu == "G" || kartu == "A" {
				if pelanggan != "" {
					fmt.Println("Kartu berhasil dibaca")
					chkaccount = true
				} else {
					fmt.Println("Kartu tidak valid")
				}
			} else {
				fmt.Println("Kartu tidak valid")
			}
		} else {
			fmt.Println("Kartu tidak valid")
		}
		chkpin = false
		tries = 0
		if chkaccount == true && chkpin == false && tries < 4 {
			tries = tries + 1
			println("===============================")
			fmt.Print("Masukkan PIN anda: ")
			fmt.Scan(&pin)
			if pin == "1234" {
				fmt.Println("PIN benar")
				chkpin = true
			} else {
				fmt.Println("PIN salah")
			}





	}
	//PHASE 2 MENU TRANSAKSI & LOOPING OPSI

	//PHASE 3 ENDPROGRAM
}
