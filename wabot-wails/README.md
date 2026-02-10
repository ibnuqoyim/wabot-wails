# WhatsApp Bot Desktop

Aplikasi desktop WhatsApp bot yang dibangun dengan Go dan Wails.

## Fitur

- ✅ Koneksi akun WhatsApp via QR code
- ✅ Lihat pesan masuk secara real-time
- ✅ Session management (tidak perlu scan QR setiap kali buka aplikasi)
- ✅ UI modern dengan tema WhatsApp dark mode

## Prerequisites

Pastikan Anda sudah menginstall:

- [Go](https://golang.org/dl/) (versi 1.21+)
- [Node.js](https://nodejs.org/) (versi 15+)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)

### Install Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

## Instalasi

1. Clone atau download repository ini
2. Install dependencies frontend:

```bash
cd frontend
npm install
cd ..
```

3. Install dependencies Go:

```bash
go mod download
```

## Development Mode

Jalankan aplikasi dalam mode development:

```bash
wails dev
```

Aplikasi akan terbuka dengan hot-reload enabled. Setiap perubahan pada kode akan otomatis di-reload.

## Build Aplikasi

Build aplikasi untuk production:

```bash
wails build
```

Executable akan tersedia di folder `build/bin/`.

## Cara Menggunakan

### 1. Login dengan QR Code

1. Buka aplikasi
2. Klik tombol "Connect WhatsApp"
3. QR code akan muncul
4. Buka WhatsApp di HP → Settings → Linked Devices → Link a Device
5. Scan QR code yang muncul di aplikasi
6. Tunggu hingga status berubah menjadi "Connected"

### 2. Melihat Pesan Masuk

Setelah terkoneksi, semua pesan yang masuk akan otomatis muncul di aplikasi. Pesan akan di-refresh setiap 3 detik.

### 3. Logout

Klik tombol "Logout" di pojok kanan atas untuk disconnect dan menghapus session WhatsApp.

## Struktur Project

```
wabot-wails/
├── main.go                 # Entry point aplikasi
├── app.go                  # App struct dengan method untuk frontend
├── whatsapp/
│   ├── client.go          # WhatsApp client management
│   ├── message.go         # Message parsing dan storage
├── frontend/
│   ├── src/
│   │   ├── App.svelte              # Main component
│   │   ├── components/
│   │   │   ├── LoginView.svelte    # Login & QR display
│   │   │   ├── MessageView.svelte  # Message list
│   │   │   └── MessageItem.svelte  # Single message item
│   │   └── style.css               # Global styles
│   └── package.json
├── go.mod
└── wails.json
```

## Teknologi

- **Backend**: Go dengan [whatsmeow](https://github.com/tulir/whatsmeow) library
- **Frontend**: Svelte dengan Vite
- **Desktop Framework**: [Wails v2](https://wails.io/)
- **Database**: SQLite untuk session storage

## Troubleshooting

### QR Code tidak muncul

- Pastikan koneksi internet stabil
- Coba restart aplikasi

### Pesan tidak muncul

- Pastikan status koneksi "Connected"
- Pesan akan auto-refresh setiap 3 detik
- Coba kirim pesan test ke nomor yang terkoneksi

### Build error di Windows

Pastikan WebView2 runtime sudah terinstall. Jalankan:

```bash
wails doctor
```

untuk mengecek dependencies.

## License

MIT
