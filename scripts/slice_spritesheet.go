//go:build ignore

// Utilitário de recorte e remoção de fundo branco (com tolerância JPEG) para spritesheet.jpg.
// Detecta automaticamente as 5 caixas delimitadoras (3 na linha superior, 2 na linha inferior),
// remove o fundo branco por flood-fill a partir das bordas (preservando o macacão branco do personagem),
// suaviza artefatos de borda JPEG e salva assets/frame_01.png .. assets/frame_05.png
// todos com dimensões padronizadas e alinhados pela âncora do corpo/pés para evitar "pulos".
//
// Uso: go run scripts/slice_spritesheet.go [caminho_spritesheet]
package main

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"sort"
)

const (
	// Tolerância para considerar um pixel como fundo branco (#FFFFFF com ruído JPEG)
	whiteThreshold = 238
	// Tolerância para suavização anti-halo de 1px na borda entre fundo e contorno
	haloThreshold = 215
	// Área mínima de um componente conectado para ser considerado um sprite (descarta poeira JPEG)
	minComponentPixels = 2000
	// Margem externa em pixels adicionada ao canvas padronizado final
	canvasPadding = 12
)

type bbox struct {
	minX, minY, maxX, maxY int
	pixelCount             int
}

func (b bbox) width() int  { return b.maxX - b.minX + 1 }
func (b bbox) height() int { return b.maxY - b.minY + 1 }

func main() {
	srcPath := "spritesheet.jpg"
	if len(os.Args) > 1 {
		srcPath = os.Args[1]
	}

	f, err := os.Open(srcPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao abrir %s: %v\n", srcPath, err)
		os.Exit(1)
	}
	defer f.Close()

	srcImg, format, err := image.Decode(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao decodificar %s: %v\n", srcPath, err)
		os.Exit(1)
	}
	b := srcImg.Bounds()
	w, h := b.Dx(), b.Dy()
	fmt.Printf("Lido %s (%s): %dx%d px\n", srcPath, format, w, h)

	// Converte para RGBA contíguo para acesso rápido
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rgba.Set(x, y, srcImg.At(b.Min.X+x, b.Min.Y+y))
		}
	}

	// 1. Flood-fill global a partir de todas as bordas da imagem para marcar o fundo branco real
	// (preserva 100% do macacão branco interno protegido pelo contorno preto!).
	bgMask := computeBackgroundMask(rgba, whiteThreshold)

	// 2. Detecta componentes conectados de foreground (não-fundo) para achar os 5 personagens
	boxes := findSpriteBoundingBoxes(w, h, bgMask)
	if len(boxes) != 5 {
		fmt.Fprintf(os.Stderr, "Aviso: esperados 5 personagens, encontrados %d. Verifique o threshold.\n", len(boxes))
		if len(boxes) == 0 {
			os.Exit(1)
		}
	}

	// 3. Ordena em ordem de leitura: linha superior (3 da esquerda p/ direita), linha inferior (2 da esquerda p/ direita)
	sortSpritesTopToBottomLeftToRight(boxes, h)

	// 4. Calcula dimensões máximas para padronizar todos os quadros no mesmo tamanho
	maxW, maxH := 0, 0
	for _, bx := range boxes {
		if bx.width() > maxW {
			maxW = bx.width()
		}
		if bx.height() > maxH {
			maxH = bx.height()
		}
	}
	outW := maxW + canvasPadding*2
	outH := maxH + canvasPadding*2
	fmt.Printf("Dimensão padronizada de saída: %dx%d px\n", outW, outH)

	if err := os.MkdirAll("assets", 0o755); err != nil {
		panic(err)
	}

	// 5. Recorta, remove fundo + halo JPEG, alinha pela âncora esquerda/inferior (corpo/pés fixos) e salva
	// Alinhar pela borda esquerda (minX) e base dos pés (maxY) evita que a inclinação do dedo à direita faça o corpo "pular"!
	for i, bx := range boxes {
		out := image.NewRGBA(image.Rect(0, 0, outW, outH))

		// Offset dentro do canvas padronizado:
		// - Horizontal: ancora o lado esquerdo do personagem (braço esquerdo + corpo) na mesma coluna,
		//   centralizando a largura máxima global no canvas.
		// - Vertical: ancora a sola dos sapatos (maxY) na mesma linha inferior.
		dstOffsetX := canvasPadding
		dstOffsetY := outH - canvasPadding - bx.height()

		// Copia pixels de foreground com limpeza de halo JPEG na fronteira de 1px
		for y := bx.minY; y <= bx.maxY; y++ {
			for x := bx.minX; x <= bx.maxX; x++ {
				if bgMask[y*w+x] {
					continue // Totalmente transparente
				}
				c := rgba.RGBAAt(x, y)

				// Se o pixel é adjacente ao fundo transparente e é quase branco (artefato JPEG), aplica alpha suave
				if isAdjacentToBg(x, y, w, h, bgMask) && isNearWhite(c, haloThreshold) {
					lum := (int(c.R) + int(c.G) + int(c.B)) / 3
					if lum >= whiteThreshold-4 {
						continue
					}
					// Transparência proporcional ao quão claro é o pixel de borda
					alpha := uint8(255 * (whiteThreshold - lum) / (whiteThreshold - haloThreshold))
					c.A = alpha
				}

				dx := dstOffsetX + (x - bx.minX)
				dy := dstOffsetY + (y - bx.minY)
				if dx >= 0 && dx < outW && dy >= 0 && dy < outH {
					out.SetRGBA(dx, dy, c)
				}
			}
		}

		outName := filepath.Join("assets", fmt.Sprintf("frame_%02d.png", i+1))
		of, err := os.Create(outName)
		if err != nil {
			panic(err)
		}
		if err := png.Encode(of, out); err != nil {
			of.Close()
			panic(err)
		}
		of.Close()

		fmt.Printf("  [%d] bbox=(%d,%d)-(%d,%d) [%dx%d] -> %s\n",
			i+1, bx.minX, bx.minY, bx.maxX, bx.maxY, bx.width(), bx.height(), outName)
	}
}

