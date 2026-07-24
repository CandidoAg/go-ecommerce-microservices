param(
    [Parameter(Mandatory=$true)]
    [string]$ServiceName,
    
    [Parameter(Mandatory=$true)]
    [int]$Port
)

if (-not (Test-Path $ServiceName)) {
    Write-Host "El servicio '$ServiceName' no existe." -ForegroundColor Red
    exit
}

Set-Location $ServiceName
$env:PORT = $Port

Write-Host "Iniciando $ServiceName en el puerto $Port con Air (Swagger automatizado)..." -ForegroundColor Cyan
air

Set-Location ..