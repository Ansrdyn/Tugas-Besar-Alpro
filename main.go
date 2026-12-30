package main

import "fmt"

const NMAX = 100

// Tipe bentukan untuk data Barang
type Barang struct {
	Kode     string
	Nama     string
	Kategori string
	Harga    float64
	Stok     int
}

// Tipe bentukan untuk item di Keranjang Kasir
type ItemKeranjang struct {
	Kode     string
	Nama     string
	Harga    float64
	Jumlah   int
	Subtotal float64
}

type TabBarang [NMAX]Barang
type TabKeranjang [NMAX]ItemKeranjang

// Variabel global HANYA untuk array utama yang diproses
var daftarBarang TabBarang
var keranjang TabKeranjang

// I.S. Array barang terdefinisi
// F.S. Data awal (dummy) terisi agar aplikasi bisa langsung diuji
func inisialisasiData(A *TabBarang, n *int) {
	A[0] = Barang{Kode: "BRG001", Nama: "Beras_5kg", Kategori: "Sembako", Harga: 75000, Stok: 20}
	A[1] = Barang{Kode: "BRG002", Nama: "Minyak_2L", Kategori: "Sembako", Harga: 36000, Stok: 35}
	A[2] = Barang{Kode: "BRG003", Nama: "Gula_1kg", Kategori: "Sembako", Harga: 18000, Stok: 50}
	A[3] = Barang{Kode: "BRG004", Nama: "Kopi_250g", Kategori: "Minuman", Harga: 28000, Stok: 15}
	A[4] = Barang{Kode: "BRG005", Nama: "Sabun_Cair", Kategori: "Kebutuhan", Harga: 22000, Stok: 40}
	*n = 5
}

// I.S. Array A terdefinisi sebanyak n elemen, nama yang dicari diketahui
// F.S. Mengembalikan indeks barang dengan nama yang sama persis menggunakan Sequential Search, atau -1 jika tidak ditemukan
func sequentialSearchByName(A TabBarang, n int, namaCari string) int {
	var i int = 0
	var idx int = -1

	for i < n && idx == -1 {
		if A[i].Nama == namaCari {
			idx = i
		}
		i++
	}
	return idx
}

// I.S. Array A terdefinisi sebanyak n elemen (mungkin belum terurut)
// F.S. Array A terurut ascending berdasarkan Kode menggunakan Selection Sort (prasyarat Binary Search)
func urutkanKodeAsc(A *TabBarang, n int) {
	var i, j, idxMin int
	var temp Barang
	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if A[j].Kode < A[idxMin].Kode {
				idxMin = j
			}
		}
		temp = A[i]
		A[i] = A[idxMin]
		A[idxMin] = temp
	}
}

