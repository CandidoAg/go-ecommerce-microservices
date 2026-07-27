Write-Host "=========================================" -ForegroundColor Cyan
Write-Host " Ejecutando Tests y Cobertura (Internal) " -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan

$services = @("users-api", "inventory-api", "notifications-api", "orders-api", "api-gateway")
$totalFailed = 0

foreach ($service in $services) {
    Write-Host "`n--- Testeando y midiendo cobertura: $service ---" -ForegroundColor Yellow
    Push-Location $service

    # Ejecutamos los tests exclusivamente sobre la carpeta internal para ignorar main.go, docs, tmp, etc.
    go test -v ./internal/... -coverprofile=coverage.out -covermode=atomic
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[ERROR] Los tests fallaron en $service" -ForegroundColor Red
        $totalFailed++
        Pop-Location
        continue
    }

    if (Test-Path "coverage.out") {
        $coverTotal = go tool cover -func=coverage.out | Select-String "total:"
        Write-Host "Cobertura en $service -> $coverTotal" -ForegroundColor Cyan
    }

    Pop-Location
}

if ($totalFailed -gt 0) {
    Write-Host "`n[ERROR] Hay tests fallidos en la infraestructura." -ForegroundColor Red
    exit 1
} else {
    Write-Host "`n[EXITO] ¡Todos los tests pasaron y la cobertura fue generada!" -ForegroundColor Green
}