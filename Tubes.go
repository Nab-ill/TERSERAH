package main

import "fmt"

type detailPemilik struct {
	idPemilik int
	nama      string
	alamat    string
	noTelepon string
}

type detailKendaraan struct {
	idKendaraan   int
	pemilikID     int
	platNo        string
	merek         string
	jenis         string
	tahunProduksi int
}

type detailRiwayat struct {
	idRiwayat   int
	kendaraanID int
	tanggal     int
	bulan       int
	tahun       int
	kategori    int
}

type dataPemilik [1000]detailPemilik
type dataKendaraan [1000]detailKendaraan
type dataRiwayat [1000]detailRiwayat

func instruksi() {
	fmt.Println("===========================================================================")
	fmt.Println("                   AUTOCARE - Manajemen Servis Kendaraan")
	fmt.Println("===========================================================================")
	fmt.Println("[1] Tambah Data")
	fmt.Println("[2] Ubah Data")
	fmt.Println("[3] Hapus Data")
	fmt.Println("[4] Catat Detail Servis")
	fmt.Println("[5] Cari Data")
	fmt.Println("[6] Urutkan Data")
	fmt.Println("[7] Tampilkan Semua Data")
	fmt.Println("[8] Tampilkan Statistik")
	fmt.Println("[-1] Keluar")
	fmt.Println("===========================================================================")
	fmt.Print("Pilihan: ")
}

func dataSaatIniPemilik(pemilik dataPemilik, terisiPemilik int) {
	if terisiPemilik == 0 {
		fmt.Println("===========================Data Pemilik Kosong===========================")
	} else {
		fmt.Println("=================================PEMILIK=================================")
		for i := 0; i < terisiPemilik; i++ {
			fmt.Printf("%d. ID: P%04d, Nama: %s, Alamat: %s, No Telepon: %s\n", i+1, pemilik[i].idPemilik, pemilik[i].nama, pemilik[i].alamat, pemilik[i].noTelepon)
		}
	}
	fmt.Print("\n\n")
}

func dataSaatIniKendaraan(pemilik dataPemilik, kendaraan dataKendaraan, terisiPemilik int, terisiKendaraan int) {
	dataSaatIniPemilik(pemilik, terisiPemilik)
	if terisiKendaraan == 0 {
		fmt.Println("==========================Data Kendaraan Kosong==========================")
	} else {
		fmt.Println("================================KENDARAAN================================")
		for i := 0; i < terisiKendaraan; i++ {
			fmt.Printf("%d. ID: K%04d, ID Pemilik: P%04d, No Plat: %s, Jenis: %s, Merek: %s, Keluaran: %d\n", i+1, kendaraan[i].idKendaraan, kendaraan[i].pemilikID, kendaraan[i].platNo, kendaraan[i].jenis, kendaraan[i].merek, kendaraan[i].tahunProduksi)
		}
	}
	fmt.Print("\n\n")
}

func dataSaatIni(pemilik dataPemilik, kendaraan dataKendaraan, riwayat dataRiwayat, terisiPemilik int, terisiKendaraan int, terisiRiwayat int) {
	dataSaatIniKendaraan(pemilik, kendaraan, terisiPemilik, terisiKendaraan)
	if terisiRiwayat == 0 {
		fmt.Println("===========================Data Riwayat Kosong===========================")
	} else {
		fmt.Println("=================================RIWAYAT=================================")
		for i := 0; i < terisiRiwayat; i++ {
			fmt.Printf("%d. ID: R%04d, ID Kendaraan: K%04d, Kategori Kerusakan: [%d], Tanggal Servis: %02d/%02d/%04d\n", i+1, riwayat[i].idRiwayat, riwayat[i].kendaraanID, riwayat[i].kategori, riwayat[i].tanggal, riwayat[i].bulan, riwayat[i].tahun)
		}
	}
	fmt.Print("\n\n")
}

