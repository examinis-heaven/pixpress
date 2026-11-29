package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"pixpress/internal/converter"
	"pixpress/internal/runner"
	"pixpress/internal/updater"
)

const appVersion = "0.0.1"

func main() {
	updater.CleanupOldBinary()

	var (
		inputPath   string
		outputPath  string
		formatStr   string
		quality     int
		effort      int
		lossless    bool
		maxWidth    int
		maxHeight   int
		recursive   bool
		workers     int
		overwrite   bool
		keepSmaller bool
		showFormats bool
		showVersion bool
		checkUpdate bool
		applyUpdate bool
	)

	flag.StringVar(&inputPath, "i", "", "Path file atau folder input (bisa juga sebagai argumen terakhir)")
	flag.StringVar(&inputPath, "input", "", "Path file atau folder input")
	flag.StringVar(&outputPath, "o", "", "Path file atau folder output (opsional)")
	flag.StringVar(&outputPath, "output", "", "Path file atau folder output (opsional)")
	flag.StringVar(&formatStr, "f", "same", "Format output: same, avif, webp, jxl, jpg, png, gif, bmp, tiff, ico, qoi, tga, ppm, pgm, pbm")
	flag.StringVar(&formatStr, "format", "same", "Format output: same, avif, webp, jxl, jpg, png, gif, bmp, tiff, ico, qoi, tga, ppm, pgm, pbm")
	flag.IntVar(&quality, "q", 80, "Kualitas kompresi 1-100 (default 80)")
	flag.IntVar(&quality, "quality", 80, "Kualitas kompresi 1-100 (default 80)")
	flag.IntVar(&effort, "effort", 6, "Tingkat usaha kompresi 1-10 (lebih tinggi = ukuran lebih kecil, lebih lambat)")
	flag.BoolVar(&lossless, "lossless", false, "Aktifkan mode lossless (untuk webp, avif, jxl, png)")
	flag.IntVar(&maxWidth, "width", 0, "Lebar maksimal dalam piksel (rasio aspek dipertahankan)")
	flag.IntVar(&maxHeight, "height", 0, "Tinggi maksimal dalam piksel (rasio aspek dipertahankan)")
	flag.BoolVar(&recursive, "r", false, "Proses subfolder secara rekursif jika input berupa folder")
	flag.BoolVar(&recursive, "recursive", false, "Proses subfolder secara rekursif jika input berupa folder")
	flag.IntVar(&workers, "w", runtime.NumCPU(), "Jumlah worker paralel")
	flag.IntVar(&workers, "workers", runtime.NumCPU(), "Jumlah worker paralel")
	flag.BoolVar(&overwrite, "overwrite", false, "Timpa file output jika sudah ada")
	flag.BoolVar(&keepSmaller, "keep-smaller", false, "Pertahankan file asli jika hasil kompresi lebih besar (format sama)")
	flag.BoolVar(&showFormats, "formats", false, "Tampilkan daftar lengkap format input & output yang didukung")
	flag.BoolVar(&showVersion, "version", false, "Tampilkan versi program")
	flag.BoolVar(&checkUpdate, "check-update", false, "Periksa apakah ada versi terbaru di GitHub")
	flag.BoolVar(&applyUpdate, "update", false, "Unduh & perbarui pixpress-cli otomatis dari GitHub Releases")

	flag.Usage = printUsage
	flag.Parse()

	if showVersion {
		fmt.Printf("pixpress-cli v%s\n", appVersion)
		return
	}

	if checkUpdate || applyUpdate {
		handleUpdate(applyUpdate)
		return
	}

	if showFormats {
		printSupportedFormats()
		return
	}

	if inputPath == "" && flag.NArg() > 0 {
		inputPath = flag.Arg(0)
	}
	if inputPath == "" {
		printUsage()
		os.Exit(1)
	}

	targetFormat, err := converter.ParseOutputFormat(formatStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	cfg := runner.Config{
		InputPath:  inputPath,
		OutputPath: outputPath,
		Recursive:  recursive,
		Workers:    workers,
		Options: converter.Options{
			TargetFormat: targetFormat,
			Quality:      quality,
			Effort:       effort,
			Lossless:     lossless,
			MaxWidth:     maxWidth,
			MaxHeight:    maxHeight,
			Overwrite:    overwrite,
			KeepSmaller:  keepSmaller,
		},
	}

	summary, err := runner.Run(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	printSummary(summary)
	if summary.Failed > 0 {
		os.Exit(1)
	}
}

func printSummary(s runner.Summary) {
	fmt.Println("------------------------------------------------------------------------")
	fmt.Printf("Selesai dalam %s | Total: %d | Berhasil: %d | Skip: %d | Gagal: %d\n",
		s.Elapsed.Round(time.Millisecond),
		s.TotalFiles,
		s.Succeeded,
		s.Skipped,
		s.Failed,
	)
	if s.TotalOrig > 0 {
		saved := s.TotalOrig - s.TotalNew
		pct := float64(saved) / float64(s.TotalOrig) * 100.0
		fmt.Printf("Ukuran: %s -> %s (Hemat %s / %.1f%%)\n",
			runner.FormatBytes(s.TotalOrig),
			runner.FormatBytes(s.TotalNew),
			runner.FormatBytes(absInt64(saved)),
			pct,
		)
	}
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func handleUpdate(doApply bool) {
	fmt.Printf("Memeriksa update dari github.com/%s ...\n", updater.DefaultRepo)
	info, err := updater.Check(appVersion, "pixpress-cli")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gagal memeriksa update: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Versi saat ini : v%s\n", info.CurrentVersion)
	fmt.Printf("Versi terbaru  : v%s\n", info.LatestVersion)

	if !info.UpdateAvailable {
		fmt.Println("Aplikasi sudah menggunakan versi terbaru.")
		return
	}

	fmt.Printf("Update tersedia! Rilis: %s\n", info.ReleaseURL)
	if !doApply {
		fmt.Println("Jalankan dengan flag -update untuk memperbarui otomatis.")
		return
	}

	if info.DownloadURL == "" {
		fmt.Fprintf(os.Stderr, "Binary rilis untuk sistem ini tidak ditemukan pada rilis v%s.\n", info.LatestVersion)
		os.Exit(1)
	}

	fmt.Printf("Mengunduh %s (%s) ...\n", info.AssetName, runner.FormatBytes(info.AssetSize))
	if err := updater.Apply(info.DownloadURL); err != nil {
		fmt.Fprintf(os.Stderr, "Gagal menerapkan update: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Berhasil diperbarui ke v%s! Jalankan ulang perintah untuk memakai versi baru.\n", info.LatestVersion)
}

func printSupportedFormats() {
	fmt.Printf("%-8s %-18s %-18s %-8s %-8s %s\n", "ID", "FORMAT", "EKSTENSI", "DECODE", "ENCODE", "KETERANGAN")
	fmt.Println(strings.Repeat("-", 96))
	for _, f := range converter.AllFormats {
		dec := "Tidak"
		if f.CanDecode {
			dec = "Ya"
		}
		enc := "Tidak"
		if f.CanEncode {
			enc = "Ya"
		}
		fmt.Printf("%-8s %-18s %-18s %-8s %-8s %s\n",
			string(f.ID),
			f.Name,
			strings.Join(f.Extensions, ", "),
			dec,
			enc,
			f.Description,
		)
	}
}

func printUsage() {
	fmt.Printf(`pixpress-cli v%s — CLI Compress & Convert Foto Lengkap (15 Format Gambar)

Penggunaan:
  pixpress-cli [opsi] -i <file_atau_folder>
  pixpress-cli [opsi] <file_atau_folder>

Contoh:
  # Kompres 1 foto dengan kualitas 75 (format tetap sama)
  pixpress-cli -i foto.jpg -q 75

  # Convert PNG ke AVIF (kualitas 65, effort 7)
  pixpress-cli -i gambar.png -f avif -q 65 -effort 7

  # Convert ke WebP secara cepat (otomatis deteksi format dari ekstensi -o)
  pixpress-cli -i foto.png -o hasil.webp -q 80

  # Convert ke JPEG XL (JXL) lossless
  pixpress-cli -i foto.png -f jxl -lossless

  # Convert ke Windows Icon (ICO) atau QOI / TGA / TIFF / PPM
  pixpress-cli -i logo.png -f ico
  pixpress-cli -i tekstur.png -f tga

  # Batch convert seluruh folder (+ subfolder) ke AVIF & resize lebar maks 1920px
  pixpress-cli -i ./koleksi-foto -o ./hasil-avif -f avif -q 70 -width 1920 -r

  # Lihat tabel lengkap 15 format yang didukung
  pixpress-cli -formats

  # Cek & perbarui versi otomatis dari GitHub
  pixpress-cli -check-update
  pixpress-cli -update

Opsi:
`, appVersion)
	flag.PrintDefaults()
}
