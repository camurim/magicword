//go:build ignore

// Gera assets/icon.png (256x256 RGBA transparente) e assets/icon.ico (multi-resolução)
// a partir de icon_src.jpg, removendo o fundo branco externo via flood-fill.
// Uso: go run scripts/gen_icon.go [caminho_imagem]
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"os"
)

const (
	whiteThreshold = 238
	haloThreshold  = 212
)

func main() {
	srcPath := "icon_src.jpg"
	if len(os.Args) > 1 {
		srcPath = os.Args[1]
	}

	f, err := os.Open(srcPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao abrir %s: %v\n", srcPath, err)
		os.Exit(1)
	}
	defer f.Close()

	srcImg, _, err := image.Decode(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao decodificar %s: %v\n", srcPath, err)
		os.Exit(1)
	}

	b := srcImg.Bounds()
	w, h := b.Dx(), b.Dy()
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rgba.Set(x, y, srcImg.At(b.Min.X+x, b.Min.Y+y))
		}
	}

	// 1. Flood-fill a partir das bordas para remover fundo branco externo preservando o macacão branco
	bgMask := computeBackgroundMask(rgba, whiteThreshold)

	// 2. Encontra bounding box do foreground
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !bgMask[y*w+x] {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}

	// Aplica transparência + limpeza de halo JPEG no recorte quadrado centralizado
	fw, fh := maxX-minX+1, maxY-minY+1
	side := fw
	if fh > side {
		side = fh
	}
	pad := side / 20
	sqSize := side + pad*2
	sq := image.NewRGBA(image.Rect(0, 0, sqSize, sqSize))
	offX := (sqSize - fw) / 2
	offY := (sqSize - fh) / 2

	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if bgMask[y*w+x] {
				continue
			}
			c := rgba.RGBAAt(x, y)
			if isAdjacentToBg(x, y, w, h, bgMask) && isNearWhite(c, haloThreshold) {
				lum := (int(c.R) + int(c.G) + int(c.B)) / 3
				if lum >= whiteThreshold-4 {
					continue
				}
				c.A = uint8(255 * (whiteThreshold - lum) / (whiteThreshold - haloThreshold))
			}
			sq.SetRGBA(offX+(x-minX), offY+(y-minY), c)
		}
	}

	if err := os.MkdirAll("assets", 0o755); err != nil {
		panic(err)
	}

	// 3. Salva assets/icon.png (256x256)
	icon256 := resizeBilinear(sq, 256, 256)
	pngFile, err := os.Create("assets/icon.png")
	if err != nil {
		panic(err)
	}
	if err := png.Encode(pngFile, icon256); err != nil {
		pngFile.Close()
		panic(err)
	}
	pngFile.Close()

	// 4. Salva assets/icon.ico com múltiplos tamanhos (16, 32, 48, 64, 256) usando PNG embutido (ICO padrão moderno)
	sizes := []int{16, 32, 48, 64, 256}
	if err := writeMultiSizeICO("assets/icon.ico", sq, sizes); err != nil {
		panic(err)
	}

	fmt.Println("Ícones gerados com sucesso:")
	fmt.Println("  - assets/icon.png (256x256)")
	fmt.Println("  - assets/icon.ico (16, 32, 48, 64, 256)")
}

func writeMultiSizeICO(path string, src *image.RGBA, sizes []int) error {
	pngBlobs := make([][]byte, len(sizes))
	for i, sz := range sizes {
		resized := resizeBilinear(src, sz, sz)
		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			return err
		}
		pngBlobs[i] = buf.Bytes()
	}

	var out bytes.Buffer
	// ICONDIR header (6 bytes): reserved=0, type=1 (ICO), count=len(sizes)
	_ = binary.Write(&out, binary.LittleEndian, uint16(0))
	_ = binary.Write(&out, binary.LittleEndian, uint16(1))
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(sizes)))

	// ICONDIRENTRY (16 bytes cada)
	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		dim := byte(sz)
		if sz >= 256 {
			dim = 0 // 0 representa 256px na especificação ICO
		}
		out.WriteByte(dim)                                                 // Width
		out.WriteByte(dim)                                                 // Height
		out.WriteByte(0)                                                   // ColorCount
		out.WriteByte(0)                                                   // Reserved
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))             // Planes
		_ = binary.Write(&out, binary.LittleEndian, uint16(32))            // BitCount
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(pngBlobs[i])))
		_ = binary.Write(&out, binary.LittleEndian, offset)
		offset += uint32(len(pngBlobs[i]))
	}

	for _, blob := range pngBlobs {
		out.Write(blob)
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

func resizeBilinear(src *image.RGBA, dstW, dstH int) *image.RGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))

	for y := 0; y < dstH; y++ {
		sy := (float64(y)+0.5)*float64(sh)/float64(dstH) - 0.5
		if sy < 0 {
			sy = 0
		}
		y0 := int(sy)
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		fy := sy - float64(y0)

		for x := 0; x < dstW; x++ {
			sx := (float64(x)+0.5)*float64(sw)/float64(dstW) - 0.5
			if sx < 0 {
				sx = 0
			}
			x0 := int(sx)
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			fx := sx - float64(x0)

			c00 := src.RGBAAt(x0, y0)
			c10 := src.RGBAAt(x1, y0)
			c01 := src.RGBAAt(x0, y1)
			c11 := src.RGBAAt(x1, y1)

			bilerp := func(v00, v10, v01, v11 uint8) uint8 {
				top := float64(v00)*(1-fx) + float64(v10)*fx
				bot := float64(v01)*(1-fx) + float64(v11)*fx
				v := top*(1-fy) + bot*fy
				if v < 0 {
					return 0
				}
				if v > 255 {
					return 255
				}
				return uint8(v + 0.5)
			}

			dst.SetRGBA(x, y, color.RGBA{
				R: bilerp(c00.R, c10.R, c01.R, c11.R),
				G: bilerp(c00.G, c10.G, c01.G, c11.G),
				B: bilerp(c00.B, c10.B, c01.B, c11.B),
				A: bilerp(c00.A, c10.A, c01.A, c11.A),
			})
		}
	}
	return dst
}

func isNearWhite(c color.RGBA, threshold int) bool {
	return int(c.R) >= threshold && int(c.G) >= threshold && int(c.B) >= threshold
}

func computeBackgroundMask(img *image.RGBA, threshold int) []bool {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	mask := make([]bool, w*h)

	type pt struct{ x, y int }
	queue := make([]pt, 0, (w+h)*2)

	tryPush := func(x, y int) {
		idx := y*w + x
		if mask[idx] {
			return
		}
		if isNearWhite(img.RGBAAt(x, y), threshold) {
			mask[idx] = true
			queue = append(queue, pt{x, y})
		}
	}

	for x := 0; x < w; x++ {
		tryPush(x, 0)
		tryPush(x, h-1)
	}
	for y := 0; y < h; y++ {
		tryPush(0, y)
		tryPush(w-1, y)
	}

	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range dirs {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if nx >= 0 && nx < w && ny >= 0 && ny < h {
				tryPush(nx, ny)
			}
		}
	}
	return mask
}

func isAdjacentToBg(x, y, w, h int, bgMask []bool) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			nx, ny := x+dx, y+dy
			if nx < 0 || nx >= w || ny < 0 || ny >= h || bgMask[ny*w+nx] {
				return true
			}
		}
	}
	return false
}
