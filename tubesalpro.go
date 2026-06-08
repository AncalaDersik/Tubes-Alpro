package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	MAX_LAPANGAN = 20
	MAX_PENYEWA  = 50
	MAX_TRANS    = 500
	MAX_JAM      = 15 // 08:00 - 22:00
)

type Lapangan struct {
	ID        int
	Nama      string
	HargaSewa int
	Status    string
}

type Penyewa struct {
	ID      int
	Nama    string
	Telepon string
}

type Transaksi struct {
	IDTransaksi int
	IDPenyewa   int
	IDLapangan  int
	Tanggal     string
	JamMulai    int
	JamSelesai  int
	TotalBayar  int
	Status      string
}

type SlotJadwal struct {
	Status      string
	IDTransaksi int
}

var (
	dataLapangan [MAX_LAPANGAN]Lapangan
	dataPenyewa  [MAX_PENYEWA]Penyewa
	dataTrans    [MAX_TRANS]Transaksi
	dataJadwal   [MAX_LAPANGAN][MAX_JAM]SlotJadwal

	jmlLapangan int
	jmlPenyewa  int
	jmlTrans    int

	reader = bufio.NewReader(os.Stdin)
)

func main() {
	inisialisasiJadwal()
	menuUtama()
}

func inputString(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func inputInt(prompt string) int {
	for {
		s := inputString(prompt)
		n, err := strconv.Atoi(s)
		if err == nil {
			return n
		}
		fmt.Println("Input harus angka.")
	}
}

func inisialisasiJadwal() {
	for i := 0; i < MAX_LAPANGAN; i++ {
		for j := 0; j < MAX_JAM; j++ {
			dataJadwal[i][j].Status = "Kosong"
		}
	}
}

func menuUtama() {
	for {
		fmt.Println("\n+++ FUTSAL-BOOK +++")
		fmt.Println("1. Kelola Data Lapangan")
		fmt.Println("2. Kelola Data Penyewa")
		fmt.Println("3. Transaksi Penyewaan")
		fmt.Println("4. Pencarian Penyewa")
		fmt.Println("5. Pengurutan")
		fmt.Println("6. Statistik")
		fmt.Println("7. Keluar")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			menuLapangan()
		case 2:
			menuPenyewa()
		case 3:
			menuTransaksi()
		case 4:
			menuPencarian()
		case 5:
			menuPengurutan()
		case 6:
			menuStatistik()
		case 7:
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuLapangan() {
	for {
		fmt.Println("\n--- Kelola Data Lapangan ---")
		fmt.Println("1. Tambah")
		fmt.Println("2. Ubah")
		fmt.Println("3. Hapus")
		fmt.Println("4. Tampil")
		fmt.Println("5. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			tambahLapangan()
		case 2:
			ubahLapangan()
		case 3:
			hapusLapangan()
		case 4:
			tampilLapangan()
		case 5:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuPenyewa() {
	for {
		fmt.Println("\n--- Kelola Data Penyewa ---")
		fmt.Println("1. Tambah")
		fmt.Println("2. Ubah")
		fmt.Println("3. Hapus")
		fmt.Println("4. Tampil")
		fmt.Println("5. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			tambahPenyewa()
		case 2:
			ubahPenyewa()
		case 3:
			hapusPenyewa()
		case 4:
			tampilPenyewa()
		case 5:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuTransaksi() {
	for {
		fmt.Println("\n--- Transaksi Penyewaan ---")
		fmt.Println("1. Tambah Transaksi")
		fmt.Println("2. Tampil Jadwal")
		fmt.Println("3. Tampil Jadwal Kosong")
		fmt.Println("4. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			tambahTransaksi()
		case 2:
			tampilJadwal()
		case 3:
			tampilJadwalKosong()
		case 4:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuPencarian() {
	for {
		fmt.Println("\n--- Pencarian Penyewa ---")
		fmt.Println("1. Sequential Search Nama")
		fmt.Println("2. Binary Search Telepon")
		fmt.Println("3. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			nama := inputString("Masukkan nama: ")
			idx := sequentialSearchNama(nama)
			tampilHasilPenyewa(idx)
		case 2:
			urutPenyewaTelepon()
			telp := inputString("Masukkan telepon: ")
			idx := binarySearchTelepon(telp)
			tampilHasilPenyewa(idx)
		case 3:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuPengurutan() {
	for {
		fmt.Println("\n--- Pengurutan ---")
		fmt.Println("1. Sort Lapangan berdasarkan Harga")
		fmt.Println("2. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			insertionSortLapanganByHarga()
			tampilLapangan()
		case 2:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func menuStatistik() {
	for {
		fmt.Println("\n--- Statistik ---")
		fmt.Println("1. Total Pendapatan Hari Ini")
		fmt.Println("2. Jam Paling Sering Dipesan")
		fmt.Println("3. Kembali")

		pilihan := inputInt("Pilih: ")
		switch pilihan {
		case 1:
			fmt.Println("Total pendapatan hari ini:", statistikPendapatanHariIni())
		case 2:
			jam, jumlah := statistikJamPalingSering()
			if jumlah == 0 {
				fmt.Println("Belum ada transaksi.")
			} else {
				fmt.Printf("Jam paling sering dipesan: %02d:00 (%d kali)\n", jam, jumlah)
			}
		case 3:
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func nextIDLapangan() int  { return jmlLapangan + 1 }
func nextIDPenyewa() int   { return jmlPenyewa + 1 }
func nextIDTransaksi() int { return jmlTrans + 1 }

func tambahLapangan() {
	if jmlLapangan >= MAX_LAPANGAN {
		fmt.Println("Data lapangan penuh.")
		return
	}
	nama := inputString("Nama lapangan: ")
	harga := inputInt("Harga sewa per jam: ")
	status := inputString("Status (Aktif/Perbaikan/Nonaktif): ")

	dataLapangan[jmlLapangan] = Lapangan{
		ID:        nextIDLapangan(),
		Nama:      nama,
		HargaSewa: harga,
		Status:    status,
	}
	jmlLapangan++
	fmt.Println("Lapangan berhasil ditambah.")
}

func ubahLapangan() {
	tampilLapangan()
	id := inputInt("Masukkan ID lapangan yang diubah: ")
	idx := cariLapanganByID(id)
	if idx < 0 {
		fmt.Println("Lapangan tidak ditemukan.")
		return
	}
	dataLapangan[idx].Nama = inputString("Nama baru: ")
	dataLapangan[idx].HargaSewa = inputInt("Harga sewa baru: ")
	dataLapangan[idx].Status = inputString("Status baru: ")
	fmt.Println("Lapangan berhasil diubah.")
}

func hapusLapangan() {
	tampilLapangan()
	id := inputInt("Masukkan ID lapangan yang dihapus: ")
	idx := cariLapanganByID(id)
	if idx < 0 {
		fmt.Println("Lapangan tidak ditemukan.")
		return
	}
	for i := idx; i < jmlLapangan-1; i++ {
		dataLapangan[i] = dataLapangan[i+1]
	}
	jmlLapangan--
	fmt.Println("Lapangan berhasil dihapus.")
}

func tampilLapangan() {
	if jmlLapangan == 0 {
		fmt.Println("Belum ada data lapangan.")
		return
	}

	fmt.Println("+----+----------------------+------------+------------+")
	fmt.Println("| ID | Nama                 | Harga/Jam  | Status     |")
	fmt.Println("+----+----------------------+------------+------------+")
	for i := 0; i < jmlLapangan; i++ {
		fmt.Printf("| %-2d | %-20s | %-10d | %-10s |\n",
			dataLapangan[i].ID,
			dataLapangan[i].Nama,
			dataLapangan[i].HargaSewa,
			dataLapangan[i].Status)
	}
	fmt.Println("+----+----------------------+------------+------------+")
}

func tambahPenyewa() {
	if jmlPenyewa >= MAX_PENYEWA {
		fmt.Println("Data penyewa penuh.")
		return
	}
	nama := inputString("Nama penyewa: ")
	telp := inputString("Telepon: ")

	dataPenyewa[jmlPenyewa] = Penyewa{
		ID:      nextIDPenyewa(),
		Nama:    nama,
		Telepon: telp,
	}
	jmlPenyewa++
	fmt.Println("Penyewa berhasil ditambah.")
}

func ubahPenyewa() {
	tampilPenyewa()
	id := inputInt("Masukkan ID penyewa yang diubah: ")
	idx := cariPenyewaByID(id)
	if idx < 0 {
		fmt.Println("Penyewa tidak ditemukan.")
		return
	}
	dataPenyewa[idx].Nama = inputString("Nama baru: ")
	dataPenyewa[idx].Telepon = inputString("Telepon baru: ")
	fmt.Println("Penyewa berhasil diubah.")
}

func hapusPenyewa() {
	tampilPenyewa()
	id := inputInt("Masukkan ID penyewa yang dihapus: ")
	idx := cariPenyewaByID(id)
	if idx < 0 {
		fmt.Println("Penyewa tidak ditemukan.")
		return
	}
	for i := idx; i < jmlPenyewa-1; i++ {
		dataPenyewa[i] = dataPenyewa[i+1]
	}
	jmlPenyewa--
	fmt.Println("Penyewa berhasil dihapus.")
}

func tampilPenyewa() {
	if jmlPenyewa == 0 {
		fmt.Println("Belum ada data penyewa.")
		return
	}

	fmt.Println("+----+----------------------+----------------+")
	fmt.Println("| ID | Nama                 | Telepon        |")
	fmt.Println("+----+----------------------+----------------+")
	for i := 0; i < jmlPenyewa; i++ {
		fmt.Printf("| %-2d | %-20s | %-14s |\n",
			dataPenyewa[i].ID,
			dataPenyewa[i].Nama,
			dataPenyewa[i].Telepon)
	}
	fmt.Println("+----+----------------------+----------------+")
}

func tambahTransaksi() {
	if jmlLapangan == 0 || jmlPenyewa == 0 {
		fmt.Println("Data lapangan atau penyewa masih kosong.")
		return
	}

	tampilLapangan()
	idLap := inputInt("Pilih ID lapangan: ")
	idxLap := cariLapanganByID(idLap)
	if idxLap < 0 {
		fmt.Println("Lapangan tidak ditemukan.")
		return
	}
	if strings.ToLower(dataLapangan[idxLap].Status) != "aktif" {
		fmt.Println("Lapangan tidak aktif.")
		return
	}

	tampilPenyewa()
	idPen := inputInt("Pilih ID penyewa: ")
	idxPen := cariPenyewaByID(idPen)
	if idxPen < 0 {
		fmt.Println("Penyewa tidak ditemukan.")
		return
	}

	fmt.Println("\nJadwal lapangan hari ini:")
	tampilJadwalLapanganHariIni(idLap)

	jamMulai := inputInt("Masukkan jam mulai (08-21): ")
	jamSelesai := inputInt("Masukkan jam selesai (09-22): ")

	if jamMulai < 8 || jamMulai > 21 {
		fmt.Println("Jam mulai tidak valid.")
		return
	}
	if jamSelesai <= jamMulai || jamSelesai > 22 {
		fmt.Println("Jam selesai tidak valid.")
		return
	}

	durasi := jamSelesai - jamMulai
	if !slotTersediaHariIni(idLap, jamMulai, jamSelesai) {
		fmt.Println("Slot sudah dipesan.")
		return
	}

	total := dataLapangan[idxLap].HargaSewa * durasi

	dataTrans[jmlTrans] = Transaksi{
		IDTransaksi: nextIDTransaksi(),
		IDPenyewa:   idPen,
		IDLapangan:  idLap,
		Tanggal:     time.Now().Format("2006-01-02"),
		JamMulai:    jamMulai,
		JamSelesai:  jamSelesai,
		TotalBayar:  total,
		Status:      "Dipesan",
	}
	jmlTrans++

	sinkronJadwalHariIni(idLap, jamMulai, jamSelesai, dataTrans[jmlTrans-1].IDTransaksi)

	fmt.Println("Transaksi berhasil.")
	fmt.Println("Total pembayaran:", total)
}

func tampilJadwal() {
	if jmlLapangan == 0 {
		fmt.Println("Belum ada data lapangan.")
		return
	}
	tampilLapangan()
	idLap := inputInt("Pilih ID lapangan untuk ditampilkan: ")
	idxLap := cariLapanganByID(idLap)
	if idxLap < 0 {
		fmt.Println("Lapangan tidak ditemukan.")
		return
	}
	tampilJadwalLapanganHariIni(idLap)
}

func tampilJadwalLapanganHariIni(idLap int) {
	fmt.Printf("\n=== Jadwal Lapangan %s Hari Ini ===\n", dataLapangan[idLap-1].Nama)
	fmt.Println("+------------+----------+")
	fmt.Println("| Jam        | Status   |")
	fmt.Println("+------------+----------+")
	for j := 0; j < MAX_JAM; j++ {
		jam := 8 + j
		status := dataJadwal[idLap-1][j].Status
		fmt.Printf("| %02d:00-%02d:00 | %-8s |\n", jam, jam+1, status)
	}
	fmt.Println("+------------+----------+")
}

func tampilJadwalKosong() {
	if jmlLapangan == 0 {
		fmt.Println("Belum ada data lapangan.")
		return
	}
	tampilLapangan()
	idLap := inputInt("Pilih ID lapangan: ")
	idxLap := cariLapanganByID(idLap)
	if idxLap < 0 {
		fmt.Println("Lapangan tidak ditemukan.")
		return
	}

	fmt.Printf("\n=== Jadwal Kosong Lapangan %s Hari Ini ===\n", dataLapangan[idxLap].Nama)
	fmt.Println("+------------+----------+")
	fmt.Println("| Jam        | Status   |")
	fmt.Println("+------------+----------+")
	for j := 0; j < MAX_JAM; j++ {
		if dataJadwal[idLap-1][j].Status == "Kosong" {
			jam := 8 + j
			fmt.Printf("| %02d:00-%02d:00 | %-8s |\n", jam, jam+1, "Kosong")
		}
	}
	fmt.Println("+------------+----------+")
}

func slotTersediaHariIni(idLap, jamMulai, jamSelesai int) bool {
	for j := jamMulai; j < jamSelesai; j++ {
		idxJam := j - 8
		if idxJam < 0 || idxJam >= MAX_JAM {
			return false
		}
		if dataJadwal[idLap-1][idxJam].Status == "Dipesan" {
			return false
		}
	}
	return true
}

func sinkronJadwalHariIni(idLap, jamMulai, jamSelesai, idTrans int) {
	for j := jamMulai; j < jamSelesai; j++ {
		idxJam := j - 8
		dataJadwal[idLap-1][idxJam].Status = "Dipesan"
		dataJadwal[idLap-1][idxJam].IDTransaksi = idTrans
	}
}

func sequentialSearchNama(nama string) int {
	nama = strings.ToLower(nama)
	for i := 0; i < jmlPenyewa; i++ {
		if strings.ToLower(dataPenyewa[i].Nama) == nama {
			return i
		}
	}
	return -1
}

func urutPenyewaTelepon() {
	for i := 0; i < jmlPenyewa-1; i++ {
		pos := i
		for j := i + 1; j < jmlPenyewa; j++ {
			if dataPenyewa[j].Telepon < dataPenyewa[pos].Telepon {
				pos = j
			}
		}
		dataPenyewa[i], dataPenyewa[pos] = dataPenyewa[pos], dataPenyewa[i]
	}
}

func binarySearchTelepon(telp string) int {
	low, high := 0, jmlPenyewa-1
	for low <= high {
		mid := (low + high) / 2
		if dataPenyewa[mid].Telepon == telp {
			return mid
		} else if dataPenyewa[mid].Telepon < telp {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

func tampilHasilPenyewa(idx int) {
	if idx >= 0 {
		fmt.Printf("Ditemukan: %d | %s | %s\n", dataPenyewa[idx].ID, dataPenyewa[idx].Nama, dataPenyewa[idx].Telepon)
	} else {
		fmt.Println("Data tidak ditemukan.")
	}
}

func insertionSortLapanganByHarga() {
	for i := 1; i < jmlLapangan; i++ {
		temp := dataLapangan[i]
		j := i - 1
		for j >= 0 && dataLapangan[j].HargaSewa > temp.HargaSewa {
			dataLapangan[j+1] = dataLapangan[j]
			j--
		}
		dataLapangan[j+1] = temp
	}
}

func statistikPendapatanHariIni() int {
	total := 0
	for i := 0; i < jmlTrans; i++ {
		if dataTrans[i].Tanggal == time.Now().Format("2006-01-02") {
			total += dataTrans[i].TotalBayar
		}
	}
	return total
}

func statistikJamPalingSering() (int, int) {
	frek := make(map[int]int)
	for i := 0; i < jmlTrans; i++ {
		frek[dataTrans[i].JamMulai]++
	}
	maxJam, max := 0, 0
	for jam, jml := range frek {
		if jml > max {
			max = jml
			maxJam = jam
		}
	}
	return maxJam, max
}

func cariLapanganByID(id int) int {
	for i := 0; i < jmlLapangan; i++ {
		if dataLapangan[i].ID == id {
			return i
		}
	}
	return -1
}

func cariPenyewaByID(id int) int {
	for i := 0; i < jmlPenyewa; i++ {
		if dataPenyewa[i].ID == id {
			return i
		}
	}
	return -1
}