func tambahData(pemilik *dataPemilik, kendaraan *dataKendaraan, terisiPemilik *int, terisiKendaraan *int, idTerisiPemilik *int, idTerisiKendaraan *int) {
	var apa, keterangan string
	var lanjut bool

	lanjut = true
	for lanjut == true {
		fmt.Print("\nData apa yang anda ingin tambahkan (pemilik/kendaraan): ")
		fmt.Scan(&apa)
		for apa != "pemilik" && apa != "kendaraan" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (pemilik/kendaraan): ")
			fmt.Scan(&apa)
		}

		switch apa {
		case "pemilik":
			dataSaatIniPemilik(*pemilik, *terisiPemilik)
			fmt.Print("===========================================================================\n")
			*idTerisiPemilik++
			pemilik[*terisiPemilik].idPemilik = *idTerisiPemilik
			fmt.Printf("ID Pelanggan: P%04d\n", pemilik[*terisiPemilik].idPemilik)
			fmt.Print("Masukkan Nama Pemilik: ")
			fmt.Scan(&pemilik[*terisiPemilik].nama)
			fmt.Print("Masukkan Alamat Pemilik: ")
			fmt.Scan(&pemilik[*terisiPemilik].alamat)
			fmt.Print("Masukkan No Telepon Pemilik: ")
			fmt.Scan(&pemilik[*terisiPemilik].noTelepon)
			*terisiPemilik++

		case "kendaraan":
			dataSaatIniKendaraan(*pemilik, *kendaraan, *terisiPemilik, *terisiKendaraan)
			fmt.Print("===========================================================================\n")
			*idTerisiKendaraan++
			kendaraan[*terisiKendaraan].idKendaraan = *idTerisiKendaraan
			fmt.Printf("ID Kendaraan: K%04d\n", kendaraan[*terisiKendaraan].idKendaraan)
			fmt.Print("Masukkan No ID dari pemilik: ")
			fmt.Scan(&kendaraan[*terisiKendaraan].pemilikID)
			fmt.Print("Masukkan Plat No Kendaraan: ")
			fmt.Scan(&kendaraan[*terisiKendaraan].platNo)
			fmt.Print("Masukkan Jenis Kendaraan (Motor/Mobil/Bus/Truk): ")
			fmt.Scan(&kendaraan[*terisiKendaraan].jenis)
			fmt.Print("Masukkan Merek Kendaraan: ")
			fmt.Scan(&kendaraan[*terisiKendaraan].merek)
			fmt.Print("Masukkan Tahun Produksi Kendaraan: ")
			fmt.Scan(&kendaraan[*terisiKendaraan].tahunProduksi)
			*terisiKendaraan++
		}

		fmt.Print("\n\nApakah ada yang ingin ditambah lagi (ya/tidak): ")
		fmt.Scan(&keterangan)
		for keterangan != "ya" && keterangan != "tidak" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (ya/tidak): ")
			fmt.Scan(&keterangan)
		}

		switch keterangan {
		case "ya":
			fmt.Println("===========================================================================")
		case "tidak":
			fmt.Print("\n\n\n")
			lanjut = false
		}
	}
}

