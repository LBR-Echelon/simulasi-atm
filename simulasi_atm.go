package main

import "fmt"

func main() {
	var nama string
	var jenisKartu string
	var pilihan string
	var lanjut string
	var namaTarget string
	var kartuTarget string
	var nominal float64
	var saldoBudi float64
	var saldoAsri float64
	var saldoVirto float64
	var akun int
	var akunTarget int
	var jumlahInput int
	var err error
	var mesin bool
	var chkaccount bool
	var chkaction bool
	var blokirBudi bool
	var blokirAsri bool
	var blokirVirto bool

	saldoBudi = 1000000
	saldoAsri = 750000
	saldoVirto = 1500000

	mesin = true
	for mesin {
		// PHASE 1: CEK AKUN (chkaccount)
		chkaccount = true
		for chkaccount {
			fmt.Println()
			fmt.Println("SIMULASI ATM")
			fmt.Println("====================================================================")
			fmt.Println("Masukkan nama dan jenis kartu ((C/S/G/A)(Contoh: Budi C)).")
			fmt.Print("Input:")
			jumlahInput, err = fmt.Scan(&nama, &jenisKartu)
			if err != nil || jumlahInput != 2 {
				fmt.Println("Input dihentikan.")
				return
			}

			if jenisKartu != "C" && jenisKartu != "S" && jenisKartu != "G" && jenisKartu != "A" {
				fmt.Println("Format kartu salah. Jenis kartu harus C, S, G, atau A.")
			} else {
				akun = 0
				if nama == "Budi" && jenisKartu == "C" {
					akun = 1
				} else if nama == "Asri" && jenisKartu == "S" {
					akun = 2
				} else if nama == "Virto" && jenisKartu == "G" {
					akun = 3
				}

				if jenisKartu == "A" && nama != "Tamanya" {
					fmt.Println("Kartu atau nama tidak terdaftar.")
				} else if jenisKartu != "A" && akun == 0 {
					fmt.Println("Kartu atau nama tidak terdaftar.")
				} else if akun == 1 && blokirBudi {
					fmt.Println("Akses kartu ini diblokir.")
				} else if akun == 2 && blokirAsri {
					fmt.Println("Akses kartu ini diblokir.")
				} else if akun == 3 && blokirVirto {
					fmt.Println("Akses kartu ini diblokir.")
				} else {
					fmt.Println("Kartu berhasil terbaca.")
					chkaccount = false
				}
			}
		}

		// PHASE 2 & 3: CEK AKSI (chkaction)
		// PHASE 2 UI PELANGGAN
		chkaction = true
		for chkaction {
			if jenisKartu != "A" {
				// ACCOUNT BASIC (C / S / G)
				fmt.Println()
				fmt.Println("MENU TRANSAKSI")
				fmt.Println("====================================================================")
				fmt.Println("[1] Tarik tunai")
				fmt.Println("[2] Setor tunai")
				fmt.Println("[3] Cek saldo")
				fmt.Println("[4] Keluarkan kartu")
				fmt.Print("Pilih menu: ")
				jumlahInput, err = fmt.Scan(&pilihan)
				if err != nil || jumlahInput != 1 {
					fmt.Println("Input dihentikan.")
					return
				}

				if pilihan == "1" {
					fmt.Print("Masukkan nominal penarikan: ")
					jumlahInput, err = fmt.Scan(&nominal)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}
					if nominal <= 0 {
						fmt.Println("Nominal harus lebih besar dari 0.")
					} else if akun == 1 && nominal <= saldoBudi {
						saldoBudi = saldoBudi - nominal
						fmt.Println("Penarikan berhasil. Sisa saldo:", saldoBudi)
					} else if akun == 2 && nominal <= saldoAsri {
						saldoAsri = saldoAsri - nominal
						fmt.Println("Penarikan berhasil. Sisa saldo:", saldoAsri)
					} else if akun == 3 && nominal <= saldoVirto {
						saldoVirto = saldoVirto - nominal
						fmt.Println("Penarikan berhasil. Sisa saldo:", saldoVirto)
					} else {
						fmt.Println("Saldo tidak mencukupi.")
					}
				} else if pilihan == "2" {
					fmt.Print("Masukkan nominal setoran: ")
					jumlahInput, err = fmt.Scan(&nominal)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}
					if nominal <= 0 {
						fmt.Println("Nominal harus lebih besar dari 0.")
					} else if akun == 1 {
						saldoBudi = saldoBudi + nominal
						fmt.Println("Setoran berhasil. Saldo sekarang:", saldoBudi)
					} else if akun == 2 {
						saldoAsri = saldoAsri + nominal
						fmt.Println("Setoran berhasil. Saldo sekarang:", saldoAsri)
					} else if akun == 3 {
						saldoVirto = saldoVirto + nominal
						fmt.Println("Setoran berhasil. Saldo sekarang:", saldoVirto)
					}
				} else if pilihan == "3" {
					if akun == 1 {
						fmt.Println("Saldo Anda:", saldoBudi)
					} else if akun == 2 {
						fmt.Println("Saldo Anda:", saldoAsri)
					} else if akun == 3 {
						fmt.Println("Saldo Anda:", saldoVirto)
					}
				} else if pilihan == "4" {
					chkaction = false
					fmt.Println("Kartu dikeluarkan.")
				} else {
					fmt.Println("Pilihan tidak valid.")
				}

				if chkaction {
					fmt.Print("Masih ingin menggunakan UI mesin? (y/n): ")
					jumlahInput, err = fmt.Scan(&lanjut)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}
					if lanjut != "y" && lanjut != "Y" {
						chkaction = false
						fmt.Println("Kartu dikeluarkan.")
					}
				}
			} else {
				// PHASE 3 UI ADMIN (A)
				// ACCOUNT ADMIN (A)
				fmt.Println()
				fmt.Println("MENU ADMIN")
				fmt.Println("====================================================================")
				fmt.Println("[1] Blokir atau buka akses pelanggan")
				fmt.Println("[2] Keluarkan kartu admin")
				fmt.Println("[3] Matikan mesin ATM")
				fmt.Print("Pilih menu: ")
				jumlahInput, err = fmt.Scan(&pilihan)
				if err != nil || jumlahInput != 1 {
					fmt.Println("Input dihentikan.")
					return
				}

				if pilihan == "1" {
					fmt.Print("Masukkan nama pelanggan: ")
					jumlahInput, err = fmt.Scan(&namaTarget)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}
					fmt.Print("Masukkan jenis kartu (C/S/G): ")
					jumlahInput, err = fmt.Scan(&kartuTarget)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}

					akunTarget = 0
					if namaTarget == "Budi" && kartuTarget == "C" {
						akunTarget = 1
					} else if namaTarget == "Asri" && kartuTarget == "S" {
						akunTarget = 2
					} else if namaTarget == "Virto" && kartuTarget == "G" {
						akunTarget = 3
					}

					if akunTarget == 1 {
						if blokirBudi {
							blokirBudi = false
							fmt.Println("Akses Budi dibuka.")
						} else {
							blokirBudi = true
							fmt.Println("Akses Budi diblokir.")
						}
					} else if akunTarget == 2 {
						if blokirAsri {
							blokirAsri = false
							fmt.Println("Akses Asri dibuka.")
						} else {
							blokirAsri = true
							fmt.Println("Akses Asri diblokir.")
						}
					} else if akunTarget == 3 {
						if blokirVirto {
							blokirVirto = false
							fmt.Println("Akses Virto dibuka.")
						} else {
							blokirVirto = true
							fmt.Println("Akses Virto diblokir.")
						}
					} else {
						fmt.Println("Pelanggan tidak ditemukan.")
					}
				} else if pilihan == "2" {
					chkaction = false
					fmt.Println("Kartu admin dikeluarkan.")
				} else if pilihan == "3" {
					// MATIKAN MESIN
					chkaction = false
					mesin = false
					fmt.Println("Mesin ATM dimatikan.")
				} else {
					fmt.Println("Pilihan tidak valid.")
				}

				if chkaction && mesin {
					fmt.Print("Masih ingin menggunakan UI admin? (y/n): ")
					jumlahInput, err = fmt.Scan(&lanjut)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}
					if lanjut != "y" && lanjut != "Y" {
						chkaction = false
						fmt.Println("Kartu admin dikeluarkan.")
					}
				}
			}
		}
	}

	fmt.Println("Terima kasih telah menggunakan Simulasi ATM.")
}
