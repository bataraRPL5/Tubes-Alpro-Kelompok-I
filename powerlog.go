package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Perangkat struct {
	ID int
	Nama string
	Ruangan string
	DayaWatt int
	DurasiJam float64
	KonsumsiEnergi float64
}

type PowerLog struct {
	PerangkatList []Perangkat
	NextID int
}

func NewPowerLog() *PowerLog {
	return &PowerLog{
		PerangkatList: []Perangkat{},
		NextID: 1,
	}
}

func hitungKonsumsi(dayaWatt int, durasiJam float64) float64 {
	return float64(dayaWatt) * durasiJam / 1000
}

func (pl *PowerLog) TambahPerangkat(nama, ruangan string, dayaWatt int, durasiJam float64) {
	perangkat := Perangkat{
		ID:           pl.NextID,
		Nama:         nama,
		Ruangan:      ruangan,
		DayaWatt:     dayaWatt,
		DurasiJam:    durasiJam,
		KonsumsiEnergi: hitungKonsumsi(dayaWatt, durasiJam),
	}
	pl.PerangkatList = append(pl.PerangkatList, perangkat)
	pl.NextID++
	fmt.Printf("✅ Perangkat '%s' berhasil ditambahkan!\n", nama)
}

func (pl *PowerLog) UbahPerangkat(id int, nama, ruangan string, dayaWatt int, durasiJam float64) bool {
	for i := range pl.PerangkatList {
		if pl.PerangkatList[i].ID == id {
			pl.PerangkatList[i].Nama = nama
			pl.PerangkatList[i].Ruangan = ruangan
			pl.PerangkatList[i].DayaWatt = dayaWatt
			pl.PerangkatList[i].DurasiJam = durasiJam
			pl.PerangkatList[i].KonsumsiEnergi = hitungKonsumsi(dayaWatt, durasiJam)
			fmt.Printf("✅ Perangkat dengan ID %d berhasil diubah!\n", id)
			return true
		}
	}
	fmt.Printf("❌ Perangkat dengan ID %d tidak ditemukan!\n", id)
	return false
}

func (pl *PowerLog) HapusPerangkat(id int) bool {
	for i, perangkat := range pl.PerangkatList {
		if perangkat.ID == id {
			pl.PerangkatList = append(pl.PerangkatList[:i], pl.PerangkatList[i+1:]...)
			fmt.Printf("✅ Perangkat dengan ID %d berhasil dihapus!\n", id)
			return true
		}
	}
	fmt.Printf("❌ Perangkat dengan ID %d tidak ditemukan!\n", id)
	return false
}

func (pl *PowerLog) SequentialSearch(nama string) []Perangkat {
	results := []Perangkat{}
	for _, perangkat := range pl.PerangkatList {
		if strings.Contains(strings.ToLower(perangkat.Nama), strings.ToLower(nama)) {
			results = append(results, perangkat)
		}
	}
	return results
}

