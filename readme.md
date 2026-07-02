# Advanced Socket Programming (Golang)

Proyek ini berisi implementasi _Socket Programming_ tingkat lanjut menggunakan bahasa pemrograman **Golang**. Terdapat dua jenis program klien-server yang dibangun di atas protokol **UDP** dan **TCP**, dilengkapi dengan berbagai fitur seperti autentikasi, broadcast, pengiriman file, private messaging, dan logging.

## 🚀 Prasyarat

- Go Compiler (Minimal Go v1.16)
- Terminal/Command Prompt (Buka 3-4 terminal terpisah untuk menguji multi-client)

---

## 🟢 1. Program UDP (Broadcast Chat & Logging)

Program UDP mendemonstrasikan sistem chat _connectionless_ dengan fitur broadcast, logging, dan validasi.

### Fitur UDP:

| No  | Fitur                      | Deskripsi                                                                                                            |
| --- | -------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| 1   | **Broadcast Real-time**    | Pesan yang dikirim oleh satu client akan otomatis diteruskan ke semua client aktif lainnya.                          |
| 2   | **Logging Otomatis**       | Semua pesan yang valid disimpan ke file `udp_chat.log` dengan timestamp.                                             |
| 3   | **Format Data & Validasi** | Client mengirim pesan dalam format `username: pesan`. Server memvalidasi format dan menolak pesan yang tidak sesuai. |
| 4   | **Multi-client Support**   | Server dapat menangani banyak client secara bersamaan.                                                               |
| 5   | **Client Tracking**        | Server melacak semua client aktif dan menghapus client yang tidak aktif lebih dari 5 menit.                          |
| 6   | **Command System**         | Mendukung perintah `/online` (lihat pengguna aktif) dan `/help` (bantuan).                                           |

### Cara Menjalankan UDP:

1. **Terminal 1** — Jalankan Server:

   ```bash
   go run udp_server.go
   ```

2. **Terminal 2** — Jalankan Client 1:

   ```bash
   go run udp_client.go
   ```

3. **Terminal 3** — Jalankan Client 2 (opsional, untuk menguji broadcast):
   ```bash
   go run udp_client.go
   ```

### Perintah UDP Client:

| Perintah  | Fungsi                                  |
| --------- | --------------------------------------- |
| `/online` | Lihat daftar pengguna yang sedang aktif |
| `/help`   | Tampilkan daftar perintah               |
| `/exit`   | Keluar dari program client              |

---

## 🔵 2. Program TCP (Multi-feature Chat Server)

Program TCP mendemonstrasikan sistem chat _connection-oriented_ dengan fitur lengkap: autentikasi, real-time chat, pengiriman file, private messaging, dan command system.

### Fitur TCP:

| No  | Fitur                    | Deskripsi                                                                                                                                                    |
| --- | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | **Autentikasi (Login)**  | Client harus login dengan username dan password sebelum bisa menggunakan chat. Maksimal 3 percobaan login.                                                   |
| 2   | **Real-time Chat**       | Pesan chat dibroadcast ke semua pengguna aktif secara real-time.                                                                                             |
| 3   | **Private Message (PM)** | Kirim pesan pribadi ke pengguna tertentu dengan perintah `/msg`.                                                                                             |
| 4   | **Pengiriman File**      | Kirim file ke semua pengguna aktif. File di-encode ke base64 untuk transmisi, lalu otomatis didecode dan disimpan oleh penerima. Maksimal ukuran file: 5 MB. |
| 5   | **Multi-connection**     | Server menangani banyak client secara bersamaan menggunakan goroutine.                                                                                       |
| 6   | **Chat Logging**         | Semua aktivitas (login, chat, PM, file transfer) dicatat ke file `tcp_chat.log`.                                                                             |
| 7   | **Command System**       | Mendukung berbagai perintah: `/help`, `/list`, `/name`, `/msg`, `/sendfile`, `/quit`.                                                                        |

### Daftar Akun Login (Hardcoded):

| Username  | Password   |
| --------- | ---------- |
| `admin`   | `admin123` |
| `user1`   | `pass1`    |
| `user2`   | `pass2`    |
| `client1` | `1234`     |
| `client2` | `1234`     |
| `syamil`  | `1234`     |

### Cara Menjalankan TCP:

1. **Terminal 1** — Jalankan Server:

   ```bash
   go run tcp_server.go
   ```

2. **Terminal 2** — Jalankan Client 1:

   ```bash
   go run tcp_client.go
   ```

   Masukkan username dan password saat diminta (contoh: `client1` / `1234`).

3. **Terminal 3** — Jalankan Client 2:
   ```bash
   go run tcp_client.go
   ```
   Login dengan akun berbeda (contoh: `client2` / `1234`).

### Perintah TCP Client:

| Perintah                  | Fungsi                                    |
| ------------------------- | ----------------------------------------- |
| `/help`                   | Tampilkan daftar perintah                 |
| `/list`                   | Lihat daftar pengguna aktif               |
| `/name [nama_baru]`       | Ganti nama tampilan                       |
| `/msg [username] [pesan]` | Kirim pesan pribadi ke pengguna tertentu  |
| `/sendfile [path_file]`   | Kirim file ke semua pengguna (maks. 5 MB) |
| `/quit`                   | Keluar dari chat                          |

---

## 📁 Struktur File

```
chat-go/
├── udp_server.go       # Server UDP (broadcast, logging, client tracking)
├── udp_client.go       # Client UDP (kirim/terima pesan, commands)
├── tcp_server.go       # Server TCP (auth, chat, file transfer, PM, logging)
├── tcp_client.go       # Client TCP (login, chat, kirim/terima file)
├── udp_chat.log        # File log pesan UDP (auto-generated)
├── tcp_chat.log        # File log aktivitas TCP (auto-generated)
├── received_files/     # Folder penyimpanan file yang diterima (auto-generated)
└── readme.md           # Dokumentasi proyek
```
