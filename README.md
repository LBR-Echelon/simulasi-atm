# simulasi-atm-go
Proyek tugas besar mata kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)** — Prodi S1 Teknologi Informasi, TA 2026/2027 Semester Ganjil.

## Identitas Kelompok & Kelas
- **Kelas:** BS1IT-50-REG-06
- **Anggota 1:** Lintang Bagaskara Randityo
- **Anggota 2:** Fadriel Hafidzh Samudera
- Bahasa Pemrograman: Go (menggunakan tipe data dasar `string`, `rune`, `int`, `float64`, `bool`, `error`, percabangan, perulangan, dan paket standar `fmt` saja tanpa library tambahan)

## Fitur Utama

1. Cek Akun & Validasi Kartu: Meminta input nama dan jenis kartu (`C`, `S`, `G`, atau `A`), memeriksa akun terdaftar dan status blokir, serta mengulang input jika tidak valid.
2. Menu Pelanggan (`C`, `S`, `G`):
   - Tarik tunai dengan pajak penarikan tetap sesuai jenis kartu dan pengecekan kecukupan saldo.
   - Setor tunai tanpa potongan pajak.
   - Cek saldo dan keluarkan kartu.
   - Validasi input nominal agar hanya menerima angka bulat positif (huruf, nol, desimal, atau nilai negatif diminta ulang tanpa menghentikan program).
   - Batas penggunaan maksimal 3 kali per sesi.
3. Menu Admin (`A`):
   - Memblokir atau membuka akses kartu pelanggan.
   - Mengeluarkan kartu admin.
   - Mematikan mesin ATM untuk mengakhiri program.

## Data Akun Terdaftar

| Nama | Jenis Kartu | Peran | Saldo Awal | Pajak Tarik Tunai |
| --- | --- | --- | --- | --- |
| Budi | C | Pelanggan | Rp 10.000.000 | Rp 5.000 |
| Asri | S | Pelanggan | Rp 7.500.000 | Rp 2.500 |
| Virto | G | Pelanggan | Rp 6.000.000 | Rp 1.000 |
| Tamanya | A | Admin | - | - |

## Cara Menjalankan Program

Pastikan Go sudah terpasang di terminal dan di folder khusus, lalu jalankan perintah berikut di folder repository:

```bash
go run simulasiATM.go
```
