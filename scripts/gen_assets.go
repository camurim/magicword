//go:build ignore

// Gerador de placeholders para os assets do projeto Magic Word (Dennis Nedry - Jurassic Park 1993).
// Uso: go run scripts/gen_assets.go
// Gera assets/frame1.png, assets/frame2.png e assets/magic_word.wav sem dependências externas.
package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	assetsDir := "assets"
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		panic(err)
	}

	if err := generateSprite(filepath.Join(assetsDir, "frame1.png"), -1); err != nil {
		panic(err)
	}
	if err := generateSprite(filepath.Join(assetsDir, "frame2.png"), 1); err != nil {
		panic(err)
	}
	if err := generateApprovedSprite(filepath.Join(assetsDir, "approved.png")); err != nil {
		panic(err)
	}
	if err := generateMagicWordWav(filepath.Join(assetsDir, "magic_word.wav")); err != nil {
		panic(err)
	}

	fmt.Println("Assets placeholder gerados com sucesso em ./assets/:")
	fmt.Println("  - assets/frame1.png")
	fmt.Println("  - assets/frame2.png")
	fmt.Println("  - assets/approved.png")
	fmt.Println("  - assets/magic_word.wav")
}

// generateSprite desenha um placeholder cartoon retrô (320x320) do Dennis Nedry com corpo de Elvis.
// fingerDir: -1 para dedo inclinado à esquerda (frame1), +1 para dedo inclinado à direita (frame2).
func generateSprite(path string, fingerDir int) error {
	const w, h = 320, 320
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Fundo branco puro
	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{20, 20, 20, 255}
	skin := color.RGBA{244, 202, 168, 255}
	skinShadow := color.RGBA{218, 170, 134, 255}
	hair := color.RGBA{65, 45, 32, 255}
	suitWhite := color.RGBA{242, 242, 246, 255}
	suitShade := color.RGBA{210, 214, 224, 255}
	gold := color.RGBA{225, 178, 42, 255}
	red := color.RGBA{196, 38, 38, 255}
	blueGem := color.RGBA{40, 110, 210, 255}
	lens := color.RGBA{225, 242, 255, 255}

	fillRect(img, 0, 0, w, h, white)

	// --- Corpo de Elvis (macacão branco com gola alta, capa e cinto dourado) ---
	// Capa vermelha atrás dos ombros
	drawPolyFilled(img, [][2]int{
		{88, 172}, {232, 172}, {258, 305}, {62, 305},
	}, red)
	drawPolyOutline(img, [][2]int{
		{88, 172}, {232, 172}, {258, 305}, {62, 305},
	}, black, 3)

	// Tronco do macacão branco
	drawPolyFilled(img, [][2]int{
		{102, 172}, {218, 172}, {230, 315}, {90, 315},
	}, suitWhite)
	// Sombra lateral do macacão
	drawPolyFilled(img, [][2]int{
		{192, 175}, {218, 175}, {228, 315}, {202, 315},
	}, suitShade)
	drawPolyOutline(img, [][2]int{
		{102, 172}, {218, 172}, {230, 315}, {90, 315},
	}, black, 3)

	// Gola alta estilo Elvis (esquerda e direita)
	drawPolyFilled(img, [][2]int{
		{118, 168}, {146, 172}, {132, 146}, {104, 152},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{118, 168}, {146, 172}, {132, 146}, {104, 152},
	}, black, 2)

	drawPolyFilled(img, [][2]int{
		{202, 168}, {174, 172}, {188, 146}, {216, 152},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{202, 168}, {174, 172}, {188, 146}, {216, 152},
	}, black, 2)

	// Decote em V (pele + colarinho)
	drawPolyFilled(img, [][2]int{
		{140, 170}, {180, 170}, {160, 212},
	}, skin)
	drawLine(img, 140, 170, 160, 212, black, 2)
	drawLine(img, 180, 170, 160, 212, black, 2)

	// Detalhes brilhantes/dourados no peito (estilo Elvis Jumpsuit)
	for _, pt := range [][2]int{{130, 196}, {190, 196}, {138, 222}, {182, 222}, {160, 234}} {
		fillCircle(img, pt[0], pt[1], 5, gold)
		drawCircleOutline(img, pt[0], pt[1], 5, black)
	}
	fillCircle(img, 160, 234, 2, blueGem)

	// Cinto dourado largo com fivela
	fillRect(img, 96, 258, 224, 278, gold)
	drawRectOutline(img, 96, 258, 224, 278, black, 3)
	fillRect(img, 144, 254, 176, 282, gold)
	drawRectOutline(img, 144, 254, 176, 282, black, 3)
	fillCircle(img, 160, 268, 5, red)

	// --- Cabeça do Dennis Nedry (estilo cartoon) ---
	// Pescoço
	fillRect(img, 144, 148, 176, 174, skinShadow)
	// Orelhas
	fillCircle(img, 108, 114, 12, skin)
	drawCircleOutline(img, 108, 114, 12, black)
	fillCircle(img, 212, 114, 12, skin)
	drawCircleOutline(img, 212, 114, 12, black)

	// Rosto (oval rechonchudo)
	fillEllipse(img, 160, 112, 52, 56, skin)
	drawEllipseOutline(img, 160, 112, 52, 56, black, 3)

	// Cabelo (penteado anos 90 + topete leve)
	fillEllipse(img, 160, 68, 52, 24, hair)
	fillEllipse(img, 122, 82, 16, 20, hair)
	fillEllipse(img, 198, 82, 16, 20, hair)
	drawEllipseOutline(img, 160, 68, 52, 24, black, 2)

	// Óculos redondos clássicos
	fillCircle(img, 138, 108, 17, lens)
	fillCircle(img, 182, 108, 17, lens)
	drawCircleOutlineThick(img, 138, 108, 17, black, 3)
	drawCircleOutlineThick(img, 182, 108, 17, black, 3)
	drawLine(img, 155, 108, 165, 108, black, 3)
	drawLine(img, 110, 106, 121, 108, black, 2)
	drawLine(img, 199, 108, 210, 106, black, 2)

	// Olhos (olhando levemente na direção do dedo)
	eyeShift := fingerDir * 3
	fillCircle(img, 138+eyeShift, 108, 4, black)
	fillCircle(img, 182+eyeShift, 108, 4, black)

	// Sobrancelhas maliciosas
	drawLine(img, 124, 88, 150, 92, hair, 3)
	drawLine(img, 170, 92, 196, 88, hair, 3)

	// Nariz
	drawArc(img, 160, 122, 7, 0.2, math.Pi-0.2, black, 2)

	// Sorriso debochado ("Ah ah ah!")
	if fingerDir < 0 {
		// Boca semi-aberta falando "Ah"
		fillEllipse(img, 160, 144, 16, 9, red)
		drawEllipseOutline(img, 160, 144, 16, 9, black, 2)
		fillRect(img, 150, 138, 170, 142, white)
	} else {
		// Sorriso mais largo
		fillEllipse(img, 160, 145, 20, 10, red)
		drawEllipseOutline(img, 160, 145, 20, 10, black, 2)
		fillRect(img, 148, 138, 172, 143, white)
	}

	// --- Braço direito levantado + mão com dedo indicador fazendo "não-não" ---
	// Manga branca levantada à direita do personagem (lado direito da imagem)
	drawPolyFilled(img, [][2]int{
		{208, 192}, {252, 198}, {270, 245}, {228, 245},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{208, 192}, {252, 198}, {270, 245}, {228, 245},
	}, black, 3)

	// Punho/mão base
	handX, handY := 248, 184
	fillCircle(img, handX, handY, 20, skin)
	drawCircleOutlineThick(img, handX, handY, 20, black, 3)

	// Dedos dobrados (polegar e dedos fechados)
	fillEllipse(img, handX+10, handY+4, 9, 6, skinShadow)
	drawEllipseOutline(img, handX+10, handY+4, 9, 6, black, 2)
	fillEllipse(img, handX-12, handY+6, 8, 6, skin)
	drawEllipseOutline(img, handX-12, handY+6, 8, 6, black, 2)

	// Dedo indicador levantado, inclinado para a esquerda (-1) ou direita (+1)
	tipX := handX + fingerDir*26
	tipY := handY - 68
	drawThickCapsule(img, handX, handY-12, tipX, tipY, 8, skin, black)

	// Linhas de movimento cartoon ("wagging finger")
	if fingerDir < 0 {
		drawLine(img, tipX+22, tipY+4, tipX+34, tipY+10, black, 2)
		drawLine(img, tipX+24, tipY+16, tipX+36, tipY+20, black, 2)
	} else {
		drawLine(img, tipX-22, tipY+4, tipX-34, tipY+10, black, 2)
		drawLine(img, tipX-24, tipY+16, tipX-36, tipY+20, black, 2)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// generateApprovedSprite desenha um sprite cartoon (320x320) de "Acesso Concedido" com joinha positivo.
func generateApprovedSprite(path string) error {
	const w, h = 320, 320
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	white := color.RGBA{255, 255, 255, 255}
	black := color.RGBA{20, 20, 20, 255}
	skin := color.RGBA{244, 202, 168, 255}
	skinShadow := color.RGBA{218, 170, 134, 255}
	hair := color.RGBA{65, 45, 32, 255}
	suitWhite := color.RGBA{242, 242, 246, 255}
	suitShade := color.RGBA{210, 214, 224, 255}
	gold := color.RGBA{225, 178, 42, 255}
	greenBadge := color.RGBA{34, 168, 86, 255}
	greenLight := color.RGBA{185, 245, 205, 255}
	lens := color.RGBA{225, 242, 255, 255}

	fillRect(img, 0, 0, w, h, white)

	// Halo verde suave de aprovação atrás do personagem
	fillCircle(img, 160, 148, 128, greenLight)
	drawCircleOutlineThick(img, 160, 148, 128, greenBadge, 4)

	// Corpo de Elvis branco
	drawPolyFilled(img, [][2]int{
		{98, 172}, {214, 172}, {226, 315}, {86, 315},
	}, suitWhite)
	drawPolyFilled(img, [][2]int{
		{188, 175}, {214, 175}, {224, 315}, {198, 315},
	}, suitShade)
	drawPolyOutline(img, [][2]int{
		{98, 172}, {214, 172}, {226, 315}, {86, 315},
	}, black, 3)

	// Gola alta
	drawPolyFilled(img, [][2]int{
		{114, 168}, {142, 172}, {128, 146}, {100, 152},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{114, 168}, {142, 172}, {128, 146}, {100, 152},
	}, black, 2)
	drawPolyFilled(img, [][2]int{
		{198, 168}, {170, 172}, {184, 146}, {212, 152},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{198, 168}, {170, 172}, {184, 146}, {212, 152},
	}, black, 2)

	// Cinto dourado
	fillRect(img, 92, 258, 220, 278, gold)
	drawRectOutline(img, 92, 258, 220, 278, black, 3)
	fillRect(img, 140, 254, 172, 282, gold)
	drawRectOutline(img, 140, 254, 172, 282, black, 3)
	fillCircle(img, 156, 268, 5, greenBadge)

	// Cabeça sorridente
	fillRect(img, 140, 148, 172, 174, skinShadow)
	fillCircle(img, 104, 114, 12, skin)
	drawCircleOutline(img, 104, 114, 12, black)
	fillCircle(img, 208, 114, 12, skin)
	drawCircleOutline(img, 208, 114, 12, black)

	fillEllipse(img, 156, 112, 52, 56, skin)
	drawEllipseOutline(img, 156, 112, 52, 56, black, 3)

	fillEllipse(img, 156, 68, 52, 24, hair)
	fillEllipse(img, 118, 82, 16, 20, hair)
	fillEllipse(img, 194, 82, 16, 20, hair)
	drawEllipseOutline(img, 156, 68, 52, 24, black, 2)

	// Óculos
	fillCircle(img, 134, 108, 17, lens)
	fillCircle(img, 178, 108, 17, lens)
	drawCircleOutlineThick(img, 134, 108, 17, black, 3)
	drawCircleOutlineThick(img, 178, 108, 17, black, 3)
	drawLine(img, 151, 108, 161, 108, black, 3)
	drawLine(img, 106, 106, 117, 108, black, 2)
	drawLine(img, 195, 108, 206, 106, black, 2)

	// Olhos felizes
	fillCircle(img, 134, 108, 4, black)
	fillCircle(img, 178, 108, 4, black)

	// Sorriso aberto feliz
	drawArc(img, 156, 132, 22, 0.25, math.Pi-0.25, black, 3)

	// --- Grande Joinha (Thumbs Up) à direita ---
	// Manga do braço
	drawPolyFilled(img, [][2]int{
		{204, 198}, {244, 192}, {252, 242}, {214, 248},
	}, suitWhite)
	drawPolyOutline(img, [][2]int{
		{204, 198}, {244, 192}, {252, 242}, {214, 248},
	}, black, 3)

	// Palma fechada do joinha
	handX, handY := 256, 196
	fillEllipse(img, handX, handY, 26, 24, skin)
	drawEllipseOutline(img, handX, handY, 26, 24, black, 3)
	// Dedos dobrados (3 linhas horizontais)
	drawLine(img, handX-4, handY-9, handX+22, handY-9, black, 2)
	drawLine(img, handX-4, handY, handX+24, handY, black, 2)
	drawLine(img, handX-4, handY+9, handX+22, handY+9, black, 2)

	// Polegar levantado para cima (👍)
	drawThickCapsule(img, handX-6, handY-16, handX-2, handY-56, 10, skin, black)

	// Estrelinhas/brilho dourado ao redor do joinha
	drawLine(img, 242, 116, 250, 128, gold, 3)
	drawLine(img, 264, 114, 260, 128, gold, 3)
	drawLine(img, 276, 134, 290, 130, gold, 3)

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// generateMagicWordWav gera um arquivo WAV PCM 16-bit mono (22050 Hz) com um jingle retrô
// rítmico ("Ah-ah-ah! You didn't say the magic word!") para funcionar imediatamente em loop.
func generateMagicWordWav(path string) error {
	const (
		sampleRate = 22050
		numSamples = sampleRate * 2 // 2 segundos por ciclo
	)

	samples := make([]int16, numSamples)

	type note struct {
		startSec float64
		durSec   float64
		freq     float64
		amp      float64
	}

	// Padrão rítmico 3 toques ("Ah - ah - ah!") + cadência retrô
	notes := []note{
		{0.05, 0.14, 523.25, 0.35}, // C5
		{0.25, 0.14, 659.25, 0.35}, // E5
		{0.45, 0.18, 523.25, 0.38}, // C5
		{0.80, 0.10, 440.00, 0.28}, // A4
		{0.94, 0.10, 493.88, 0.28}, // B4
		{1.08, 0.10, 523.25, 0.28}, // C5
		{1.22, 0.12, 392.00, 0.30}, // G4
		{1.40, 0.22, 329.63, 0.32}, // E4
	}

	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		var val float64
		for _, n := range notes {
			if t >= n.startSec && t < n.startSec+n.durSec {
				lt := t - n.startSec
				// Envelope suave de ataque/release para evitar cliques
				env := 1.0
				if lt < 0.015 {
					env = lt / 0.015
				} else if lt > n.durSec-0.03 {
					env = (n.durSec - lt) / 0.03
				}
				if env < 0 {
					env = 0
				}
				// Onda quadrada suavizada (estética retrô anos 90)
				phase := 2 * math.Pi * n.freq * lt
				wave := math.Sin(phase) + 0.33*math.Sin(3*phase) + 0.2*math.Sin(5*phase)
				val += wave * n.amp * env * 0.7
			}
		}
		if val > 0.95 {
			val = 0.95
		} else if val < -0.95 {
			val = -0.95
		}
		samples[i] = int16(val * 32767)
	}

	return writePCM16Wav(path, sampleRate, samples)
}

func writePCM16Wav(path string, sampleRate int, samples []int16) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	dataSize := uint32(len(samples) * 2)
	riffSize := 36 + dataSize

	var header [44]byte
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:8], riffSize)
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:20], 16) // PCM chunk size
	binary.LittleEndian.PutUint16(header[20:22], 1)  // PCM format
	binary.LittleEndian.PutUint16(header[22:24], 1)  // Mono
	binary.LittleEndian.PutUint32(header[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(header[28:32], uint32(sampleRate*2)) // ByteRate
	binary.LittleEndian.PutUint16(header[32:34], 2)                    // BlockAlign
	binary.LittleEndian.PutUint16(header[34:36], 16)                   // BitsPerSample
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:44], dataSize)

	if _, err := f.Write(header[:]); err != nil {
		return err
	}
	return binary.Write(f, binary.LittleEndian, samples)
}

