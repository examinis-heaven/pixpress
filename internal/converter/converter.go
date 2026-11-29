package converter

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/ftrvxmtrx/tga"
	"github.com/gen2brain/avif"
	"github.com/gen2brain/heic"
	"github.com/gen2brain/jpegxl"
	"github.com/gen2brain/webp"
	"github.com/xfmoulet/qoi"
	"golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	"golang.org/x/image/tiff"

	"compres-foto/internal/codec/ico"
	"compres-foto/internal/codec/pnm"
)

// Options mengatur parameter kompresi, konversi, dan resize gambar.
type Options struct {
	TargetFormat Format // Format target (FormatSame = pertahankan format asli)
	Quality      int    // Kualitas 1-100 (default 80)
	Effort       int    // Usaha kompresi 1-10 (default 6; lebih tinggi = file lebih kecil tapi lebih lambat)
	Lossless     bool   // Mode lossless (untuk webp, avif, jxl, png)
	MaxWidth     int    // Lebar maksimal (0 = tidak di-resize)
	MaxHeight    int    // Tinggi maksimal (0 = tidak di-resize)
	Overwrite    bool   // Timpa file output jika sudah ada
	KeepSmaller  bool   // Jika format sama dan hasil lebih besar dari file asli, pakai file asli
}

// Result menyimpan ringkasan hasil proses satu file.
type Result struct {
	InputPath    string `json:"inputPath"`
	OutputPath   string `json:"outputPath"`
	InputFormat  Format `json:"inputFormat"`
	OutputFormat Format `json:"outputFormat"`
	OrigSize     int64  `json:"origSize"`
	NewSize      int64  `json:"newSize"`
	OrigWidth    int    `json:"origWidth"`
	OrigHeight   int    `json:"origHeight"`
	NewWidth     int    `json:"newWidth"`
	NewHeight    int    `json:"newHeight"`
	Skipped      bool   `json:"skipped"`
	SkipReason   string `json:"skipReason,omitempty"`
	KeptOriginal bool   `json:"keptOriginal"`
}

// ProcessBytes memproses gambar dari memori (dipakai oleh GUI dan ProcessFile).
func ProcessBytes(rawInput []byte, filename string, opts Options) ([]byte, Result, error) {
	res := Result{
		InputPath: filename,
		OrigSize:  int64(len(rawInput)),
	}

	img, detectedName, err := decodeImage(rawInput, filename)
	if err != nil {
		return nil, res, fmt.Errorf("gagal decode gambar: %w", err)
	}

	inFormat := normalizeDecodedFormat(detectedName, filename)
	res.InputFormat = inFormat

	outFormat := opts.TargetFormat
	if outFormat == FormatSame || outFormat == "" {
		if inFormat == FormatHEIC || !SupportedOutputFormats[inFormat] {
			// HEIC hanya mendukung decode; fallback ke JPEG jika target "same"
			outFormat = FormatJPEG
		} else {
			outFormat = inFormat
		}
	}
	res.OutputFormat = outFormat

	bounds := img.Bounds()
	res.OrigWidth = bounds.Dx()
	res.OrigHeight = bounds.Dy()

	if opts.MaxWidth > 0 || opts.MaxHeight > 0 {
		img = resizeFit(img, opts.MaxWidth, opts.MaxHeight)
	}
	newBounds := img.Bounds()
	res.NewWidth = newBounds.Dx()
	res.NewHeight = newBounds.Dy()

	var outBuf bytes.Buffer
	if err := encodeImage(&outBuf, img, outFormat, opts); err != nil {
		return nil, res, fmt.Errorf("gagal encode ke %s: %w", outFormat, err)
	}

	outBytes := outBuf.Bytes()

	if opts.KeepSmaller &&
		inFormat == outFormat &&
		res.OrigWidth == res.NewWidth &&
		res.OrigHeight == res.NewHeight &&
		int64(len(outBytes)) >= res.OrigSize {
		outBytes = rawInput
		res.KeptOriginal = true
	}

	res.NewSize = int64(len(outBytes))
	return outBytes, res, nil
}

// ProcessFile membaca gambar dari inputPath, melakukan resize jika diminta,
// lalu meng-encode dan menyimpannya ke outputPath.
func ProcessFile(inputPath, outputPath string, opts Options) (Result, error) {
	res := Result{
		InputPath:  inputPath,
		OutputPath: outputPath,
	}

	inInfo, err := os.Stat(inputPath)
	if err != nil {
		return res, fmt.Errorf("gagal membaca info file input: %w", err)
	}
	res.OrigSize = inInfo.Size()

	if !opts.Overwrite {
		if _, err := os.Stat(outputPath); err == nil {
			res.Skipped = true
			res.SkipReason = "file output sudah ada (gunakan -overwrite untuk menimpa)"
			return res, nil
		}
	}

	rawInput, err := os.ReadFile(inputPath)
	if err != nil {
		return res, fmt.Errorf("gagal membaca file input: %w", err)
	}

	outBytes, procRes, err := ProcessBytes(rawInput, inputPath, opts)
	if err != nil {
		procRes.OutputPath = outputPath
		return procRes, err
	}
	procRes.OutputPath = outputPath

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return procRes, fmt.Errorf("gagal membuat direktori output: %w", err)
	}

	if err := os.WriteFile(outputPath, outBytes, 0o644); err != nil {
		return procRes, fmt.Errorf("gagal menyimpan file output: %w", err)
	}

	return procRes, nil
}

