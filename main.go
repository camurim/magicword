package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"math"
	"math/rand"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed assets/frame_01.png
var frame01PNG []byte

//go:embed assets/frame_02.png
var frame02PNG []byte

//go:embed assets/frame_03.png
var frame03PNG []byte

//go:embed assets/approved.png
var approvedPNG []byte

//go:embed assets/icon.png
var iconPNG []byte

//go:embed assets/magic_word.wav
var magicWordWAV []byte

type appState int

const (
	stateTerminal appState = iota
	stateDeniedDelay
	stateMagicWord
	stateApproved
)

const (
	termWinW = 640
	termWinH = 440

	nedrySingleW = 450
	nedrySingleH = 450

	multiWinW = 660
	multiWinH = 560

	borderSize        = 5
	titleBarH         = 30
	btnSize           = 22
	normalAnimStep    = 0.14  // ~140ms por quadro (ritmo retrô com 3 frames)
	discoAnimStep     = 0.055 // Acelerado no Modo Disco
	approvedCloseTime = 3.0   // Fecha 3s após Palavra Mágica Aceita
	maxFakeWins       = 3
)

// Sequência ping-pong com os 3 quadros superiores: esquerda (2) -> centro (1) -> direita (3) -> centro (1)
var pingPongOrder = [4]int{1, 0, 2, 0}

// Paleta retrô anos 90 (IRIX / NeXTSTEP / Windows 3.1)
var (
	colFrameBg      = rl.NewColor(192, 192, 192, 255)
	colTitleActive  = rl.NewColor(138, 142, 154, 255)
	colTitleIrix    = rl.NewColor(72, 92, 118, 255)
	colTitleFlash   = rl.NewColor(186, 36, 36, 255)
	colTitleApprove = rl.NewColor(32, 138, 72, 255)
	colBevelLight   = rl.NewColor(255, 255, 255, 255)
	colBevelMid     = rl.NewColor(223, 223, 223, 255)
	colBevelDark    = rl.NewColor(128, 128, 128, 255)
	colBevelDarkest = rl.NewColor(48, 48, 48, 255)
	colBlack        = rl.NewColor(16, 16, 16, 255)

	// Cores do Terminal IRIX / NeXTSTEP
	colTermBg     = rl.NewColor(22, 34, 48, 255)
	colTermText   = rl.NewColor(198, 226, 240, 255)
	colTermPrompt = rl.NewColor(120, 235, 165, 255)
	colTermDenied = rl.NewColor(255, 88, 78, 255)
	colTermSpam   = rl.NewColor(96, 165, 195, 255)
	colScanline   = rl.NewColor(0, 0, 0, 28)

	// Cores Neon Anos 90 para o Modo Disco (Konami Code)
	discoColors = []rl.Color{
		rl.NewColor(255, 20, 147, 255), // Magenta neon
		rl.NewColor(0, 255, 255, 255),  // Ciano elétrico
		rl.NewColor(57, 255, 20, 255),  // Verde limão neon
		rl.NewColor(255, 238, 0, 255),  // Amarelo neon
		rl.NewColor(255, 95, 31, 255),  // Laranja neon
		rl.NewColor(168, 50, 255, 255), // Roxo UV
	}

	konamiSequence = []int32{
		rl.KeyUp, rl.KeyUp,
		rl.KeyDown, rl.KeyDown,
		rl.KeyLeft, rl.KeyRight,
		rl.KeyLeft, rl.KeyRight,
		rl.KeyB, rl.KeyA,
	}
)

type termLine struct {
	text  string
	color rl.Color
}

type fakeNedryWindow struct {
	x, y             float32
	w, h             float32
	flashTime        float32
	flashedBtn       int // 0=nenhum, 1=sys, 2=min, 3=close
	dealWithItActive bool
	dealWithItProg   float32 // 0.0 (topo) -> 1.0 (nos olhos)
}