// --- Primitivas de desenho 2D ---

func fillRect(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	b := img.Bounds()
	for y := max(y0, b.Min.Y); y < min(y1, b.Max.Y); y++ {
		for x := max(x0, b.Min.X); x < min(x1, b.Max.X); x++ {
			img.SetRGBA(x, y, c)
		}
	}
}

func drawRectOutline(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA, thick int) {
	fillRect(img, x0, y0, x1, y0+thick, c)
	fillRect(img, x0, y1-thick, x1, y1, c)
	fillRect(img, x0, y0, x0+thick, y1, c)
	fillRect(img, x1-thick, y0, x1, y1, c)
}

func fillCircle(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	r2 := r * r
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				setSafe(img, x, y, c)
			}
		}
	}
}

func drawCircleOutline(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	drawCircleOutlineThick(img, cx, cy, r, c, 2)
}

func drawCircleOutlineThick(img *image.RGBA, cx, cy, r int, c color.RGBA, thick int) {
	outer := float64(r) + float64(thick)/2.0
	inner := float64(r) - float64(thick)/2.0
	o2, i2 := outer*outer, inner*inner
	pad := r + thick + 1
	for y := cy - pad; y <= cy+pad; y++ {
		for x := cx - pad; x <= cx+pad; x++ {
			d2 := float64((x-cx)*(x-cx) + (y-cy)*(y-cy))
			if d2 <= o2 && d2 >= i2 {
				setSafe(img, x, y, c)
			}
		}
	}
}

