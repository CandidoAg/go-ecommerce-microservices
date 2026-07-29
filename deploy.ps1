$ErrorActionPreference = "Stop"

Write-Host "1. Verificando imagen base..." -ForegroundColor Cyan
docker build -t go-microservice-base:latest -f Dockerfile.builder .

$services = @("notifications-api", "users-api", "inventory-api", "orders-api", "api-gateway")

$cacheDir = "$PSScriptRoot\.build-cache"
if (!(Test-Path $cacheDir)) { New-Item -ItemType Directory -Path $cacheDir | Out-Null }

Write-Host "2. Analizando cambios y compilando servicios necesarios..." -ForegroundColor Cyan

$changedServices = @()

foreach ($service in $services) {
    $servicePath = Join-Path $PSScriptRoot $service
    $cacheFile = Join-Path $cacheDir "$service.txt"

    $latestFile = Get-ChildItem -Path $servicePath -Recurse -Filter "*.go" | Sort-Object LastWriteTime -Descending | Select-Object -First 1

    $needsBuild = $true
    $fileTime = ""
    
    if ($latestFile) {
        $fileTime = $latestFile.LastWriteTime.Ticks.ToString()
        if ((Test-Path $cacheFile) -and ((Get-Content $cacheFile) -eq $fileTime)) {
            $needsBuild = $false
        }
    }

    if ($needsBuild) {
        Write-Host "    [+] Cambios detectados en -> $service (Compilando sin caché...)" -ForegroundColor Yellow
        $changedServices += $service
        
        Set-Location $servicePath
        docker build --no-cache -t "${service}:latest" .
        
        if ($LASTEXITCODE -ne 0) {
            Write-Host "Error al compilar $service" -ForegroundColor Red
            Set-Location $PSScriptRoot
            exit 1
        }
        Set-Location $PSScriptRoot

        if ($fileTime) { Set-Content -Path $cacheFile -Value $fileTime }
    } else {
        Write-Host "    [=] Sin cambios en -> $service (Saltando compilación)" -ForegroundColor DarkGray
    }
}

if ($changedServices.Count -gt 0) {
    Write-Host "3. Cargando imágenes modificadas en Minikube (con limpieza de caché)..." -ForegroundColor Cyan
    foreach ($service in $changedServices) {
        Write-Host "-> Limpiando versión anterior de ${service}:latest en Minikube..." -ForegroundColor DarkCyan
        minikube ssh -- "docker rmi -f ${service}:latest" 2>$Null

        Write-Host "-> Cargando nueva imagen ${service}:latest en Minikube..." -ForegroundColor DarkCyan
        minikube image load "${service}:latest"
    }
} else {
    Write-Host "3. No hay nuevas imágenes que cargar en Minikube." -ForegroundColor Cyan
}

Write-Host "4. Aplicando manifiestos en Kubernetes..." -ForegroundColor Cyan
kubectl apply -k k8s/

Write-Host "5. Forzando a Kubernetes a actualizar los despliegues modificados..." -ForegroundColor Cyan
$timestamp = Get-Date -Format "yyyyMMdd-HHmmss"

foreach ($service in $changedServices) {
    $deploymentName = if ($service -eq "api-gateway") { "gateway" } else { "$service" }
    
    Write-Host "   Actualizando deployment/$deploymentName para refrescar la imagen..." -ForegroundColor DarkCyan
    
    kubectl patch deployment $deploymentName --type=json -p="[
        {
            'op': 'add', 
            'path': '/spec/template/metadata/annotations', 
            'value': { 'kubectl.kubernetes.io/restartedAt': '$timestamp' }
        }
    ]" 2>$null

    if ($LASTEXITCODE -ne 0) {
        kubectl rollout restart deployment/$deploymentName | Out-Null
    }
}

Write-Host "¡Despliegue y actualización completados con éxito!" -ForegroundColor Green