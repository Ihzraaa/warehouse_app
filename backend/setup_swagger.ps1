# ================================================
# Swagger Setup Script
# Run this script to setup Swagger documentation
# ================================================

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Swagger API Documentation Setup" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Step 1: Check if Go is installed
Write-Host "[1/5] Checking Go installation..." -ForegroundColor Yellow
$goVersion = go version 2>$null
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: Go is not installed or not in PATH!" -ForegroundColor Red
    exit 1
}
Write-Host "✅ Go installed: $goVersion`n" -ForegroundColor Green

# Step 2: Install swag CLI
Write-Host "[2/5] Installing swag CLI tool..." -ForegroundColor Yellow
$swagCheck = Get-Command swag -ErrorAction SilentlyContinue
if ($null -eq $swagCheck) {
    Write-Host "Installing swag..." -ForegroundColor Cyan
    go install github.com/swaggo/swag/cmd/swag@latest
    
    # Add Go bin to PATH if not already
    $goBin = "$env:USERPROFILE\go\bin"
    if ($env:PATH -notlike "*$goBin*") {
        $env:PATH += ";$goBin"
        Write-Host "Added Go bin to PATH: $goBin" -ForegroundColor Cyan
    }
} else {
    Write-Host "✅ swag CLI already installed`n" -ForegroundColor Green
}

# Step 3: Install Swagger dependencies
Write-Host "[3/5] Installing Swagger dependencies..." -ForegroundColor Yellow
go get -u github.com/swaggo/swag
go get -u github.com/swaggo/http-swagger
go get -u github.com/swaggo/files
Write-Host "✅ Dependencies installed`n" -ForegroundColor Green

# Step 4: Generate Swagger documentation
Write-Host "[4/5] Generating Swagger documentation..." -ForegroundColor Yellow
swag init
if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Swagger docs generated successfully!`n" -ForegroundColor Green
} else {
    Write-Host "ERROR: Failed to generate swagger docs!" -ForegroundColor Red
    exit 1
}

# Step 5: Update go.mod
Write-Host "[5/5] Tidying go.mod..." -ForegroundColor Yellow
go mod tidy
Write-Host "✅ go.mod updated`n" -ForegroundColor Green

# Success message
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  ✅ Setup Complete!" -ForegroundColor Green
Write-Host "========================================`n" -ForegroundColor Cyan

Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Run backend server: " -NoNewline
Write-Host "go run main.go" -ForegroundColor Cyan
Write-Host "2. Open Swagger UI: " -NoNewline
Write-Host "http://localhost:8080/swagger/index.html" -ForegroundColor Cyan
Write-Host ""

Write-Host "To regenerate docs after code changes, run: " -NoNewline
Write-Host "swag init" -ForegroundColor Cyan
Write-Host ""
