package main

// FungsiPembanding mendefinisikan aturan perbandingan dua akun (true jika a harus sebelum b)
type FungsiPembanding func(a, b Akun) bool

// BuatPembanding membuat fungsi pembanding sesuai kriteria ("follower" / "id")
// dan arah pengurutan ("naik" / "turun").
func BuatPembanding(berdasarkan, arah string) FungsiPembanding {
	if berdasarkan == "id" {
		if arah == "turun" {
			return func(a, b Akun) bool { return a.ID > b.ID }
		}
		return func(a, b Akun) bool { return a.ID < b.ID }
	}

	// Default: urutkan berdasarkan jumlah follower (dengan ID sebagai pemecah seri)
	if arah == "turun" {
		return func(a, b Akun) bool {
			if a.JumlahFollower != b.JumlahFollower {
				return a.JumlahFollower > b.JumlahFollower
			}
			return a.ID < b.ID
		}
	}
	return func(a, b Akun) bool {
		if a.JumlahFollower != b.JumlahFollower {
			return a.JumlahFollower < b.JumlahFollower
		}
		return a.ID < b.ID
	}
}

// gabung menggabungkan dua sub-array terurut: data[kiri..tengah] dan data[tengah+1..kanan]
func gabung(data, bantu []Akun, kiri, tengah, kanan int, lebihKecil FungsiPembanding) {
	copy(bantu[kiri:kanan+1], data[kiri:kanan+1])

	i := kiri
	j := tengah + 1
	for k := kiri; k <= kanan; k++ {
		if i > tengah {
			data[k] = bantu[j]
			j++
		} else if j > kanan {
			data[k] = bantu[i]
			i++
		} else if !lebihKecil(bantu[j], bantu[i]) {
			data[k] = bantu[i]
			i++
		} else {
			data[k] = bantu[j]
			j++
		}
	}
}

// MergeSortRekursif mengurutkan slice menggunakan pendekatan Top-Down (Rekursif)
func MergeSortRekursif(data []Akun, lebihKecil FungsiPembanding) {
	n := len(data)
	if n <= 1 {
		return
	}
	bantu := make([]Akun, n)
	mergeSortRekursifBantu(data, bantu, 0, n-1, lebihKecil)
}

func mergeSortRekursifBantu(data, bantu []Akun, kiri, kanan int, lebihKecil FungsiPembanding) {
	if kiri >= kanan {
		return
	}
	tengah := kiri + (kanan-kiri)/2
	mergeSortRekursifBantu(data, bantu, kiri, tengah, lebihKecil)
	mergeSortRekursifBantu(data, bantu, tengah+1, kanan, lebihKecil)
	gabung(data, bantu, kiri, tengah, kanan, lebihKecil)
}

// MergeSortIteratif mengurutkan slice menggunakan pendekatan Bottom-Up (Iteratif)
func MergeSortIteratif(data []Akun, lebihKecil FungsiPembanding) {
	n := len(data)
	if n <= 1 {
		return
	}
	bantu := make([]Akun, n)
	for ukuran := 1; ukuran < n; ukuran *= 2 {
		for kiri := 0; kiri < n-ukuran; kiri += 2 * ukuran {
			tengah := kiri + ukuran - 1
			kanan := kiri + 2*ukuran - 1
			if kanan >= n {
				kanan = n - 1
			}
			gabung(data, bantu, kiri, tengah, kanan, lebihKecil)
		}
	}
}

// SudahTerurut memverifikasi apakah slice sudah benar-benar terurut
func SudahTerurut(data []Akun, lebihKecil FungsiPembanding) bool {
	for i := 1; i < len(data); i++ {
		if lebihKecil(data[i], data[i-1]) {
			return false
		}
	}
	return true
}

// ApakahSama memverifikasi apakah dua slice memiliki isi yang 100% identik
func ApakahSama(a, b []Akun) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
