package main

import "fmt"

const NMAX int = 100

type mahasiswa struct {
	nama            string
	nim             int
	statusKehadiran [10]string
}

type dataMahasiswa [NMAX]mahasiswa

func main() {
	var jumlahData, jumlahPertemuan, pilihanMenu, penentu int
	var A dataMahasiswa
	fmt.Print("Masukkan jumlah data yang digunakan : ")
	fmt.Scan(&jumlahData)
	fmt.Print("Masukkan jumlah pertemuan yang diperlukan : ")
	fmt.Scan(&jumlahPertemuan)
	inputData(&A, jumlahData, jumlahPertemuan)
	penentu = 0
	for penentu != -1 {
		fmt.Println()
		menuPilihan()
		fmt.Scan(&pilihanMenu)
		if pilihanMenu == 1 {
			menambahkanData(&A, &jumlahData, jumlahPertemuan)
		} else if pilihanMenu == 2 {
			mengubahData(&A, jumlahData, jumlahPertemuan)
		} else if pilihanMenu == 3 {
			menghapusData(&A, &jumlahData, jumlahPertemuan)
		} else if pilihanMenu == 8 {
			printData(A, jumlahData, jumlahPertemuan)
		} else {
			penentu = -1
		}
	}
	fmt.Println("TERIMA KASIH")
}

func inputData(A *dataMahasiswa, m, n int) {
	var i, j int
	for i = 0; i < m; i++ {
		fmt.Scan(&A[i].nim, &A[i].nama)
		for j = 0; j < n; j++ {
			fmt.Scan(&A[i].statusKehadiran[j])
		}
	}
}

func menuPilihan() {
	fmt.Println("Menu Pilihan :")
	fmt.Println("1. Menambahkan Data")
	fmt.Println("2. Mengubah Data")
	fmt.Println("3. Menghapus Data")
	fmt.Println("4. Mencari Data berdasarkan Status Kehadiran")
	fmt.Println("5. Mencari Data berdasarkan NIM")
	fmt.Println("6. Mengurutkan Data berdasarkan Jumlah Total Absensi")
	fmt.Println("7. Mengurutkan Data berdasarkan Nama Mahasiswa")
	fmt.Println("8. Print Data")
	fmt.Print("Pilih nomor yang mau dilakukan : ")
}

func menambahkanData(A *dataMahasiswa, m *int, n int) {
	var banyakData, i, j, temp int
	fmt.Print("Banyak data yang ingin ditambah : ")
	fmt.Scan(&banyakData)
	temp = *m
	*m = *m + banyakData
	fmt.Println("Masukkan Data NIM, Nama, dan Status Kehadiran : ")
	for i = temp; i < *m; i++ {
		fmt.Scan(&A[i].nim, &A[i].nama)
		for j = 0; j < n; j++ {
			fmt.Scan(&A[i].statusKehadiran[j])
		}
	}
}

func mengubahData(A *dataMahasiswa, m, n int) {
	var i, j, NIM int
	fmt.Print("Masukkan data NIM yang ingin diubah : ")
	fmt.Scan(&NIM)
	fmt.Print("Masukkan data pengganti (NIM, Nama, Status Kehadiran) : ")
	for i = 0; i < m; i++ {
		if A[i].nim == NIM {
			fmt.Scan(&A[i].nim, &A[i].nama)
			for j = 0; j < n; j++ {
				fmt.Scan(&A[i].statusKehadiran[j])
			}
		}
	}
}

func menghapusData(A *dataMahasiswa, m *int, n int) {
	var i, NIM, idx int
	var ketemu bool
	fmt.Print("Masukkan data NIM yang ingin dihapus : ")
	fmt.Scan(&NIM)
	ketemu = false
	for i = 0; i < *m; i++ {
		if A[i].nim == NIM {
			idx = i
			ketemu = true
		}
	}
	if ketemu {
		*m = *m - 1
		for i = idx; i < *m; i++ {
			A[i] = A[i+1]
		}
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

func printData(A dataMahasiswa, m, n int) {
	var i, j int
	for i = 0; i < m; i++ {
		fmt.Print(A[i].nim, " ", A[i].nama, " ")
		for j = 0; j < n; j++ {
			if j == n-1 {
				fmt.Println(A[i].statusKehadiran[j])
			} else {
				fmt.Print(A[i].statusKehadiran[j], " ")
			}
		}
	}
}
func statistikData(A dataMahasiswa, m, n int) {
	var i, j, hadir, izin, sakit, alpa int
	hadir = 0
	izin = 0
	sakit = 0
	alpa = 0
	for i = 0; i < m; i++ {
		for j = 0; j < n; j++ {
			if A[i].statusKehadiran[j] == "ALPA" || A[i].statusKehadiran[j] == "alpa" || A[i].statusKehadiran[j] == "Alpa" {
				alpa = alpa + 1
			} else if A[i].statusKehadiran[j] == "HADIR" || A[i].statusKehadiran[j] == "hadir" || A[i].statusKehadiran[j] == "Hadir" {
				hadir = hadir + 1
			} else if A[i].statusKehadiran[j] == "IZIN" || A[i].statusKehadiran[j] == "izin" || A[i].statusKehadiran[j] == "Izin" {
				izin = izin + 1
			} else {
				sakit = sakit + 1
			}
		}
	}
	fmt.Printf("Persentase Alpa : %.2f\n", (float64(alpa)/float64(m*n))*100.0)
	fmt.Printf("Persentase Hadir : %.2f\n", (float64(hadir)/float64(m*n))*100.0)
	fmt.Printf("Persentase Izin : %.2f\n", (float64(izin)/float64(m*n))*100.0)
	fmt.Printf("Persentase Sakit : %.2f\n", (float64(sakit)/float64(m*n))*100.0)
}
func sequentialSearch(A dataMahasiswa, m, NIM int) int {
	var i int

	for i = 0; i < m; i++ {
		if A[i].nim == NIM {
			return i
		}
	}

	return -1
}
func binarySearchStatus(A dataMahasiswa, m, pertemuan int, status string) int {
	var left, right, mid int

	left = 0
	right = m - 1

	for left <= right {
		mid = (left + right) / 2

		if A[mid].statusKehadiran[pertemuan] == status {
			return mid
		} else if A[mid].statusKehadiran[pertemuan] < status {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}
