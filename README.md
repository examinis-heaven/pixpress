# PixPress — Image Compressor & Converter (CLI & GUI)

[![Build & Release](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml/badge.svg)](https://github.com/examinis-heaven/pixpress/actions/workflows/release.yml)

🌐 **Language:** **English** | [Bahasa Indonesia](README.id.md)

A **Go-based** application (100% pure Go, no CGo / no external DLLs) to **compress**, **convert**, and **resize** images in **2 versions**:
1. **CLI Version (`pixpress-cli.exe`)** — fast for terminal usage, automation, and parallel folder batch processing.
2. **GUI Version (`pixpress-gui.exe`)** — **Claymorphism + GSAP Motion Parallax** interface (multi-file drag & drop, quality/effort/lossless/resize controls, animated progress bars, space-saving statistics, single or `.zip` batch download, and built-in auto-updater).

## Complete List of 15 Supported Image Formats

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

## Project Structure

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
└── go.mod
```

## How to Build Both Versions (Standalone `.exe`)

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

## CLI Usage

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

## GUI Usage

Simply double-click `dist\pixpress-gui.exe` — the app opens a standalone desktop window (Edge/Chrome App Mode, or fallback to your default browser) with a **Claymorphism + GSAP Motion Parallax** interface:
- Drag & drop multiple image files at once (supports all 15 input formats).
- Pick the output format from a categorized dropdown (Modern Web, Standard, Classic & Desktop, Graphics & Technical).
- Configure **Quality**, **Effort**, **Lossless**, **Resize (Max Width/Height)**, and **Keep Smaller**.
- Interactive animated progress bar and download results individually or together in a single **`.ZIP`** archive.
- **Built-in Auto-Updater** (**Cek Update** button in the header) directly from GitHub Releases (`examinis-heaven/pixpress`).

## Auto-Updater Feature (GitHub Releases)

Both versions include a built-in auto-updater from `examinis-heaven/pixpress`:
- **CLI:**
  ```powershell
  .\pixpress-cli.exe -check-update   # Check if a newer version is available
  .\pixpress-cli.exe -update         # Automatically download & replace binary
  ```
- **GUI:** Click the **Cek Update** button in the top-right corner, then click **Perbarui Sekarang** when a new release is available.
- **Automated Releases (GitHub Actions):** Whenever you push a new version tag (e.g., `git tag v0.0.2 && git push origin v0.0.2`), the [.github/workflows/release.yml](.github/workflows/release.yml) workflow automatically builds `pixpress-cli.exe` & `pixpress-gui.exe` and publishes them to GitHub Releases.
