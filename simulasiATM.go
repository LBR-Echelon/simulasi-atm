package main

import "fmt"

func main() {
	var nama string
	var inputKartu string
	var inputNominal string
	var pilihan string
	var lanjut string
	var namaTarget string
	var jenisKartu rune
	var kartuTarget rune
	var digit rune
	var nominal float64
	var pajak float64
	var totalTransaksi float64
	var saldoBudi float64
	var saldoAsri float64
	var saldoVirto float64
	var akun int
	var akunTarget int
	var jumlahInput int
	var i int
	var idx int
	var err error
	var mesin bool
	var chkaccount bool
	var chkaction bool
	var validNominal bool
	var blokirBudi bool
	var blokirAsri bool
	var blokirVirto bool

	saldoBudi = 10000000
	saldoAsri = 7500000
	saldoVirto = 6000000

	mesin = true
	for mesin {
		// PHASE 1: CEK AKUN (chkaccount)
		chkaccount = true
		for chkaccount {
			fmt.Println()
			fmt.Println("====================================================================")
			fmt.Println("SIMULASI ATM")
			fmt.Println("--------------------------------------------------------------------")
			fmt.Println("Masukkan nama dan jenis kartu ((C/S/G/A)(Contoh: Budi C)).")
			fmt.Print("Input:")
			jumlahInput, err = fmt.Scan(&nama, &inputKartu)
			if err != nil || jumlahInput != 2 {
				fmt.Println("Input dihentikan.")
				return
			}

			jenisKartu = 0
			if len(inputKartu) == 1 {
				jenisKartu = rune(inputKartu[0])
			}

			if jenisKartu != 'C' && jenisKartu != 'S' && jenisKartu != 'G' && jenisKartu != 'A' {
				fmt.Println("Format kartu salah. Jenis kartu harus C, S, G, atau A.")
			} else {
				akun = 0
				if nama == "Budi" && jenisKartu == 'C' {
					akun = 1
				} else if nama == "Asri" && jenisKartu == 'S' {
					akun = 2
				} else if nama == "Virto" && jenisKartu == 'G' {
					akun = 3
				}

				if jenisKartu == 'A' && nama != "Tamanya" {
					fmt.Println("Kartu atau nama tidak terdaftar.")
				} else if jenisKartu != 'A' && akun == 0 {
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
		chkaction = true
		if jenisKartu != 'A' {
			// Tentukan pajak nominal tetap berdasarkan jenis kartu (C: 5000, S: 2500, G: 1000)
			if jenisKartu == 'C' {
				pajak = 5000
			} else if jenisKartu == 'S' {
				pajak = 2500
			} else if jenisKartu == 'G' {
				pajak = 1000
			}

			// PHASE 2 UI PELANGGAN (ACCOUNT BASIC: C / S / G)
			// Limit penggunaan opsi maksimal 3 kali per sesi
			for i = 1; i <= 3 && chkaction; i++ {
				fmt.Println()
				fmt.Println("--------------------------------------------------------------------")
				fmt.Println("MENU TRANSAKSI (Penggunaan", i, "dari 3)")
				fmt.Println("--------------------------------------------------------------------")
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
					validNominal = false
					for !validNominal {
						fmt.Print("Masukkan nominal penarikan: Rp ")
						jumlahInput, err = fmt.Scan(&inputNominal)
						if err != nil || jumlahInput != 1 {
							fmt.Println("Input dihentikan.")
							return
						}

						if len(inputNominal) == 0 {
							fmt.Println("Nominal tidak valid. Masukkan angka saja.")
						} else {
							validNominal = true
							nominal = 0
							for idx = 0; idx < len(inputNominal) && validNominal; idx++ {
								digit = rune(inputNominal[idx])
								if digit < '0' || digit > '9' {
									validNominal = false
								} else {
									nominal = nominal*10 + float64(digit-'0')
								}
							}

							if !validNominal {
								fmt.Println("Input tidak valid. Masukkan angka bulat positif saja.")
							} else if nominal <= 0 {
								fmt.Println("Nominal harus lebih besar dari 0.")
								validNominal = false
							}
						}
					}

					totalTransaksi = nominal + pajak
					if akun == 1 && totalTransaksi <= saldoBudi {
						saldoBudi = saldoBudi - totalTransaksi
						fmt.Println("Penarikan berhasil. Pajak: Rp", int(pajak), "| Total terpotong: Rp", int(totalTransaksi), "| Saldo Anda: Rp", int(saldoBudi))
					} else if akun == 2 && totalTransaksi <= saldoAsri {
						saldoAsri = saldoAsri - totalTransaksi
						fmt.Println("Penarikan berhasil. Pajak: Rp", int(pajak), "| Total terpotong: Rp", int(totalTransaksi), "| Saldo Anda: Rp", int(saldoAsri))
					} else if akun == 3 && totalTransaksi <= saldoVirto {
						saldoVirto = saldoVirto - totalTransaksi
						fmt.Println("Penarikan berhasil. Pajak: Rp", int(pajak), "| Total terpotong: Rp", int(totalTransaksi), "| Saldo Anda: Rp", int(saldoVirto))
					} else {
						fmt.Println("Saldo tidak mencukupi. Total penarikan + pajak: Rp", int(totalTransaksi))
					}
				} else if pilihan == "2" {
					validNominal = false
					for !validNominal {
						fmt.Print("Masukkan nominal setoran: Rp ")
						jumlahInput, err = fmt.Scan(&inputNominal)
						if err != nil || jumlahInput != 1 {
							fmt.Println("Input dihentikan.")
							return
						}

						if len(inputNominal) == 0 {
							fmt.Println("Nominal tidak valid. Masukkan angka saja.")
						} else {
							validNominal = true
							nominal = 0
							for idx = 0; idx < len(inputNominal) && validNominal; idx++ {
								digit = rune(inputNominal[idx])
								if digit < '0' || digit > '9' {
									validNominal = false
								} else {
									nominal = nominal*10 + float64(digit-'0')
								}
							}

							if !validNominal {
								fmt.Println("Input tidak valid. Masukkan angka bulat positif saja.")
							} else if nominal <= 0 {
								fmt.Println("Nominal harus lebih besar dari 0.")
								validNominal = false
							}
						}
					}

					if akun == 1 {
						saldoBudi = saldoBudi + nominal
						fmt.Println("Setoran berhasil. Saldo Anda: Rp", int(saldoBudi))
					} else if akun == 2 {
						saldoAsri = saldoAsri + nominal
						fmt.Println("Setoran berhasil. Saldo Anda: Rp", int(saldoAsri))
					} else if akun == 3 {
						saldoVirto = saldoVirto + nominal
						fmt.Println("Setoran berhasil. Saldo Anda: Rp", int(saldoVirto))
					}
				} else if pilihan == "3" {
					if akun == 1 {
						fmt.Println("Saldo Anda: Rp", int(saldoBudi))
					} else if akun == 2 {
						fmt.Println("Saldo Anda: Rp", int(saldoAsri))
					} else if akun == 3 {
						fmt.Println("Saldo Anda: Rp", int(saldoVirto))
					}
				} else if pilihan == "4" {
					chkaction = false
					fmt.Println("Kartu dikeluarkan.")
				} else {
					fmt.Println("Pilihan tidak valid.")
				}
				if chkaction {
					if i < 3 {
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
					} else {
						chkaction = false
						fmt.Println("Batas penggunaan opsi (3 kali) telah tercapai. Kartu terpaksa dikeluarkan.")
					}
				}
			}
		} else {
			// PHASE 3 UI ADMIN (A)
			// ACCOUNT ADMIN (A)
			for chkaction {
				fmt.Println()
				fmt.Println("--------------------------------------------------------------------")
				fmt.Println("MENU ADMIN")
				fmt.Println("--------------------------------------------------------------------")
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
					jumlahInput, err = fmt.Scan(&inputKartu)
					if err != nil || jumlahInput != 1 {
						fmt.Println("Input dihentikan.")
						return
					}

					kartuTarget = 0
					if len(inputKartu) == 1 {
						kartuTarget = rune(inputKartu[0])
					}

					akunTarget = 0
					if namaTarget == "Budi" && kartuTarget == 'C' {
						akunTarget = 1
					} else if namaTarget == "Asri" && kartuTarget == 'S' {
						akunTarget = 2
					} else if namaTarget == "Virto" && kartuTarget == 'G' {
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