func main() {
	rl.SetConfigFlags(rl.FlagWindowUndecorated)
	rl.InitWindow(termWinW, termWinH, "Jurassic Park - System Security Interface")
	defer rl.CloseWindow()

	// Define o ícone da janela na barra de tarefas / Alt+Tab (Linux e Windows)
	iconImg := rl.LoadImageFromMemory(".png", iconPNG, int32(len(iconPNG)))
	rl.SetWindowIcon(*iconImg)
	rl.UnloadImage(iconImg)

	// Impede que ESC feche o programa (saída secreta: Ctrl+Shift+Q ou digitar please/por favor)
	rl.SetExitKey(rl.KeyNull)
	rl.SetTargetFPS(60)
	centerOSWindow(termWinW, termWinH)

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	// Sprites oficiais embutidos em memória (3 quadros da linha superior)
	frameRaw := [3][]byte{frame01PNG, frame02PNG, frame03PNG}
	var frames [3]rl.Texture2D
	for i := range frames {
		frames[i] = loadTextureFromEmbeddedPNG(frameRaw[i])
		defer rl.UnloadTexture(frames[i])
	}

	texApproved := loadTextureFromEmbeddedPNG(approvedPNG)
	defer rl.UnloadTexture(texApproved)

	// Loop de áudio principal embutido em memória
	music := rl.LoadMusicStreamFromMemory(".wav", magicWordWAV, int32(len(magicWordWAV)))
	defer rl.UnloadMusicStream(music)
	music.Looping = true

	// Efeitos sonoros sintetizados em memória
	errSound := loadSoundFromWAVBytes(synthesizeErrorBeepWAV())
	defer rl.UnloadSound(errSound)

	keySound := loadSoundFromWAVBytes(synthesizeKeyClickWAV())
	defer rl.UnloadSound(keySound)

	honkSound := loadSoundFromWAVBytes(synthesizeHonkWAV())
	defer rl.UnloadSound(honkSound)

	fanfareSound := loadSoundFromWAVBytes(synthesizeFanfareWAV())
	defer rl.UnloadSound(fanfareSound)

	// Estado do Terminal Retrô
	state := stateTerminal
	termLines := []termLine{
		{text: "Jurassic Park, System Security Interface", color: colTermText},
		{text: "Version 4.0.5, Alpha E", color: colTermText},
		{text: "Ready...", color: colTermPrompt},
	}
	var (
		inputBuf        string
		attempts        int
		cursorTimer     float32
		delayTimer      float32
		approvedTimer   float32
		backspaceHold   float32
		spamScrollTimer float32
		spamLineCount   int
		musicStarted    bool
	)

	// Estado da janela / animação / easter eggs
	var (
		curWinW = termWinW
		curWinH = termWinH

		animTimer    float32
		currentFrame int

		draggingOS    bool
		dragOSOffset  rl.Vector2
		draggingSub   = -1
		dragSubOffset rl.Vector2

		shakeTimer   float32
		shakeBasePos rl.Vector2

		termFlashTime  float32
		termFlashedBtn int

		muted           bool
		showMuteButton  bool
		shouldQuit      bool
		closeEventArmed = true

		// Easter Eggs ocultos
		bossMode      bool
		discoMode     bool
		discoTimer    float32
		konamiIdx     int
		secretWordBuf string

		fakeWindows []fakeNedryWindow
	)

	enterMagicWordPhase := func() {
		state = stateMagicWord
		curWinW = nedrySingleW
		curWinH = nedrySingleH
		rl.SetWindowTitle("theKing.Object")
		rl.SetWindowSize(curWinW, curWinH)
		centerOSWindow(curWinW, curWinH)

		fakeWindows = []fakeNedryWindow{
			{x: 0, y: 0, w: nedrySingleW, h: nedrySingleH},
		}

		if !musicStarted {
			rl.PlayMusicStream(music)
			musicStarted = true
		}
		if discoMode {
			rl.SetMusicPitch(music, 1.55)
		} else {
			rl.SetMusicPitch(music, 1.0)
		}
	}

	// Modo "Palavra Mágica Aceita" (por favor / please)
	enterApprovedPhase := func() {
		if state == stateApproved {
			return
		}
		state = stateApproved
		bossMode = false
		discoMode = false
		shakeTimer = 0
		draggingOS = false
		draggingSub = -1
		approvedTimer = approvedCloseTime

		rl.StopMusicStream(music)
		rl.SetMusicPitch(music, 1.0)
		rl.StopSound(errSound)
		rl.StopSound(honkSound)

		curWinW = nedrySingleW
		curWinH = nedrySingleH
		rl.SetWindowTitle("ACCESS GRANTED - theKing.Object")
		rl.SetWindowSize(curWinW, curWinH)
		centerOSWindow(curWinW, curWinH)

		if !muted {
			rl.PlaySound(fanfareSound)
		}
	}

	// Efeito Pegadinha Seguro (shake + som de erro + multiplica até 3 / centraliza)
	triggerSafePrank := func(clickedWinIdx int, clickedBtn int) {
		if !muted {
			rl.PlaySound(errSound)
		}

		if len(fakeWindows) < maxFakeWins {
			if curWinW != multiWinW || curWinH != multiWinH {
				curWinW = multiWinW
				curWinH = multiWinH
				rl.SetWindowSize(curWinW, curWinH)
				fakeWindows[0].x = 24
				fakeWindows[0].y = 22
				fakeWindows[0].w = 420
				fakeWindows[0].h = 420
			}
			idx := len(fakeWindows)
			fakeWindows = append(fakeWindows, fakeNedryWindow{
				x:          float32(24 + idx*95),
				y:          float32(22 + idx*54),
				w:          420,
				h:          420,
				flashTime:  0.35,
				flashedBtn: clickedBtn,
			})
		}

		if clickedWinIdx >= 0 && clickedWinIdx < len(fakeWindows) {
			fakeWindows[clickedWinIdx].flashTime = 0.35
			fakeWindows[clickedWinIdx].flashedBtn = clickedBtn
		} else {
			for i := range fakeWindows {
				fakeWindows[i].flashTime = 0.35
				fakeWindows[i].flashedBtn = 3
			}
		}

		centerOSWindow(curWinW, curWinH)
		shakeBasePos = rl.GetWindowPosition()
		shakeTimer = 0.42
		draggingOS = false
		draggingSub = -1
	}

	for !shouldQuit {
		dt := rl.GetFrameTime()
		mouse := rl.GetMousePosition()

		ctrlDown := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
		shiftDown := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
		altDown := rl.IsKeyDown(rl.KeyLeftAlt) || rl.IsKeyDown(rl.KeyRightAlt)

		// =====================================================================
		// 1. PANIC BUTTON SECRETO: Ctrl + Shift + Q (encerra imediatamente)
		// =====================================================================
		if ctrlDown && shiftDown && rl.IsKeyPressed(rl.KeyQ) {
			shouldQuit = true
			continue
		}

		// =====================================================================
		// 2. MODO 'BUSTED / CHEFE CHEGOU' (F12): pausa áudio no mesmo ms
		// =====================================================================
		if state != stateApproved && rl.IsKeyPressed(rl.KeyF12) {
			bossMode = !bossMode
			if bossMode {
				if rl.IsMusicStreamPlaying(music) {
					rl.PauseMusicStream(music)
				}
				rl.StopSound(errSound)
				rl.StopSound(honkSound)
				rl.StopSound(keySound)
				shakeTimer = 0
				draggingOS = false
				draggingSub = -1
				rl.SetWindowTitle("Q4_Financial_Forecast_2026.xlsx")
			} else {
				if state == stateMagicWord {
					rl.SetWindowTitle("theKing.Object")
				} else {
					rl.SetWindowTitle("Jurassic Park - System Security Interface")
				}
			}
		}

		// No Boss Mode, permite apenas arrastar a planilha ou sair via F12 / Ctrl+Shift+Q
		if bossMode {
			if rl.WindowShouldClose() {
				shouldQuit = true
				continue
			}
			// Permite arrastar a planilha pela barra superior falsa
			bossTitleRect := rl.NewRectangle(0, 0, float32(curWinW), 28)
			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(mouse, bossTitleRect) {
				draggingOS = true
				dragOSOffset = mouse
			}
			if draggingOS {
				if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
					winPos := rl.GetWindowPosition()
					rl.SetWindowPosition(int(winPos.X+(mouse.X-dragOSOffset.X)), int(winPos.Y+(mouse.Y-dragOSOffset.Y)))
				} else {
					draggingOS = false
				}
			}

			rl.BeginDrawing()
			drawBossSpreadsheet(curWinW, curWinH)
			rl.EndDrawing()
			continue
		}

		// =====================================================================
		// 3. DETECTOR DE KONAMI CODE (↑ ↑ ↓ ↓ ← → ← → B A) -> MODO DISCO
		// =====================================================================
		if state != stateApproved {
			if k := rl.GetKeyPressed(); k != 0 {
				if k == konamiSequence[konamiIdx] {
					konamiIdx++
					if konamiIdx == len(konamiSequence) {
						konamiIdx = 0
						discoMode = !discoMode
						if discoMode {
							rl.SetMusicPitch(music, 1.55) // Pitch agudo (esquilo)
						} else {
							rl.SetMusicPitch(music, 1.0)
						}
					}
				} else if k == rl.KeyUp && konamiIdx == 2 {
					// Mantém em 2 se o usuário apertar ↑ uma terceira vez no início
					konamiIdx = 2
				} else if k == konamiSequence[0] {
					konamiIdx = 1
				} else {
					konamiIdx = 0
				}
			}
		}

		// =====================================================================
		// 4. CAPTURA GLOBAL DE CARACTERES (palavra secreta "please" / "por favor")
		// =====================================================================
		var frameChars []rune
		for {
			ch := rl.GetCharPressed()
			if ch == 0 {
				break
			}
			r := rune(ch)
			frameChars = append(frameChars, r)

			if state != stateApproved && (unicode.IsLetter(r) || r == ' ') {
				secretWordBuf += string(unicode.ToLower(r))
				if len(secretWordBuf) > 24 {
					secretWordBuf = secretWordBuf[len(secretWordBuf)-24:]
				}
				if strings.HasSuffix(secretWordBuf, "please") || strings.HasSuffix(secretWordBuf, "por favor") {
					secretWordBuf = ""
					enterApprovedPhase()
					break
				}
			}
		}

		// Atalho discreto de Mute (Ctrl+M revela/oculta botão; M alterna quando visível)
		if ctrlDown && rl.IsKeyPressed(rl.KeyM) {
			showMuteButton = !showMuteButton
		}
		if showMuteButton && !ctrlDown && state == stateMagicWord && rl.IsKeyPressed(rl.KeyM) {
			muted = !muted
		}

		// Intercepta Alt+F4, Esc ou tentativa externa de fechamento na fase da animação
		if state == stateMagicWord {
			altF4Pressed := altDown && rl.IsKeyPressed(rl.KeyF4)
			escPressed := rl.IsKeyPressed(rl.KeyEscape)
			osCloseTriggered := rl.WindowShouldClose() && closeEventArmed

			if altF4Pressed || escPressed || osCloseTriggered {
				if osCloseTriggered {
					closeEventArmed = false
				}
				triggerSafePrank(-1, 3)
			}
		} else if state != stateApproved {
			if rl.WindowShouldClose() {
				shouldQuit = true
				continue
			}
		}

		// Atualiza efeito Shake
		if shakeTimer > 0 {
			shakeTimer -= dt
			if shakeTimer <= 0 {
				shakeTimer = 0
				rl.SetWindowPosition(int(shakeBasePos.X), int(shakeBasePos.Y))
			} else {
				amp := 10.0 * (shakeTimer / 0.42)
				dx := int(math.Round((rand.Float64()*2 - 1) * float64(amp)))
				dy := int(math.Round((rand.Float64()*2 - 1) * float64(amp)))
				rl.SetWindowPosition(int(shakeBasePos.X)+dx, int(shakeBasePos.Y)+dy)
			}
		}

		if discoMode {
			discoTimer += dt
		}

		// =====================================================================
		// 5. LÓGICA POR ESTADO
		// =====================================================================
		switch state {
		case stateTerminal, stateDeniedDelay:
			cursorTimer += dt
			if termFlashTime > 0 {
				termFlashTime -= dt
				if termFlashTime <= 0 {
					termFlashTime = 0
					termFlashedBtn = 0
				}
			}

			titleBarRect := rl.NewRectangle(borderSize, borderSize, float32(curWinW-2*borderSize), titleBarH)
			btnY := float32(borderSize + (titleBarH-btnSize)/2)
			closeBtnRect := rl.NewRectangle(float32(curWinW-borderSize-btnSize-4), btnY, btnSize, btnSize)
			minBtnRect := rl.NewRectangle(closeBtnRect.X-btnSize-3, btnY, btnSize, btnSize)

			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				switch {
				case rl.CheckCollisionPointRec(mouse, closeBtnRect):
					termFlashTime = 0.25
					termFlashedBtn = 3
					if !muted {
						rl.PlaySound(errSound)
					}
				case rl.CheckCollisionPointRec(mouse, minBtnRect):
					termFlashTime = 0.25
					termFlashedBtn = 2
					if !muted {
						rl.PlaySound(errSound)
					}
				case rl.CheckCollisionPointRec(mouse, titleBarRect):
					draggingOS = true
					dragOSOffset = mouse
				}
			}
			if draggingOS {
				if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
					winPos := rl.GetWindowPosition()
					rl.SetWindowPosition(int(winPos.X+(mouse.X-dragOSOffset.X)), int(winPos.Y+(mouse.Y-dragOSOffset.Y)))
				} else {
					draggingOS = false
				}
			}

			if state == stateTerminal {
				for _, r := range frameChars {
					if r >= 32 && r <= 126 && len(inputBuf) < 48 {
						inputBuf += string(r)
						if !muted {
							rl.PlaySound(keySound)
						}
					}
				}

				if rl.IsKeyPressed(rl.KeyBackspace) {
					if len(inputBuf) > 0 {
						inputBuf = inputBuf[:len(inputBuf)-1]
					}
					backspaceHold = 0
				} else if rl.IsKeyDown(rl.KeyBackspace) {
					backspaceHold += dt
					if backspaceHold > 0.35 && len(inputBuf) > 0 {
						inputBuf = inputBuf[:len(inputBuf)-1]
						backspaceHold = 0.30
					}
				}

				if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
					cmd := strings.TrimSpace(inputBuf)
					termLines = append(termLines, termLine{
						text:  "> " + inputBuf,
						color: colTermPrompt,
					})
					inputBuf = ""
					attempts++

					normalized := strings.ToLower(cmd)
					isMagicTrigger := normalized == "access main security grid" || attempts >= 3

					if isMagicTrigger {
						termLines = append(termLines, termLine{
							text:  "access: PERMISSION DENIED....and....",
							color: colTermDenied,
						})
						if !muted {
							rl.PlaySound(errSound)
						}
						state = stateDeniedDelay
						delayTimer = 1.0
					} else {
						termLines = append(termLines, termLine{
							text:  "access: PERMISSION DENIED.",
							color: colTermDenied,
						})
						if !muted {
							rl.PlaySound(errSound)
						}
					}

					const maxVisibleLines = 15
					if len(termLines) > maxVisibleLines {
						termLines = termLines[len(termLines)-maxVisibleLines:]
					}
				}
			} else if state == stateDeniedDelay {
				delayTimer -= dt
				if delayTimer <= 0 {
					enterMagicWordPhase()
				}
			}

		case stateMagicWord:
			step := float32(normalAnimStep)
			if discoMode {
				step = discoAnimStep
			}
			animTimer += dt
			if animTimer >= step {
				animTimer -= step
				currentFrame = (currentFrame + 1) % len(pingPongOrder)
			}

			if len(fakeWindows) > 1 {
				spamScrollTimer += dt
				if spamScrollTimer >= 0.14 {
					spamScrollTimer = 0
					spamLineCount++
				}
			}

			for i := range fakeWindows {
				if fakeWindows[i].flashTime > 0 {
					fakeWindows[i].flashTime -= dt
					if fakeWindows[i].flashTime <= 0 {
						fakeWindows[i].flashTime = 0
						fakeWindows[i].flashedBtn = 0
					}
				}
				if fakeWindows[i].dealWithItActive && fakeWindows[i].dealWithItProg < 1.0 {
					fakeWindows[i].dealWithItProg += dt * 1.6
					if fakeWindows[i].dealWithItProg > 1.0 {
						fakeWindows[i].dealWithItProg = 1.0
					}
				}
			}

			if rl.IsMouseButtonPressed(rl.MouseButtonLeft) && shakeTimer == 0 {
				handled := false
				for i := len(fakeWindows) - 1; i >= 0; i-- {
					fw := &fakeWindows[i]
					winRect := rl.NewRectangle(fw.x, fw.y, fw.w, fw.h)
					if !rl.CheckCollisionPointRec(mouse, winRect) {
						continue
					}

					if i != len(fakeWindows)-1 {
						clicked := fakeWindows[i]
						fakeWindows = append(fakeWindows[:i], fakeWindows[i+1:]...)
						fakeWindows = append(fakeWindows, clicked)
						i = len(fakeWindows) - 1
						fw = &fakeWindows[i]
					}

					titleRect, sysRect, minRect, closeRect, contentRect, muteRect := nedryWindowLayout(fw)
					spriteDst := nedrySpriteDestRect(contentRect, frames[0])
					// Hitbox invisível alinhada exatamente sobre os óculos e nariz nos sprites 323x381
					noseHitbox := rl.NewRectangle(
						spriteDst.X+spriteDst.Width*0.28,
						spriteDst.Y+spriteDst.Height*0.21,
						spriteDst.Width*0.38,
						spriteDst.Height*0.14,
					)

					switch {
					case rl.CheckCollisionPointRec(mouse, closeRect):
						triggerSafePrank(i, 3)
					case rl.CheckCollisionPointRec(mouse, minRect):
						fw.flashTime = 0.28
						fw.flashedBtn = 2
						if !muted {
							rl.PlaySound(errSound)
						}
					case rl.CheckCollisionPointRec(mouse, sysRect):
						fw.flashTime = 0.28
						fw.flashedBtn = 1
						if !muted {
							rl.PlaySound(errSound)
						}
					case showMuteButton && rl.CheckCollisionPointRec(mouse, muteRect):
						muted = !muted
					case rl.CheckCollisionPointRec(mouse, noseHitbox):
						// Easter Egg: Clique no nariz/óculos -> Honk + Deal With It!
						if !muted {
							rl.PlaySound(honkSound)
						}
						fw.dealWithItActive = true
						fw.dealWithItProg = 0.0
					case rl.CheckCollisionPointRec(mouse, titleRect):
						if len(fakeWindows) == 1 {
							draggingOS = true
							dragOSOffset = mouse
						} else {
							draggingSub = i
							dragSubOffset = rl.NewVector2(mouse.X-fw.x, mouse.Y-fw.y)
						}
					}

					handled = true
					break
				}

				if !handled && len(fakeWindows) > 1 {
					draggingOS = true
					dragOSOffset = mouse
				}
			}

			if draggingOS {
				if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
					winPos := rl.GetWindowPosition()
					rl.SetWindowPosition(int(winPos.X+(mouse.X-dragOSOffset.X)), int(winPos.Y+(mouse.Y-dragOSOffset.Y)))
				} else {
					draggingOS = false
				}
			}

			if draggingSub >= 0 && draggingSub < len(fakeWindows) {
				if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
					fw := &fakeWindows[draggingSub]
					nx := mouse.X - dragSubOffset.X
					ny := mouse.Y - dragSubOffset.Y
					if nx < 4 {
						nx = 4
					}
					if ny < 4 {
						ny = 4
					}
					if nx+fw.w > float32(curWinW-4) {
						nx = float32(curWinW-4) - fw.w
					}
					if ny+fw.h > float32(curWinH-4) {
						ny = float32(curWinH-4) - fw.h
					}
					fw.x = nx
					fw.y = ny
				} else {
					draggingSub = -1
				}
			}

			// Loop de áudio contínuo quando janela ativa e não mutada
			windowActive := rl.IsWindowFocused() && !rl.IsWindowMinimized()
			if windowActive && !muted {
				if !rl.IsMusicStreamPlaying(music) {
					rl.ResumeMusicStream(music)
				}
				rl.UpdateMusicStream(music)
			} else {
				if rl.IsMusicStreamPlaying(music) {
					rl.PauseMusicStream(music)
				}
			}

		case stateApproved:
			approvedTimer -= dt
			if approvedTimer <= 0 {
				shouldQuit = true
			}
		}

		// =====================================================================
		// 6. RENDERIZAÇÃO
		// =====================================================================
		rl.BeginDrawing()

		switch state {
		case stateTerminal, stateDeniedDelay:
			drawTerminalScreen(
				curWinW, curWinH,
				termLines, inputBuf,
				cursorTimer, state == stateDeniedDelay,
				termFlashTime, termFlashedBtn,
			)

		case stateMagicWord:
			if len(fakeWindows) == 1 {
				rl.ClearBackground(colFrameBg)
			} else {
				drawIrixSpamBackground(curWinW, curWinH, spamLineCount, discoMode, discoTimer)
			}

			activeTex := frames[pingPongOrder[currentFrame]]

			for i := range fakeWindows {
				drawFakeNedryWindow(
					&fakeWindows[i],
					activeTex,
					showMuteButton && i == len(fakeWindows)-1,
					muted,
					discoMode,
					discoTimer,
				)
			}

		case stateApproved:
			drawApprovedWindow(curWinW, curWinH, texApproved, approvedTimer)
		}

		rl.EndDrawing()
	}
}

