# Magic Word (Jurassic Park 1993) — Go + Raylib

Réplica portátil em Go + Raylib da sequência clássica do terminal IRIX/NeXTSTEP e da tela de bloqueio do Dennis Nedry (*"Ah ah ah! Você não disse a palavra mágica!"*) de Jurassic Park (1993).

## Fluxo da Aplicação

1. **Terminal Retrô (IRIX / NeXTSTEP)**:
   - Exibe o cabeçalho `Jurassic Park, System Security Interface` / `Version 4.0.5, Alpha E` / `Ready...` com cursor bloco piscando (`>`) sobre fundo cinza-azulado escuro com scanlines CRT.
   - **1ª e 2ª tentativas**: responde instantaneamente com `access: PERMISSION DENIED.` em vermelho destacado e som de erro retrô.
   - **3ª tentativa** (ou digitando `access main security grid`): exibe `access: PERMISSION DENIED....and....` e, após **1 segundo**, abre a janela animada do personagem com áudio em loop.
2. **Janela Animada + Efeito Pegadinha Seguro**:
   - Anima os 3 quadros superiores (`assets/frame_01.png` a `assets/frame_03.png`, recortados de `spritesheet.jpg` com fundo transparente) em ciclo retrô **ping-pong** (`esquerda -> centro -> direita -> centro`) a `~140ms` por quadro, com loop contínuo de `magic_word.wav` enquanto a janela estiver ativa.
   - Tentar fechar clicando no botão **`X`**, pressionando **`Esc`** ou **`Alt+F4`** não fecha o programa: a janela **treme (shake)**, emite um som de erro retrô, **centraliza** novamente na tela e **multiplica** até no máximo **3 janelas falsas internas** em cascata sobre o terminal IRIX.

## Comandos Secretos e Easter Eggs (invisíveis na interface)

- **`Ctrl + Shift + Q` (Panic Button)**: encerra o programa imediatamente de forma limpa em qualquer tela.
- **`F12` (Modo Busted / Chefe Chegou)**: pausa o áudio no mesmo milissegundo e transforma instantaneamente a janela em uma planilha financeira corporativa (`Q4_Financial_Forecast_2026.xlsx`). Pressione `F12` novamente para retornar.
- **Digitar `por favor` ou `please`** (a qualquer momento no teclado): para o loop, exibe o sprite de **Acesso Concedido** com joinha 👍 (`assets/approved.png`), toca uma fanfarra curta e encerra o programa automaticamente após 3 segundos.
- **Konami Code (`↑ ↑ ↓ ↓ ← → ← → B A`)**: ativa/desativa o **Modo Disco** — fundo neon anos 90 piscante, dedo em velocidade acelerada (`85ms`) e áudio com pitch agudo (efeito esquilo).
- **Clique no Nariz/Óculos do personagem**: hitbox invisível que dispara um som de buzina (*honk*) e faz óculos escuros pixelados descerem estilo meme **Deal With It**.
- **`Ctrl + M`**: revela ou oculta o botão discreto de **Mute** no canto inferior direito (`M` alterna quando visível).

## Gerando ou Reprocessando Assets

Recortar `spritesheet.jpg` em `assets/frame_01.png` .. `assets/frame_05.png` (com detecção automática das 5 caixas, remoção de fundo branco por flood-fill preservando o macacão branco e alinhamento anti-pulo):

```bash
go run scripts/slice_spritesheet.go
```

Gerar placeholders de áudio/aprovação (`assets/magic_word.wav` e `assets/approved.png`):

```bash
go run scripts/gen_assets.go
```

## Compilação

### Linux (binário único)

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build -ldflags="-s -w" -o dist/magicword-linux-amd64 .
```

### Windows `.exe` (binário único sem console)

No Linux (cross-compilation com MinGW-w64):

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc go build -ldflags="-s -w -H=windowsgui" -o dist/magicword-windows-amd64.exe .
```

No Windows (PowerShell):

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="1"; go build -ldflags="-s -w -H=windowsgui" -o dist\magicword-windows-amd64.exe .
```
