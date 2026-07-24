# Limpiamos jobs anteriores por si acaso
Get-Job | Remove-Job -Force

Write-Host "=========================================" -ForegroundColor Green
Write-Host " Levantando ecosistema con Orden Estricto" -ForegroundColor Green
Write-Host " Logs unificados en esta misma terminal" -ForegroundColor Green
Write-Host "=========================================" -ForegroundColor Green

$rootPath = $PSScriptRoot

# ORDEN ESTRICTO DE EJECUCIÓN (API Gateway al final con color DarkCyan)
$services = @(
    @{ Name = "orders-api"; Port = 8081; Color = "Green" },
    @{ Name = "users-api"; Port = 8082; Color = "Cyan" },
    @{ Name = "inventory-api"; Port = 8083; Color = "Yellow" },
    @{ Name = "notifications-api"; Port = 8084; Color = "Magenta" },
    @{ Name = "api-gateway"; Port = 8000; Color = "DarkCyan" }
)

# Lanzamiento secuencial con BLOQUEO INTELIGENTE (espera real a que el puerto abra)
foreach ($svc in $services) {
    Write-Host "[Orquestador] Lanzando $($svc.Name) en puerto $($svc.Port)..." -ForegroundColor $svc.Color

    Start-Job -ScriptBlock {
        param($root, $name, $port)
        Set-Location $root
        .\run-service.ps1 -ServiceName $name -Port $port
    } -ArgumentList $rootPath, $svc.Name, $svc.Port -Name $svc.Name | Out-Null

    # Bucle de bloqueo: Esperamos de forma activa hasta que el puerto esté abierto y escuchando
    Write-Host "[Orquestador] Esperando a que $($svc.Name) esté listo en el puerto $($svc.Port)..." -ForegroundColor DarkGray
    $portOpen = $false
    while (-not $portOpen) {
        try {
            $connection = Test-NetConnection -ComputerName "localhost" -Port $svc.Port -WarningAction SilentlyContinue
            if ($connection.TcpTestSucceeded) {
                $portOpen = $true
            }
        } catch {
            # Ignoramos errores de red mientras el servicio termina de compilar
        }
        if (-not $portOpen) {
            Start-Sleep -Milliseconds 500
        }
    }
    Write-Host "[Orquestador] -> $($svc.Name) ya está activo." -ForegroundColor Green
}

Write-Host "`n[!] Todos los servicios están corriendo de forma estrictamente ordenada. Mostrando logs en tiempo real. Pulsa Ctrl+C para parar todo.`n" -ForegroundColor White

try {
    while ($true) {
        foreach ($svc in $services) {
            $job = Get-Job -Name $svc.Name
            if ($job) {
                $output = Receive-Job -Job $job
                if ($output) {
                    foreach ($line in $output) {
                        Write-Host "[$($svc.Name)] $line" -ForegroundColor $svc.Color
                    }
                }
            }
        }
        Start-Sleep -Milliseconds 200
    }
}
finally {
    Write-Host "`nApagando todos los microservicios..." -ForegroundColor Red
    Get-Job | Stop-Job
    Get-Job | Remove-Job -Force
    Write-Host "Sistema detenido correctamente." -ForegroundColor Green
}