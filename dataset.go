package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Akun merepresentasikan 1 akun pengguna di graf sosial
type Akun struct {
	ID             int `json:"id"`
	JumlahFollower int `json:"jumlah_follower"`
}

// MuatDataAkunSNAP membaca file edge list (misal: "0 1")
// dan menghitung jumlah teman/follower tiap akun.
func MuatDataAkunSNAP(lokasiFile string) ([]Akun, int, error) {
	berkas, err := os.Open(lokasiFile)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal membuka file dataset: %w", err)
	}
	defer berkas.Close()

	jumlahTeman := make(map[int]int)
	var urutan []int // menjaga urutan kemunculan pertama agar konsisten di tiap run
	jumlahRelasi := 0

	pembaca := bufio.NewScanner(berkas)
	nomorBaris := 0
	for pembaca.Scan() {
		nomorBaris++
		baris := strings.TrimSpace(pembaca.Text())
		if baris == "" || strings.HasPrefix(baris, "#") {
			continue
		}

		bagian := strings.Fields(baris)
		if len(bagian) != 2 {
			return nil, 0, fmt.Errorf("baris %d: diharapkan 2 ID akun, ditemukan %d kolom", nomorBaris, len(bagian))
		}

		penggunaA, err := strconv.Atoi(bagian[0])
		if err != nil {
			return nil, 0, fmt.Errorf("baris %d: ID akun pertama tidak valid: %w", nomorBaris, err)
		}
		penggunaB, err := strconv.Atoi(bagian[1])
		if err != nil {
			return nil, 0, fmt.Errorf("baris %d: ID akun kedua tidak valid: %w", nomorBaris, err)
		}

		if _, sudahAda := jumlahTeman[penggunaA]; !sudahAda {
			urutan = append(urutan, penggunaA)
		}
		jumlahTeman[penggunaA]++

		if _, sudahAda := jumlahTeman[penggunaB]; !sudahAda {
			urutan = append(urutan, penggunaB)
		}
		jumlahTeman[penggunaB]++

		jumlahRelasi++
	}

	if err := pembaca.Err(); err != nil {
		return nil, 0, fmt.Errorf("error saat membaca file: %w", err)
	}

	daftarAkun := make([]Akun, 0, len(urutan))
	for _, id := range urutan {
		daftarAkun = append(daftarAkun, Akun{
			ID:             id,
			JumlahFollower: jumlahTeman[id],
		})
	}

	return daftarAkun, jumlahRelasi, nil
}
