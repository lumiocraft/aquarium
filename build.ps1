# Build on Windows (PowerShell). Needs Go 1.22+.
param([string]$Version = "1.0.1")
New-Item -ItemType Directory -Force dist | Out-Null
$env:GOOS = "windows"; $env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o dist/lumio-aquarium.exe .
Copy-Item LICENSE, NOTICE.md, README.md dist/
Compress-Archive -Force -Path dist/lumio-aquarium.exe, dist/LICENSE, dist/NOTICE.md, dist/README.md -DestinationPath "dist/LumioAquarium-$Version-windows-amd64.zip"
Write-Host "built dist/LumioAquarium-$Version-windows-amd64.zip"