// =============================================================================
// RENDERIZADORES DE TELAS
// =============================================================================

func drawTerminalScreen(
	w, h int,
	lines []termLine,
	inputBuf string,
	cursorTimer float32,
	locked bool,
	flashTime float32,
	flashedBtn int,
) {
	rl.ClearBackground(colFrameBg)
	drawRaisedBevel(0, 0, int32(w), int32(h), 2)
	rl.DrawRectangleLines(0, 0, int32(w), int32(h), colBlack)

	titleBarRect := rl.NewRectangle(borderSize, borderSize, float32(w-2*borderSize), titleBarH)
	btnY := float32(borderSize + (titleBarH-btnSize)/2)
	sysMenuBtnRect := rl.NewRectangle(borderSize+4, btnY, btnSize, btnSize)
	closeBtnRect := rl.NewRectangle(float32(w-borderSize-btnSize-4), btnY, btnSize, btnSize)
	minBtnRect := rl.NewRectangle(closeBtnRect.X-btnSize-3, btnY, btnSize, btnSize)

	isFlashing := flashTime > 0 && (int(flashTime*24)%2 == 0)
	titleBg := colTitleIrix
	if isFlashing {
		titleBg = colTitleFlash
	}
	rl.DrawRectangleRec(titleBarRect, titleBg)
	drawRaisedBevel(int32(titleBarRect.X), int32(titleBarRect.Y), int32(titleBarRect.Width), int32(titleBarRect.Height), 1)

	titleText := "IRIX / NeXTSTEP - Park Security Terminal"
	fontSize := int32(15)
	tw := rl.MeasureText(titleText, fontSize)
	tx := int32(titleBarRect.X) + (int32(titleBarRect.Width)-tw)/2
	ty := int32(titleBarRect.Y) + (int32(titleBarRect.Height)-fontSize)/2
	rl.DrawText(titleText, tx+1, ty+1, fontSize, colBlack)
	rl.DrawText(titleText, tx, ty, fontSize, rl.White)

	drawRetroButton(sysMenuBtnRect, "-", false, false)
	drawRetroButton(minBtnRect, "_", flashedBtn == 2 && flashTime > 0, isFlashing && flashedBtn == 2)
	drawRetroButton(closeBtnRect, "X", flashedBtn == 3 && flashTime > 0, isFlashing && flashedBtn == 3)

	termRect := rl.NewRectangle(
		borderSize+4,
		borderSize+titleBarH+5,
		float32(w-2*(borderSize+4)),
		float32(h-(borderSize+titleBarH+5)-(borderSize+4)),
	)
	rl.DrawRectangleRec(termRect, colTermBg)
	drawSunkenBevel(int32(termRect.X)-2, int32(termRect.Y)-2, int32(termRect.Width)+4, int32(termRect.Height)+4, 2)

	const (
		monoSize   = int32(16)
		charStep   = int32(10)
		lineHeight = int32(22)
	)
	startX := int32(termRect.X) + 14
	y := int32(termRect.Y) + 14

	for _, ln := range lines {
		drawMonoText(ln.text, startX, y, monoSize, charStep, ln.color)
		y += lineHeight
	}

	if !locked {
		promptStr := "> " + inputBuf
		drawMonoText(promptStr, startX, y, monoSize, charStep, colTermPrompt)

		cursorBlinkOn := int(cursorTimer*2)%2 == 0
		if cursorBlinkOn {
			cx := startX + int32(len(promptStr))*charStep + 2
			rl.DrawRectangle(cx, y+1, 9, monoSize-2, colTermPrompt)
		}
	}

	for sy := int32(termRect.Y); sy < int32(termRect.Y+termRect.Height); sy += 3 {
		rl.DrawLine(int32(termRect.X), sy, int32(termRect.X+termRect.Width), sy, colScanline)
	}
}