func isNearWhite(c color.RGBA, threshold int) bool {
	return int(c.R) >= threshold && int(c.G) >= threshold && int(c.B) >= threshold
}

// computeBackgroundMask faz BFS a partir de todas as bordas da imagem para marcar o fundo branco externo.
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

// findSpriteBoundingBoxes encontra todos os componentes conectados de foreground com área >= minComponentPixels.
func findSpriteBoundingBoxes(w, h int, bgMask []bool) []bbox {
	visited := make([]bool, w*h)
	type pt struct{ x, y int }
	var boxes []bbox
	dirs := [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if bgMask[idx] || visited[idx] {
				continue
			}
			// BFS para extrair este componente
			queue := []pt{{x, y}}
			visited[idx] = true
			bx := bbox{minX: x, minY: y, maxX: x, maxY: y, pixelCount: 0}

			for head := 0; head < len(queue); head++ {
				cur := queue[head]
				bx.pixelCount++
				if cur.x < bx.minX {
					bx.minX = cur.x
				}
				if cur.x > bx.maxX {
					bx.maxX = cur.x
				}
				if cur.y < bx.minY {
					bx.minY = cur.y
				}
				if cur.y > bx.maxY {
					bx.maxY = cur.y
				}
				for _, d := range dirs {
					nx, ny := cur.x+d[0], cur.y+d[1]
					if nx >= 0 && nx < w && ny >= 0 && ny < h {
						nIdx := ny*w + nx
						if !bgMask[nIdx] && !visited[nIdx] {
							visited[nIdx] = true
							queue = append(queue, pt{nx, ny})
						}
					}
				}
			}

			if bx.pixelCount >= minComponentPixels {
				boxes = append(boxes, bx)
			}
		}
	}
	return boxes
}

// sortSpritesTopToBottomLeftToRight agrupa por linha (usando o centro Y) e ordena da esquerda para a direita.
func sortSpritesTopToBottomLeftToRight(boxes []bbox, imgH int) {
	midY := imgH / 2
	sort.Slice(boxes, func(i, j int) bool {
		cyI := (boxes[i].minY + boxes[i].maxY) / 2
		cyJ := (boxes[j].minY + boxes[j].maxY) / 2
		rowI := 0
		if cyI >= midY {
			rowI = 1
		}
		rowJ := 0
		if cyJ >= midY {
			rowJ = 1
		}
		if rowI != rowJ {
			return rowI < rowJ
		}
		return boxes[i].minX < boxes[j].minX
	})
}
