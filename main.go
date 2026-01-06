package main

import (
	"fmt"
)

// ==========================================
// STRUCT (PENGELOMPOKAN DATA)
// ==========================================
type Absensi struct {
	NIM    string
	Nama   string
	Matkul string
	Status string
}

// Global Slice untuk menyimpan semua data absensi
var dataAbsensi []Absensi

func main() {
	var menu int

	for {
		fmt.Println("\n==========================================")
		fmt.Println("      SISTEM ABSENSI MAHASISWA")
		fmt.Println("==========================================")
		fmt.Println("1. Tambah Absensi")
		fmt.Println("2. Lihat Rekap")
		fmt.Println("3. Tampilkan Data Absensi")
		fmt.Println("4. Hapus Data Terakhir")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")

		_, err := fmt.Scanln(&menu)
		if err != nil {
			fmt.Println("\nMasukkan angka saja (0-4)!")
			
			var sampah string
			fmt.Scanln(&sampah) 
			 
			continue
		}

		switch menu {
		case 1:
			tambahData()
		case 2:
			lihatRekap()
		case 3:
			tampilkanDataAbsensi()
		case 4:
			hapusDataTerakhir()
		case 0:
			fmt.Println("\nTerima kasih! Program selesai.")
			return
		}
	}
}

// ==========================================
// FUNGSI TAMBAH DATA
// ==========================================
func tambahData() {
	var mhs Absensi

	fmt.Println("\n--- INPUT DATA ABSENSI ---")

	// Input NIM
	fmt.Print("NIM: ")
	fmt.Scanln(&mhs.NIM)

	// Input Nama (simple tanpa spasi)
	fmt.Print("Nama (tanpa spasi): ")
	fmt.Scanln(&mhs.Nama)

	// Input Matkul (simple tanpa spasi)
	fmt.Print("Mata Kuliah (tanpa spasi): ")
	fmt.Scanln(&mhs.Matkul)

	// Input Status
	fmt.Println("\nPilih Status Kehadiran:")
	fmt.Println("1. Hadir")
	fmt.Println("2. Sakit")
	fmt.Println("3. Alpa (Tidak Hadir)")
	fmt.Print("Pilihan (1-3): ")

	var pilihan int
	fmt.Scanln(&pilihan)

	switch pilihan {
	case 1:
		mhs.Status = "Hadir"
	case 2:
		mhs.Status = "Sakit"
	case 3:
		mhs.Status = "Alpa"
	default:
		fmt.Println("Pilihan tidak valid, default ke 'Hadir'")
		mhs.Status = "Hadir"
	}

	// Simpan data
	dataAbsensi = append(dataAbsensi, mhs)
	fmt.Println("\n" + buatGaris("=", 40))
	fmt.Println("DATA BERHASIL DISIMPAN!")
	fmt.Println(buatGaris("=", 40))
	fmt.Printf("NIM      : %s\n", mhs.NIM)
	fmt.Printf("Nama     : %s\n", mhs.Nama)
	fmt.Printf("Mata Kuliah: %s\n", mhs.Matkul)
	fmt.Printf("Status   : %s\n", mhs.Status)
	fmt.Println(buatGaris("=", 40))
}

// ==========================================
// FUNGSI LIHAT REKAP
// ==========================================
func lihatRekap() {
	if len(dataAbsensi) == 0 {
		fmt.Println("\nBelum ada data absensi.")
		return
	}

	// Hitung statistik
	hadir, sakit, alpa := 0, 0, 0
	for _, mhs := range dataAbsensi {
		if mhs.Status == "Hadir" {
			hadir++
		} else if mhs.Status == "Sakit" {
			sakit++
		} else if mhs.Status == "Alpa" {
			alpa++
		}
	}

	total := len(dataAbsensi)
	fmt.Println("\n" + buatGaris("=", 40))
	fmt.Println("REKAP ABSENSI")
	fmt.Println(buatGaris("=", 40))
	fmt.Printf("Total Data: %d\n\n", total)
	fmt.Printf("Hadir : %d\n", hadir)
	fmt.Printf("Sakit : %d\n", sakit)
	fmt.Printf("Alpa  : %d\n", alpa)
	fmt.Println(buatGaris("=", 40))
}

