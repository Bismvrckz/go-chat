package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// ============================================================
// TCP Chat Server - Advanced Socket Programming (Golang)
// Fitur: Autentikasi, Real-time Chat, File Transfer,
//        Private Message, Logging, Command System
// ============================================================

const Port = ":9090"              // Port server TCP
const TCPLogFile = "tcp_chat.log" // File untuk menyimpan log

// Daftar akun pengguna untuk autentikasi sederhana (hardcoded)
var userCredentials = map[string]string{
	"atmin":   "atmin123",
	"member1": "member1",
	"member2": "member2",
	"client1": "1234",
	"client2": "1234",
	"syamil":  "1234",
}

// Client menyimpan informasi koneksi setiap pengguna
type Client struct {
	Conn     net.Conn // Koneksi TCP
	Name     string   // Nama tampilan pengguna
	LoggedIn bool     // Status login
}

var (
	clients   = make(map[net.Conn]*Client) // Map seluruh client aktif
	clientsMu sync.Mutex                   // Mutex untuk akses konkuren yang aman
	logger    *log.Logger                  // Logger untuk menyimpan ke file
)

func main() {
	// ---- Setup File Logging ----
	logFile, err := os.OpenFile(TCPLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Gagal membuka file log: %v", err)
	}
	defer logFile.Close()
	logger = log.New(logFile, "", 0)

	// ---- Inisialisasi TCP Listener ----
	listener, err := net.Listen("tcp", Port)
	if err != nil {
		log.Fatalf("Gagal menjalankan TCP Server: %v", err)
	}
	defer listener.Close()

	// Tampilkan banner server
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║       TCP Chat Server - Golang           ║")
	fmt.Printf("║       Listening on port %-17s║\n", Port)
	fmt.Println("║       Fitur: Auth, Chat, File, PM        ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println("[INFO] Server siap menerima koneksi...")
	logMessage("[SYSTEM] Server dimulai pada port " + Port)

	// ---- Loop Utama: Menerima Koneksi Baru ----
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[ERROR] Gagal menerima koneksi: %v", err)
			continue
		}
		fmt.Printf("[INFO] Koneksi baru dari %s\n", conn.RemoteAddr())

		// Jalankan handler untuk client di goroutine terpisah (multi-connection)
		go handleClient(conn)
	}
}

// handleClient menangani siklus hidup satu client: autentikasi → chat → disconnect
func handleClient(conn net.Conn) {
	defer conn.Close()

	client := &Client{
		Conn:     conn,
		Name:     conn.RemoteAddr().String(),
		LoggedIn: false,
	}

	// ═══════════════════════════════════
	// FASE 1: AUTENTIKASI
	// ═══════════════════════════════════
	if !authenticateClient(client) {
		conn.Write([]byte("[SERVER] Terlalu banyak percobaan login. Koneksi ditutup.\n"))
		logMessage(fmt.Sprintf("[AUTH] Login gagal dari %s - koneksi ditutup", conn.RemoteAddr()))
		fmt.Printf("[AUTH] Koneksi %s ditutup (gagal login)\n", conn.RemoteAddr())
		return
	}

	// ═══════════════════════════════════
	// FASE 2: MASUK KE CHAT ROOM
	// ═══════════════════════════════════
	clientsMu.Lock()
	clients[conn] = client
	clientsMu.Unlock()

	// Kirim pesan selamat datang ke client
	welcomeMsg := fmt.Sprintf("Selamat datang, %s! Anda berhasil login.\n", client.Name)
	welcomeMsg += "Ketik '/help' untuk melihat daftar perintah.\n"
	conn.Write([]byte(welcomeMsg))

	// Beritahu semua client lain
	joinMsg := fmt.Sprintf("[SERVER] %s telah bergabung ke chat room.", client.Name)
	broadcast(joinMsg+"\n", conn)
	logMessage(joinMsg)
	fmt.Println(joinMsg)

	// ═══════════════════════════════════
	// FASE 3: LOOP BACA PESAN
	// ═══════════════════════════════════
	scanner := bufio.NewScanner(conn)
	// Buffer besar untuk mendukung transfer file (maks ~10MB encoded)
	scanner.Buffer(make([]byte, 1024*1024*10), 1024*1024*10)

	for scanner.Scan() {
		msg := strings.TrimSpace(scanner.Text())
		if msg == "" {
			continue
		}

		// Deteksi pengiriman file (format khusus: FILE:nama:data)
		if strings.HasPrefix(msg, "FILE:") {
			handleFileReceive(client, msg)
			continue
		}

		// Deteksi perintah (diawali dengan '/')
		if strings.HasPrefix(msg, "/") {
			handleCommand(client, msg)
			continue
		}

		// Pesan chat biasa - broadcast ke semua client lain
		chatMsg := fmt.Sprintf("[%s]: %s", client.Name, msg)
		fmt.Println(chatMsg)
		logMessage(chatMsg)
		broadcast(chatMsg+"\n", conn)
	}

	// ═══════════════════════════════════
	// FASE 4: CLIENT TERPUTUS
	// ═══════════════════════════════════
	clientsMu.Lock()
	delete(clients, conn)
	clientsMu.Unlock()

	leaveMsg := fmt.Sprintf("[SERVER] %s telah meninggalkan chat room.", client.Name)
	broadcast(leaveMsg+"\n", nil)
	logMessage(leaveMsg)
	fmt.Println(leaveMsg)
}

