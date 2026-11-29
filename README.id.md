# PixPress — Image Compressor & Converter (Versi CLI & GUI)

[![Build & Release](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml/badge.svg)](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml)

🌐 **Bahasa:** [English](README.md) | **Bahasa Indonesia**

Aplikasi berbasis **Go** (100% tanpa CGo / tanpa DLL eksternal) untuk **compress**, **convert**, dan **resize** foto dalam **2 versi**:
1. **Versi CLI (`pixpress-cli.exe`)** — cepat untuk terminal, otomasi, dan batch folder paralel.
2. **Versi GUI (`pixpress-gui.exe`)** — antarmuka **Claymorphism + GSAP Motion Parallax** (drag & drop banyak file, pengaturan kualitas/effort/lossless/resize, animasi progress bar, statistik penghematan, unduh satuan atau sekaligus `.zip`, dan auto-updater bawaan).

## Daftar Lengkap 15 Format Gambar yang Didukung

| Kategori | Format | Ekstensi | Decode (Input) | Encode (Output) | Keterangan |
| --- | --- | --- | :---: | :---: | --- |
| **Modern Web** | **AVIF** | `.avif` | Ya | Ya | AV1 Image — kompresi paling hemat |
| **Modern Web** | **WebP** | `.webp` | Ya | Ya | Format web cepat (lossy & lossless) |
| **Modern Web** | **JPEG XL (JXL)** | `.jxl` | Ya | Ya | Next-gen format (lossy & lossless) |
| **Standar** | **JPEG / JPG** | `.jpg`, `.jpeg`, `.jpe` | Ya | Ya | Standar foto universal |
| **Standar** | **PNG** | `.png` | Ya | Ya | Lossless dengan transparansi |
| **Standar** | **GIF** | `.gif` | Ya | Ya | Grafis 256 warna |
| **Klasik & Desktop** | **BMP** | `.bmp` | Ya | Ya | Bitmap Windows |
| **Klasik & Desktop** | **TIFF** | `.tif`, `.tiff` | Ya | Ya | Format cetak & arsip lossless (Deflate) |
| **Klasik & Desktop** | **ICO** | `.ico` | Ya | Ya | Ikon Windows (otomatis maks 256×256) |
| **Grafis & Teknis** | **QOI** | `.qoi` | Ya | Ya | Quite OK Image — lossless ultra-cepat |
| **Grafis & Teknis** | **TGA (Targa)** | `.tga` | Ya | Ya | Truevision Targa untuk tekstur & grafis |
| **Grafis & Teknis** | **PPM** | `.ppm`, `.pnm` | Ya | Ya | Netpbm RGB biner (P6) |
| **Grafis & Teknis** | **PGM** | `.pgm` | Ya | Ya | Netpbm Grayscale biner (P5) |
| **Grafis & Teknis** | **PBM** | `.pbm` | Ya | Ya | Netpbm Monochrome biner (P4) |
| **Mobile** | **HEIC / HEIF** | `.heic`, `.heif` | Ya | — | Format kamera iPhone/Apple (input) |

> Catatan: Input `HEIC/HEIF` dengan format target `same` akan otomatis dikonversi ke `JPG`.

## Struktur Proyek

```text
pixpress/
├── .github/workflows/release.yml # Auto-build & publish GitHub Releases saat push tag v*
├── cmd/
│   ├── cli/main.go               # Entry point versi CLI
│   └── gui/
│       ├── main.go               # Entry point versi GUI (server lokal + jendela desktop)
│       └── ui/index.html         # Antarmuka Claymorphism + GSAP Parallax (embed.FS)
├── internal/
│   ├── codec/
│   │   ├── ico/ico.go            # Pure-Go ICO encoder & decoder
│   │   └── pnm/pnm.go            # Pure-Go Netpbm (PPM/PGM/PBM) encoder & decoder
│   ├── converter/
│   │   ├── formats.go            # Katalog & validasi 15 format gambar
│   │   └── converter.go          # Engine decode, resize, alpha-flatten, & encode
│   ├── runner/
│   │   └── runner.go             # Batch runner paralel untuk CLI
│   └── updater/
│       └── updater.go            # Auto-updater dari GitHub Releases
├── build.ps1                     # Script build otomatis kedua versi (.exe)
└── go.mod
```