func ubahData(pemilik *dataPemilik, kendaraan *dataKendaraan, terisiPemilik int, terisiKendaraan int) {
	var ubah, apa, menjadi, keterangan string
	var id, indeks, berubah int
	var lanjut bool

	lanjut = true
	for lanjut == true {
		indeks = -1
		fmt.Print("\nUbah Data (pemilik/kendaraan): ")
		fmt.Scan(&ubah)
		for ubah != "pemilik" && ubah != "kendaraan" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (pemilik/kendaraan): ")
			fmt.Scan(&ubah)
		}

		switch ubah {
		case "pemilik":
			dataSaatIniPemilik(*pemilik, terisiPemilik)
			if terisiPemilik != 0 {
				for {
					fmt.Print("Masukkan No ID-nya: ")
					fmt.Scan(&id)
					for i := 0; i < terisiPemilik; i++ {
						if id == pemilik[i].idPemilik {
							indeks = i
						}
					}
					if indeks != -1 {
						break
					} else {
						fmt.Println("ID Tidak Ditemukan")
					}
				}

				fmt.Print("Data yang diubah (nama/alamat/noTelepon): ")
				fmt.Scan(&apa)
				for apa != "nama" && apa != "alamat" && apa != "noTelepon" {
					fmt.Println("Input Tidak Valid")
					fmt.Print("Masukkan inputan yang benar!!! (nama/alamat/noTelepon): ")
					fmt.Scan(&apa)
				}

				switch apa {
				case "nama":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*pemilik)[indeks].nama = menjadi
				case "alamat":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*pemilik)[indeks].alamat = menjadi
				case "noTelepon":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*pemilik)[indeks].noTelepon = menjadi
				}
			}

		case "kendaraan":
			dataSaatIniKendaraan(*pemilik, *kendaraan, terisiPemilik, terisiKendaraan)
			if terisiKendaraan != 0 {
				for {
					fmt.Print("Masukkan No ID-nya: ")
					fmt.Scan(&id)
					for i := 0; i < terisiKendaraan; i++ {
						if id == kendaraan[i].idKendaraan {
							indeks = i
						}
					}
					if indeks != -1 {
						break
					} else {
						fmt.Println("ID Tidak Ditemukan")
					}
				}

				fmt.Print("Data yang diubah (idPemilik/platNo/merek/jenis/tahunProduksi): ")
				fmt.Scan(&apa)
				for apa != "idPemilik" && apa != "platNo" && apa != "merek" && apa != "jenis" && apa != "tahunProduksi" {
					fmt.Println("Input Tidak Valid")
					fmt.Print("Masukkan inputan yang benar!!! (nama/alamat/noTelepon): ")
					fmt.Scan(&apa)
				}

				switch apa {
				case "idPemilik":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&berubah)
					(*kendaraan)[indeks].pemilikID = berubah
				case "platNo":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*kendaraan)[indeks].platNo = menjadi
				case "merek":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*kendaraan)[indeks].merek = menjadi
				case "jenis":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&menjadi)
					(*kendaraan)[indeks].jenis = menjadi
				case "tahunProduksi":
					fmt.Print("Ubah menjadi: ")
					fmt.Scan(&berubah)
					(*kendaraan)[indeks].tahunProduksi = berubah
				}
			}
		}

		fmt.Print("\n\nApakah ada yang ingin diubah lagi (ya/tidak): ")
		fmt.Scan(&keterangan)
		for keterangan != "ya" && keterangan != "tidak" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (ya/tidak): ")
			fmt.Scan(&keterangan)
		}

		switch keterangan {
		case "ya":
			fmt.Println("===========================================================================")
		case "tidak":
			fmt.Print("\n\n\n")
			lanjut = false
		}
	}
}

