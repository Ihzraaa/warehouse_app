# ========================================
# SEEDING DATABASE WITH DUMMY DATA
# ========================================

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "SEEDING DATABASE WITH DUMMY DATA" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Load environment variables from .env file
if (Test-Path ".env") {
    Get-Content ".env" | ForEach-Object {
        if ($_ -match '^([^#][^=]+)=(.*)$') {
            $name = $matches[1].Trim()
            $value = $matches[2].Trim()
            Set-Variable -Name $name -Value $value
        }
    }
    Write-Host "✓ Environment variables loaded" -ForegroundColor Green
} else {
    Write-Host "✗ .env file not found!" -ForegroundColor Red
    exit 1
}

# Check if seed_data.sql exists
if (-not (Test-Path "migrations\seed_data.sql")) {
    Write-Host "✗ seed_data.sql not found in migrations folder!" -ForegroundColor Red
    exit 1
}

Write-Host "✓ SQL file found" -ForegroundColor Green
Write-Host ""

# Set PostgreSQL password environment variable
$env:PGPASSWORD = $DB_PASSWORD

Write-Host "Connecting to database..." -ForegroundColor Yellow
Write-Host "Host: $DB_HOST" -ForegroundColor Gray
Write-Host "Port: $DB_PORT" -ForegroundColor Gray
Write-Host "Database: $DB_NAME" -ForegroundColor Gray
Write-Host "User: $DB_USER" -ForegroundColor Gray
Write-Host ""

# Execute seed data SQL
Write-Host "Executing seed_data.sql..." -ForegroundColor Yellow
try {
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations\seed_data.sql
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host ""
        Write-Host "========================================" -ForegroundColor Green
        Write-Host "DATABASE SEEDING COMPLETED!" -ForegroundColor Green
        Write-Host "========================================" -ForegroundColor Green
        Write-Host ""
        Write-Host "Login Credentials:" -ForegroundColor Cyan
        Write-Host "  • Username: admin   | Password: admin123" -ForegroundColor White
        Write-Host "  • Username: staff1  | Password: admin123" -ForegroundColor White
        Write-Host "  • Username: staff2  | Password: admin123" -ForegroundColor White
        Write-Host ""
        Write-Host "Data Summary:" -ForegroundColor Cyan
        Write-Host "  • 3 Users created" -ForegroundColor White
        Write-Host "  • 10 Products added" -ForegroundColor White
        Write-Host "  • 3 Purchase transactions" -ForegroundColor White
        Write-Host "  • 3 Sales transactions" -ForegroundColor White
        Write-Host "  • Stock history tracked" -ForegroundColor White
        Write-Host ""
    } else {
        Write-Host ""
        Write-Host "✗ Seeding failed with error code: $LASTEXITCODE" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host ""
    Write-Host "✗ Error occurred: $_" -ForegroundColor Red
    exit 1
} finally {
    # Clear password from environment
    Remove-Item Env:PGPASSWORD -ErrorAction SilentlyContinue
}

Write-Host "Press any key to continue..."
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
