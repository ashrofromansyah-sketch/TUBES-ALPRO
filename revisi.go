package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

type Jadwal struct {
	ID         int
	MataKuliah string
	Dosen      string
	Ruangan    string
	JamMulai   string
	JamSelesai string
	Hari       string
}

var daftarJadwal []Jadwal
var nextID = 1
var scanner = bufio.NewScanner(os.Stdin)

func parseJam(jamStr string) time.Time {
	t, _ := time.Parse("15:04", jamStr)
	return t
}

func isValidHari(hari string) bool {
	h := strings.ToLower(strings.TrimSpace(hari))
	return h == "senin" || h == "selasa" || h == "rabu" || h == "kamis" || h == "jumat"
}

func isValidJam(jam string) bool {
	j := strings.TrimSpace(jam)
	if len(j) != 5 || j[2] != ':' {
		return false
	}
	for i := 0; i < len(j); i++ {
		if i == 2 {
			continue
		}
		if j[i] < '0' || j[i] > '9' {
			return false
		}
	}
	hour := int(j[0]-'0')*10 + int(j[1]-'0')
	min := int(j[3]-'0')*10 + int(j[4]-'0')
	return hour >= 0 && hour <= 23 && min >= 0 && min <= 59
}

func isValidRuangan(ruangan string) bool {
	r := strings.TrimSpace(ruangan)
	if len(r) < 3 || len(r) > 10 {
		return false
	}
	for i := 0; i < len(r); i++ {
		ch := r[i]
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '.' || ch == '-') {
			return false
		}
	}
	return true
}

