$ErrorActionPreference = "Stop"

$dist = "dist"

# clean + recreate dist folder
if (Test-Path $dist) {
    Remove-Item $dist -Recurse -Force
}
New-Item -ItemType Directory -Path $dist | Out-Null

Write-Host "Building Go clipboard server..." -ForegroundColor Cyan

# -------------------------
# Windows build
# -------------------------
Write-Host "→ Windows amd64" -ForegroundColor Yellow
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -ldflags "-H=windowsgui" -o "$dist\clipboard-windows-amd64.exe"

# -------------------------
# macOS Intel build
# -------------------------
Write-Host "→ macOS amd64 (Intel)" -ForegroundColor Yellow
$env:GOOS = "darwin"
$env:GOARCH = "amd64"
go build -o "$dist\clipboard-macos-amd64"

# -------------------------
# macOS Apple Silicon build
# -------------------------
Write-Host "→ macOS arm64 (Apple Silicon)" -ForegroundColor Yellow
$env:GOOS = "darwin"
$env:GOARCH = "arm64"
go build -o "$dist\clipboard-macos-arm64"

# -------------------------
# reset env vars
# -------------------------
Remove-Item Env:GOOS -ErrorAction SilentlyContinue
Remove-Item Env:GOARCH -ErrorAction SilentlyContinue

Write-Host "`nBuild complete!" -ForegroundColor Green
Write-Host "Output folder: $dist"