// authenticateClient melakukan proses autentikasi login dengan batas percobaan
func authenticateClient(c *Client) bool {
	c.Conn.Write([]byte("══════════════════════════════════\n"))
	c.Conn.Write([]byte("     LOGIN - TCP Chat Server\n"))
	c.Conn.Write([]byte("══════════════════════════════════\n"))

	scanner := bufio.NewScanner(c.Conn)
	maxAttempts := 3

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		c.Conn.Write([]byte(fmt.Sprintf("Percobaan %d/%d\n", attempt, maxAttempts)))
		c.Conn.Write([]byte("AUTH_REQUEST\n"))

		// Tunggu response dari client: "LOGIN username password"
		if !scanner.Scan() {
			return false
		}
		response := strings.TrimSpace(scanner.Text())

		// Validasi format login
		parts := strings.SplitN(response, " ", 3)
		if len(parts) != 3 || parts[0] != "LOGIN" {
			c.Conn.Write([]byte("AUTH_FAIL Format login salah.\n"))
			logMessage(fmt.Sprintf("[AUTH] Format login salah dari %s", c.Conn.RemoteAddr()))
			continue
		}

		username := parts[1]
		password := parts[2]

		// Cek kredensial
		storedPass, exists := userCredentials[username]
		if !exists || storedPass != password {
			c.Conn.Write([]byte("AUTH_FAIL Username atau password salah.\n"))
			logMessage(fmt.Sprintf("[AUTH] Login gagal untuk '%s' dari %s (percobaan %d)",
				username, c.Conn.RemoteAddr(), attempt))
			continue
		}

		// Cek apakah username sudah digunakan oleh client lain
		clientsMu.Lock()
		alreadyUsed := false
		for _, client := range clients {
			if client.Name == username {
				alreadyUsed = true
				break
			}
		}
		clientsMu.Unlock()

		if alreadyUsed {
			c.Conn.Write([]byte("AUTH_FAIL Username sudah digunakan oleh pengguna lain.\n"))
			continue
		}

		// Login berhasil
		c.Name = username
		c.LoggedIn = true
		c.Conn.Write([]byte(fmt.Sprintf("AUTH_OK %s\n", username)))
		logMessage(fmt.Sprintf("[AUTH] %s berhasil login dari %s", username, c.Conn.RemoteAddr()))
		fmt.Printf("[AUTH] %s berhasil login dari %s\n", username, c.Conn.RemoteAddr())
		return true
	}

	return false
}

