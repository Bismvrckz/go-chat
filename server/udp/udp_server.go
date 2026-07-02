package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// ============================================================
// UDP Chat Server - Advanced Socket Programming (Golang)
// Fitur: Broadcast, Logging, Validasi, Client Tracking, Commands
// ============================================================

const (
	Port    = ":8080"         // Port server UDP
	LogFile = "udp_chat.log"  // File untuk menyimpan log pesan
	Timeout = 5 * time.Minute // Timeout client tidak aktif
)

// UDPClient menyimpan informasi setiap client yang terhubung
type UDPClient struct {
	Addr       *net.UDPAddr // Alamat UDP client
	Username   string       // Nama pengguna
	LastActive time.Time    // Waktu aktivitas terakhir
}

var (
	clients   = make(map[string]*UDPClient) // Map client aktif (key: addr string)
	clientsMu sync.RWMutex                  // RWMutex untuk akses konkuren yang aman
)

func main() {
	// ---- Setup File Logging ----
	file, err := os.OpenFile(LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Gagal membuka file log: %v", err)
	}
	defer file.Close()
	logger := log.New(file, "", 0)

	// ---- Inisialisasi Koneksi UDP ----
	addr, err := net.ResolveUDPAddr("udp", Port)
	if err != nil {
		log.Fatalf("Gagal resolve alamat UDP: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("Gagal listen di port %s: %v", Port, err)
	}
	defer conn.Close()

	// Tampilkan banner server
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       UDP Chat Server - Golang           ║")
	fmt.Printf("║       Listening on port %-17s║\n", Port)
	fmt.Println("║       Fitur: Broadcast, Log, Validasi    ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println("[INFO] Server siap menerima pesan...")

	// Goroutine untuk membersihkan client yang tidak aktif secara berkala
	go cleanupInactiveClients(conn)

	buffer := make([]byte, 4096)

	// ---- Loop Utama: Menerima Pesan dari Banyak Client ----
	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("[ERROR] Gagal membaca pesan:", err)
			continue
		}

		rawMessage := strings.TrimSpace(string(buffer[:n]))
		if rawMessage == "" {
			continue
		}

		// Handle perintah (command) dari client
		if strings.HasPrefix(rawMessage, "/") {
			// Register client jika belum ada
			registerClient(clientAddr, "")
			handleCommand(conn, clientAddr, rawMessage, logger)
			continue
		}

		// Validasi format pesan: harus sesuai "username: pesan"
		parts := strings.SplitN(rawMessage, ":", 2)
		if len(parts) < 2 {
			sendTo(conn, clientAddr, "[SERVER] ✗ Format pesan salah. Gunakan: username: pesan")
			fmt.Printf("[INVALID] Pesan dari %s tidak sesuai format: %s\n", clientAddr, rawMessage)
			continue
		}

		username := strings.TrimSpace(parts[0])
		pesan := strings.TrimSpace(parts[1])

		// Validasi input: username dan pesan tidak boleh kosong
		if username == "" || pesan == "" {
			sendTo(conn, clientAddr, "[SERVER] ✗ Username atau pesan tidak boleh kosong.")
			fmt.Printf("[INVALID] Username/pesan kosong dari %s\n", clientAddr)
			continue
		}

		// Register/update informasi client
		registerClient(clientAddr, username)

		// Format log entry dengan timestamp
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		logEntry := fmt.Sprintf("[%s] %s (%s): %s", timestamp, username, clientAddr, pesan)

		fmt.Println(logEntry)    // Tampilkan di terminal server
		logger.Println(logEntry) // Simpan ke file log

		// Kirim konfirmasi penerimaan ke pengirim
		sendTo(conn, clientAddr, "[SERVER] ✓ Pesan terkirim")

		// Broadcast pesan ke semua client lain
		broadcastMsg := fmt.Sprintf("[%s]: %s", username, pesan)
		broadcastUDP(conn, clientAddr, broadcastMsg)
	}
}

