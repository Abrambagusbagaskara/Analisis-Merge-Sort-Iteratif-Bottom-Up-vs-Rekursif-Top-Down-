package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMuatDataAkunSNAPMenolakBarisTidakValid(t *testing.T) {
	kasusUji := []struct {
		nama  string
		baris string
		ingin string
	}{
		{nama: "jumlah kolom salah", baris: "0", ingin: "baris 2"},
		{nama: "ID akun tidak valid", baris: "0 nope", ingin: "baris 2"},
	}

	for _, kasus := range kasusUji {
		t.Run(kasus.nama, func(t *testing.T) {
			lokasiBerkas := filepath.Join(t.TempDir(), "relasi.txt")
			if err := os.WriteFile(lokasiBerkas, []byte("0 1\n"+kasus.baris+"\n"), 0600); err != nil {
				t.Fatal(err)
			}

			daftarAkun, jumlahRelasi, err := MuatDataAkunSNAP(lokasiBerkas)
			if err == nil || !strings.Contains(err.Error(), kasus.ingin) {
				t.Fatalf("MuatDataAkunSNAP() error = %v, seharusnya memuat %q", err, kasus.ingin)
			}
			if daftarAkun != nil || jumlahRelasi != 0 {
				t.Fatalf("MuatDataAkunSNAP() = (%v, %d, error), seharusnya (nil, 0, error)", daftarAkun, jumlahRelasi)
			}
		})
	}
}
