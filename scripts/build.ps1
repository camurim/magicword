param(
    [ValidateSet("windows", "run", "vet", "slice", "clean")]
    [string]$Target = "windows"
)

$ErrorActionPreference = "Stop"
$RootDir = Split-Path -Parent $PSScriptRoot
Set-Location $RootDir

switch ($Target) {
    "windows" {
        New-Item -ItemType Directory -Force -Path "dist" | Out-Null
        if ((Get-Command windres -ErrorAction SilentlyContinue) -and (Test-Path "assets\icon.ico")) {
            windres scripts\windows_icon.rc -O coff -o rsrc_windows_amd64.syso
        }
        Write-Host "==> Compilando Windows (amd64, sem console)..."
        $env:GOOS = "windows"
        $env:GOARCH = "amd64"
        $env:CGO_ENABLED = "1"
        go build -ldflags="-s -w -H=windowsgui" -o "dist\magicword-windows-amd64.exe" .
        Remove-Item -Force -ErrorAction SilentlyContinue "rsrc_windows_amd64.syso"
        Get-Item "dist\magicword-windows-amd64.exe" | Select-Object Name, Length, LastWriteTime
    }
    "run" {
        go run .
    }
    "vet" {
        go vet .
    }
    "slice" {
        go run scripts/slice_spritesheet.go
        Remove-Item -Force -ErrorAction SilentlyContinue "assets\frame_04.png", "assets\frame_05.png"
        Get-ChildItem "assets\frame_*.png"
    }
    "clean" {
        Remove-Item -Recurse -Force -ErrorAction SilentlyContinue "dist"
        Write-Host "Pasta dist\ removida."
    }
}
