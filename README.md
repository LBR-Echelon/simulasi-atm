# simulasi-atm-go
Proyek tugas besar mata kuliah **Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)** — Prodi S1 Teknologi Informasi, TA 2026/2027 Semester Ganjil.

## Identitas Kelompok & Kelas
- **Kelas:** BS1IT-50-REG-06
- **Anggota 1:** Lintang Bagaskara Randityo
- **Anggota 2:** Fadriel Hafidzh Samudera
- **Bahasa Pemrograman:** Go (menggunakan tipe data dasar, percabangan, perulangan, dan paket `fmt` saja tanpa *slice* atau *library* tambahan)

## Fitur Utama (Basic)
1. **Cek Kartu & Validasi Input:** Meminta input nama dan tipe kartu (`C`, `S`, `G`, `A`), lalu mencocokkan nama pada *string* berpemisah `-` (`<no>-<Tipekartu>-<Nama>`) serta mengulang input jika tidak valid.
2. **Verifikasi PIN:** Mencocokkan PIN sesuai data pelanggan dari *string* `<no>-<PIN>` dengan batas maksimal 3 kali percobaan.
3. **Menu Transaksi Dasar:** Pilihan cek saldo, setor tunai, dan tarik tunai dengan pengecekan saldo cukup dan nominal positif, serta opsi transaksi lagi atau keluar.
4. **Tampilan Data per Baris:** Mencetak isi *string* terpisah `-` dengan mengubah setiap `-` menjadi baris baru (`\n`) menggunakan perulangan dan `fmt`.

## Cara Menjalankan Program
Pastikan Go sudah terpasang di terminal, lalu jalankan:

```bash
go run simulasi_atm.go