// handleCommand memproses perintah yang diawali dengan '/'
func handleCommand(c *Client, msg string) {
	parts := strings.SplitN(msg, " ", 3)
	cmd := parts[0]

	switch cmd {
	// ---- Ganti Nama Tampilan ----
	case "/name":
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			c.Conn.Write([]byte("[SERVER] Format salah. Gunakan: /name [nama_baru]\n"))
			return
		}
		newName := strings.TrimSpace(parts[1])

		// Cek apakah nama sudah digunakan
		clientsMu.Lock()
		for _, client := range clients {
			if client.Name == newName && client != c {
				clientsMu.Unlock()
				c.Conn.Write([]byte("[SERVER] Nama tersebut sudah digunakan.\n"))
				return
			}
		}
		clientsMu.Unlock()

		oldName := c.Name
		c.Name = newName
		c.Conn.Write([]byte(fmt.Sprintf("[SERVER] Nama berhasil diubah menjadi %s\n", c.Name)))
		changeMsg := fmt.Sprintf("[SERVER] %s mengganti nama menjadi %s", oldName, c.Name)
		broadcast(changeMsg+"\n", c.Conn)
		logMessage(changeMsg)

	// ---- Lihat Daftar Pengguna Aktif ----
	case "/list":
		c.Conn.Write([]byte("[SERVER] ══ Pengguna Aktif ══\n"))
		clientsMu.Lock()
		i := 1
		for _, client := range clients {
			c.Conn.Write([]byte(fmt.Sprintf("  %d. %s\n", i, client.Name)))
			i++
		}
		c.Conn.Write([]byte(fmt.Sprintf("[SERVER] Total: %d pengguna\n", len(clients))))
		clientsMu.Unlock()

	// ---- Kirim Pesan Pribadi (Private Message) ----
	case "/msg":
		if len(parts) < 3 {
			c.Conn.Write([]byte("[SERVER] Format salah. Gunakan: /msg [username] [pesan]\n"))
			return
		}
		targetName := strings.TrimSpace(parts[1])
		privatePesan := strings.TrimSpace(parts[2])

		if privatePesan == "" {
			c.Conn.Write([]byte("[SERVER] Pesan tidak boleh kosong.\n"))
			return
		}

		// Cari client target
		clientsMu.Lock()
		var targetClient *Client
		for _, client := range clients {
			if client.Name == targetName {
				targetClient = client
				break
			}
		}
		clientsMu.Unlock()

		if targetClient == nil {
			c.Conn.Write([]byte(fmt.Sprintf("[SERVER] Pengguna '%s' tidak ditemukan.\n", targetName)))
			return
		}

		if targetClient == c {
			c.Conn.Write([]byte("[SERVER] Tidak bisa mengirim PM ke diri sendiri.\n"))
			return
		}

		// Kirim ke penerima
		targetClient.Conn.Write([]byte(fmt.Sprintf("[PM dari %s]: %s\n", c.Name, privatePesan)))
		// Konfirmasi ke pengirim
		c.Conn.Write([]byte(fmt.Sprintf("[PM ke %s]: %s\n", targetName, privatePesan)))
		logMessage(fmt.Sprintf("[PM] %s -> %s: %s", c.Name, targetName, privatePesan))
		fmt.Printf("[PM] %s -> %s: %s\n", c.Name, targetName, privatePesan)

	// ---- Instruksi Pengiriman File ----
	case "/sendfile":
		if len(parts) < 2 {
			c.Conn.Write([]byte("[SERVER] Format salah. Gunakan: /sendfile [path_file]\n"))
			return
		}
		// Kirim sinyal ke client untuk mulai mengirim data file
		c.Conn.Write([]byte("SENDFILE_READY\n"))

	// ---- Tampilkan Bantuan ----
	case "/help":
		helpMsg := "[SERVER] ══════ Daftar Perintah ══════\n" +
			"  /help                   - Tampilkan bantuan ini\n" +
			"  /list                   - Lihat pengguna aktif\n" +
			"  /name [nama_baru]       - Ganti nama tampilan\n" +
			"  /msg [user] [pesan]     - Kirim pesan pribadi\n" +
			"  /sendfile [path_file]   - Kirim file ke semua user\n" +
			"  /quit                   - Keluar dari chat\n" +
			"══════════════════════════════════════\n"
		c.Conn.Write([]byte(helpMsg))

	default:
		c.Conn.Write([]byte("[SERVER] Perintah tidak dikenal. Ketik /help untuk bantuan.\n"))
	}
}

// handleFileReceive memproses file yang diterima dari client lalu broadcast ke client lain
func handleFileReceive(sender *Client, msg string) {
	// Format yang diterima: FILE:namafile:base64data
	parts := strings.SplitN(msg, ":", 3)
	if len(parts) < 3 {
		sender.Conn.Write([]byte("[SERVER] Format file tidak valid.\n"))
		return
	}

	filename := parts[1]
	fileData := parts[2]

	// Validasi: cek apakah data base64 valid
	decoded, err := base64.StdEncoding.DecodeString(fileData)
	if err != nil {
		sender.Conn.Write([]byte("[SERVER] Data file tidak valid (gagal decode base64).\n"))
		return
	}

	fileSize := len(decoded)
	fmt.Printf("[FILE] %s mengirim file '%s' (%d bytes)\n", sender.Name, filename, fileSize)
	logMessage(fmt.Sprintf("[FILE] %s mengirim '%s' (%d bytes)", sender.Name, filename, fileSize))

	// Konfirmasi ke pengirim
	sender.Conn.Write([]byte(fmt.Sprintf(
		"[SERVER] File '%s' (%d bytes) berhasil dikirim ke semua pengguna.\n",
		filename, fileSize)))

	// Broadcast file ke semua client lain
	fileMsg := fmt.Sprintf("FILE_RECV:%s:%s:%s\n", sender.Name, filename, fileData)

	clientsMu.Lock()
	for conn, client := range clients {
		if conn != sender.Conn {
			// Beritahu penerima bahwa ada file masuk
			client.Conn.Write([]byte(fmt.Sprintf(
				"[SERVER] Menerima file '%s' dari %s (%d bytes). Menyimpan...\n",
				filename, sender.Name, fileSize)))
			// Kirim data file
			conn.Write([]byte(fileMsg))
		}
	}
	clientsMu.Unlock()
}

// broadcast mengirim pesan ke semua client aktif kecuali pengirim
func broadcast(message string, sender net.Conn) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for conn := range clients {
		if conn != sender {
			conn.Write([]byte(message))
		}
	}
}

// logMessage menyimpan pesan ke file log dengan timestamp
func logMessage(message string) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logger.Printf("[%s] %s", timestamp, message)
}
