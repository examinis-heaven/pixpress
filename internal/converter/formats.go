package converter

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Format merepresentasikan format gambar yang didukung.
type Format string

const (
	FormatSame Format = "same"
	FormatJPEG Format = "jpg"
	FormatPNG  Format = "png"
	FormatWebP Format = "webp"
	FormatAVIF Format = "avif"
	FormatJXL  Format = "jxl"
	FormatHEIC Format = "heic"
	FormatGIF  Format = "gif"
	FormatBMP  Format = "bmp"
	FormatTIFF Format = "tiff"
	FormatICO  Format = "ico"
	FormatQOI  Format = "qoi"
	FormatTGA  Format = "tga"
	FormatPPM  Format = "ppm"
	FormatPGM  Format = "pgm"
	FormatPBM  Format = "pbm"
)

// FormatInfo menyimpan metadata untuk ditampilkan di CLI maupun GUI.
type FormatInfo struct {
	ID          Format   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Extensions  []string `json:"extensions"`
	MIME        string   `json:"mime"`
	CanDecode   bool     `json:"canDecode"`
	CanEncode   bool     `json:"canEncode"`
	HasQuality  bool     `json:"hasQuality"`
	HasLossless bool     `json:"hasLossless"`
	Description string   `json:"description"`
}

// AllFormats adalah katalog lengkap seluruh format gambar yang didukung.
var AllFormats = []FormatInfo{
	{ID: FormatAVIF, Name: "AVIF", Category: "Modern Web", Extensions: []string{".avif"}, MIME: "image/avif", CanDecode: true, CanEncode: true, HasQuality: true, HasLossless: true, Description: "AV1 Image File Format — kompresi paling efisien"},
	{ID: FormatWebP, Name: "WebP", Category: "Modern Web", Extensions: []string{".webp"}, MIME: "image/webp", CanDecode: true, CanEncode: true, HasQuality: true, HasLossless: true, Description: "Format web modern cepat (lossy & lossless)"},
	{ID: FormatJXL, Name: "JPEG XL (JXL)", Category: "Modern Web", Extensions: []string{".jxl"}, MIME: "image/jxl", CanDecode: true, CanEncode: true, HasQuality: true, HasLossless: true, Description: "Next-gen image format dengan kualitas tinggi"},
	{ID: FormatJPEG, Name: "JPEG / JPG", Category: "Standar", Extensions: []string{".jpg", ".jpeg", ".jpe"}, MIME: "image/jpeg", CanDecode: true, CanEncode: true, HasQuality: true, HasLossless: false, Description: "Standar foto universal"},
	{ID: FormatPNG, Name: "PNG", Category: "Standar", Extensions: []string{".png"}, MIME: "image/png", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Lossless dengan dukungan transparansi"},
	{ID: FormatGIF, Name: "GIF", Category: "Standar", Extensions: []string{".gif"}, MIME: "image/gif", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: false, Description: "Grafis 256 warna"},
	{ID: FormatBMP, Name: "BMP", Category: "Klasik & Desktop", Extensions: []string{".bmp"}, MIME: "image/bmp", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Bitmap Windows tanpa kompresi"},
	{ID: FormatTIFF, Name: "TIFF", Category: "Klasik & Desktop", Extensions: []string{".tif", ".tiff"}, MIME: "image/tiff", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Format cetak & arsip lossless (Deflate)"},
	{ID: FormatICO, Name: "ICO", Category: "Klasik & Desktop", Extensions: []string{".ico"}, MIME: "image/x-icon", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Ikon Windows (otomatis maks 256x256)"},
	{ID: FormatQOI, Name: "QOI", Category: "Grafis & Teknis", Extensions: []string{".qoi"}, MIME: "image/qoi", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Quite OK Image — lossless ultra-cepat"},
	{ID: FormatTGA, Name: "TGA (Targa)", Category: "Grafis & Teknis", Extensions: []string{".tga"}, MIME: "image/x-tga", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Truevision Targa untuk tekstur & grafis"},
	{ID: FormatPPM, Name: "PPM (Netpbm RGB)", Category: "Grafis & Teknis", Extensions: []string{".ppm", ".pnm"}, MIME: "image/x-portable-pixmap", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Portable Pixmap RGB biner (P6)"},
	{ID: FormatPGM, Name: "PGM (Netpbm Gray)", Category: "Grafis & Teknis", Extensions: []string{".pgm"}, MIME: "image/x-portable-graymap", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Portable Graymap skala abu-abu (P5)"},
	{ID: FormatPBM, Name: "PBM (Netpbm Mono)", Category: "Grafis & Teknis", Extensions: []string{".pbm"}, MIME: "image/x-portable-bitmap", CanDecode: true, CanEncode: true, HasQuality: false, HasLossless: true, Description: "Portable Bitmap hitam-putih (P4)"},
	{ID: FormatHEIC, Name: "HEIC / HEIF", Category: "Mobile", Extensions: []string{".heic", ".heif"}, MIME: "image/heic", CanDecode: true, CanEncode: false, HasQuality: false, HasLossless: false, Description: "Format kamera iPhone/Apple (khusus input/decode)"},
}

// SupportedInputExtensions adalah daftar ekstensi file gambar yang dapat dibaca.
var SupportedInputExtensions = map[string]Format{
	".jpg":  FormatJPEG,
	".jpeg": FormatJPEG,
	".jpe":  FormatJPEG,
	".png":  FormatPNG,
	".webp": FormatWebP,
	".avif": FormatAVIF,
	".jxl":  FormatJXL,
	".heic": FormatHEIC,
	".heif": FormatHEIC,
	".gif":  FormatGIF,
	".bmp":  FormatBMP,
	".tif":  FormatTIFF,
	".tiff": FormatTIFF,
	".ico":  FormatICO,
	".qoi":  FormatQOI,
	".tga":  FormatTGA,
	".ppm":  FormatPPM,
	".pnm":  FormatPPM,
	".pgm":  FormatPGM,
	".pbm":  FormatPBM,
}

// SupportedOutputFormats adalah daftar format yang dapat ditulis/di-encode.
var SupportedOutputFormats = map[Format]bool{
	FormatJPEG: true,
	FormatPNG:  true,
	FormatWebP: true,
	FormatAVIF: true,
	FormatJXL:  true,
	FormatGIF:  true,
	FormatBMP:  true,
	FormatTIFF: true,
	FormatICO:  true,
	FormatQOI:  true,
	FormatTGA:  true,
	FormatPPM:  true,
	FormatPGM:  true,
	FormatPBM:  true,
}

// ParseOutputFormat memvalidasi dan menormalisasi nama format output dari user.
func ParseOutputFormat(raw string) (Format, error) {
	s := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(raw, ".")))
	switch s {
	case "", "same", "auto":
		return FormatSame, nil
	case "jpg", "jpeg", "jpe":
		return FormatJPEG, nil
	case "png":
		return FormatPNG, nil
	case "webp":
		return FormatWebP, nil
	case "avif":
		return FormatAVIF, nil
	case "jxl", "jpegxl":
		return FormatJXL, nil
	case "gif":
		return FormatGIF, nil
	case "bmp":
		return FormatBMP, nil
	case "tif", "tiff":
		return FormatTIFF, nil
	case "ico":
		return FormatICO, nil
	case "qoi":
		return FormatQOI, nil
	case "tga", "targa":
		return FormatTGA, nil
	case "ppm", "pnm":
		return FormatPPM, nil
	case "pgm":
		return FormatPGM, nil
	case "pbm":
		return FormatPBM, nil
	default:
		return "", fmt.Errorf("format output tidak didukung: %q (gunakan: jpg, png, webp, avif, jxl, gif, bmp, tiff, ico, qoi, tga, ppm, pgm, pbm, atau same)", raw)
	}
}

// IsSupportedInput mengecek apakah file memiliki ekstensi gambar yang didukung.
func IsSupportedInput(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	_, ok := SupportedInputExtensions[ext]
	return ok
}

// DetectFormatFromExt menebak format dari ekstensi file.
func DetectFormatFromExt(path string) (Format, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	f, ok := SupportedInputExtensions[ext]
	return f, ok
}

// Extension mengembalikan ekstensi file dengan titik untuk sebuah format.
func (f Format) Extension() string {
	switch f {
	case FormatJPEG:
		return ".jpg"
	case FormatTIFF:
		return ".tiff"
	default:
		return "." + string(f)
	}
}

// MIME mengembalikan Content-Type MIME untuk sebuah format.
func (f Format) MIME() string {
	for _, info := range AllFormats {
		if info.ID == f {
			return info.MIME
		}
	}
	return "application/octet-stream"
}