// I.S. Array A terdefinisi sebanyak n elemen dan sudah terurut ascending berdasarkan Kode
// F.S. Mengembalikan indeks barang dengan kode yang sama menggunakan Binary Search, atau -1 jika tidak ditemukan
func binarySearchByCode(A TabBarang, n int, kodeCari string) int {
	var left int = 0
	var right int = n - 1
	var mid int
	var idx int = -1

	for left <= right && idx == -1 {
		mid = (left + right) / 2
		if A[mid].Kode == kodeCari {
			idx = mid
		} else if kodeCari < A[mid].Kode {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return idx
}

// I.S. Array A terdefinisi sebanyak n elemen, asc bernilai true (naik) atau false (turun)
// F.S. Array A terurut berdasarkan Harga menggunakan Selection Sort
func selectionSortHarga(A *TabBarang, n int, asc bool) {
	var i, j, idxExtreme int
	var temp Barang
	for i = 0; i < n-1; i++ {
		idxExtreme = i
		for j = i + 1; j < n; j++ {
			if asc {
				if A[j].Harga < A[idxExtreme].Harga {
					idxExtreme = j
				}
			} else {
				if A[j].Harga > A[idxExtreme].Harga {
					idxExtreme = j
				}
			}
		}
		temp = A[i]
		A[i] = A[idxExtreme]
		A[idxExtreme] = temp
	}
}

// I.S. Array A terdefinisi sebanyak n elemen, asc bernilai true (naik) atau false (turun)
// F.S. Array A terurut berdasarkan Stok menggunakan Insertion Sort
func insertionSortStok(A *TabBarang, n int, asc bool) {
	var i, j int
	var key Barang
	var geser bool
	for i = 1; i < n; i++ {
		key = A[i]
		j = i - 1
		geser = true
		for j >= 0 && geser {
			if asc {
				if A[j].Stok > key.Stok {
					A[j+1] = A[j]
					j--
				} else {
					geser = false
				}
			} else {
				if A[j].Stok < key.Stok {
					A[j+1] = A[j]
					j--
				} else {
					geser = false
				}
			}
		}
		A[j+1] = key
	}
}

// I.S. Array A terdefinisi sebanyak n elemen
// F.S. Menampilkan seluruh data barang dalam format tabel rapi di terminal
func tampilkanKatalog(A TabBarang, n int) {
	fmt.Println("\n-------------------------------------------------------------------------")
	fmt.Printf("| %-8s | %-22s | %-12s | %-10s | %-5s |\n", "Kode", "Nama Barang", "Kategori", "Harga", "Stok")
	fmt.Println("-------------------------------------------------------------------------")
	if n == 0 {
		fmt.Println("|                    Katalog barang masih kosong.                       |")
	} else {
		for i := 0; i < n; i++ {
			fmt.Printf("| %-8s | %-22s | %-12s | %10.0f | %5d |\n",
				A[i].Kode, A[i].Nama, A[i].Kategori, A[i].Harga, A[i].Stok)
		}
	}
	fmt.Println("-------------------------------------------------------------------------")
}

// I.S. Array A terdefinisi dengan n < NMAX
// F.S. Satu data barang baru ditambahkan jika kode belum terdaftar
func tambahBarang(A *TabBarang, n *int) {
	fmt.Println("\n* Menu >> Katalog >> Tambah Barang")
	fmt.Println("(Catatan: gunakan '_' sebagai pengganti spasi, cth: Susu_UHT)")
	if *n >= NMAX {
		fmt.Println("Katalog penuh! Tidak dapat menambah barang lagi.")
		return
	}

	var b Barang
	fmt.Print("Kode Barang (cth: BRG006): ")
	fmt.Scan(&b.Kode)

	urutkanKodeAsc(A, *n)
	if binarySearchByCode(*A, *n, b.Kode) != -1 {
		fmt.Println("Kode barang sudah terdaftar!")
		return
	}

	fmt.Print("Nama Barang              : ")
	fmt.Scan(&b.Nama)
	fmt.Print("Kategori                 : ")
	fmt.Scan(&b.Kategori)
	fmt.Print("Harga (Rp)               : ")
	fmt.Scan(&b.Harga)
	fmt.Print("Stok                     : ")
	fmt.Scan(&b.Stok)

	A[*n] = b
	*n++
	fmt.Println("Barang berhasil ditambahkan!")
}

// I.S. Array A terdefinisi sebanyak n elemen
// F.S. Data barang diubah jika kode ditemukan menggunakan Binary Search
func editBarang(A *TabBarang, n int) {
	var kode string
	fmt.Println("\n* Menu >> Katalog >> Edit Barang")
	fmt.Print("Masukkan Kode Barang yang akan diubah: ")
	fmt.Scan(&kode)

	urutkanKodeAsc(A, n)
	idx := binarySearchByCode(*A, n, kode)

	if idx == -1 {
		fmt.Println("Barang dengan kode tersebut tidak ditemukan.")
		return
	}

	fmt.Printf("Data saat ini: %s | %s | Rp%.0f | Stok: %d\n",
		A[idx].Nama, A[idx].Kategori, A[idx].Harga, A[idx].Stok)
	fmt.Print("Nama Baru     : ")
	fmt.Scan(&A[idx].Nama)
	fmt.Print("Kategori Baru : ")
	fmt.Scan(&A[idx].Kategori)
	fmt.Print("Harga Baru    : ")
	fmt.Scan(&A[idx].Harga)
	fmt.Print("Stok Baru     : ")
	fmt.Scan(&A[idx].Stok)
	fmt.Println("Data barang berhasil diperbarui!")
}

// I.S. Array A terdefinisi sebanyak n elemen
// F.S. Data barang dihapus dan elemen setelahnya digeser jika kode ditemukan via Binary Search
func hapusBarang(A *TabBarang, n *int) {
	var kode string
	fmt.Println("\n* Menu >> Katalog >> Hapus Barang")
	fmt.Print("Masukkan Kode Barang yang akan dihapus: ")
	fmt.Scan(&kode)

	urutkanKodeAsc(A, *n)
	idx := binarySearchByCode(*A, *n, kode)

	if idx == -1 {
		fmt.Println("Barang dengan kode tersebut tidak ditemukan.")
		return
	}

	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
	fmt.Println("Barang berhasil dihapus dari katalog!")
}

// I.S. Array A terdefinisi sebanyak n elemen
// F.S. Menampilkan hasil pencarian barang berdasarkan nama (Sequential) atau kode (Binary)
func cariBarang(A *TabBarang, n int) {
	var pilihan int
	var nama, kode string
	fmt.Println("\n* Menu >> Katalog >> Cari Barang")
	fmt.Println("1. Cari berdasarkan Nama (Sequential Search)")
	fmt.Println("2. Cari berdasarkan Kode (Binary Search)")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		fmt.Print("Masukkan Nama Barang (persis, cth: Beras_5kg): ")
		fmt.Scan(&nama)
		idx := sequentialSearchByName(*A, n, nama)
		if idx != -1 {
			fmt.Printf("\nDitemukan: [%s] %s | %s | Rp%.0f | Stok: %d\n",
				A[idx].Kode, A[idx].Nama, A[idx].Kategori, A[idx].Harga, A[idx].Stok)
		} else {
			fmt.Println("Barang tidak ditemukan.")
		}
	} else if pilihan == 2 {
		fmt.Print("Masukkan Kode Barang (cth: BRG001): ")
		fmt.Scan(&kode)
		urutkanKodeAsc(A, n)
		idx := binarySearchByCode(*A, n, kode)
		if idx != -1 {
			fmt.Printf("\nDitemukan: [%s] %s | %s | Rp%.0f | Stok: %d\n",
				A[idx].Kode, A[idx].Nama, A[idx].Kategori, A[idx].Harga, A[idx].Stok)
		} else {
			fmt.Println("Barang tidak ditemukan.")
		}
	} else {
		fmt.Println("Pilihan tidak valid.")
	}
}

// I.S. Array A terdefinisi sebanyak n elemen
// F.S. Menampilkan katalog yang sudah diurutkan dengan Selection Sort (Harga) atau Insertion Sort (Stok)
func menuUrutkan(A *TabBarang, n int) {
	var pilihan int
	fmt.Println("\n* Menu >> Katalog >> Urutkan Barang")
	fmt.Println("1. Harga Termurah -> Termahal (Selection Sort Asc)")
	fmt.Println("2. Harga Termahal -> Termurah (Selection Sort Desc)")
	fmt.Println("3. Stok Terdikit  -> Terbanyak (Insertion Sort Asc)")
	fmt.Println("4. Stok Terbanyak -> Terdikit  (Insertion Sort Desc)")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		selectionSortHarga(A, n, true)
		tampilkanKatalog(*A, n)
	} else if pilihan == 2 {
		selectionSortHarga(A, n, false)
		tampilkanKatalog(*A, n)
	} else if pilihan == 3 {
		insertionSortStok(A, n, true)
		tampilkanKatalog(*A, n)
	} else if pilihan == 4 {
		insertionSortStok(A, n, false)
		tampilkanKatalog(*A, n)
	} else {
		fmt.Println("Pilihan tidak valid.")
	}
}

