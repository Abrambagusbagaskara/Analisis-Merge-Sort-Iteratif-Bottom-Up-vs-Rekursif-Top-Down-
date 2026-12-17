// File: benchmark.go
// Tujuan: Menyiapkan skenario uji (asli, terbaik, terburuk) dan mengukur
// rata-rata running time Merge Sort Iteratif vs Rekursif pada berbagai ukuran input.
package main

import (
	"math"
	"time"
)

// HasilUkuran menyimpan hasil pengukuran waktu dan validasi untuk 1 ukuran input (n).
type HasilUkuran struct {
	Ukuran          int     `json:"ukuran"`
	JumlahUlang     int     `json:"jumlah_ulang"`
	WaktuIteratifUs float64 `json:"waktu_iteratif_us"`
	WaktuRekursifUs float64 `json:"waktu_rekursif_us"`
	Valid           bool    `json:"valid"`
}

// HasilBenchmark menyimpan seluruh paket hasil pengujian untuk ditampilkan di terminal maupun web.
type HasilBenchmark struct {
	Berdasarkan    string        `json:"berdasarkan"`
	Arah           string        `json:"arah"`
	Skenario       string        `json:"skenario"`
	TotalAkun      int           `json:"total_akun"`
	TotalRelasi    int           `json:"total_relasi"`
	HasilPerUkuran []HasilUkuran `json:"hasil_per_ukuran"`
	ContohSebelum  []Akun        `json:"contoh_sebelum"`
	ContohSesudah  []Akun        `json:"contoh_sesudah"`
}

// DaftarUkuranDefault menghasilkan 10 titik ukuran uji dari 1 sampai total akun (4039).
func DaftarUkuranDefault(totalAkun int) []int {
	kandidat := []int{1, 10, 50, 100, 250, 500, 1000, 2000, 3000, totalAkun}
	var ukuran []int
	for _, n := range kandidat {
		if n <= totalAkun {
			if len(ukuran) == 0 || ukuran[len(ukuran)-1] != n {
				ukuran = append(ukuran, n)
			}
		}
	}
	return ukuran
}

// jumlahUlangAdaptif menentukan jumlah pengulangan per ukuran n.
// Ukuran kecil diulang lebih banyak agar total durasi melampaui resolusi timer Windows (~500 us).
func jumlahUlangAdaptif(n int) int {
	switch {
	case n <= 10:
		return 20000
	case n <= 50:
		return 5000
	case n <= 250:
		return 1000
	case n <= 1000:
		return 300
	default:
		return 100
	}
}

// susunTerburukMergeSort mengubah slice yang sudah terurut menjadi pola worst-case Merge Sort
// dengan memisahkan elemen berindeks genap dan ganjil secara rekursif.
func susunTerburukMergeSort(data []Akun) {
	n := len(data)
	if n <= 2 {
		return
	}

	kiri := make([]Akun, 0, (n+1)/2)
	kanan := make([]Akun, 0, n/2)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			kiri = append(kiri, data[i])
		} else {
			kanan = append(kanan, data[i])
		}
	}

	susunTerburukMergeSort(kiri)
	susunTerburukMergeSort(kanan)

	copy(data, kiri)
	copy(data[len(kiri):], kanan)
}

// SiapkanSkenario membuat salinan potongan data sesuai skenario ("asli", "terbaik", "terburuk").
func SiapkanSkenario(potongan []Akun, skenario string, lebihKecil FungsiPembanding) []Akun {
	hasil := make([]Akun, len(potongan))
	copy(hasil, potongan)

	switch skenario {
	case "terbaik":
		// Best case: data sudah terurut sesuai kriteria
		MergeSortIteratif(hasil, lebihKecil)
	case "terburuk":
		// Worst case: urutkan dulu lalu susun pola perbandingan maksimum Merge Sort
		MergeSortIteratif(hasil, lebihKecil)
		susunTerburukMergeSort(hasil)
	default:
		// "asli": biarkan sesuai urutan mentah dari file dataset
	}

	return hasil
}

