# Windows-ийн openim_sdk_ffi.dll-ийг build хийж open-im-sdk-flutter руу хуулна (make/bash шаардахгүй).
#
#   powershell -ExecutionPolicy Bypass -File scripts\build_windows.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\build_windows.ps1 -FlutterSdkDir D:\work\open-im-sdk-flutter
#
# Шаардлага: Go, MinGW-w64 gcc (cgo). gcc PATH-д байхгүй бол `winget install BrechtSanders.WinLibs.POSIX.UCRT`-ээр
# суусан хувилбарыг автоматаар хайна.
param(
    [string]$FlutterSdkDir = (Join-Path $PSScriptRoot '..\..\open-im-sdk-flutter'),
    [string]$OutDir = (Join-Path $PSScriptRoot '..\build\mobile\windows')
)
$ErrorActionPreference = 'Stop'
$root = Resolve-Path (Join-Path $PSScriptRoot '..')

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $goBin = 'C:\Program Files\Go\bin'
    if (-not (Test-Path "$goBin\go.exe")) { throw 'Go олдсонгүй (https://go.dev/dl).' }
    $env:Path = "$goBin;$env:Path"
}
if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
    $gcc = Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WinGet\Packages\BrechtSanders.WinLibs*" -Recurse -Filter gcc.exe -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if (-not $gcc) { throw 'gcc олдсонгүй: winget install BrechtSanders.WinLibs.POSIX.UCRT' }
    $env:Path = "$($gcc.DirectoryName);$env:Path"
}

New-Item -ItemType Directory -Force $OutDir | Out-Null
$dll = Join-Path $OutDir 'openim_sdk_ffi.dll'
$env:CGO_ENABLED = '1'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CC = 'gcc'

Push-Location $root
# Repo дахь go.sum дутуу (golang.org/x/net-ийн h1 байхгүй) тул -mod=mod-оор нөхүүлж build хийгээд,
# Makefile-ийн flutter-* target-уудын адил go.mod / go.sum-ыг анхны байдалд нь сэргээнэ.
Copy-Item go.mod, go.sum $OutDir -Force
try {
    # -static: libwinpthread/libgcc-ийг DLL дотор нь холбоно (хэрэглэгчийн машинд MinGW runtime шаардахгүй).
    go build -mod=mod -trimpath -buildmode=c-shared -ldflags '-s -w -extldflags=-static' -o $dll ./ffi
    if ($LASTEXITCODE -ne 0) { throw "go build failed ($LASTEXITCODE)" }
} finally {
    Copy-Item (Join-Path $OutDir 'go.mod'), (Join-Path $OutDir 'go.sum') . -Force
    Pop-Location
}

$dest = Join-Path $FlutterSdkDir 'windows\libs'
New-Item -ItemType Directory -Force $dest | Out-Null
Copy-Item $dll $dest -Force
Write-Host "===========> Copied $dll to $dest"
