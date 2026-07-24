Write-Host "=========================================" -ForegroundColor Cyan
Write-Host " Ejecutando tests de todos los microservicios" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan

$services = @("users-api", "inventory-api", "notifications-api", "orders-api", "api-gateway")

foreach ($service in $services) {
    Write-Host "`n--- Testeando: $service ---" -ForegroundColor Yellow
    Push-Location $service
    go test -v ./...
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[ERROR] Los tests fallaron en $service" -ForegroundColor Red
        Pop-Location
        exit 1
    }
    Pop-Location
}

Write-Host "`n[ÉXITO] ¡Todos los tests de todos los microservicios pasaron correctamente!" -ForegroundColor Green