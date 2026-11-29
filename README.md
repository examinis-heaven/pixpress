# PixPress — Image Compressor & Converter (CLI & GUI)

[![Build & Release](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml/badge.svg)](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **Note:** GitHub Markdown strips `<script>` / JavaScript for security, so language switching below uses native interactive `<details>` toggles inside this single file.

<details open>
<summary><strong>🇬🇧 English</strong> (Click to collapse / expand)</summary>

A **Go-based** application (100% pure Go, no CGo / no external DLLs) to **compress**, **convert**, and **resize** images in **2 versions**:
1. **CLI Version (`pixpress-cli.exe`)** — fast for terminal usage, automation, and parallel folder batch processing.
2. **GUI Version (`pixpress-gui.exe`)** — **Claymorphism + GSAP Motion Parallax** interface (multi-file drag & drop, quality/effort/lossless/resize controls, animated progress bars, space-saving statistics, single or `.zip` batch download, and built-in auto-updater).

### Complete List of 15 Supported Image Formats

| Category | Format | Extensions | Decode (Input) | Encode (Output) | Notes |
| --- | --- | --- | :---: | :---: | --- |
| **Modern Web** | **AVIF** | `.avif` | Yes | Yes | AV1 Image — highest compression efficiency |
| **Modern Web** | **WebP** | `.webp` | Yes | Yes | Fast web format (lossy & lossless) |
| **Modern Web** | **JPEG XL (JXL)** | `.jxl` | Yes | Yes | Next-gen format (lossy & lossless) |
| **Standard** | **JPEG / JPG** | `.jpg`, `.jpeg`, `.jpe` | Yes | Yes | Universal photo standard |
| **Standard** | **PNG** | `.png` | Yes | Yes | Lossless with transparency |
| **Standard** | **GIF** | `.gif` | Yes | Yes | 256-color graphics |
| **Classic & Desktop** | **BMP** | `.bmp` | Yes | Yes | Windows Bitmap |
| **Classic & Desktop** | **TIFF** | `.tif`, `.tiff` | Yes | Yes | Print & lossless archival format (Deflate) |
| **Classic & Desktop** | **ICO** | `.ico` | Yes | Yes | Windows Icon (automatically capped at 256×256) |
| **Graphics & Technical** | **QOI** | `.qoi` | Yes | Yes | Quite OK Image — ultra-fast lossless |
| **Graphics & Technical** | **TGA (Targa)** | `.tga` | Yes | Yes | Truevision Targa for textures & graphics |
| **Graphics & Technical** | **PPM** | `.ppm`, `.pnm` | Yes | Yes | Netpbm Binary RGB (P6) |
| **Graphics & Technical** | **PGM** | `.pgm` | Yes | Yes | Netpbm Binary Grayscale (P5) |
| **Graphics & Technical** | **PBM** | `.pbm` | Yes | Yes | Netpbm Binary Monochrome (P4) |
| **Mobile** | **HEIC / HEIF** | `.heic`, `.heif` | Yes | — | iPhone/Apple camera format (input) |

> Note: `HEIC/HEIF` inputs with target format `same` are automatically converted to `JPG`.

### Project Structure

```text
pixpress/
├── .github/workflows/release.yml # Auto-build & publish GitHub Releases on v* tag push
├── cmd/
│   ├── cli/main.go               # CLI version entry point
│   └── gui/
│       ├── main.go               # GUI version entry point (local server + desktop window)
│       └── ui/index.html         # Claymorphism + GSAP Parallax UI (embed.FS)
├── internal/
│   ├── codec/
│   │   ├── ico/ico.go            # Pure-Go ICO encoder & decoder
│   │   └── pnm/pnm.go            # Pure-Go Netpbm (PPM/PGM/PBM) encoder & decoder
│   ├── converter/
│   │   ├── formats.go            # Catalog & validation for 15 image formats
│   │   └── converter.go          # Decode, resize, alpha-flatten, & encode engine
│   ├── runner/
│   │   └── runner.go             # Parallel batch runner for CLI
│   └── updater/
│       └── updater.go            # Auto-updater from GitHub Releases
├── build.ps1                     # Automated build script for both versions (.exe)
├── LICENSE                       # MIT License (EN & ID)
└── go.mod
```

### How to Build Both Versions (Standalone `.exe`)

Once built, both `.exe` binaries can run directly on any Windows machine **without installing Go**.

```powershell
# 1. If Go is not installed on the build machine:
winget install GoLang.Go

# 2. Run the build script (automatically outputs CLI + GUI into dist\):
.\build.ps1
```

Build outputs:
- `dist\pixpress-cli.exe` — CLI version
- `dist\pixpress-gui.exe` — GUI version (built with `-H windowsgui`, no black console window)

### CLI Usage

```powershell
# Show the table of 15 supported formats
.\dist\pixpress-cli.exe -formats

# Compress 1 photo at quality 75 (keep original format)
.\dist\pixpress-cli.exe -i photo.jpg -q 75

# Convert PNG to AVIF (quality 65, effort 7)
.\dist\pixpress-cli.exe -i image.png -f avif -q 65 -effort 7

# Convert to WebP (auto-detect format from -o extension)
.\dist\pixpress-cli.exe -i photo.png -o output.webp -q 80

# Convert to JPEG XL (JXL) in lossless mode
.\dist\pixpress-cli.exe -i photo.png -f jxl -lossless

# Convert to ICO / QOI / TGA / TIFF / PPM / PGM / PBM
.\dist\pixpress-cli.exe -i logo.png -f ico
.\dist\pixpress-cli.exe -i texture.png -f qoi

# Batch convert an entire folder (+ subfolders) to AVIF & resize max width to 1920px
.\dist\pixpress-cli.exe -i .\photos -o .\output-avif -f avif -q 70 -width 1920 -r
```

### GUI Usage

Simply double-click `dist\pixpress-gui.exe` — the app opens a standalone desktop window (Edge/Chrome App Mode, or fallback to your default browser) with a **Claymorphism + GSAP Motion Parallax** interface:
- Drag & drop multiple image files at once (supports all 15 input formats).
- Pick the output format from a categorized dropdown (Modern Web, Standard, Classic & Desktop, Graphics & Technical).
- Configure **Quality**, **Effort**, **Lossless**, **Resize (Max Width/Height)**, and **Keep Smaller**.
- Interactive animated progress bar and download results individually or together in a single **`.ZIP`** archive.
- **Built-in Auto-Updater** (**Cek Update** button in the header) directly from GitHub Releases (`examinis-heaven/pixpress`).

### Auto-Updater Feature (GitHub Releases)

Both versions include a built-in auto-updater from `examinis-heaven/pixpress`:
- **CLI:**
  ```powershell
  .\pixpress-cli.exe -check-update   # Check if a newer version is available
  .\pixpress-cli.exe -update         # Automatically download & replace binary
  ```
- **GUI:** Click the **Cek Update** button in the top-right corner, then click **Perbarui Sekarang** when a new release is available.
- **Automated Releases (GitHub Actions):** Whenever you push a new version tag (e.g., `git tag v0.0.2 && git push origin v0.0.2`), the [.github/workflows/release.yml](.github/workflows/release.yml) workflow automatically builds `pixpress-cli.exe` & `pixpress-gui.exe` and publishes them to GitHub Releases.

### License

Licensed under the [MIT License (English & Bahasa Indonesia)](LICENSE).

</details>

---

<details>
<summary><strong>🇮🇩 Bahasa Indonesia</strong> (Klik untuk membuka / menutup)</summary>

Aplikasi berbasis **Go** (100% tanpa CGo / tanpa DLL eksternal) untuk **compress**, **convert**, dan **resize** foto dalam **2 versi**:
1. **Versi CLI (`pixpress-cli.exe`)** — cepat untuk terminal, otomasi, dan batch folder paralel.
2. **Versi GUI (`pixpress-gui.exe`)** — antarmuka **Claymorphism + GSAP Motion Parallax** (drag & drop banyak file, pengaturan kualitas/effort/lossless/resize, animasi progress bar, statistik penghematan, unduh satuan atau sekaligus `.zip`, dan auto-updater bawaan).

### Daftar Lengkap 15 Format Gambar yang Didukung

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

### Struktur Proyek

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
├── LICENSE                       # Lisensi MIT (EN & ID)
└── go.mod
```

### Cara Build Kedua Versi (Standalone `.exe`)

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

### Penggunaan Versi CLI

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

### Penggunaan Versi GUI

Cukup klik ganda `dist\pixpress-gui.exe` — aplikasi akan langsung membuka jendela desktop mandiri (Edge/Chrome App Mode, atau fallback ke browser default) dengan antarmuka **Claymorphism + GSAP Motion Parallax**:
- Tarik & lepaskan banyak file gambar sekaligus (mendukung semua 15 format input).
- Pilih format output dari dropdown berkategori (Modern Web, Standar, Klasik & Desktop, Grafis & Teknis).
- Atur **Quality**, **Effort**, **Lossless**, **Resize (Max Width/Height)**, dan **Keep Smaller**.
- Animasi progress bar interaktif dan unduh hasil satuan atau sekaligus dalam 1 file **`.ZIP`**.
- **Auto-Updater bawaan** (tombol **Cek Update** di header) langsung dari GitHub Releases (`examinis-heaven/pixpress`).

### Fitur Auto-Updater (GitHub Releases)

Kedua versi sudah dilengkapi fitur auto-updater dari repository `examinis-heaven/pixpress`:
- **CLI:**
  ```powershell
  .\pixpress-cli.exe -check-update   # Cek apakah ada versi baru
  .\pixpress-cli.exe -update         # Unduh & perbarui binary otomatis
  ```
- **GUI:** Klik tombol **Cek Update** di pojok kanan atas, lalu klik **Perbarui Sekarang** jika ada rilis baru.
- **Rilis Otomatis (GitHub Actions):** Setiap kali Anda push tag versi baru (misal `git tag v0.0.2 && git push origin v0.0.2`), workflow [.github/workflows/release.yml](.github/workflows/release.yml) otomatis mem-build `pixpress-cli.exe` & `pixpress-gui.exe` dan memublikasikannya ke GitHub Releases.

### Lisensi

Menggunakan [Lisensi MIT (English & Bahasa Indonesia)](LICENSE).

</details>