func decodeImage(raw []byte, filename string) (image.Image, string, error) {
	if len(raw) < 4 {
		return nil, "", fmt.Errorf("file terlalu kecil atau kosong")
	}

	r := func() *bytes.Reader { return bytes.NewReader(raw) }

	// 1. PNG
	if len(raw) >= 8 && bytes.Equal(raw[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		img, err := png.Decode(r())
		return img, "png", err
	}
	// 2. JPEG
	if raw[0] == 0xff && raw[1] == 0xd8 && raw[2] == 0xff {
		img, err := jpeg.Decode(r())
		return img, "jpeg", err
	}
	// 3. GIF
	if len(raw) >= 6 && (bytes.Equal(raw[:6], []byte("GIF87a")) || bytes.Equal(raw[:6], []byte("GIF89a"))) {
		img, err := gif.Decode(r())
		return img, "gif", err
	}
	// 4. WebP
	if len(raw) >= 12 && bytes.Equal(raw[:4], []byte("RIFF")) && bytes.Equal(raw[8:12], []byte("WEBP")) {
		img, err := webp.Decode(r())
		return img, "webp", err
	}
	// 5. JPEG XL (codestream atau ISO BMFF container)
	if (raw[0] == 0xff && raw[1] == 0x0a) ||
		(len(raw) >= 12 && bytes.Equal(raw[:12], []byte{0x00, 0x00, 0x00, 0x0c, 'J', 'X', 'L', ' ', 0x0d, 0x0a, 0x87, 0x0a})) {
		img, err := jpegxl.Decode(r())
		return img, "jxl", err
	}
	// 6. ISO BMFF (AVIF / HEIC / HEIF)
	if len(raw) >= 12 && bytes.Equal(raw[4:8], []byte("ftyp")) {
		headerEnd := len(raw)
		if headerEnd > 64 {
			headerEnd = 64
		}
		ftypBox := raw[8:headerEnd]
		if bytes.Contains(ftypBox, []byte("avif")) || bytes.Contains(ftypBox, []byte("avis")) {
			img, err := avif.Decode(r())
			return img, "avif", err
		}
		if bytes.Contains(ftypBox, []byte("heic")) || bytes.Contains(ftypBox, []byte("heix")) ||
			bytes.Contains(ftypBox, []byte("hevc")) || bytes.Contains(ftypBox, []byte("hevx")) ||
			bytes.Contains(ftypBox, []byte("mif1")) || bytes.Contains(ftypBox, []byte("msf1")) {
			img, err := heic.Decode(r())
			return img, "heic", err
		}
	}
	// 7. BMP
	if raw[0] == 'B' && raw[1] == 'M' {
		img, err := bmp.Decode(r())
		return img, "bmp", err
	}
	// 8. TIFF
	if (raw[0] == 'I' && raw[1] == 'I' && raw[2] == 42 && raw[3] == 0) ||
		(raw[0] == 'M' && raw[1] == 'M' && raw[2] == 0 && raw[3] == 42) {
		img, err := tiff.Decode(r())
		return img, "tiff", err
	}
	// 9. QOI
	if bytes.Equal(raw[:4], []byte("qoif")) {
		img, err := qoi.Decode(r())
		return img, "qoi", err
	}
	// 10. ICO
	if raw[0] == 0 && raw[1] == 0 && (raw[2] == 1 || raw[2] == 2) && raw[3] == 0 {
		img, err := ico.Decode(r())
		return img, "ico", err
	}
	// 11. Netpbm (P1..P6)
	if raw[0] == 'P' && raw[1] >= '1' && raw[1] <= '6' &&
		(raw[2] == ' ' || raw[2] == '\t' || raw[2] == '\r' || raw[2] == '\n' || raw[2] == '#') {
		img, err := pnm.Decode(r())
		fmtName := "ppm"
		switch raw[1] {
		case '2', '5':
			fmtName = "pgm"
		case '1', '4':
			fmtName = "pbm"
		}
		return img, fmtName, err
	}
	// 12. TGA (tidak punya magic header baku, cek ekstensi atau fallback terakhir)
	if strings.EqualFold(filepath.Ext(filename), ".tga") {
		img, err := tga.Decode(r())
		return img, "tga", err
	}

	// Fallback terakhir via TGA atau standar image.Decode
	if img, name, err := image.Decode(r()); err == nil {
		return img, name, nil
	}
	return nil, "", fmt.Errorf("format gambar tidak dikenali atau tidak didukung")
}

func normalizeDecodedFormat(decodedName, path string) Format {
	switch strings.ToLower(decodedName) {
	case "jpeg", "jpg":
		return FormatJPEG
	case "png":
		return FormatPNG
	case "webp":
		return FormatWebP
	case "avif":
		return FormatAVIF
	case "jxl", "jpegxl":
		return FormatJXL
	case "heic", "heif":
		return FormatHEIC
	case "gif":
		return FormatGIF
	case "bmp":
		return FormatBMP
	case "tiff", "tif":
		return FormatTIFF
	case "ico":
		return FormatICO
	case "qoi":
		return FormatQOI
	case "tga":
		return FormatTGA
	case "ppm", "pnm":
		return FormatPPM
	case "pgm":
		return FormatPGM
	case "pbm":
		return FormatPBM
	default:
		if f, ok := DetectFormatFromExt(path); ok {
			return f
		}
		return Format(decodedName)
	}
}

func encodeImage(buf *bytes.Buffer, img image.Image, format Format, opts Options) error {
	quality := clamp(opts.Quality, 1, 100)
	effort := clamp(opts.Effort, 1, 10)

	switch format {
	case FormatJPEG:
		flat := flattenAlpha(img, color.White)
		return jpeg.Encode(buf, flat, &jpeg.Options{Quality: quality})

	case FormatPNG:
		level := png.DefaultCompression
		if effort >= 7 {
			level = png.BestCompression
		} else if effort <= 3 {
			level = png.BestSpeed
		}
		enc := &png.Encoder{CompressionLevel: level}
		return enc.Encode(buf, img)

	case FormatGIF:
		return gif.Encode(buf, img, &gif.Options{NumColors: 256})

	case FormatBMP:
		flat := flattenAlpha(img, color.White)
		return bmp.Encode(buf, flat)

	case FormatTIFF:
		return tiff.Encode(buf, img, &tiff.Options{
			Compression: tiff.Deflate,
			Predictor:   true,
		})

	case FormatWebP:
		method := int(math.Round(float64(effort-1) * 6.0 / 9.0))
		return webp.Encode(buf, img, webp.Options{
			Quality:  quality,
			Method:   method,
			Lossless: opts.Lossless,
			Exact:    opts.Lossless,
		})

	case FormatAVIF:
		speed := clamp(10-effort, 0, 10)
		q := quality
		if opts.Lossless {
			q = 100
		}
		return avif.Encode(buf, img, avif.Options{
			Quality:      q,
			QualityAlpha: q,
			Speed:        speed,
		})

	case FormatJXL:
		return jpegxl.Encode(buf, img, jpegxl.Options{
			Quality:  quality,
			Effort:   effort,
			Lossless: opts.Lossless,
		})

	case FormatICO:
		return ico.Encode(buf, img)

	case FormatQOI:
		return qoi.Encode(buf, img)

	case FormatTGA:
		return tga.Encode(buf, img)

	case FormatPPM:
		flat := flattenAlpha(img, color.White)
		return pnm.EncodePPM(buf, flat)

	case FormatPGM:
		flat := flattenAlpha(img, color.White)
		return pnm.EncodePGM(buf, flat)

	case FormatPBM:
		flat := flattenAlpha(img, color.White)
		return pnm.EncodePBM(buf, flat)

	default:
		return fmt.Errorf("encoder untuk format %q tidak tersedia", format)
	}
}

func resizeFit(src image.Image, maxW, maxH int) image.Image {
	b := src.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return src
	}

	scaleW := 1.0
	scaleH := 1.0
	if maxW > 0 && srcW > maxW {
		scaleW = float64(maxW) / float64(srcW)
	}
	if maxH > 0 && srcH > maxH {
		scaleH = float64(maxH) / float64(srcH)
	}

	scale := math.Min(scaleW, scaleH)
	if scale >= 1.0 {
		return src
	}

	dstW := int(math.Round(float64(srcW) * scale))
	dstH := int(math.Round(float64(srcH) * scale))
	if dstW < 1 {
		dstW = 1
	}
	if dstH < 1 {
		dstH = 1
	}

	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}

func flattenAlpha(src image.Image, bg color.Color) image.Image {
	if isOpaque(src) {
		return src
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

func isOpaque(img image.Image) bool {
	type opaquer interface {
		Opaque() bool
	}
	if o, ok := img.(opaquer); ok {
		return o.Opaque()
	}
	return false
}

func clamp(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