func drawIrixSpamBackground(w, h, lineCount int, discoMode bool, discoTimer float32) {
	bg := colTermBg
	if discoMode {
		bg = discoColors[int(discoTimer*10)%len(discoColors)]
	}
	rl.ClearBackground(bg)
	rl.DrawRectangleLines(0, 0, int32(w), int32(h), colBlack)

	const (
		monoSize   = int32(14)
		charStep   = int32(9)
		lineHeight = int32(18)
	)
	rows := h/int(lineHeight) + 1
	txtCol := colTermSpam
	if discoMode {
		txtCol = colBlack
	}
	for r := 0; r < rows; r++ {
		if r > lineCount+8 {
			break
		}
		y := int32(8 + r*int(lineHeight))
		drawMonoText("YOU DIDN'T SAY THE MAGIC WORD!", 14, y, monoSize, charStep, txtCol)
	}
	for sy := int32(0); sy < int32(h); sy += 3 {
		rl.DrawLine(0, sy, int32(w), sy, colScanline)
	}
}

func nedryWindowLayout(fw *fakeNedryWindow) (titleBar, sysBtn, minBtn, closeBtn, content, muteBtn rl.Rectangle) {
	titleBar = rl.NewRectangle(
		fw.x+borderSize,
		fw.y+borderSize,
		fw.w-2*borderSize,
		titleBarH,
	)
	btnY := fw.y + float32(borderSize+(titleBarH-btnSize)/2)
	sysBtn = rl.NewRectangle(fw.x+borderSize+4, btnY, btnSize, btnSize)
	closeBtn = rl.NewRectangle(fw.x+fw.w-borderSize-btnSize-4, btnY, btnSize, btnSize)
	minBtn = rl.NewRectangle(closeBtn.X-btnSize-3, btnY, btnSize, btnSize)
	content = rl.NewRectangle(
		fw.x+borderSize+3,
		fw.y+borderSize+titleBarH+4,
		fw.w-2*(borderSize+3),
		fw.h-(borderSize+titleBarH+4)-(borderSize+3),
	)
	muteBtn = rl.NewRectangle(
		content.X+content.Width-74,
		content.Y+content.Height-26,
		68,
		20,
	)
	return
}

