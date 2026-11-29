package ico

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"

	"golang.org/x/image/draw"
)

func init() {
	image.RegisterFormat("ico", "\x00\x00\x01\x00", Decode, DecodeConfig)
}

type dirEntry struct {
	Width       uint8
	Height      uint8
	ColorCount  uint8
	Reserved    uint8
	Planes      uint16
	BitCount    uint16
	BytesInRes  uint32
	ImageOffset uint32
}

// Encode menulis gambar dalam format Windows ICO (PNG-in-ICO, standar sejak Vista).
// Jika gambar lebih besar dari 256x256, otomatis di-resize proporsional agar valid sebagai ICO.
func Encode(w io.Writer, img image.Image) error {
	b := img.Bounds()
	srcW, srcH := b.Dx(), b.Dy()
	if srcW <= 0 || srcH <= 0 {
		return errors.New("dimensi gambar tidak valid untuk ICO")
	}

	target := img
	if srcW > 256 || srcH > 256 {
		scale := math.Min(256.0/float64(srcW), 256.0/float64(srcH))
		dstW := int(math.Round(float64(srcW) * scale))
		dstH := int(math.Round(float64(srcH) * scale))
		if dstW < 1 {
			dstW = 1
		}
		if dstH < 1 {
			dstH = 1
		}
		dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
		target = dst
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, target); err != nil {
		return fmt.Errorf("gagal encode payload PNG untuk ICO: %w", err)
	}
	payload := pngBuf.Bytes()

	tb := target.Bounds()
	wByte := uint8(tb.Dx())
	if tb.Dx() >= 256 {
		wByte = 0
	}
	hByte := uint8(tb.Dy())
	if tb.Dy() >= 256 {
		hByte = 0
	}

	// ICONDIR header (6 bytes)
	header := [3]uint16{0, 1, 1} // Reserved=0, Type=1 (ICO), Count=1
	if err := binary.Write(w, binary.LittleEndian, header); err != nil {
		return err
	}

	// ICONDIRENTRY (16 bytes)
	entry := dirEntry{
		Width:       wByte,
		Height:      hByte,
		ColorCount:  0,
		Reserved:    0,
		Planes:      1,
		BitCount:    32,
		BytesInRes:  uint32(len(payload)),
		ImageOffset: 6 + 16,
	}
	if err := binary.Write(w, binary.LittleEndian, entry); err != nil {
		return err
	}

	_, err := w.Write(payload)
	return err
}

// Decode membaca file ICO dan mengambil frame dengan resolusi terbesar.
func Decode(r io.Reader) (image.Image, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	entry, payload, err := pickBestEntry(data)
	if err != nil {
		return nil, err
	}

	// Cek apakah payload berupa PNG
	if len(payload) >= 8 && bytes.Equal(payload[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}) {
		return png.Decode(bytes.NewReader(payload))
	}

	// Jika bukan PNG, decode sebagai DIB (BMP tanpa file header 14 byte)
	return decodeDIB(payload, entry)
}

// DecodeConfig mengembalikan dimensi frame terbesar di file ICO.
func DecodeConfig(r io.Reader) (image.Config, error) {
	img, err := Decode(r)
	if err != nil {
		return image.Config{}, err
	}
	b := img.Bounds()
	return image.Config{
		ColorModel: img.ColorModel(),
		Width:      b.Dx(),
		Height:     b.Dy(),
	}, nil
}

func pickBestEntry(data []byte) (dirEntry, []byte, error) {
	if len(data) < 6 {
		return dirEntry{}, nil, errors.New("file ICO terlalu pendek")
	}
	reserved := binary.LittleEndian.Uint16(data[0:2])
	imgType := binary.LittleEndian.Uint16(data[2:4])
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if reserved != 0 || (imgType != 1 && imgType != 2) || count == 0 {
		return dirEntry{}, nil, errors.New("header ICO tidak valid")
	}
	if len(data) < 6+count*16 {
		return dirEntry{}, nil, errors.New("direktori ICO terpotong")
	}

	bestIdx := -1
	bestArea := -1
	var best dirEntry

	for i := 0; i < count; i++ {
		off := 6 + i*16
		var e dirEntry
		if err := binary.Read(bytes.NewReader(data[off:off+16]), binary.LittleEndian, &e); err != nil {
			continue
		}
		w := int(e.Width)
		if w == 0 {
			w = 256
		}
		h := int(e.Height)
		if h == 0 {
			h = 256
		}
		end := int(e.ImageOffset) + int(e.BytesInRes)
		if end > len(data) || int(e.ImageOffset) >= end {
			continue
		}
		if w*h > bestArea {
			bestArea = w * h
			best = e
			bestIdx = i
		}
	}

	if bestIdx == -1 {
		return dirEntry{}, nil, errors.New("tidak ada frame ICO yang valid")
	}

	payload := data[best.ImageOffset : best.ImageOffset+best.BytesInRes]
	return best, payload, nil
}

func decodeDIB(payload []byte, entry dirEntry) (image.Image, error) {
	if len(payload) < 40 {
		return nil, errors.New("header DIB ICO terlalu pendek")
	}
	headerSize := int(binary.LittleEndian.Uint32(payload[0:4]))
	if headerSize < 40 || headerSize > len(payload) {
		return nil, errors.New("ukuran header DIB ICO tidak didukung")
	}
	width := int(int32(binary.LittleEndian.Uint32(payload[4:8])))
	height := int(int32(binary.LittleEndian.Uint32(payload[8:12]))) / 2
	bpp := int(binary.LittleEndian.Uint16(payload[14:16]))
	compression := binary.LittleEndian.Uint32(payload[16:20])

	if width <= 0 {
		width = int(entry.Width)
		if width == 0 {
			width = 256
		}
	}
	if height <= 0 {
		height = int(entry.Height)
		if height == 0 {
			height = 256
		}
	}
	if compression != 0 {
		return nil, fmt.Errorf("kompresi DIB ICO (%d) tidak didukung", compression)
	}
	if bpp != 32 && bpp != 24 {
		return nil, fmt.Errorf("bit depth DIB ICO (%d bpp) tidak didukung", bpp)
	}

	rowStride := ((bpp*width + 31) / 32) * 4
	pixelData := payload[headerSize:]
	if len(pixelData) < rowStride*height {
		return nil, errors.New("data piksel DIB ICO terpotong")
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := height - 1 - y
		row := pixelData[srcY*rowStride : (srcY+1)*rowStride]
		for x := 0; x < width; x++ {
			if bpp == 32 {
				o := x * 4
				img.SetNRGBA(x, y, color.NRGBA{R: row[o+2], G: row[o+1], B: row[o], A: row[o+3]})
			} else {
				o := x * 3
				img.SetNRGBA(x, y, color.NRGBA{R: row[o+2], G: row[o+1], B: row[o], A: 255})
			}
		}
	}
	return img, nil
}