func hapusData(pemilik *dataPemilik, kendaraan *dataKendaraan, riwayat *dataRiwayat, terisiPemilik *int, terisiKendaraan *int, terisiRiwayat *int) {
	var apa, hapus, keterangan string
	var lanjut bool
	var a, idKendaraan int

	lanjut = true
	for lanjut == true {
		fmt.Print("\nData apa yang anda ingin dihapus (pemilik/kendaraan): ")
		fmt.Scan(&apa)
		for apa != "pemilik" && apa != "kendaraan" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (pemilik/kendaraan): ")
			fmt.Scan(&apa)
		}

		switch apa {
		case "pemilik":
			dataSaatIniPemilik(*pemilik, *terisiPemilik)
			fmt.Print("Masukkan No ID-nya: ")
			fmt.Scan(&a)
			fmt.Print("Apakah anda yakin ingin menghapusnya (semua data kendaraan dan riwayat terkait dengan id yang dihapus akan terhapus juga) (ya/tidak): ")
			fmt.Scan(&hapus)

			if hapus == "ya" {
				for i := 0; i < *terisiPemilik; i++ {
					if pemilik[i].idPemilik == a {
						for j := i; j < *terisiPemilik-1; j++ {
							(*pemilik)[j] = (*pemilik)[j+1]
						}
						*terisiPemilik--
						i--
					}
				}

				for i := 0; i < *terisiKendaraan; i++ {
					if kendaraan[i].pemilikID == a {
						idKendaraan = (*kendaraan)[i].idKendaraan
						for j := 0; j < *terisiRiwayat; j++ {
							if (*riwayat)[j].kendaraanID == idKendaraan {
								for k := j; k < *terisiRiwayat-1; k++ {
									(*riwayat)[k] = (*riwayat)[k+1]
								}
								(*terisiRiwayat)--
								j--
							}
						}

						for j := i; j < *terisiKendaraan-1; j++ {
							(*kendaraan)[j] = (*kendaraan)[j+1]
						}
						(*terisiKendaraan)--
						i--
					}
				}
			}

		case "kendaraan":
			dataSaatIniKendaraan(*pemilik, *kendaraan, *terisiPemilik, *terisiKendaraan)
			fmt.Print("Masukkan No ID-nya: ")
			fmt.Scan(&a)
			fmt.Print("Apakah anda yakin ingin menghapusnya (semua data riwayat terkait dengan id yang dihapus akan terhapus juga) (ya/tidak): ")
			fmt.Scan(&hapus)

			if hapus == "ya" {
				for i := 0; i < *terisiKendaraan; i++ {
					if kendaraan[i].idKendaraan == a {
						for j := i; j < *terisiKendaraan-1; j++ {
							(*kendaraan)[j] = (*kendaraan)[j+1]
						}
						*terisiKendaraan--
						i--
					}
				}

				for i := 0; i < *terisiRiwayat; i++ {
					if riwayat[i].kendaraanID == a {
						for j := i; j < *terisiRiwayat-1; j++ {
							(*riwayat)[j] = (*riwayat)[j+1]
						}
						*terisiRiwayat--
						i--
					}
				}
			}
		}

		fmt.Print("\n\nApakah ada yang ingin dihapus lagi (ya/tidak): ")
		fmt.Scan(&keterangan)
		for keterangan != "ya" && keterangan != "tidak" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (ya/tidak): ")
			fmt.Scan(&keterangan)
		}

		switch keterangan {
		case "ya":
			fmt.Println("===========================================================================")
		case "tidak":
			fmt.Print("\n\n\n")
			lanjut = false
		}
	}
}

func catatServis(pemilik dataPemilik, kendaraan dataKendaraan, riwayat *dataRiwayat, terisiPemilik int, terisiKendaraan int, terisiRiwayat *int, idTerisiRiwayat *int) {
	var keterangan string
	var lanjut bool

	lanjut = true
	for lanjut == true {
		dataSaatIniKendaraan(pemilik, kendaraan, terisiPemilik, terisiKendaraan)
		fmt.Print("\n===========================================================================\n")
		*idTerisiRiwayat++
		riwayat[*terisiRiwayat].idRiwayat = *idTerisiRiwayat
		fmt.Printf("ID Riwayat: R%04d\n", riwayat[*terisiRiwayat].idRiwayat)
		fmt.Print("Masukkan No ID dari Kendaraan: ")
		fmt.Scan(&riwayat[*terisiRiwayat].kendaraanID)
		fmt.Print("Masukkan Tanggal Servis: ")
		fmt.Scan(&riwayat[*terisiRiwayat].tanggal)
		fmt.Print("Masukkan Bulan Servis: ")
		fmt.Scan(&riwayat[*terisiRiwayat].bulan)
		fmt.Print("Masukkan Tahun Servis: ")
		fmt.Scan(&riwayat[*terisiRiwayat].tahun)
		fmt.Println("[1] Ringan")
		fmt.Println("[2] Tune Up")
		fmt.Println("[3] Besar")
		fmt.Println("[4] Khusus")
		fmt.Print("Kategori kerusakan: ")
		fmt.Scan(&riwayat[*terisiRiwayat].kategori)
		*terisiRiwayat++

		fmt.Print("\n\nApakah ada yang ingin ditambah lagi (ya/tidak): ")
		fmt.Scan(&keterangan)
		for keterangan != "ya" && keterangan != "tidak" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (ya/tidak): ")
			fmt.Scan(&keterangan)
		}

		switch keterangan {
		case "ya":
			fmt.Println("===========================================================================")
		case "tidak":
			fmt.Print("\n\n\n")
			lanjut = false
		}
	}
}