func fillEllipse(img *image.RGBA, cx, cy, rx, ry int, c color.RGBA) {
	for y := cy - ry; y <= cy+ry; y++ {
		for x := cx - rx; x <= cx+rx; x++ {
			dx := float64(x-cx) / float64(rx)
			dy := float64(y-cy) / float64(ry)
			if dx*dx+dy*dy <= 1.0 {
				setSafe(img, x, y, c)
			}
		}
	}
}

func drawEllipseOutline(img *image.RGBA, cx, cy, rx, ry int, c color.RGBA, thick int) {
	steps := 360
	for i := 0; i < steps; i++ {
		ang := 2 * math.Pi * float64(i) / float64(steps)
		x := cx + int(math.Round(float64(rx)*math.Cos(ang)))
		y := cy + int(math.Round(float64(ry)*math.Sin(ang)))
		fillCircle(img, x, y, max(1, thick/2), c)
	}
}

func drawArc(img *image.RGBA, cx, cy, r int, startAng, endAng float64, c color.RGBA, thick int) {
	steps := 90
	for i := 0; i <= steps; i++ {
		ang := startAng + (endAng-startAng)*float64(i)/float64(steps)
		x := cx + int(math.Round(float64(r)*math.Cos(ang)))
		y := cy + int(math.Round(float64(r)*math.Sin(ang)))
		fillCircle(img, x, y, max(1, thick/2), c)
	}
}

