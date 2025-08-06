package main

import (
	"fmt"
)

// fungsi
func bumikeRoketin(h, m, s int) (int, int, int)  {
	// ubah semua jdi detik
	totalDetikBumi := h*3600 + m*60 + s

	// ubah pake 0.864 biar jadi detik roketin, jadi 1 detik di bumi = 0.864 di roketin
	totalDetikRoketin := int(float64(totalDetikBumi) / 0.864)

	// ubah satuan
	jamRoketin := totalDetikRoketin / (100 * 100)
	totalDetikRoketin %= (100 * 100)
	menitRoketin := totalDetikRoketin / 100
	detikRoketin := totalDetikRoketin % 100

	return jamRoketin, menitRoketin, detikRoketin
}

func main() {
	var h, m, s int

	// input
	fmt.Print("Masukkan waktu di bumi (jam menit detik): ")
	fmt.Scan(&h, &m, &s)

	// call fungsi
	rh, rm, rs := bumikeRoketin(h, m, s)

	// output
	fmt.Printf("Waktu di Planet Roketin: %02d:%02d:%02d\n", rh, rm, rs)
}