func selectionSortBinary(kendaraan *dataKendaraan, terisiKendaraan int) {
	var simpen detailKendaraan
	var indeks int

	for i := 0; i < terisiKendaraan; i++ {
		indeks = i
		for j := i + 1; j < terisiKendaraan; j++ {
			if (*kendaraan)[j].platNo < (*kendaraan)[indeks].platNo {
				indeks = j
			}
		}

		simpen = (*kendaraan)[i]
		(*kendaraan)[i] = (*kendaraan)[indeks]
		(*kendaraan)[indeks] = simpen
	}
}

func cariData(kendaraan *dataKendaraan, terisiKendaraan *int) {
	var search, cariPlat, keterangan string
	var lanjut bool
	var indeks int

	lanjut = true
	for lanjut == true {
		fmt.Print("\nMasukkan metode mencari data (sequential/binary): ")
		fmt.Scan(&search)
		for search != "sequential" && search != "binary" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (sequential/binary): ")
			fmt.Scan(&search)
		}

		fmt.Print("Masukkan Plat No Kendaraan yang ingin dicari: ")
		fmt.Scan(&cariPlat)

		switch search {
		case "sequential":
			indeks = -1

			for i := 0; i < *terisiKendaraan; i++ {
				if (kendaraan)[i].platNo == cariPlat {
					indeks = i
					break
				}
			}

			if indeks != -1 {
				fmt.Printf("ID: K%04d, ID Pemilik: P%04d, No Plat: %s, Jenis: %s, Merek: %s, Keluaran: %d\n", (*kendaraan)[indeks].idKendaraan, (*kendaraan)[indeks].pemilikID, (*kendaraan)[indeks].platNo, (*kendaraan)[indeks].jenis, (*kendaraan)[indeks].merek, (*kendaraan)[indeks].tahunProduksi)
			} else {
				fmt.Println("Data Tidak Ditemukan")
			}

		case "binary":
			selectionSortBinary(kendaraan, *terisiKendaraan)
			low, high := 0, *terisiKendaraan-1
			indeks = -1

			for low <= high {
				mid := (low + high) / 2
				if (*kendaraan)[mid].platNo == cariPlat {
					indeks = mid
					break
				} else if (*kendaraan)[mid].platNo < cariPlat {
					low = mid + 1
				} else {
					high = mid - 1
				}
			}

			if indeks != -1 {
				fmt.Printf("ID: K%04d, ID Pemilik: P%04d, No Plat: %s, Jenis: %s, Merek: %s, Keluaran: %d\n", (*kendaraan)[indeks].idKendaraan, (*kendaraan)[indeks].pemilikID, (*kendaraan)[indeks].platNo, (*kendaraan)[indeks].jenis, (*kendaraan)[indeks].merek, (*kendaraan)[indeks].tahunProduksi)
			} else {
				fmt.Println("Data Tidak Ditemukan")
			}
		}

		fmt.Print("\n\nApakah ada yang ingin dicari lagi (ya/tidak): ")
		fmt.Scan(&keterangan)
		for keterangan != "ya" && keterangan != "tidak" {
			fmt.Println("Input Tidak Valid")
			fmt.Print("Masukkan inputan yang benar!!! (ya/tidak): ")
			fmt.Scan(&keterangan)
		}

		switch keterangan {
		case "ya":
			fmt.Println("===========================================================================")
		case "tidak":
			fmt.Print("\n\n\n")
			lanjut = false
		}
	}

}

