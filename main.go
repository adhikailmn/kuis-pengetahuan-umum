package main

import "fmt"

func main() {
	// ============================================================
	// DEKLARASI VARIABEL (int, float64, string, bool)
	// ============================================================
	var nama, jawaban, kunci, kunciKecil string
	var soal, opsiA, opsiB, opsiC, opsiD string
	var hint, pembahasan, predikat, ulang string

	var jumlahSoal, nomor, benar, salah, totalMain int

	var nilai, totalNilai, rataRata float64

	var valid, hintTersedia, lulus bool

	// Inisialisasi awal
	jumlahSoal = 5
	totalMain = 0
	totalNilai = 0.0
	ulang = "y"

	fmt.Println("================================================")
	fmt.Println("      KUIS PILIHAN GANDA: PENGETAHUAN UMUM      ")
	fmt.Println("================================================")
	fmt.Print("Masukkan nama panggilan (1 kata, tanpa spasi): ")
	fmt.Scan(&nama)
	fmt.Println("Halo,", nama+"! Jawab dengan A/B/C/D, atau ketik H untuk 1x Hint.")

	// ============================================================
	// [WHILE LOOP] Mengulang kuis selama pengguna memilih "y" / "Y"
	// ============================================================
	for ulang == "y" || ulang == "Y" {
		// Reset nilai tiap sesi baru
		benar = 0
		salah = 0
		hintTersedia = true

		// ============================================================
		// [FOR LOOP] Menampilkan soal nomor 1 sampai 5
		// ============================================================
		for nomor = 1; nomor <= jumlahSoal; nomor++ {
			// [PERCABANGAN: if - else if - else] Memilih isi soal
			if nomor == 1 {
				soal = "Tanggal berapakah Hari Kemerdekaan Republik Indonesia?"
				opsiA = "A. 10 November 1945"
				opsiB = "B. 17 Agustus 1945"
				opsiC = "C. 28 Oktober 1928"
				opsiD = "D. 1 Juni 1945"
				kunci = "B"
				kunciKecil = "b"
				hint = "Diperingati setiap bulan Agustus dengan upacara bendera."
				pembahasan = "Proklamasi Kemerdekaan RI dibacakan pada 17 Agustus 1945."
			} else if nomor == 2 {
				soal = "Planet terbesar di Tata Surya kita adalah..."
				opsiA = "A. Jupiter"
				opsiB = "B. Mars"
				opsiC = "C. Venus"
				opsiD = "D. Merkurius"
				kunci = "A"
				kunciKecil = "a"
				hint = "Nama planet ini diawali huruf J."
				pembahasan = "Jupiter adalah planet terbesar di Tata Surya."
			} else if nomor == 3 {
				soal = "Warna bendera nasional Republik Indonesia adalah..."
				opsiA = "A. Biru dan Putih"
				opsiB = "B. Merah dan Kuning"
				opsiC = "C. Merah dan Putih"
				opsiD = "D. Hijau dan Putih"
				kunci = "C"
				kunciKecil = "c"
				hint = "Dikenal dengan sebutan Sang Saka Dwiwarna."
				pembahasan = "Bendera Indonesia berwarna Merah di atas dan Putih di bawah."
			} else if nomor == 4 {
				soal = "Hewan yang dijuluki sebagai 'Raja Hutan' adalah..."
				opsiA = "A. Gajah"
				opsiB = "B. Jerapah"
				opsiC = "C. Zebra"
				opsiD = "D. Singa"
				kunci = "D"
				kunciKecil = "d"
				hint = "Hewan karnivora berambut surai yang hidup berkelompok."
				pembahasan = "Singa secara populer dijuluki sebagai Raja Hutan."
			} else {
				soal = "Matahari terbit dari arah..."
				opsiA = "A. Barat"
				opsiB = "B. Timur"
				opsiC = "C. Utara"
				opsiD = "D. Selatan"
				kunci = "B"
				kunciKecil = "b"
				hint = "Kebalikan dari arah terbenamnya matahari di sore hari."
				pembahasan = "Karena rotasi Bumi dari barat ke timur, Matahari terbit dari Timur."
			}

			// Tampilkan soal dan pilihan
			fmt.Println("\n------------------------------------------------")
			fmt.Printf("Soal %d dari %d:\n", nomor, jumlahSoal)
			fmt.Println(soal)
			fmt.Println(" ", opsiA)
			fmt.Println(" ", opsiB)
			fmt.Println(" ", opsiC)
			fmt.Println(" ", opsiD)

			// [PERCABANGAN: if tunggal] Tampilkan info Hint jika masih ada
			if hintTersedia {
				fmt.Println("  [Ketik H untuk 1x Hint]")
			}

			// [WHILE LOOP] Validasi input jawaban (A/B/C/D atau H)
			valid = false
			for !valid {
				fmt.Print("Jawaban Anda (A/B/C/D atau H): ")
				fmt.Scan(&jawaban)

				if jawaban == "A" || jawaban == "a" || jawaban == "B" || jawaban == "b" || jawaban == "C" || jawaban == "c" || jawaban == "D" || jawaban == "d" {
					valid = true
				} else if jawaban == "H" || jawaban == "h" {
					// [PERCABANGAN BERSARANG: nested if] Cek kuota Hint
					if hintTersedia {
						fmt.Println(">> HINT:", hint)
						hintTersedia = false
					} else {
						fmt.Println("Error: Kuota Hint sudah habis! Silakan jawab A, B, C, atau D.")
					}
				} else {
					fmt.Println("Error: Input tidak valid! Masukkan A, B, C, D, atau H.")
				}
			}

			// [PERCABANGAN: if - else] Cek jawaban benar atau salah
			if jawaban == kunci || jawaban == kunciKecil {
				benar = benar + 1
				fmt.Println(">> BENAR!")
			} else {
				salah = salah + 1
				fmt.Println(">> SALAH! Jawaban yang benar adalah:", kunci)
			}
			fmt.Println("Pembahasan:", pembahasan)
		}

		// Hitung nilai persentase (konversi ke float64 agar tidak dibulatkan)
		nilai = (float64(benar) / float64(jumlahSoal)) * 100.0
		lulus = (nilai >= 70.0)

		// [PERCABANGAN: if - else if - else] Tentukan predikat
		if nilai >= 80.0 {
			predikat = "A (Sangat Baik)"
		} else if nilai >= 70.0 {
			predikat = "B (Baik)"
		} else if nilai >= 60.0 {
			predikat = "C (Cukup)"
		} else {
			predikat = "D (Perlu Belajar Lagi)"
		}

		// Simpan akumulasi untuk rata-rata antar sesi
		totalMain = totalMain + 1
		totalNilai = totalNilai + nilai

		// Tampilkan hasil sesi
		fmt.Println("\n================== HASIL KUIS ==================")
		fmt.Println("Nama Peserta  :", nama)
		fmt.Printf("Jawaban Benar : %d dari %d\n", benar, jumlahSoal)
		fmt.Printf("Jawaban Salah : %d\n", salah)
		fmt.Printf("Nilai Akhir   : %.2f%%\n", nilai)
		fmt.Println("Predikat      :", predikat)
		if lulus {
			fmt.Println("Status        : LULUS (Nilai >= 70.00%)")
		} else {
			fmt.Println("Status        : BELUM LULUS (Nilai < 70.00%)")
		}
		fmt.Println("================================================")

		// [WHILE LOOP] Validasi konfirmasi main lagi (y/n)
		valid = false
		for !valid {
			fmt.Print("\nMain lagi? (y/n): ")
			fmt.Scan(&ulang)
			if ulang == "y" || ulang == "Y" || ulang == "n" || ulang == "N" {
				valid = true
			} else {
				fmt.Println("Error: Input tidak valid! Masukkan y atau n.")
			}
		}
	}

	// [PERCABANGAN: if tunggal] Tampilkan rata-rata jika bermain lebih dari 1 kali
	if totalMain > 1 {
		rataRata = totalNilai / float64(totalMain)
		fmt.Printf("\nTotal bermain: %d kali | Rata-rata nilai: %.2f%%\n", totalMain, rataRata)
	}

	fmt.Println("Terima kasih telah bermain,", nama+"! Selesai.")
}