// ==========================================
// FUNGSI TAMPILKAN SEMUA DATA
// ==========================================
func tampilkanDataAbsensi() {
	if len(dataAbsensi) == 0 {
		fmt.Println("\nBelum ada data absensi.")
		return
	}

	// Tentukan lebar kolom yang tetap
	const (
		colNo   = 4
		colNIM  = 12
		colNama = 20
		colMatkul = 20
		colStatus = 10
	)

	totalWidth := colNo + colNIM + colNama + colMatkul + colStatus + 8

	fmt.Println("\n" + buatGaris("=", totalWidth))
	fmt.Println("SEMUA DATA ABSENSI")
	fmt.Println(buatGaris("=", totalWidth))

	// Header
	fmt.Printf("%-*s  %-*s  %-*s  %-*s  %-*s\n",
		colNo, "No",
		colNIM, "NIM",
		colNama, "Nama",
		colMatkul, "Mata Kuliah",
		colStatus, "Status")

	fmt.Println(buatGaris("-", totalWidth))

	// Data
	for i, mhs := range dataAbsensi {
		// Jika data terlalu panjang, potong
		namaTampil := mhs.Nama
		if hitungPanjang(namaTampil) > colNama {
			namaTampil = namaTampil[:colNama-3] + "..."
		}
		
		matkulTampil := mhs.Matkul
		if hitungPanjang(matkulTampil) > colMatkul {
			matkulTampil = matkulTampil[:colMatkul-3] + "..."
		}

		fmt.Printf("%-*d  %-*s  %-*s  %-*s  %-*s\n",
			colNo, i+1,
			colNIM, mhs.NIM,
			colNama, namaTampil,
			colMatkul, matkulTampil,
			colStatus, mhs.Status)
	}				

	fmt.Println(buatGaris("=", totalWidth))
	fmt.Printf("Total Data: %d\n", len(dataAbsensi))
}

// ==========================================
// FUNGSI HAPUS DATA TERAKHIR
// ==========================================
func hapusDataTerakhir() {
	if len(dataAbsensi) == 0 {
		fmt.Println("\nTidak ada data yang bisa dihapus.")
		return
	}

	// Tampilkan data yang akan dihapus
	lastIndex := len(dataAbsensi) - 1
	lastData := dataAbsensi[lastIndex]

	fmt.Println("\n" + buatGaris("=", 40))
	fmt.Println("HAPUS DATA TERAKHIR")
	fmt.Println(buatGaris("=", 40))
	fmt.Println("Data yang akan dihapus:")
	fmt.Printf("NIM      : %s\n", lastData.NIM)
	fmt.Printf("Nama     : %s\n", lastData.Nama)
	fmt.Printf("Mata Kuliah: %s\n", lastData.Matkul)
	fmt.Printf("Status   : %s\n", lastData.Status)
	fmt.Println(buatGaris("-", 40))

	fmt.Print("\nYakin ingin menghapus? (y/t): ")

	var konfirmasi string
	fmt.Scanln(&konfirmasi)

	if konfirmasi == "y" || konfirmasi == "Y" {
		// Hapus data terakhir
		dataAbsensi = dataAbsensi[:lastIndex]
		fmt.Println("\nData terakhir berhasil dihapus!")
		fmt.Printf("Sisa data: %d\n", len(dataAbsensi))
	} else {
		fmt.Println("\nPenghapusan dibatalkan.")
	}
}

// ==========================================
// FUNGSI BANTUAN
// ==========================================
func buatGaris(karakter string, panjang int) string {
	line := ""
	for i := 0; i < panjang; i++ {
		line += karakter
	}
	return line
}

func hitungPanjang(s string) int {
	count := 0
	for range s {
		count++
	}
	return count
}