func selection(kendaraan *dataKendaraan, terisiKendaraan int) {
	var simpen detailKendaraan
	var indeks int

	for i := 0; i < terisiKendaraan; i++ {
		indeks = i
		for j := i + 1; j < terisiKendaraan; j++ {
			if (*kendaraan)[j].tahunProduksi > (*kendaraan)[indeks].tahunProduksi {
				indeks = j
			}
		}

		simpen = (*kendaraan)[i]
		(*kendaraan)[i] = (*kendaraan)[indeks]
		(*kendaraan)[indeks] = simpen
	}
}

func kendaraanServisTerakhir(kendaraanID int, riwayat dataRiwayat, terisiRiwayat int) int {
	for i := 0; i < terisiRiwayat; i++ {
		if riwayat[i].kendaraanID == kendaraanID {
			return i
		}
	}

	return 1000
}

func insertionSort(kendaraan *dataKendaraan, riwayat *dataRiwayat, terisiKendaraan int, terisiRiwayat int) {
	var simpenKendaraan detailKendaraan
	var simpenRiwayat detailRiwayat
	var j, indeks int

	for i := 1; i < terisiRiwayat; i++ {
		simpenRiwayat = (*riwayat)[i]
		j = i - 1
		for j >= 0 && ((*riwayat)[j].tahun < simpenRiwayat.tahun || ((*riwayat)[j].tahun == simpenRiwayat.tahun && (*riwayat)[j].bulan < simpenRiwayat.bulan) || (((*riwayat)[j].tahun == simpenRiwayat.tahun && (*riwayat)[j].bulan == simpenRiwayat.bulan) && (*riwayat)[j].tanggal < simpenRiwayat.tanggal)) {
			(*riwayat)[j+1] = (*riwayat)[j]
			j--
		}
		(*riwayat)[j+1] = simpenRiwayat
	}

	for i := 0; i < terisiKendaraan; i++ {
		indeks = i
		for j := i + 1; j < terisiKendaraan; j++ {
			if kendaraanServisTerakhir((*kendaraan)[j].idKendaraan, *riwayat, terisiRiwayat) < kendaraanServisTerakhir((*kendaraan)[indeks].idKendaraan, *riwayat, terisiRiwayat) {
				indeks = j
			}
		}

		simpenKendaraan = (*kendaraan)[i]
		(*kendaraan)[i] = (*kendaraan)[indeks]
		(*kendaraan)[indeks] = simpenKendaraan
	}
}

func urutkanData(kendaraan *dataKendaraan, riwayat *dataRiwayat, terisiKendaraan int, terisiRiwayat int) {
	var berdasar string

	fmt.Print("\nUrutkan data berdasarkan (tahunProduksi/servisTerakhir): ")
	fmt.Scan(&berdasar)

	for berdasar != "tahunProduksi" && berdasar != "servisTerakhir" {
		fmt.Println("Input Tidak Valid")
		fmt.Print("Masukkan inputan yang benar!!! (tahunProduksi/servisTerakhir): ")
		fmt.Scan(&berdasar)
	}

	switch berdasar {
	case "tahunProduksi":
		selection(kendaraan, terisiKendaraan)
		fmt.Print("\n\n")
		for i := 0; i < terisiKendaraan; i++ {
			fmt.Printf("%d. ID: K%04d, ID Pemilik: P%04d, No Plat: %s, Jenis: %s, Merek: %s, Keluaran: %d\n", i+1, (*kendaraan)[i].idKendaraan, (*kendaraan)[i].pemilikID, (*kendaraan)[i].platNo, (*kendaraan)[i].jenis, (*kendaraan)[i].merek, (*kendaraan)[i].tahunProduksi)
		}

	case "servisTerakhir":
		insertionSort(kendaraan, riwayat, terisiKendaraan, terisiRiwayat)
		fmt.Print("\n\n")
		for i := 0; i < terisiKendaraan; i++ {
			fmt.Printf("%d. ID: K%04d, ID Pemilik: P%04d, No Plat: %s, Jenis: %s, Merek: %s, Keluaran: %d\n", i+1, (*kendaraan)[i].idKendaraan, (*kendaraan)[i].pemilikID, (*kendaraan)[i].platNo, (*kendaraan)[i].jenis, (*kendaraan)[i].merek, (*kendaraan)[i].tahunProduksi)
		}
		fmt.Print("\n\n")
		for i := 0; i < terisiRiwayat; i++ {
			fmt.Printf("%d. ID: R%04d, ID Kendaraan: K%04d, Kategori Kerusakan: [%d], Tanggal Servis: %02d/%02d/%04d\n", i+1, riwayat[i].idRiwayat, riwayat[i].kendaraanID, riwayat[i].kategori, riwayat[i].tanggal, riwayat[i].bulan, riwayat[i].tahun)
		}
	}
	fmt.Print("\n\n\n")
}

