package main

import "fmt"

const NMAX int = 100

type mahasiswa int
type dataMahasiswa [NMAX]mahasiswa

func main() {
	var A dataMahasiswa
	var n, x int
	fmt.Scan(&n)
	fmt.Println(sequencialsearch(A, n, x))
}
func sequencialsearch(A dataMahasiswa, n, x int) {
	var ketemu, k int
	ketemu = -1
	k = 0
	for ketemu == -1 && k < n {
		if A[k] == x {
			ketemu = k
		}
		k++
	}
	return ketemu
}