func nedrySpriteDestRect(contentRect rl.Rectangle, tex rl.Texture2D) rl.Rectangle {
	const captionReserve = 36
	availW := contentRect.Width - 20
	availH := contentRect.Height - captionReserve - 12
	scale := minFloat32(availW/float32(tex.Width), availH/float32(tex.Height))
	drawW := float32(tex.Width) * scale
	drawH := float32(tex.Height) * scale
	return rl.NewRectangle(
		contentRect.X+(contentRect.Width-drawW)/2,
		contentRect.Y+6+(availH-drawH)/2,
		drawW,
		drawH,
	)
}

func drawFakeNedryWindow(fw *fakeNedryWindow, tex rl.Texture2D, showMute, muted, discoMode bool, discoTimer float32) {
	titleBarRect, sysMenuBtnRect, minBtnRect, closeBtnRect, contentRect, muteBtnRect := nedryWindowLayout(fw)

	rl.DrawRectangle(int32(fw.x)+4, int32(fw.y)+4, int32(fw.w), int32(fw.h), rl.NewColor(0, 0, 0, 90))
	rl.DrawRectangle(int32(fw.x), int32(fw.y), int32(fw.w), int32(fw.h), colFrameBg)
	drawRaisedBevel(int32(fw.x), int32(fw.y), int32(fw.w), int32(fw.h), 2)
	rl.DrawRectangleLines(int32(fw.x), int32(fw.y), int32(fw.w), int32(fw.h), colBlack)

	isFlashing := fw.flashTime > 0 && (int(fw.flashTime*24)%2 == 0)
	titleBg := colTitleActive
	if discoMode {
		titleBg = discoColors[int(discoTimer*12+2)%len(discoColors)]
	}
	if isFlashing {
		titleBg = colTitleFlash
	}
	rl.DrawRectangleRec(titleBarRect, titleBg)
	drawRaisedBevel(int32(titleBarRect.X), int32(titleBarRect.Y), int32(titleBarRect.Width), int32(titleBarRect.Height), 1)

	titleText := "theKing.Object"
	fontSize := int32(16)
	textW := rl.MeasureText(titleText, fontSize)
	textX := int32(titleBarRect.X) + (int32(titleBarRect.Width)-textW)/2
	textY := int32(titleBarRect.Y) + (int32(titleBarRect.Height)-fontSize)/2
	rl.DrawText(titleText, textX+1, textY+1, fontSize, colBevelDarkest)
	rl.DrawText(titleText, textX, textY, fontSize, rl.White)

	drawRetroButton(sysMenuBtnRect, "-", fw.flashedBtn == 1 && fw.flashTime > 0, isFlashing && fw.flashedBtn == 1)
	drawRetroButton(minBtnRect, "_", fw.flashedBtn == 2 && fw.flashTime > 0, isFlashing && fw.flashedBtn == 2)
	drawRetroButton(closeBtnRect, "X", fw.flashedBtn == 3 && fw.flashTime > 0, isFlashing && fw.flashedBtn == 3)

	// Área central (branco puro por padrão; neon piscante no Modo Disco!)
	contentBg := rl.White
	spriteTint := rl.White
	if discoMode {
		contentBg = discoColors[int(discoTimer*10)%len(discoColors)]
		spriteTint = rl.NewColor(255, 255, 255, 228)
	}
	rl.DrawRectangleRec(contentRect, contentBg)
	drawSunkenBevel(int32(contentRect.X)-2, int32(contentRect.Y)-2, int32(contentRect.Width)+4, int32(contentRect.Height)+4, 2)

	dstRect := nedrySpriteDestRect(contentRect, tex)
	srcRect := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
	rl.DrawTexturePro(tex, srcRect, dstRect, rl.NewVector2(0, 0), 0, spriteTint)

	// Easter Egg: Óculos escuros "Deal With It" descendo sobre os olhos do personagem
	if fw.dealWithItActive {
		drawDealWithItGlasses(contentRect, dstRect, fw.dealWithItProg)
	}

	caption := "AH AH AH! VOCE NAO DISSE A PALAVRA MAGICA!"
	capSize := int32(13)
	capW := rl.MeasureText(caption, capSize)
	if capW > int32(contentRect.Width)-12 {
		capSize = 12
		capW = rl.MeasureText(caption, capSize)
	}
	capX := int32(contentRect.X) + (int32(contentRect.Width)-capW)/2
	capY := int32(contentRect.Y+contentRect.Height) - 24
	rl.DrawText(caption, capX, capY, capSize, colBlack)

	if showMute {
		label := "MUTE"
		if muted {
			label = "MUTED"
		}
		drawRetroButton(muteBtnRect, label, muted, false)
	}
}

