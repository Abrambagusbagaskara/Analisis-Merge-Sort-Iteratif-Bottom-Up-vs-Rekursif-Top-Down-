// File: main.go
// Tujuan: Menjalankan server web lokal (http://localhost:8080) dengan 2 endpoint API:
// 1. /api/urutkan   -> Mengurutkan n data akun asli memakai Iteratif atau Rekursif (Tab 1)
// 2. /api/benchmark -> Mengukur running time 10 ukuran input + 3 skenario (Tab 2)
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// AplikasiServer menyimpan dataset yang sudah dimuat ke memori agar server cepat merespons.
type AplikasiServer struct {
	DaftarAkun  []Akun
	TotalRelasi int
}

// HasilPengurutan menyimpan paket hasil pengurutan data akun asli untuk Tab 1.
type HasilPengurutan struct {
	Algoritma   string  `json:"algoritma"`
	Berdasarkan string  `json:"berdasarkan"`
	Arah        string  `json:"arah"`
	Ukuran      int     `json:"ukuran"`
	WaktuUs     float64 `json:"waktu_us"`
	Terurut     bool    `json:"terurut"`
	Sebelum     []Akun  `json:"sebelum"`
	Sesudah     []Akun  `json:"sesudah"`
}

// tanganiPengurutan melayani GET /api/urutkan untuk mengurutkan n data asli
// sesuai pilihan algoritma ("iteratif" | "rekursif"), kriteria, arah, dan ukuran input.
func (s *AplikasiServer) tanganiPengurutan(w http.ResponseWriter, r *http.Request) {
	algoritma := r.URL.Query().Get("algoritma")
	if algoritma != "rekursif" {
		algoritma = "iteratif"
	}

	berdasarkan := r.URL.Query().Get("berdasarkan")
	if berdasarkan != "id" {
		berdasarkan = "follower"
	}

	arah := r.URL.Query().Get("arah")
	if arah != "naik" {
		arah = "turun"
	}

	ukuran, err := strconv.Atoi(r.URL.Query().Get("ukuran"))
	if err != nil || ukuran < 1 {
		ukuran = 50
	}
	if ukuran > len(s.DaftarAkun) {
		ukuran = len(s.DaftarAkun)
	}

	// Ambil potongan data asli dari dataset tanpa mengubah data sumber
	sebelum := append([]Akun(nil), s.DaftarAkun[:ukuran]...)
	sesudah := append([]Akun(nil), sebelum...)
	pembanding := BuatPembanding(berdasarkan, arah)

	mulai := time.Now()
	if algoritma == "rekursif" {
		MergeSortRekursif(sesudah, pembanding)
	} else {
		MergeSortIteratif(sesudah, pembanding)
	}
	durasiUs := bulatkanTigaDesimal(float64(time.Since(mulai).Nanoseconds()) / 1000.0)

	hasil := HasilPengurutan{
		Algoritma:   algoritma,
		Berdasarkan: berdasarkan,
		Arah:        arah,
		Ukuran:      ukuran,
		WaktuUs:     durasiUs,
		Terurut:     SudahTerurut(sesudah, pembanding),
		Sebelum:     sebelum,
		Sesudah:     sesudah,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(hasil); err != nil {
		http.Error(w, "Gagal mengirim data JSON", http.StatusInternalServerError)
	}
}

// tanganiBenchmark melayani GET /api/benchmark untuk pengujian running time
// pada 10 ukuran input dan 3 skenario ("asli" | "terbaik" | "terburuk").
func (s *AplikasiServer) tanganiBenchmark(w http.ResponseWriter, r *http.Request) {
	berdasarkan := r.URL.Query().Get("berdasarkan")
	if berdasarkan != "id" {
		berdasarkan = "follower"
	}

	arah := r.URL.Query().Get("arah")
	if arah != "naik" {
		arah = "turun"
	}

	skenario := r.URL.Query().Get("skenario")
	if skenario != "terbaik" && skenario != "terburuk" {
		skenario = "asli"
	}

	hasil := JalankanBenchmark(s.DaftarAkun, s.TotalRelasi, berdasarkan, arah, skenario)

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(hasil); err != nil {
		http.Error(w, "Gagal mengirim data JSON", http.StatusInternalServerError)
	}
}

// main memuat dataset SNAP ke memori lalu menyalakan server web lokal di port 8080.
func main() {
	daftarAkun, jumlahRelasi, err := MuatDataAkunSNAP("data/facebook_combined.txt")
	if err != nil {
		log.Fatalf("Gagal memuat dataset: %v\n", err)
	}

	server := &AplikasiServer{
		DaftarAkun:  daftarAkun,
		TotalRelasi: jumlahRelasi,
	}

	http.Handle("/", http.FileServer(http.Dir("static")))
	http.HandleFunc("/api/urutkan", server.tanganiPengurutan)
	http.HandleFunc("/api/benchmark", server.tanganiBenchmark)

	fmt.Printf("Dataset berhasil dimuat: %d akun, %d relasi\n", len(daftarAkun), jumlahRelasi)
	fmt.Println("Aplikasi siap! Buka browser di: http://localhost:8080")
	fmt.Println("Tekan Ctrl + C di terminal untuk menghentikan server.")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