func (pl *PowerLog) BinarySearch(nama string) *Perangkat {
	sortedList := make([]Perangkat, len(pl.PerangkatList))
	copy(sortedList, pl.PerangkatList)
	
	for i := 0; i < len(sortedList)-1; i++ {
		for j := i + 1; j < len(sortedList); j++ {
			if sortedList[i].Nama > sortedList[j].Nama {
				sortedList[i], sortedList[j] = sortedList[j], sortedList[i]
			}
		}
	}
	
	left, right := 0, len(sortedList)-1
	for left <= right {
		mid := (left + right) / 2
		if strings.EqualFold(sortedList[mid].Nama, nama) {
			return &sortedList[mid]
		} else if sortedList[mid].Nama < nama {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return nil
}

func (pl *PowerLog) SearchByRuangan(ruangan string) []Perangkat {
	results := []Perangkat{}
	for _, perangkat := range pl.PerangkatList {
		if strings.Contains(strings.ToLower(perangkat.Ruangan), strings.ToLower(ruangan)) {
			results = append(results, perangkat)
		}
	}
	return results
}

func (pl *PowerLog) SortByKonsumsiSelection(descending bool) {
	n := len(pl.PerangkatList)
	for i := 0; i < n-1; i++ {
		target := i
		for j := i + 1; j < n; j++ {
			if descending {
				if pl.PerangkatList[j].KonsumsiEnergi > pl.PerangkatList[target].KonsumsiEnergi {
					target = j
				}
			} else {
				if pl.PerangkatList[j].KonsumsiEnergi < pl.PerangkatList[target].KonsumsiEnergi {
					target = j
				}
			}
		}
		pl.PerangkatList[i], pl.PerangkatList[target] = pl.PerangkatList[target], pl.PerangkatList[i]
	}
	fmt.Println("✅ Data berhasil diurutkan berdasarkan konsumsi energi!")
}

func (pl *PowerLog) SortByNamaInsertion(descending bool) {
	n := len(pl.PerangkatList)
	for i := 1; i < n; i++ {
		key := pl.PerangkatList[i]
		j := i - 1
		
		if descending {
			for j >= 0 && pl.PerangkatList[j].Nama < key.Nama {
				pl.PerangkatList[j+1] = pl.PerangkatList[j]
				j--
			}
		} else {
			for j >= 0 && pl.PerangkatList[j].Nama > key.Nama {
				pl.PerangkatList[j+1] = pl.PerangkatList[j]
				j--
			}
		}
		pl.PerangkatList[j+1] = key
	}
	fmt.Println("✅ Data berhasil diurutkan berdasarkan nama!")
}

func (pl *PowerLog) TampilkanStatistik() {
	if len(pl.PerangkatList) == 0 {
		fmt.Println("📊 Belum ada data perangkat!")
		return
	}
	
	totalKonsumsi := 0.0
	for _, perangkat := range pl.PerangkatList {
		totalKonsumsi += perangkat.KonsumsiEnergi
	}
	
	pl.SortByKonsumsiSelection(true)
	
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📊 STATISTIK KONSUMSI LISTRIK HARIAN")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("🏠 Total konsumsi harian: %.2f kWh\n", totalKonsumsi)
	fmt.Printf("💡 Rata-rata konsumsi: %.2f kWh\n", totalKonsumsi/float64(len(pl.PerangkatList)))
	fmt.Printf("🔌 Jumlah perangkat: %d\n", len(pl.PerangkatList))
	
	fmt.Println("\n🔥 PERANGKAT PALING BOROS (Top 3):")
	tampil := 3
	if len(pl.PerangkatList) < 3 {
		tampil = len(pl.PerangkatList)
	}
	for i := 0; i < tampil; i++ {
		fmt.Printf("%d. %s - %.2f kWh/hari (Ruangan: %s)\n", 
			i+1, pl.PerangkatList[i].Nama, pl.PerangkatList[i].KonsumsiEnergi, pl.PerangkatList[i].Ruangan)
	}
	fmt.Println(strings.Repeat("=", 60))
}

func (pl *PowerLog) TampilkanSemuaPerangkat() {
	if len(pl.PerangkatList) == 0 {
		fmt.Println("📋 Belum ada data perangkat!")
		return
	}
	
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Printf("%-5s %-20s %-15s %-10s %-12s %-10s\n", 
		"ID", "Nama", "Ruangan", "Daya(W)", "Durasi(Jam)", "Konsumsi(kWh)")
	fmt.Println(strings.Repeat("-", 80))
	
	for _, perangkat := range pl.PerangkatList {
		fmt.Printf("%-5d %-20s %-15s %-10d %-12.2f %-10.2f\n",
			perangkat.ID, perangkat.Nama, perangkat.Ruangan, 
			perangkat.DayaWatt, perangkat.DurasiJam, perangkat.KonsumsiEnergi)
	}
	fmt.Println(strings.Repeat("=", 80))
}

func main() {
	pl := NewPowerLog()
	scanner := bufio.NewScanner(os.Stdin)
	
	pl.TambahPerangkat("Kulkas", "Dapur", 150, 24)
	pl.TambahPerangkat("AC", "Kamar Tidur", 1000, 8)
	pl.TambahPerangkat("TV", "Ruang Tamu", 100, 5)
	pl.TambahPerangkat("Mesin Cuci", "Belakang", 500, 1.5)
	
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("🏠 POWERLOG - Aplikasi Pencatatan Konsumsi Listrik")
	fmt.Println(strings.Repeat("=", 50))
	
	for {
		fmt.Println("\n📋 MENU UTAMA:")
		fmt.Println("1️⃣  Tambah Perangkat")
		fmt.Println("2️⃣  Ubah Perangkat")
		fmt.Println("3️⃣  Hapus Perangkat")
		fmt.Println("4️⃣  Cari Perangkat (Sequential Search)")
		fmt.Println("5️⃣  Cari Perangkat (Binary Search)")
		fmt.Println("6️⃣  Cari Berdasarkan Ruangan")
		fmt.Println("7️⃣  Urutkan Berdasarkan Konsumsi (Selection Sort)")
		fmt.Println("8️⃣  Urutkan Berdasarkan Nama (Insertion Sort)")
		fmt.Println("9️⃣  Tampilkan Statistik")
		fmt.Println("🔟  Tampilkan Semua Perangkat")
		fmt.Println("0️⃣  Keluar")
		fmt.Print("\nPilihan Anda: ")
		
		scanner.Scan()
		pilihan := strings.TrimSpace(scanner.Text())
		
		switch pilihan {
		case "1":
			fmt.Print("Nama perangkat: ")
			scanner.Scan()
			nama := scanner.Text()
			
			fmt.Print("Ruangan: ")
			scanner.Scan()
			ruangan := scanner.Text()
			
			fmt.Print("Daya (Watt): ")
			scanner.Scan()
			dayaStr := scanner.Text()
			daya, _ := strconv.Atoi(dayaStr)
			
			fmt.Print("Durasi pemakaian (Jam/hari): ")
			scanner.Scan()
			durasiStr := scanner.Text()
			durasi, _ := strconv.ParseFloat(durasiStr, 64)
			
			pl.TambahPerangkat(nama, ruangan, daya, durasi)
			
		case "2":
			fmt.Print("ID perangkat yang akan diubah: ")
			scanner.Scan()
			idStr := scanner.Text()
			id, _ := strconv.Atoi(idStr)
			
			fmt.Print("Nama baru: ")
			scanner.Scan()
			nama := scanner.Text()
			
			fmt.Print("Ruangan baru: ")
			scanner.Scan()
			ruangan := scanner.Text()
			
			fmt.Print("Daya baru (Watt): ")
			scanner.Scan()
			dayaStr := scanner.Text()
			daya, _ := strconv.Atoi(dayaStr)
			
			fmt.Print("Durasi baru (Jam/hari): ")
			scanner.Scan()
			durasiStr := scanner.Text()
			durasi, _ := strconv.ParseFloat(durasiStr, 64)
			
			pl.UbahPerangkat(id, nama, ruangan, daya, durasi)
			
		case "3":
			fmt.Print("ID perangkat yang akan dihapus: ")
			scanner.Scan()
			idStr := scanner.Text()
			id, _ := strconv.Atoi(idStr)
			pl.HapusPerangkat(id)
			
		case "4":
			fmt.Print("Masukkan nama perangkat: ")
			scanner.Scan()
			nama := scanner.Text()
			results := pl.SequentialSearch(nama)
			if len(results) > 0 {
				fmt.Printf("\n🔍 Ditemukan %d perangkat:\n", len(results))
				for _, p := range results {
					fmt.Printf("- %s (ID: %d, Ruangan: %s, Konsumsi: %.2f kWh/hari)\n", 
						p.Nama, p.ID, p.Ruangan, p.KonsumsiEnergi)
				}
			} else {
				fmt.Println("❌ Perangkat tidak ditemukan!")
			}
			
		case "5":
			fmt.Print("Masukkan nama perangkat (tepat): ")
			scanner.Scan()
			nama := scanner.Text()
			result := pl.BinarySearch(nama)
			if result != nil {
				fmt.Printf("\n🔍 Perangkat ditemukan:\n")
				fmt.Printf("- %s (ID: %d, Ruangan: %s, Daya: %dW, Durasi: %.2f jam, Konsumsi: %.2f kWh/hari)\n",
					result.Nama, result.ID, result.Ruangan, result.DayaWatt, result.DurasiJam, result.KonsumsiEnergi)
			} else {
				fmt.Println("❌ Perangkat tidak ditemukan!")
			}
			
		case "6":
			fmt.Print("Masukkan nama ruangan: ")
			scanner.Scan()
			ruangan := scanner.Text()
			results := pl.SearchByRuangan(ruangan)
			if len(results) > 0 {
				fmt.Printf("\n🔍 Ditemukan %d perangkat di ruangan %s:\n", len(results), ruangan)
				for _, p := range results {
					fmt.Printf("- %s (ID: %d, Daya: %dW, Konsumsi: %.2f kWh/hari)\n",
						p.Nama, p.ID, p.DayaWatt, p.KonsumsiEnergi)
				}
			} else {
				fmt.Println("❌ Tidak ada perangkat di ruangan tersebut!")
			}
			
		case "7":
			fmt.Print("Urutan (1: Tertinggi ke Terendah, 2: Terendah ke Tertinggi): ")
			scanner.Scan()
			urut := scanner.Text()
			if urut == "1" {
				pl.SortByKonsumsiSelection(true)
			} else {
				pl.SortByKonsumsiSelection(false)
			}
			pl.TampilkanSemuaPerangkat()
			
		case "8":
			fmt.Print("Urutan (1: A-Z, 2: Z-A): ")
			scanner.Scan()
			urut := scanner.Text()
			if urut == "2" {
				pl.SortByNamaInsertion(true)
			} else {
				pl.SortByNamaInsertion(false)
			}
			pl.TampilkanSemuaPerangkat()
			
		case "9":
			pl.TampilkanStatistik()
			
		case "10":
			pl.TampilkanSemuaPerangkat()
			
		case "0":
			fmt.Println("\n👋 Terima kasih telah menggunakan PowerLog!")
			return
			
		default:
			fmt.Println("❌ Pilihan tidak valid!")
		}
	}
}