// bulatkanTigaDesimal membulatkan angka pecahan ke 3 angka di belakang koma agar tabel rapi.
func bulatkanTigaDesimal(nilai float64) float64 {
	return math.Round(nilai*1000) / 1000
}

// ukurWaktuBatch menyiapkan seluruh salinan data di luar timer, lalu mengukur total waktu
// eksekusi sejumlah jumlahUlang sekaligus dan mengembalikan rata-rata waktu (mikrosekon)
// beserta hasil pengurutan terakhir untuk validasi.
func ukurWaktuBatch(dasar []Akun, jumlahUlang int, algoritma func([]Akun, FungsiPembanding), pembanding FungsiPembanding) (float64, []Akun) {
	n := len(dasar)
	kumpulanSalinan := make([][]Akun, jumlahUlang)
	for i := 0; i < jumlahUlang; i++ {
		salinan := make([]Akun, n)
		copy(salinan, dasar)
		kumpulanSalinan[i] = salinan
	}

	mulai := time.Now()
	for i := 0; i < jumlahUlang; i++ {
		algoritma(kumpulanSalinan[i], pembanding)
	}
	totalDurasi := time.Since(mulai)

	rataMikrosekon := float64(totalDurasi.Nanoseconds()) / float64(jumlahUlang) / 1000.0
	return bulatkanTigaDesimal(rataMikrosekon), kumpulanSalinan[jumlahUlang-1]
}

// JalankanBenchmark menjalankan pengujian lengkap untuk semua ukuran input pada 1 skenario.
func JalankanBenchmark(daftarAkun []Akun, totalRelasi int, berdasarkan, arah, skenario string) HasilBenchmark {
	pembanding := BuatPembanding(berdasarkan, arah)
	daftarUkuran := DaftarUkuranDefault(len(daftarAkun))

	// Pemanasan (warm-up) agar CPU dan runtime Go berada dalam kondisi stabil sebelum diukur
	pemanasan := append([]Akun(nil), daftarAkun...)
	MergeSortIteratif(pemanasan, pembanding)
	pemanasan = append([]Akun(nil), daftarAkun...)
	MergeSortRekursif(pemanasan, pembanding)

	hasilPerUkuran := make([]HasilUkuran, 0, len(daftarUkuran))
	var contohSebelum []Akun
	var contohSesudah []Akun

	for _, n := range daftarUkuran {
		dasar := SiapkanSkenario(daftarAkun[:n], skenario, pembanding)
		ulang := jumlahUlangAdaptif(n)

		waktuIteratifUs, hasilIteratif := ukurWaktuBatch(dasar, ulang, MergeSortIteratif, pembanding)
		waktuRekursifUs, hasilRekursif := ukurWaktuBatch(dasar, ulang, MergeSortRekursif, pembanding)

		valid := SudahTerurut(hasilIteratif, pembanding) &&
			SudahTerurut(hasilRekursif, pembanding) &&
			ApakahSama(hasilIteratif, hasilRekursif)

		hasilPerUkuran = append(hasilPerUkuran, HasilUkuran{
			Ukuran:          n,
			JumlahUlang:     ulang,
			WaktuIteratifUs: waktuIteratifUs,
			WaktuRekursifUs: waktuRekursifUs,
			Valid:           valid,
		})

		// Simpan 10 contoh akun pertama sebelum & sesudah urut pada ukuran penuh
		if n == len(daftarAkun) {
			batas := 10
			if n < batas {
				batas = n
			}
			contohSebelum = append([]Akun(nil), dasar[:batas]...)
			contohSesudah = append([]Akun(nil), hasilIteratif[:batas]...)
		}
	}

	return HasilBenchmark{
		Berdasarkan:    berdasarkan,
		Arah:           arah,
		Skenario:       skenario,
		TotalAkun:      len(daftarAkun),
		TotalRelasi:    totalRelasi,
		HasilPerUkuran: hasilPerUkuran,
		ContohSebelum:  contohSebelum,
		ContohSesudah:  contohSesudah,
	}
}