// drawDealWithItGlasses desenha os óculos escuros pixelados descendo do topo até os olhos do sprite.
func drawDealWithItGlasses(contentRect, spriteDst rl.Rectangle, progress float32) {
	// Ease-out cúbico suave
	t := 1.0 - (1.0-progress)*(1.0-progress)*(1.0-progress)

	// Coordenadas calibradas para os sprites 323x381 recortados de spritesheet.jpg
	targetX := spriteDst.X + spriteDst.Width*0.285
	targetY := spriteDst.Y + spriteDst.Height*0.225
	startY := contentRect.Y - 26

	gx := int32(targetX)
	gy := int32(startY + (targetY-startY)*t)
	gw := int32(spriteDst.Width * 0.375)
	gh := int32(spriteDst.Height * 0.082)
	if gh < 14 {
		gh = 14
	}
	px := maxInt32(2, gw/26)

	// Recorta dentro da área branca para os óculos surgirem de cima da barra de título
	rl.BeginScissorMode(int32(contentRect.X), int32(contentRect.Y), int32(contentRect.Width), int32(contentRect.Height))
	defer rl.EndScissorMode()

	// Barra superior da armação
	rl.DrawRectangle(gx, gy, gw, px*2, colBlack)
	// Lente esquerda pixelada
	lensW := gw/2 - px*2
	lensH := gh - px
	rl.DrawRectangle(gx+px, gy+px, lensW, lensH, colBlack)
	rl.DrawRectangle(gx+px*2, gy+px+lensH, lensW-px*2, px, colBlack)
	// Lente direita pixelada
	rx := gx + gw/2 + px
	rl.DrawRectangle(rx, gy+px, lensW, lensH, colBlack)
	rl.DrawRectangle(rx+px, gy+px+lensH, lensW-px*2, px, colBlack)

	// Reflexos brancos diagonais estilo meme 8-bit
	rl.DrawRectangle(gx+px*3, gy+px*2, px, px, rl.White)
	rl.DrawRectangle(gx+px*4, gy+px*3, px, px, rl.White)
	rl.DrawRectangle(gx+px*5, gy+px*2, px, px, rl.White)

	rl.DrawRectangle(rx+px*2, gy+px*2, px, px, rl.White)
	rl.DrawRectangle(rx+px*3, gy+px*3, px, px, rl.White)
	rl.DrawRectangle(rx+px*4, gy+px*2, px, px, rl.White)
}

// drawApprovedWindow desenha a tela de "Palavra Mágica Aceita" (Acesso Concedido + joinha).
func drawApprovedWindow(w, h int, tex rl.Texture2D, timeLeft float32) {
	rl.ClearBackground(colFrameBg)
	drawRaisedBevel(0, 0, int32(w), int32(h), 2)
	rl.DrawRectangleLines(0, 0, int32(w), int32(h), colBlack)

	titleBarRect := rl.NewRectangle(borderSize, borderSize, float32(w-2*borderSize), titleBarH)
	rl.DrawRectangleRec(titleBarRect, colTitleApprove)
	drawRaisedBevel(int32(titleBarRect.X), int32(titleBarRect.Y), int32(titleBarRect.Width), int32(titleBarRect.Height), 1)

	titleText := "ACCESS GRANTED - theKing.Object"
	fontSize := int32(15)
	tw := rl.MeasureText(titleText, fontSize)
	tx := int32(titleBarRect.X) + (int32(titleBarRect.Width)-tw)/2
	ty := int32(titleBarRect.Y) + (int32(titleBarRect.Height)-fontSize)/2
	rl.DrawText(titleText, tx+1, ty+1, fontSize, colBlack)
	rl.DrawText(titleText, tx, ty, fontSize, rl.White)

	contentRect := rl.NewRectangle(
		borderSize+3,
		borderSize+titleBarH+4,
		float32(w-2*(borderSize+3)),
		float32(h-(borderSize+titleBarH+4)-(borderSize+3)),
	)
	rl.DrawRectangleRec(contentRect, rl.White)
	drawSunkenBevel(int32(contentRect.X)-2, int32(contentRect.Y)-2, int32(contentRect.Width)+4, int32(contentRect.Height)+4, 2)

	dstRect := nedrySpriteDestRect(contentRect, tex)
	srcRect := rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height))
	rl.DrawTexturePro(tex, srcRect, dstRect, rl.NewVector2(0, 0), 0, rl.White)

	msg := "ACESSO CONCEDIDO! PALAVRA MAGICA ACEITA!"
	msgSize := int32(14)
	mw := rl.MeasureText(msg, msgSize)
	mx := int32(contentRect.X) + (int32(contentRect.Width)-mw)/2
	my := int32(contentRect.Y+contentRect.Height) - 34
	rl.DrawText(msg, mx, my, msgSize, colTitleApprove)

	// Barra de progresso discreta dos 3 segundos antes de encerrar
	barW := contentRect.Width - 60
	barX := contentRect.X + 30
	barY := contentRect.Y + contentRect.Height - 14
	prog := 1.0 - (timeLeft / approvedCloseTime)
	if prog < 0 {
		prog = 0
	}
	if prog > 1 {
		prog = 1
	}
	rl.DrawRectangle(int32(barX), int32(barY), int32(barW), 6, colBevelMid)
	rl.DrawRectangle(int32(barX), int32(barY), int32(barW*prog), 6, colTitleApprove)
}