## Cara Build Kedua Versi (Standalone `.exe`)

Setelah di-build, kedua file `.exe` dapat dijalankan langsung di komputer Windows mana pun **tanpa perlu menginstal Go**.

```powershell
# 1. Jika Go belum terpasang di mesin build:
winget install GoLang.Go

# 2. Jalankan script build (otomatis menghasilkan CLI + GUI di folder dist\):
.\build.ps1
```

Hasil build:
- `dist\pixpress-cli.exe` — Versi CLI
- `dist\pixpress-gui.exe` — Versi GUI (dibangun dengan `-H windowsgui` tanpa jendela terminal hitam)

## Penggunaan Versi CLI

```powershell
# Lihat tabel 15 format yang didukung
.\dist\pixpress-cli.exe -formats

# Kompres 1 foto dengan kualitas 75 (format tetap sama)
.\dist\pixpress-cli.exe -i foto.jpg -q 75

# Convert PNG ke AVIF (kualitas 65, effort 7)
.\dist\pixpress-cli.exe -i gambar.png -f avif -q 65 -effort 7

# Convert ke WebP (otomatis deteksi format dari ekstensi -o)
.\dist\pixpress-cli.exe -i foto.png -o hasil.webp -q 80

# Convert ke JPEG XL (JXL) mode lossless
.\dist\pixpress-cli.exe -i foto.png -f jxl -lossless

# Convert ke ICO / QOI / TGA / TIFF / PPM / PGM / PBM
.\dist\pixpress-cli.exe -i logo.png -f ico
.\dist\pixpress-cli.exe -i tekstur.png -f qoi

# Batch convert seluruh folder (+ subfolder) ke AVIF & resize lebar maks 1920px
.\dist\pixpress-cli.exe -i .\koleksi-foto -o .\hasil-avif -f avif -q 70 -width 1920 -r
```

## Penggunaan Versi GUI

Cukup klik ganda `dist\pixpress-gui.exe` — aplikasi akan langsung membuka jendela desktop mandiri (Edge/Chrome App Mode, atau fallback ke browser default) dengan antarmuka **Claymorphism + GSAP Motion Parallax**:
- Tarik & lepaskan banyak file gambar sekaligus (mendukung semua 15 format input).
- Pilih format output dari dropdown berkategori (Modern Web, Standar, Klasik & Desktop, Grafis & Teknis).
- Atur **Quality**, **Effort**, **Lossless**, **Resize (Max Width/Height)**, dan **Keep Smaller**.
- Animasi progress bar interaktif dan unduh hasil satuan atau sekaligus dalam 1 file **`.ZIP`**.
- **Auto-Updater bawaan** (tombol **Cek Update** di header) langsung dari GitHub Releases (`examinis-heaven/pixpress`).

## Fitur Auto-Updater (GitHub Releases)

Kedua versi sudah dilengkapi fitur auto-updater dari repository `examinis-heaven/pixpress`:
- **CLI:**
  ```powershell
  .\pixpress-cli.exe -check-update   # Cek apakah ada versi baru
  .\pixpress-cli.exe -update         # Unduh & perbarui binary otomatis
  ```
- **GUI:** Klik tombol **Cek Update** di pojok kanan atas, lalu klik **Perbarui Sekarang** jika ada rilis baru.
- **Rilis Otomatis (GitHub Actions):** Setiap kali Anda push tag versi baru (misal `git tag v0.0.2 && git push origin v0.0.2`), workflow [.github/workflows/release.yml](.github/workflows/release.yml) otomatis mem-build `pixpress-cli.exe` & `pixpress-gui.exe` dan memublikasikannya ke GitHub Releases.
