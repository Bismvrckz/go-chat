package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// ============================================================
// TCP Chat Client - Advanced Socket Programming (Golang)
// Fitur: Login, Real-time Chat, File Transfer, Private Message
// ============================================================

const ReceivedFilesDir = "received_files" // Folder untuk menyimpan file yang diterima

// getServerAddr mengembalikan alamat server dari environment variable atau default
func getServerAddr() string {
	if addr := os.Getenv("SERVER_ADDR"); addr != "" {
		return addr
	}
	return "localhost:9090"
}

func main() {
	serverAddr := getServerAddr()

	// ---- Koneksi ke Server TCP ----
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatalf("[ERROR] Gagal terhubung ke TCP Server: %v", err)
	}
	defer conn.Close()

	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       TCP Chat Client - Golang           ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println("Terhubung ke server", serverAddr)

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(conn)
	// Buffer besar untuk mendukung penerimaan file
	scanner.Buffer(make([]byte, 1024*1024*10), 1024*1024*10)

	// ═══════════════════════════════════
	// FASE 1: AUTENTIKASI (LOGIN)
	// ═══════════════════════════════════
	username := handleAuth(scanner, reader, conn)
	if username == "" {
		fmt.Println("[ERROR] Autentikasi gagal. Program ditutup.")
		return
	}

	fmt.Println("\n══════════════════════════════════════")
	fmt.Printf("  Login berhasil sebagai: %s\n", username)
	fmt.Println("  Ketik '/help' untuk bantuan.")
	fmt.Println("══════════════════════════════════════")

	// ═══════════════════════════════════
	// FASE 2: GOROUTINE PENERIMA PESAN
	// ═══════════════════════════════════
	// Goroutine ini berjalan di background untuk menerima dan menampilkan
	// pesan dari server secara asinkron (real-time)
	go func() {
		for scanner.Scan() {
			msg := scanner.Text()

			// Deteksi penerimaan file dari client lain
			if strings.HasPrefix(msg, "FILE_RECV:") {
				handleFileRecv(msg)
				continue
			}

			// Abaikan sinyal internal
			if msg == "SENDFILE_READY" {
				continue
			}

			// Tampilkan pesan biasa dari server
			fmt.Printf("\r%s\n", msg)
			fmt.Print("> ")
		}
		fmt.Println("\n[INFO] Koneksi ke server terputus.")
		os.Exit(0)
	}()

	// ═══════════════════════════════════
	// FASE 3: LOOP UTAMA KIRIM PESAN
	// ═══════════════════════════════════
	for {
		fmt.Print("> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		// Command: keluar dari chat
		if input == "/quit" {
			fmt.Println("Meninggalkan chat...")
			return
		}

		// Skip input kosong
		if input == "" {
			continue
		}

		// Handle pengiriman file secara lokal
		if strings.HasPrefix(input, "/sendfile ") {
			filePath := strings.TrimPrefix(input, "/sendfile ")
			filePath = strings.TrimSpace(filePath)
			sendFile(conn, filePath)
			continue
		}

		// Kirim pesan/command ke server
		_, err := conn.Write([]byte(input + "\n"))
		if err != nil {
			fmt.Println("[ERROR] Gagal mengirim pesan:", err)
			return
		}
	}
}

// handleAuth menangani proses login interaktif dengan server
// Mengembalikan username jika berhasil, atau string kosong jika gagal
func handleAuth(scanner *bufio.Scanner, reader *bufio.Reader, conn net.Conn) string {
	for scanner.Scan() {
		line := scanner.Text()

		// Server meminta kredensial login
		if line == "AUTH_REQUEST" {
			fmt.Print("Username: ")
			username, _ := reader.ReadString('\n')
			username = strings.TrimSpace(username)

			fmt.Print("Password: ")
			password, _ := reader.ReadString('\n')
			password = strings.TrimSpace(password)

			// Validasi input tidak kosong
			if username == "" || password == "" {
				fmt.Println("[ERROR] Username dan password tidak boleh kosong.")
				conn.Write([]byte("LOGIN _ _\n"))
				continue
			}

			// Kirim kredensial ke server
			loginMsg := fmt.Sprintf("LOGIN %s %s\n", username, password)
			conn.Write([]byte(loginMsg))
			continue
		}

		// Login berhasil
		if strings.HasPrefix(line, "AUTH_OK") {
			parts := strings.SplitN(line, " ", 2)
			if len(parts) >= 2 {
				return parts[1]
			}
			return "user"
		}

		// Login gagal
		if strings.HasPrefix(line, "AUTH_FAIL") {
			reason := strings.TrimPrefix(line, "AUTH_FAIL ")
			fmt.Printf("[LOGIN GAGAL] %s\n", reason)
			continue
		}

		// Tampilkan pesan lainnya (banner, info percobaan, dll)
		fmt.Println(line)
	}
	return ""
}

// sendFile membaca file dari disk, encode ke base64, dan kirim ke server
func sendFile(conn net.Conn, filePath string) {
	// Baca file dari disk
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("[ERROR] Gagal membaca file '%s': %v\n", filePath, err)
		return
	}

	// Validasi ukuran file (maksimal 5 MB)
	maxSize := 5 * 1024 * 1024
	if len(data) > maxSize {
		fmt.Printf("[ERROR] File terlalu besar (%d bytes). Maksimal %d bytes (5 MB).\n", len(data), maxSize)
		return
	}

	// Encode file ke base64 untuk transmisi yang aman
	encoded := base64.StdEncoding.EncodeToString(data)
	filename := filepath.Base(filePath)

	// Kirim ke server dengan format: FILE:namafile:base64data
	fileMsg := fmt.Sprintf("FILE:%s:%s\n", filename, encoded)
	_, err = conn.Write([]byte(fileMsg))
	if err != nil {
		fmt.Printf("[ERROR] Gagal mengirim file: %v\n", err)
		return
	}

	fmt.Printf("[INFO] Mengirim file '%s' (%d bytes)...\n", filename, len(data))
}

// handleFileRecv menerima data file dari server dan menyimpan ke disk
func handleFileRecv(msg string) {
	// Format yang diterima: FILE_RECV:pengirim:namafile:base64data
	parts := strings.SplitN(msg, ":", 4)
	if len(parts) < 4 {
		fmt.Println("[ERROR] Format file yang diterima tidak valid.")
		return
	}

	sender := parts[1]
	filename := parts[2]
	fileData := parts[3]

	// Decode base64 ke bytes asli
	decoded, err := base64.StdEncoding.DecodeString(fileData)
	if err != nil {
		fmt.Printf("[ERROR] Gagal decode file dari %s: %v\n", sender, err)
		return
	}

	// Buat direktori penyimpanan jika belum ada
	if err := os.MkdirAll(ReceivedFilesDir, 0755); err != nil {
		fmt.Printf("[ERROR] Gagal membuat direktori '%s': %v\n", ReceivedFilesDir, err)
		return
	}

	// Simpan file ke disk
	savePath := filepath.Join(ReceivedFilesDir, filename)
	err = os.WriteFile(savePath, decoded, 0644)
	if err != nil {
		fmt.Printf("[ERROR] Gagal menyimpan file: %v\n", err)
		return
	}

	fmt.Printf("\r[FILE] File '%s' dari %s berhasil disimpan ke '%s' (%d bytes)\n",
		filename, sender, savePath, len(decoded))
	fmt.Print("> ")
}