// drawBossSpreadsheet renderiza uma planilha corporativa séria instantânea (Modo F12).
func drawBossSpreadsheet(w, h int) {
	rl.ClearBackground(rl.White)

	// Barra de título verde corporativa (estilo Excel)
	excelGreen := rl.NewColor(33, 115, 70, 255)
	excelHeaderBg := rl.NewColor(243, 243, 243, 255)
	gridLine := rl.NewColor(212, 212, 212, 255)
	darkGray := rl.NewColor(64, 64, 64, 255)

	rl.DrawRectangle(0, 0, int32(w), 28, excelGreen)
	rl.DrawText("Q4_Financial_Forecast_2026.xlsx  -  Spreadsheet", 10, 7, 14, rl.White)

	// Barra de menus
	rl.DrawRectangle(0, 28, int32(w), 22, excelHeaderBg)
	rl.DrawLine(0, 50, int32(w), 50, gridLine)
	rl.DrawText("File   Home   Insert   Page Layout   Formulas   Data   Review   View", 10, 33, 12, darkGray)

	// Barra de fórmulas
	rl.DrawRectangle(0, 50, int32(w), 24, rl.White)
	rl.DrawLine(0, 74, int32(w), 74, gridLine)
	rl.DrawRectangleLines(6, 53, 52, 18, gridLine)
	rl.DrawText("E12", 18, 56, 12, darkGray)
	rl.DrawText("fx", 68, 56, 12, rl.NewColor(110, 110, 110, 255))
	rl.DrawRectangleLines(88, 53, int32(w)-96, 18, gridLine)
	rl.DrawText("=SUM(E2:E11) * (1 + $B$14)", 96, 56, 12, colBlack)

	// Cabeçalho de colunas
	const (
		rowNumW = 34
		rowH    = 22
		startY  = 74
	)
	colWidths := []int32{135, 92, 92, 92, 105}
	colLabels := []string{"A", "B", "C", "D", "E"}

	rl.DrawRectangle(0, startY, int32(w), rowH, excelHeaderBg)
	rl.DrawLine(0, startY+rowH, int32(w), startY+rowH, gridLine)
	cx := int32(rowNumW)
	for i, cw := range colWidths {
		rl.DrawLine(cx, startY, cx, int32(h), gridLine)
		tw := rl.MeasureText(colLabels[i], 12)
		rl.DrawText(colLabels[i], cx+(cw-tw)/2, startY+5, 12, darkGray)
		cx += cw
	}

	// Dados financeiros corporativos sérios
	rows := [][]string{
		{"Department", "Q1 Actual", "Q2 Actual", "Q3 Actual", "Q4 Forecast"},
		{"Infrastructure", "$48,200", "$51,450", "$49,800", "$53,100"},
		{"Security Ops", "$32,100", "$34,000", "$36,250", "$38,900"},
		{"Cloud & Data", "$61,500", "$64,200", "$67,900", "$71,400"},
		{"Compliance", "$19,400", "$20,100", "$19,850", "$21,000"},
		{"Licensing", "$28,750", "$28,750", "$30,100", "$31,200"},
		{"Support Tier 2", "$22,300", "$23,100", "$24,050", "$24,800"},
		{"R&D Systems", "$41,000", "$43,800", "$45,200", "$47,600"},
		{"Contingency", "$12,000", "$12,000", "$14,500", "$15,000"},
		{"Audit Reserve", "$8,500", "$9,000", "$9,200", "$9,500"},
		{"Total OPEX", "$273,750", "$286,400", "$296,850", "$312,500"},
		{"Variance (%)", "+2.1%", "+4.6%", "+3.6%", "+5.3%"},
		{"Tax Rate", "14.5%", "", "", ""},
		{"Status", "APPROVED", "REVIEWED", "LOCKED", "PENDING"},
	}

	maxRows := (h - (startY + rowH) - 22) / rowH
	for r := 0; r < maxRows; r++ {
		ry := int32(startY + rowH + r*rowH)
		rl.DrawRectangle(0, ry, rowNumW, rowH, excelHeaderBg)
		rl.DrawLine(0, ry+rowH, int32(w), ry+rowH, gridLine)
		rl.DrawLine(rowNumW, ry, rowNumW, ry+rowH, gridLine)

		numStr := intToStr(r + 1)
		rl.DrawText(numStr, 10, ry+5, 11, darkGray)

		if r < len(rows) {
			x := int32(rowNumW)
			for c := 0; c < len(colWidths) && c < len(rows[r]); c++ {
				cellCol := colBlack
				if r == 0 || r == 10 {
					rl.DrawRectangle(x+1, ry+1, colWidths[c]-1, rowH-1, rl.NewColor(236, 244, 239, 255))
				}
				rl.DrawText(rows[r][c], x+6, ry+5, 11, cellCol)
				x += colWidths[c]
			}
		}
	}

	// Destaque da célula selecionada (E11 - Total OPEX Forecast)
	selX := int32(rowNumW) + colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3]
	selY := int32(startY + rowH + 10*rowH)
	if selY+rowH < int32(h-22) {
		rl.DrawRectangleLinesEx(rl.NewRectangle(float32(selX), float32(selY), float32(colWidths[4]), rowH), 2, excelGreen)
	}

	// Barra de status inferior
	rl.DrawRectangle(0, int32(h-22), int32(w), 22, excelGreen)
	rl.DrawText("READY   |   Sheet1 (Budget_Q4)   |   Sum: $312,500.00   |   100%", 10, int32(h-17), 11, rl.White)
	rl.DrawRectangleLines(0, 0, int32(w), int32(h), colBevelDarkest)
}

// =============================================================================
// UTILITÁRIOS DE DESENHO, JANELA E ÁUDIO SINTETIZADO
// =============================================================================

func drawMonoText(text string, x, y, fontSize, step int32, col rl.Color) {
	cx := x
	for _, r := range text {
		s := string(r)
		cw := rl.MeasureText(s, fontSize)
		offset := (step - cw) / 2
		if offset < 0 {
			offset = 0
		}
		rl.DrawText(s, cx+offset, y, fontSize, col)
		cx += step
	}
}

func centerOSWindow(w, h int) {
	mon := rl.GetCurrentMonitor()
	mw := rl.GetMonitorWidth(mon)
	mh := rl.GetMonitorHeight(mon)
	if mw > 0 && mh > 0 {
		rl.SetWindowPosition((mw-w)/2, (mh-h)/2)
	}
}

func loadTextureFromEmbeddedPNG(data []byte) rl.Texture2D {
	img := rl.LoadImageFromMemory(".png", data, int32(len(data)))
	tex := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	return tex
}

