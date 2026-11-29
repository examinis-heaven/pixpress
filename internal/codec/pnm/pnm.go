package pnm

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"strconv"
)

func init() {
	image.RegisterFormat("ppm", "P6", Decode, DecodeConfig)
	image.RegisterFormat("ppm", "P3", Decode, DecodeConfig)
	image.RegisterFormat("pgm", "P5", Decode, DecodeConfig)
	image.RegisterFormat("pgm", "P2", Decode, DecodeConfig)
	image.RegisterFormat("pbm", "P4", Decode, DecodeConfig)
	image.RegisterFormat("pbm", "P1", Decode, DecodeConfig)
}

// EncodePPM menulis gambar dalam format Netpbm binary RGB (P6).
func EncodePPM(w io.Writer, img image.Image) error {
	b := img.Bounds()
	width, height := b.Dx(), b.Dy()
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "P6\n%d %d\n255\n", width, height); err != nil {
		return err
	}
	row := make([]byte, width*3)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		idx := 0
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			row[idx] = uint8(r >> 8)
			row[idx+1] = uint8(g >> 8)
			row[idx+2] = uint8(bl >> 8)
			idx += 3
		}
		if _, err := bw.Write(row); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// EncodePGM menulis gambar dalam format Netpbm binary Grayscale (P5).
func EncodePGM(w io.Writer, img image.Image) error {
	b := img.Bounds()
	width, height := b.Dx(), b.Dy()
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "P5\n%d %d\n255\n", width, height); err != nil {
		return err
	}
	row := make([]byte, width)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			gray := color.GrayModel.Convert(img.At(x, y)).(color.Gray)
			row[x-b.Min.X] = gray.Y
		}
		if _, err := bw.Write(row); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// EncodePBM menulis gambar dalam format Netpbm binary Monochrome (P4).
func EncodePBM(w io.Writer, img image.Image) error {
	b := img.Bounds()
	width, height := b.Dx(), b.Dy()
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "P4\n%d %d\n", width, height); err != nil {
		return err
	}
	rowBytes := (width + 7) / 8
	row := make([]byte, rowBytes)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		clear(row)
		for x := 0; x < width; x++ {
			gray := color.GrayModel.Convert(img.At(b.Min.X+x, y)).(color.Gray)
			if gray.Y < 128 {
				row[x/8] |= 1 << (7 - uint(x%8))
			}
		}
		if _, err := bw.Write(row); err != nil {
			return err
		}
	}
	return bw.Flush()
}