// I.S. Array barang terdefinisi
// F.S. Mengelola submenu CRUD, pencarian, dan pengurutan katalog barang
func menuKatalog(A *TabBarang, n *int) {
	var pilihan int = 0
	var sub int
	for pilihan != 6 {
		fmt.Println("\n* Menu >> Katalog Barang")
		fmt.Println("===================================")
		fmt.Println("= 1. Lihat Katalog Barang         =")
		fmt.Println("= 2. Tambah Barang                =")
		fmt.Println("= 3. Edit Barang                  =")
		fmt.Println("= 4. Hapus Barang                 =")
		fmt.Println("= 5. Cari / Urutkan Barang        =")
		fmt.Println("= 6. Kembali                      =")
		fmt.Println("===================================")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tampilkanKatalog(*A, *n)
		} else if pilihan == 2 {
			tambahBarang(A, n)
		} else if pilihan == 3 {
			editBarang(A, *n)
		} else if pilihan == 4 {
			hapusBarang(A, n)
		} else if pilihan == 5 {
			fmt.Println("1. Cari Barang  |  2. Urutkan Barang")
			fmt.Print("Pilihan: ")
			fmt.Scan(&sub)
			if sub == 1 {
				cariBarang(A, *n)
			} else if sub == 2 {
				menuUrutkan(A, *n)
			}
		} else if pilihan != 6 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// I.S. Keranjang terdefinisi sebanyak m item
// F.S. Menampilkan isi keranjang dan mengembalikan total belanja
func tampilkanKeranjang(K TabKeranjang, m int) float64 {
	var total float64 = 0
	fmt.Println("\n----------------------------------------------------------------")
	fmt.Printf("| %-8s | %-20s | %-6s | %-10s |\n", "Kode", "Nama Barang", "Jumlah", "Subtotal")
	fmt.Println("----------------------------------------------------------------")
	if m == 0 {
		fmt.Println("|                 Keranjang belanja kosong.                    |")
	} else {
		for i := 0; i < m; i++ {
			fmt.Printf("| %-8s | %-20s | %6d | %10.0f |\n",
				K[i].Kode, K[i].Nama, K[i].Jumlah, K[i].Subtotal)
			total += K[i].Subtotal
		}
	}
	fmt.Println("----------------------------------------------------------------")
	fmt.Printf("TOTAL BELANJA: Rp %.0f\n", total)
	return total
}

// I.S. Array barang A dan keranjang K terdefinisi
// F.S. Mengelola proses transaksi kasir, pemotongan stok, dan cetak struk
func menuKasir(A *TabBarang, n int, K *TabKeranjang, m *int) {
	var pilihan int = 0
	var kode string
	var qty int
	var bayar float64

	for pilihan != 4 {
		fmt.Println("\n* Menu >> Kasir / Keranjang")
		fmt.Println("===================================")
		fmt.Println("= 1. Tambah Barang ke Keranjang   =")
		fmt.Println("= 2. Lihat Keranjang              =")
		fmt.Println("= 3. Checkout & Cetak Struk       =")
		fmt.Println("= 4. Kembali                      =")
		fmt.Println("===================================")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tampilkanKatalog(*A, n)
			fmt.Print("Masukkan Kode Barang: ")
			fmt.Scan(&kode)
			urutkanKodeAsc(A, n)
			idx := binarySearchByCode(*A, n, kode)
			if idx == -1 {
				fmt.Println("Barang tidak ditemukan!")
			} else {
				fmt.Printf("Jumlah beli (%s, stok: %d): ", A[idx].Nama, A[idx].Stok)
				fmt.Scan(&qty)
				if qty <= 0 || qty > A[idx].Stok {
					fmt.Println("Jumlah tidak valid atau stok tidak mencukupi!")
				} else if *m >= NMAX {
					fmt.Println("Keranjang penuh!")
				} else {
					K[*m] = ItemKeranjang{
						Kode:     A[idx].Kode,
						Nama:     A[idx].Nama,
						Harga:    A[idx].Harga,
						Jumlah:   qty,
						Subtotal: A[idx].Harga * float64(qty),
					}
					*m++
					A[idx].Stok -= qty
					fmt.Println("Barang berhasil dimasukkan ke keranjang!")
				}
			}
		} else if pilihan == 2 {
			tampilkanKeranjang(*K, *m)
		} else if pilihan == 3 {
			if *m == 0 {
				fmt.Println("Keranjang masih kosong!")
			} else {
				total := tampilkanKeranjang(*K, *m)
				fmt.Print("Uang Pembayaran (Rp): ")
				fmt.Scan(&bayar)
				if bayar < total {
					fmt.Println("Uang pembayaran kurang! Transaksi dibatalkan sementara.")
				} else {
					fmt.Println("\n========== STRUK PEMBAYARAN ==========")
					for i := 0; i < *m; i++ {
						fmt.Printf("%s x%d = Rp %.0f\n", K[i].Nama, K[i].Jumlah, K[i].Subtotal)
					}
					fmt.Println("--------------------------------------")
					fmt.Printf("Total     : Rp %.0f\n", total)
					fmt.Printf("Bayar     : Rp %.0f\n", bayar)
					fmt.Printf("Kembalian : Rp %.0f\n", bayar-total)
					fmt.Println("===== Terima kasih telah belanja =====")
					*m = 0 // kosongkan keranjang setelah checkout
				}
			}
		} else if pilihan != 4 {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func main() {
	var jumlahBarang int = 0
	var jumlahKeranjang int = 0
	var pilihan int = 0

	inisialisasiData(&daftarBarang, &jumlahBarang)

	for pilihan != 3 {
		fmt.Println("\n* Menu Utama")
		fmt.Println("===================================")
		fmt.Println("=    APLIKASI KASIR / POS MINI    =")
		fmt.Println("= 1. Katalog Barang               =")
		fmt.Println("= 2. Kasir / Keranjang            =")
		fmt.Println("= 3. Exit                         =")
		fmt.Println("===================================")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			menuKatalog(&daftarBarang, &jumlahBarang)
		} else if pilihan == 2 {
			menuKasir(&daftarBarang, jumlahBarang, &keranjang, &jumlahKeranjang)
		} else if pilihan == 3 {
			fmt.Println("Terima kasih telah menggunakan aplikasi!")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