func loadSoundFromWAVBytes(wav []byte) rl.Sound {
	wave := rl.LoadWaveFromMemory(".wav", wav, int32(len(wav)))
	snd := rl.LoadSoundFromWave(wave)
	rl.UnloadWave(wave)
	return snd
}

func drawRaisedBevel(x, y, w, h, thickness int32) {
	for i := int32(0); i < thickness; i++ {
		light := colBevelLight
		dark := colBevelDarkest
		if i > 0 {
			light = colBevelMid
			dark = colBevelDark
		}
		rl.DrawLine(x+i, y+i, x+w-1-i, y+i, light)
		rl.DrawLine(x+i, y+i, x+i, y+h-1-i, light)
		rl.DrawLine(x+i, y+h-1-i, x+w-1-i, y+h-1-i, dark)
		rl.DrawLine(x+w-1-i, y+i, x+w-1-i, y+h-1-i, dark)
	}
}

func drawSunkenBevel(x, y, w, h, thickness int32) {
	for i := int32(0); i < thickness; i++ {
		dark := colBevelDark
		light := colBevelLight
		if i > 0 {
			dark = colBevelDarkest
			light = colBevelMid
		}
		rl.DrawLine(x+i, y+i, x+w-1-i, y+i, dark)
		rl.DrawLine(x+i, y+i, x+i, y+h-1-i, dark)
		rl.DrawLine(x+i, y+h-1-i, x+w-1-i, y+h-1-i, light)
		rl.DrawLine(x+w-1-i, y+i, x+w-1-i, y+h-1-i, light)
	}
}

func drawRetroButton(rect rl.Rectangle, label string, pressed bool, flashError bool) {
	bg := colFrameBg
	if flashError {
		bg = colTitleFlash
	}
	rl.DrawRectangleRec(rect, bg)
	if pressed {
		drawSunkenBevel(int32(rect.X), int32(rect.Y), int32(rect.Width), int32(rect.Height), 2)
	} else {
		drawRaisedBevel(int32(rect.X), int32(rect.Y), int32(rect.Width), int32(rect.Height), 2)
	}

	fontSize := int32(12)
	tw := rl.MeasureText(label, fontSize)
	offset := int32(0)
	if pressed {
		offset = 1
	}
	tx := int32(rect.X) + (int32(rect.Width)-tw)/2 + offset
	ty := int32(rect.Y) + (int32(rect.Height)-fontSize)/2 + offset
	fg := colBlack
	if flashError {
		fg = rl.White
	}
	rl.DrawText(label, tx, ty, fontSize, fg)
}

func synthesizeErrorBeepWAV() []byte {
	const (
		sampleRate = 22050
		duration   = 0.18
		numSamples = int(sampleRate * duration)
	)
	samples := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 210.0
		if t > 0.085 {
			freq = 145.0
		}
		env := 1.0
		if t > duration-0.025 {
			env = (duration - t) / 0.025
		}
		s := math.Sin(2 * math.Pi * freq * t)
		if s >= 0 {
			s = 0.45
		} else {
			s = -0.45
		}
		samples[i] = int16(s * env * 32767)
	}
	return encodePCM16WAV(sampleRate, samples)
}

func synthesizeKeyClickWAV() []byte {
	const (
		sampleRate = 22050
		duration   = 0.02
		numSamples = int(sampleRate * duration)
	)
	samples := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		env := 1.0 - (t / duration)
		s := math.Sin(2*math.Pi*920.0*t) * 0.18 * env
		samples[i] = int16(s * 32767)
	}
	return encodePCM16WAV(sampleRate, samples)
}

// synthesizeHonkWAV gera um som nasal de buzina de palhaço/bicicleta (honk-honk!).
func synthesizeHonkWAV() []byte {
	const (
		sampleRate = 22050
		numSamples = 6615 // ~0.30s
	)
	samples := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		// Dois toques curtos (0.00-0.12s e 0.15-0.29s)
		var env float64
		var baseFreq float64
		if t < 0.12 {
			env = math.Sin(math.Pi * t / 0.12)
			baseFreq = 370.0 + 35.0*math.Sin(2*math.Pi*12*t)
		} else if t >= 0.15 && t < 0.29 {
			lt := t - 0.15
			env = math.Sin(math.Pi * lt / 0.14)
			baseFreq = 340.0 + 30.0*math.Sin(2*math.Pi*10*lt)
		}
		// Harmônicos nasais estilo buzina
		val := 0.50*math.Sin(2*math.Pi*baseFreq*t) +
			0.35*math.Sin(2*math.Pi*baseFreq*2*t) +
			0.25*math.Sin(2*math.Pi*baseFreq*3*t) +
			0.15*math.Sin(2*math.Pi*baseFreq*4*t)
		val *= 0.55 * env
		if val > 0.95 {
			val = 0.95
		} else if val < -0.95 {
			val = -0.95
		}
		samples[i] = int16(val * 32767)
	}
	return encodePCM16WAV(sampleRate, samples)
}

// synthesizeFanfareWAV gera uma fanfarra triunfante curta (C5 -> E5 -> G5 -> C6) para "Acesso Concedido".
func synthesizeFanfareWAV() []byte {
	const (
		sampleRate = 22050
		numSamples = 22050 // 1.0s
	)
	type note struct {
		start, dur, freq float64
	}
	notes := []note{
		{0.00, 0.14, 523.25},  // C5
		{0.14, 0.14, 659.25},  // E5
		{0.28, 0.14, 783.99},  // G5
		{0.42, 0.54, 1046.50}, // C6 (sustentado)
	}
	samples := make([]int16, numSamples)
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		var val float64
		for _, n := range notes {
			if t >= n.start && t < n.start+n.dur {
				lt := t - n.start
				env := 1.0
				if lt < 0.015 {
					env = lt / 0.015
				} else if lt > n.dur-0.06 {
					env = (n.dur - lt) / 0.06
				}
				if env < 0 {
					env = 0
				}
				p := 2 * math.Pi * n.freq * lt
				val += (0.6*math.Sin(p) + 0.25*math.Sin(2*p) + 0.15*math.Sin(3*p)) * 0.55 * env
			}
		}
		if val > 0.95 {
			val = 0.95
		} else if val < -0.95 {
			val = -0.95
		}
		samples[i] = int16(val * 32767)
	}
	return encodePCM16WAV(sampleRate, samples)
}

func encodePCM16WAV(sampleRate int, samples []int16) []byte {
	dataSize := uint32(len(samples) * 2)
	buf := bytes.NewBuffer(make([]byte, 0, 44+int(dataSize)))

	buf.WriteString("RIFF")
	_ = binary.Write(buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	_ = binary.Write(buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(buf, binary.LittleEndian, dataSize)
	_ = binary.Write(buf, binary.LittleEndian, samples)

	return buf.Bytes()
}

func minFloat32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