func tampilkanStatistik(riwayat *dataRiwayat, terisiRiwayat int) {
	var perBulan [12]int
	var terbanyak, kategori int
	namaBulan := [12]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}

	for i := 0; i < terisiRiwayat; i++ {
		bulan := (*riwayat)[i].bulan
		if bulan >= 1 && bulan <= 12 {
			perBulan[bulan-1]++
		}
	}

	fmt.Println("\nStatistik Servis per Bulan:")
	for i := 0; i < 12; i++ {
		fmt.Printf("%s: %d servis\n", namaBulan[i], perBulan[i])
	}

	for i := 1; i <= 4; i++ {
		banyak := 0
		for j := 0; j < terisiRiwayat; j++ {
			if (*riwayat)[j].kategori == i {
				banyak++
			}
		}
		if i == 1 {
			terbanyak = banyak
		} else {
			if terbanyak < banyak {
				terbanyak = banyak
			}
		}
	}

	for i := 1; i <= 4; i++ {
		banyak := 0
		kategori = i
		for j := 0; j < terisiRiwayat; j++ {
			if (*riwayat)[j].kategori == i {
				banyak++
			}
		}
		if terbanyak == banyak {
			switch kategori {
			case 1:
				fmt.Println("Kategori kerusakan paling sering muncul: Ringan")
			case 2:
				fmt.Println("Kategori kerusakan paling sering muncul: Tune Up")
			case 3:
				fmt.Println("Kategori kerusakan paling sering muncul: Besar")
			case 4:
				fmt.Println("Kategori kerusakan paling sering muncul: Khusus")
			}
		}
	}

	fmt.Print("\n\n\n")
}

func main() {
	var pemilik dataPemilik
	var kendaraan dataKendaraan
	var riwayat dataRiwayat
	var n, terisiPemilik, terisiKendaraan, terisiRiwayat, idTerisiPemilik, idTerisiKendaraan, idTerisiRiwayat int

	for {
		instruksi()
		fmt.Scan(&n)

		if n == -1 {
			break
		}

		switch n {
		case 1:
			tambahData(&pemilik, &kendaraan, &terisiPemilik, &terisiKendaraan, &idTerisiPemilik, &idTerisiKendaraan)
		case 2:
			ubahData(&pemilik, &kendaraan, terisiPemilik, terisiKendaraan)
		case 3:
			hapusData(&pemilik, &kendaraan, &riwayat, &terisiPemilik, &terisiKendaraan, &terisiRiwayat)
		case 4:
			catatServis(pemilik, kendaraan, &riwayat, terisiPemilik, terisiKendaraan, &terisiRiwayat, &idTerisiRiwayat)
		case 5:
			cariData(&kendaraan, &terisiKendaraan)
		case 6:
			urutkanData(&kendaraan, &riwayat, terisiKendaraan, terisiRiwayat)
		case 7:
			dataSaatIni(pemilik, kendaraan, riwayat, terisiPemilik, terisiKendaraan, terisiRiwayat)
		case 8:
			tampilkanStatistik(&riwayat, terisiRiwayat)
		default:
			fmt.Println("Pilihan tidak valid, coba lagi.")
		}
	}
}