// Decode membaca file PNM/PPM/PGM/PBM (P1 sampai P6).
func Decode(r io.Reader) (image.Image, error) {
	br := bufio.NewReader(r)
	magic, err := readToken(br)
	if err != nil {
		return nil, err
	}
	wStr, err := readToken(br)
	if err != nil {
		return nil, err
	}
	hStr, err := readToken(br)
	if err != nil {
		return nil, err
	}
	width, err := strconv.Atoi(wStr)
	if err != nil || width <= 0 {
		return nil, errors.New("lebar PNM tidak valid")
	}
	height, err := strconv.Atoi(hStr)
	if err != nil || height <= 0 {
		return nil, errors.New("tinggi PNM tidak valid")
	}

	maxVal := 1
	if magic != "P1" && magic != "P4" {
		mStr, err := readToken(br)
		if err != nil {
			return nil, err
		}
		maxVal, err = strconv.Atoi(mStr)
		if err != nil || maxVal <= 0 || maxVal > 65535 {
			return nil, errors.New("maxval PNM tidak valid")
		}
	}

	scale := func(v int) uint8 {
		if maxVal == 255 {
			return uint8(v)
		}
		return uint8((v * 255) / maxVal)
	}

	switch magic {
	case "P6":
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		bytesPerSample := 1
		if maxVal > 255 {
			bytesPerSample = 2
		}
		buf := make([]byte, width*3*bytesPerSample)
		for y := 0; y < height; y++ {
			if _, err := io.ReadFull(br, buf); err != nil {
				return nil, err
			}
			for x := 0; x < width; x++ {
				if bytesPerSample == 1 {
					o := x * 3
					img.SetNRGBA(x, y, color.NRGBA{R: scale(int(buf[o])), G: scale(int(buf[o+1])), B: scale(int(buf[o+2])), A: 255})
				} else {
					o := x * 6
					r := int(buf[o])<<8 | int(buf[o+1])
					g := int(buf[o+2])<<8 | int(buf[o+3])
					b := int(buf[o+4])<<8 | int(buf[o+5])
					img.SetNRGBA(x, y, color.NRGBA{R: scale(r), G: scale(g), B: scale(b), A: 255})
				}
			}
		}
		return img, nil

	case "P5":
		img := image.NewGray(image.Rect(0, 0, width, height))
		bytesPerSample := 1
		if maxVal > 255 {
			bytesPerSample = 2
		}
		buf := make([]byte, width*bytesPerSample)
		for y := 0; y < height; y++ {
			if _, err := io.ReadFull(br, buf); err != nil {
				return nil, err
			}
			for x := 0; x < width; x++ {
				if bytesPerSample == 1 {
					img.SetGray(x, y, color.Gray{Y: scale(int(buf[x]))})
				} else {
					v := int(buf[x*2])<<8 | int(buf[x*2+1])
					img.SetGray(x, y, color.Gray{Y: scale(v)})
				}
			}
		}
		return img, nil

	case "P4":
		img := image.NewGray(image.Rect(0, 0, width, height))
		rowBytes := (width + 7) / 8
		buf := make([]byte, rowBytes)
		for y := 0; y < height; y++ {
			if _, err := io.ReadFull(br, buf); err != nil {
				return nil, err
			}
			for x := 0; x < width; x++ {
				bit := (buf[x/8] >> (7 - uint(x%8))) & 1
				val := uint8(255)
				if bit == 1 {
					val = 0
				}
				img.SetGray(x, y, color.Gray{Y: val})
			}
		}
		return img, nil

	case "P3":
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				rs, err := readToken(br)
				if err != nil {
					return nil, err
				}
				gs, err := readToken(br)
				if err != nil {
					return nil, err
				}
				bs, err := readToken(br)
				if err != nil {
					return nil, err
				}
				rv, _ := strconv.Atoi(rs)
				gv, _ := strconv.Atoi(gs)
				bv, _ := strconv.Atoi(bs)
				img.SetNRGBA(x, y, color.NRGBA{R: scale(rv), G: scale(gv), B: scale(bv), A: 255})
			}
		}
		return img, nil

	case "P2":
		img := image.NewGray(image.Rect(0, 0, width, height))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				vs, err := readToken(br)
				if err != nil {
					return nil, err
				}
				v, _ := strconv.Atoi(vs)
				img.SetGray(x, y, color.Gray{Y: scale(v)})
			}
		}
		return img, nil

	case "P1":
		img := image.NewGray(image.Rect(0, 0, width, height))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				vs, err := readToken(br)
				if err != nil {
					return nil, err
				}
				val := uint8(255)
				if vs == "1" {
					val = 0
				}
				img.SetGray(x, y, color.Gray{Y: val})
			}
		}
		return img, nil

	default:
		return nil, fmt.Errorf("magic PNM tidak didukung: %s", magic)
	}
}

// DecodeConfig membaca dimensi gambar PNM.
func DecodeConfig(r io.Reader) (image.Config, error) {
	br := bufio.NewReader(r)
	magic, err := readToken(br)
	if err != nil {
		return image.Config{}, err
	}
	wStr, err := readToken(br)
	if err != nil {
		return image.Config{}, err
	}
	hStr, err := readToken(br)
	if err != nil {
		return image.Config{}, err
	}
	w, err := strconv.Atoi(wStr)
	if err != nil {
		return image.Config{}, err
	}
	h, err := strconv.Atoi(hStr)
	if err != nil {
		return image.Config{}, err
	}
	cm := color.NRGBAModel
	if magic == "P1" || magic == "P2" || magic == "P4" || magic == "P5" {
		cm = color.GrayModel
	}
	return image.Config{ColorModel: cm, Width: w, Height: h}, nil
}

func readToken(br *bufio.Reader) (string, error) {
	var tok []byte
	for {
		b, err := br.ReadByte()
		if err != nil {
			if len(tok) > 0 && errors.Is(err, io.EOF) {
				return string(tok), nil
			}
			return "", err
		}
		if b == '#' {
			// Lewati komentar sampai akhir baris
			for {
				cb, cerr := br.ReadByte()
				if cerr != nil || cb == '\n' {
					break
				}
			}
			if len(tok) > 0 {
				return string(tok), nil
			}
			continue
		}
		if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
			if len(tok) > 0 {
				return string(tok), nil
			}
			continue
		}
		tok = append(tok, b)
	}
}
