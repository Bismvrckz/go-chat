package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// ============================================================
// UDP Chat Client - Advanced Socket Programming (Golang)
// Fitur: Real-time Broadcast Receive, Commands, Validasi
// ============================================================

// getServerAddr mengembalikan alamat server dari environment variable atau default
func getServerAddr() string {
	if addr := os.Getenv("SERVER_ADDR"); addr != "" {
		return addr
	}
	return "localhost:8080"
}

func main() {
	serverAddr := getServerAddr()

	// ---- Koneksi ke Server UDP ----
	addr, err := net.ResolveUDPAddr("udp", serverAddr)
	if err != nil {
		log.Fatalf("[ERROR] Gagal resolve server: %v", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatalf("[ERROR] Gagal koneksi ke server: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	// ---- Input Username ----
	fmt.Print("Masukkan Username Anda: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	// Validasi username tidak boleh kosong
	if username == "" {
		fmt.Println("[ERROR] Username tidak boleh kosong!")
		return
	}

	// Validasi username tidak mengandung karakter ':'
	if strings.Contains(username, ":") {
		fmt.Println("[ERROR] Username tidak boleh mengandung karakter ':'")
		return
	}

	// Tampilkan banner client
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       UDP Chat Client - Golang           ║")
	fmt.Printf("║       Username: %-24s ║\n", username)
	fmt.Println("╠══════════════════════════════════════════╣")
	fmt.Println("║  Perintah yang tersedia:                 ║")
	fmt.Println("║    /online  - Lihat pengguna aktif       ║")
	fmt.Println("║    /help    - Tampilkan bantuan          ║")
	fmt.Println("║    /exit    - Keluar dari chat           ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	// ---- Goroutine: Menerima Pesan dari Server (Broadcast) ----
	// Goroutine ini berjalan di background untuk menampilkan pesan
	// yang dikirim oleh client lain melalui server secara real-time
	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				// Koneksi ditutup, keluar dari goroutine
				return
			}
			msg := strings.TrimSpace(string(buffer[:n]))
			if msg != "" {
				// Tampilkan pesan dan cetak ulang prompt agar UI tetap rapi
				fmt.Printf("\r%s\n", msg)
				fmt.Printf("[%s] > ", username)
			}
		}
	}()

	// Kirim pesan registrasi ke server agar server tahu client ini ada
	registMsg := fmt.Sprintf("%s: bergabung ke chat", username)
	conn.Write([]byte(registMsg))

	// ---- Loop Utama: Mengirim Pesan ----
	for {
		fmt.Printf("[%s] > ", username)
		pesan, _ := reader.ReadString('\n')
		pesan = strings.TrimSpace(pesan)

		// Command: keluar dari program
		if pesan == "/exit" {
			fmt.Println("Keluar dari program...")
			break
		}

		// Skip pesan kosong
		if pesan == "" {
			continue
		}

		// Handle perintah - kirim langsung ke server tanpa format username
		if strings.HasPrefix(pesan, "/") {
			_, err = conn.Write([]byte(pesan))
			if err != nil {
				fmt.Println("[ERROR] Gagal mengirim perintah:", err)
			}
			continue
		}

		// Format pesan biasa: "username: pesan" lalu kirim ke server
		formattedMsg := fmt.Sprintf("%s: %s", username, pesan)
		_, err = conn.Write([]byte(formattedMsg))
		if err != nil {
			fmt.Println("[ERROR] Gagal mengirim pesan:", err)
		}
	}
}