func readInput(prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func tambahJadwal() {
	fmt.Println("\n--- TAMBAH JADWAL BARU ---")

	mk := readInput("Nama Mata Kuliah: ")
	if mk == "" {
		fmt.Println("Gagal: Nama Mata Kuliah tidak boleh kosong!")
		return
	}

	dos := readInput("Nama Dosen: ")
	if dos == "" {
		fmt.Println("Gagal: Nama Dosen tidak boleh kosong!")
		return
	}

	har := readInput("Hari (Senin - Jumat): ")
	if !isValidHari(har) {
		fmt.Println("Gagal: Input hari tidak valid!")
		return
	}
	har = strings.Title(strings.ToLower(har))

	mulai := readInput("Jam Mulai (HH:MM): ")
	if !isValidJam(mulai) {
		fmt.Println("Gagal: Format jam mulai salah!")
		return
	}

	selesai := readInput("Jam Selesai (HH:MM): ")
	if !isValidJam(selesai) {
		fmt.Println("Gagal: Format jam selesai salah!")
		return
	}

	if !parseJam(selesai).After(parseJam(mulai)) {
		fmt.Println("Gagal: Jam selesai harus lebih lambat dari jam mulai!")
		return
	}

	rug := readInput("Ruangan (Contoh: 1.07, R-302, LAB-01): ")
	if !isValidRuangan(rug) {
		fmt.Println("Gagal: Format ruangan tidak valid!")
		return
	}
	rug = strings.ToUpper(rug)

	for i := 0; i < len(daftarJadwal); i++ {
		j := daftarJadwal[i]
		if j.Hari == har && j.Ruangan == rug {
			m1, s1 := parseJam(j.JamMulai), parseJam(j.JamSelesai)
			m2, s2 := parseJam(mulai), parseJam(selesai)
			if (m2.Before(s1) && m2.After(m1)) || (s2.Before(s1) && s2.After(m1)) || m2.Equal(m1) {
				fmt.Printf("\nGagal: Bentrok dengan jadwal ID [%d] (%s)!\n", j.ID, j.MataKuliah)
				return
			}
		}
	}

	daftarJadwal = append(daftarJadwal, Jadwal{
		ID: nextID, MataKuliah: mk, Dosen: dos,
		Ruangan: rug, Hari: har, JamMulai: mulai, JamSelesai: selesai,
	})
	nextID++
	fmt.Println("\nJadwal berhasil ditambahkan!")
}

func tampilkanSemua() {
	if len(daftarJadwal) == 0 {
		fmt.Println("\nBelum ada jadwal.")
		return
	}
	fmt.Println("\n=================================== DAFTAR JADWAL ===================================")
	fmt.Printf("%-4s | %-20s | %-20s | %-10s | %-8s | %-11s\n", "ID", "Mata Kuliah", "Dosen", "Hari", "Ruangan", "Waktu")
	fmt.Println("-------------------------------------------------------------------------------------")
	for i := 0; i < len(daftarJadwal); i++ {
		j := daftarJadwal[i]
		fmt.Printf("%-4d | %-20s | %-20s | %-10s | %-8s | %s - %s\n",
			j.ID, j.MataKuliah, j.Dosen, j.Hari, j.Ruangan, j.JamMulai, j.JamSelesai)
	}
}

func ubahJadwal() {
	tampilkanSemua()
	if len(daftarJadwal) == 0 {
		return
	}

	idStr := readInput("\nMasukkan ID Jadwal yang ingin diubah: ")
	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	if err != nil {
		fmt.Println("Input ID harus berupa angka!")
		return
	}

	idx := -1
	for i := 0; i < len(daftarJadwal); i++ {
		if daftarJadwal[i].ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		fmt.Println("ID Jadwal tidak ditemukan.")
		return
	}

	fmt.Println("\n--- Masukkan Data Baru ---")
	mk := readInput("Nama Mata Kuliah Baru: ")
	dos := readInput("Nama Dosen Baru: ")
	har := readInput("Hari Baru (Senin - Jumat): ")
	mulai := readInput("Jam Mulai Baru (HH:MM): ")
	selesai := readInput("Jam Selesai Baru (HH:MM): ")
	rug := readInput("Ruangan Baru: ")

	if mk == "" || dos == "" || !isValidHari(har) || !isValidJam(mulai) || !isValidJam(selesai) || !isValidRuangan(rug) {
		fmt.Println("Gagal: Ada input data baru yang tidak valid!")
		return
	}

	har = strings.Title(strings.ToLower(har))
	rug = strings.ToUpper(rug)

	daftarJadwal[idx] = Jadwal{
		ID: id, MataKuliah: mk, Dosen: dos,
		Ruangan: rug, Hari: har, JamMulai: mulai, JamSelesai: selesai,
	}
	fmt.Println("\nJadwal berhasil diperbarui!")
}

func hapusJadwal() {
	tampilkanSemua()
	if len(daftarJadwal) == 0 {
		return
	}

	idStr := readInput("\nMasukkan ID Jadwal yang ingin dihapus: ")
	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	if err != nil {
		fmt.Println("Input ID harus berupa angka!")
		return
	}

	for i := 0; i < len(daftarJadwal); i++ {
		if daftarJadwal[i].ID == id {
			daftarJadwal = append(daftarJadwal[:i], daftarJadwal[i+1:]...)
			fmt.Println("\nJadwal berhasil dihapus!")
			return
		}
	}
	fmt.Println("ID Jadwal tidak ditemukan.")
}

func sequentialSearchMatkul() {
	kw := readInput("Masukkan Nama Mata Kuliah yang dicari: ")
	if kw == "" || dosen == "" {

		fmt.Println("Kata kunci tidak boleh kosong dan dosen tidak boleh kosong")
		return
	}
	fmt.Println("\n--- Hasil Pencarian (Sequential Search) ---")
	found := false
	for i := 0; i < len(daftarJadwal); i++ {
		j := daftarJadwal[i]
		if strings.Contains(strings.ToLower(j.MataKuliah), strings.ToLower(kw)) {

	match := strings.Contains(strings.ToLower(j.Dosen), strings.ToLower(dosen))
	matchmatakuliah := strings.Contains(strings.ToLower(j.MataKuliah), strings.ToLower(kw))

			
		}
			fmt.Printf("[%d] %s - %s (%s, %s-%s) di %s\n",
				j.ID, j.MataKuliah, j.Dosen, j.Hari, j.JamMulai, j.JamSelesai, j.Ruangan)
			found = true
		}
	}
	if !found {
		fmt.Println("Data tidak ditemukan.")
	}


func binarySearchDosen() {
	kw := readInput("Masukkan Nama Dosen (eksak): ")
	if kw == "" {
		fmt.Println("Kata kunci tidak boleh kosong.")
		return
	}

	for i := 1; i < len(daftarJadwal); i++ {
		key := daftarJadwal[i]
		j := i - 1
		for j >= 0 && strings.ToLower(daftarJadwal[j].Dosen) > strings.ToLower(key.Dosen) {
			daftarJadwal[j+1] = daftarJadwal[j]
			j--
		}
		daftarJadwal[j+1] = key
	}

	low, high, foundIndex := 0, len(daftarJadwal)-1, -1
	kw = strings.ToLower(kw)
	for low <= high {
		mid := (low + high) / 2
		dosenMid := strings.ToLower(daftarJadwal[mid].Dosen)
		if dosenMid == kw {
			foundIndex = mid
			break
		} else if dosenMid < kw {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	fmt.Println("\n--- Hasil Pencarian (Binary Search) ---")
	if foundIndex != -1 {
		start := foundIndex
		for start > 0 && strings.ToLower(daftarJadwal[start-1].Dosen) == kw {
			start--
		}
		for i := start; i < len(daftarJadwal) && strings.ToLower(daftarJadwal[i].Dosen) == kw; i++ {
			j := daftarJadwal[i]
			fmt.Printf("[%d] %s - %s (%s, %s)\n", j.ID, j.Dosen, j.MataKuliah, j.Hari, j.JamMulai)
		}
	} else {
		fmt.Println("Data dosen tidak ditemukan.")
	}
}

func selectionSortJamMulai() {
	n := len(daftarJadwal)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if parseJam(daftarJadwal[j].JamMulai).Before(parseJam(daftarJadwal[minIdx].JamMulai)) {
				minIdx = j
			}
		}
		daftarJadwal[i], daftarJadwal[minIdx] = daftarJadwal[minIdx], daftarJadwal[i]
	}
	fmt.Println("\nDiurutkan dengan Selection Sort!")
	tampilkanSemua()
}

func insertionSortJamMulai() {
	n := len(daftarJadwal)
	for i := 1; i < n; i++ {
		key := daftarJadwal[i]
		j := i - 1
		for j >= 0 && parseJam(daftarJadwal[j].JamMulai).After(parseJam(key.JamMulai)) {
			daftarJadwal[j+1] = daftarJadwal[j]
			j--
		}
		daftarJadwal[j+1] = key
	}
	fmt.Println("\nDiurutkan dengan Insertion Sort!")
	tampilkanSemua()
}

func tampilkanStatistik() {
	hariTarget := readInput("Masukkan hari untuk cek sisa slot (contoh: Senin): ")
	if !isValidHari(hariTarget) {
		fmt.Println("Hari tidak valid!")
		return
	}
	hariTarget = strings.Title(strings.ToLower(hariTarget))

	totalDurasi := 0
	jumlahHariIni := 0
	for i := 0; i < len(daftarJadwal); i++ {
		j := daftarJadwal[i]
		m := parseJam(j.JamMulai)
		s := parseJam(j.JamSelesai)
		totalDurasi += int(s.Sub(m).Minutes())
		if j.Hari == hariTarget {
			jumlahHariIni++
		}
	}

	kuota := 4
	sisa := kuota - jumlahHariIni
	if sisa < 0 {
		sisa = 0
	}

	fmt.Println("\n================ STATISTIK JADWAL ================")
	fmt.Printf("Total Jam Kuliah per Minggu : %.2f Jam\n", float64(totalDurasi)/60.0)
	fmt.Printf("Jumlah Matkul hari %s       : %d\n", hariTarget, jumlahHariIni)
	fmt.Printf("Sisa slot hari %s           : %d (dari kapasitas %d)\n", hariTarget, sisa, kuota)
	fmt.Println("==================================================")
}

func main() {
	daftarJadwal = append(daftarJadwal, Jadwal{ID: nextID, MataKuliah: "Algoritma 2", Dosen: "Dr. Budi", Ruangan: "LAB-01", Hari: "Senin", JamMulai: "08:00", JamSelesai: "10:30"})
	nextID++
	daftarJadwal = append(daftarJadwal, Jadwal{ID: nextID, MataKuliah: "Struktur Data", Dosen: "Amir M.Kom", Ruangan: "R-302", Hari: "Selasa", JamMulai: "13:00", JamSelesai: "15:00"})
	nextID++

	for {
		fmt.Println("\n=== MENU UTAMA JADWALKU ===")
		fmt.Println("1. Tambah Jadwal")
		fmt.Println("2. Tampilkan Semua Jadwal")
		fmt.Println("3. Ubah Jadwal")
		fmt.Println("4. Hapus Jadwal")
		fmt.Println("5. Cari Jadwal (Mata Kuliah - Sequential)")
		fmt.Println("6. Cari Jadwal (Dosen - Binary Search)")
		fmt.Println("7. Urutkan (Selection Sort)")
		fmt.Println("8. Urutkan (Insertion Sort)")
		fmt.Println("9. Statistik Kuliah")
		fmt.Println("0. Keluar")

		pilihan := readInput("Pilih menu: ")
		switch pilihan {
		case "1":
			tambahJadwal()
		case "2":
			tampilkanSemua()
		case "3":
			ubahJadwal()
		case "4":
			hapusJadwal()
		case "5":
			sequentialSearchMatkul()
		case "6":
			binarySearchDosen()
		case "7":
			selectionSortJamMulai()
		case "8":
			insertionSortJamMulai()
		case "9":
			tampilkanStatistik()
		case "0", "":
			fmt.Println("Terima kasih telah menggunakan JadwalKu!")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}