// registerClient mendaftarkan client baru atau memperbarui aktivitas client yang sudah ada
func registerClient(addr *net.UDPAddr, username string) {
	key := addr.String()
	clientsMu.Lock()
	defer clientsMu.Unlock()

	if existing, exists := clients[key]; !exists {
		// Client baru terdeteksi
		if username == "" {
			username = "Anonim"
		}
		clients[key] = &UDPClient{
			Addr:       addr,
			Username:   username,
			LastActive: time.Now(),
		}
		fmt.Printf("[INFO] Client baru terhubung: %s (%s)\n", username, key)
	} else {
		// Update aktivitas terakhir
		existing.LastActive = time.Now()
		// Update username jika disediakan
		if username != "" {
			existing.Username = username
		}
	}
}

// handleCommand memproses perintah slash dari client
func handleCommand(conn *net.UDPConn, addr *net.UDPAddr, msg string, logger *log.Logger) {
	// Ambil info client
	clientsMu.RLock()
	client, exists := clients[addr.String()]
	username := "Anonim"
	if exists {
		username = client.Username
	}
	clientsMu.RUnlock()

	parts := strings.SplitN(msg, " ", 2)
	cmd := strings.TrimSpace(parts[0])

	switch cmd {
	case "/online":
		// Tampilkan daftar client yang sedang aktif
		clientsMu.RLock()
		var sb strings.Builder
		sb.WriteString("[SERVER] ══ Pengguna Online ══\n")
		i := 1
		for _, c := range clients {
			sb.WriteString(fmt.Sprintf("  %d. %s (%s)\n", i, c.Username, c.Addr))
			i++
		}
		sb.WriteString(fmt.Sprintf("[SERVER] Total: %d pengguna", len(clients)))
		clientsMu.RUnlock()
		sendTo(conn, addr, sb.String())

		timestamp := time.Now().Format("2006-01-02 15:04:05")
		logger.Printf("[%s] [CMD] %s meminta daftar pengguna online", timestamp, username)
		fmt.Printf("[CMD] %s meminta daftar /online\n", username)

	case "/help":
		// Tampilkan daftar perintah yang tersedia
		helpMsg := "[SERVER] ══ Daftar Perintah ══\n" +
			"  /online  - Lihat daftar pengguna aktif\n" +
			"  /help    - Tampilkan bantuan ini\n" +
			"  /exit    - Keluar dari chat"
		sendTo(conn, addr, helpMsg)

	default:
		sendTo(conn, addr, "[SERVER] ✗ Perintah tidak dikenal. Ketik /help untuk bantuan.")
	}
}

// sendTo mengirim pesan ke satu client tertentu
func sendTo(conn *net.UDPConn, addr *net.UDPAddr, message string) {
	_, err := conn.WriteToUDP([]byte(message+"\n"), addr)
	if err != nil {
		fmt.Printf("[ERROR] Gagal mengirim ke %s: %v\n", addr, err)
	}
}

// broadcastUDP mengirim pesan ke semua client aktif kecuali pengirim
func broadcastUDP(conn *net.UDPConn, sender *net.UDPAddr, message string) {
	clientsMu.RLock()
	defer clientsMu.RUnlock()

	senderKey := sender.String()
	sent := 0
	for key, client := range clients {
		if key != senderKey {
			_, err := conn.WriteToUDP([]byte(message+"\n"), client.Addr)
			if err != nil {
				fmt.Printf("[ERROR] Gagal broadcast ke %s: %v\n", key, err)
			} else {
				sent++
			}
		}
	}

	if sent > 0 {
		fmt.Printf("[BROADCAST] Pesan diteruskan ke %d client\n", sent)
	}
}

// cleanupInactiveClients secara berkala menghapus client yang tidak aktif
// melebihi batas waktu Timeout (default: 5 menit)
func cleanupInactiveClients(conn *net.UDPConn) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		clientsMu.Lock()
		now := time.Now()
		for key, client := range clients {
			if now.Sub(client.LastActive) > Timeout {
				fmt.Printf("[CLEANUP] Client %s (%s) dihapus (tidak aktif > %v)\n",
					client.Username, key, Timeout)
				delete(clients, key)
			}
		}
		clientsMu.Unlock()
	}
}