func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA, thick int) {
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	steps := int(math.Max(math.Abs(dx), math.Abs(dy)))
	if steps == 0 {
		fillCircle(img, x0, y0, max(1, thick/2), c)
		return
	}
	r := max(1, thick/2)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := int(math.Round(float64(x0) + dx*t))
		y := int(math.Round(float64(y0) + dy*t))
		fillCircle(img, x, y, r, c)
	}
}

func drawThickCapsule(img *image.RGBA, x0, y0, x1, y1, radius int, fill, outline color.RGBA) {
	drawLine(img, x0, y0, x1, y1, outline, radius*2+5)
	drawLine(img, x0, y0, x1, y1, fill, radius*2)
}

func drawPolyFilled(img *image.RGBA, pts [][2]int, c color.RGBA) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts[1:] {
		if p[1] < minY {
			minY = p[1]
		}
		if p[1] > maxY {
			maxY = p[1]
		}
	}
	for y := minY; y <= maxY; y++ {
		var nodes []int
		j := len(pts) - 1
		for i := 0; i < len(pts); i++ {
			yi, yj := pts[i][1], pts[j][1]
			if (yi < y && yj >= y) || (yj < y && yi >= y) {
				x := pts[i][0] + (y-yi)*(pts[j][0]-pts[i][0])/(yj-yi)
				nodes = append(nodes, x)
			}
			j = i
		}
		for i := 0; i < len(nodes)-1; i++ {
			for k := i + 1; k < len(nodes); k++ {
				if nodes[k] < nodes[i] {
					nodes[i], nodes[k] = nodes[k], nodes[i]
				}
			}
		}
		for i := 0; i+1 < len(nodes); i += 2 {
			for x := nodes[i]; x <= nodes[i+1]; x++ {
				setSafe(img, x, y, c)
			}
		}
	}
}

func drawPolyOutline(img *image.RGBA, pts [][2]int, c color.RGBA, thick int) {
	for i := 0; i < len(pts); i++ {
		next := (i + 1) % len(pts)
		drawLine(img, pts[i][0], pts[i][1], pts[next][0], pts[next][1], c, thick)
	}
}

func setSafe(img *image.RGBA, x, y int, c color.RGBA) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetRGBA(x, y, c)
	}
}
