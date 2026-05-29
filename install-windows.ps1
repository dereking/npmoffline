# install-windows.ps1 - Windows installation script

$ErrorActionPreference = "Stop"

$SCRIPT_DIR = Split-Path -Parent $MyInvocation.MyCommand.Path
$NVM_DIR = if ($env:NVM_DIR) { $env:NVM_DIR } else { "$env:USERPROFILE\.nvm" }
$INSTALL_TARGET = if ($env:INSTALL_TARGET) { $env:INSTALL_TARGET } else { "$env:USERPROFILE\npm-offline-packages" }
$PKG_DIR = "$SCRIPT_DIR\packages"
$MODEL_DIR = "$SCRIPT_DIR\models"
$QMD_CACHE_DIR = "$env:LOCALAPPDATA\qmd\models"

Write-Host "NPM Offline Environment Installer (Windows)"
Write-Host "=============================================="

function Setup-Nvm {
    if (Test-Path "$NVM_DIR\nvm.sh") {
        . "$NVM_DIR\nvm.sh"
    }
}

function Install-Nvm {
    if (Test-Path "$NVM_DIR\nvm.sh") {
        Write-Host "  NVM already installed"
        return
    }

    Write-Host "  Installing NVM..."
    New-Item -ItemType Directory -Force -Path $NVM_DIR | Out-Null

    $NVM_TAR = "$SCRIPT_DIR\nvm.tar.gz"
    if (Test-Path $NVM_TAR) {
        tar -xzf $NVM_TAR -C $NVM_DIR
    } else {
        # Download NVM
        $tmpFile = "$env:TEMP\nvm.tar.gz"
        [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
        Invoke-WebRequest -Uri "https://github.com/nvm-sh/nvm/archive/refs/tags/v0.39.7.tar.gz" -OutFile $tmpFile
        tar -xzf $tmpFile -C "$env:TEMP"
        Move-Item -Path "$env:TEMP\nvm-0.39.7\*" -Destination $NVM_DIR -Force
        Remove-Item $tmpFile -Force
        Remove-Item "$env:TEMP\nvm-0.39.7" -Recurse -Force
    }

    Write-Host "  NVM installed to $NVM_DIR"
}

function Install-Node {
    param([string]$Version)

    Setup-Nvm
    Write-Host "  Installing Node.js v$Version..."

    # Check if nvm is available
    try {
        $nvmCmd = Get-Command nvm -ErrorAction SilentlyContinue
        if (-not $nvmCmd) {
            # NVM for Windows - need to use nvm for Windows
            $nvmFw = "$env:PROGRAMFILES\nodejs\nvm.exe"
            if (Test-Path $nvmFw) {
                & $nvmFw install $Version
                & $nvmFw use $Version
            } else {
                # Fallback to direct node install
                $nodeUrl = "https://nodejs.org/dist/v${Version}/node-v${Version}-win-x64.zip"
                $tmpFile = "$env:TEMP\node.zip"
                Invoke-WebRequest -Uri $nodeUrl -OutFile $tmpFile
                Expand-Archive -Path $tmpFile -DestinationPath "$env:TEMP" -Force
                Move-Item -Path "$env:TEMP\node-v${Version}-win-x64\*" -Destination "$env:PROGRAMFILES\nodejs" -Force
                Remove-Item $tmpFile -Force
                Remove-Item "$env:TEMP\node-v${Version}-win-x64" -Recurse -Force
            }
        }
    } catch {
        Write-Host "  Warning: NVM not fully configured, installing Node directly..."
        $nodeUrl = "https://nodejs.org/dist/v${Version}/node-v${Version}-win-x64.zip"
        $tmpFile = "$env:TEMP\node.zip"
        Invoke-WebRequest -Uri $nodeUrl -OutFile $tmpFile
        Expand-Archive -Path $tmpFile -DestinationPath "$env:TEMP" -Force
        New-Item -ItemType Directory -Force -Path "$env:PROGRAMFILES\nodejs" | Out-Null
        Move-Item -Path "$env:TEMP\node-v${Version}-win-x64\*" -Destination "$env:PROGRAMFILES\nodejs" -Force
        Remove-Item $tmpFile -Force
        Remove-Item "$env:TEMP\node-v${Version}-win-x64" -Recurse -Force
    }

    Write-Host "  Node.js v$Version installed"
}

function Install-Package {
    param([string]$Package, [string]$Dir)

    $tgz = Get-ChildItem -Path $Dir -Filter "$Package-*.tgz" -ErrorAction SilentlyContinue | Select-Object -First 1

    if ($tgz) {
        Write-Host "  Installing $Package..."
        try {
            npm install -g $tgz.FullName 2>$null
            Write-Host "    $Package done"
        } catch {
            Write-Host "    $Package failed"
        }
    } else {
        Write-Host "  $Package not found, trying online..."
        try {
            npm install -g $Package 2>$null
            Write-Host "    $Package done"
        } catch {
            Write-Host "    $Package failed"
        }
    }
}

function Install-QmdModels {
    if (Test-Path $MODEL_DIR) {
        $models = Get-ChildItem -Path $MODEL_DIR -File -ErrorAction SilentlyContinue
        if ($models) {
            Write-Host "  Installing QMD models..."
            New-Item -ItemType Directory -Force -Path $QMD_CACHE_DIR | Out-Null
            foreach ($model in $models) {
                Copy-Item -Path $model.FullName -Destination $QMD_CACHE_DIR -Force
                Write-Host "    $($model.Name)"
            }
            Write-Host "    Models installed to $QMD_CACHE_DIR"
        }
    }
}

# Main
Write-Host ""
Write-Host "Step 1: Installing NVM"
Install-Nvm

# Get version from config
$config = Get-Content "$SCRIPT_DIR\config.yaml" -Raw
if ($config -match 'node_version:\s*["\x27]*([0-9.]+)["\x27]*') {
    $version = $matches[1]
} else {
    $version = "20"
}

Write-Host ""
Write-Host "Step 2: Installing Node.js v$version"
Install-Node -Version $version

Write-Host ""
Write-Host "Step 3: Installing packages"
Setup-Nvm

New-Item -ItemType Directory -Force -Path $INSTALL_TARGET | Out-Null

# Parse packages from config
$packages = @()
$inPackages = $false
foreach ($line in (Get-Content "$SCRIPT_DIR\config.yaml")) {
    $line = $line.Trim() -replace '`r', ''
    if ($line -match 'npm_packages:') {
        $inPackages = $true
        continue
    }
    if ($line -match '^(node_version|nvm|install_target):') {
        $inPackages = $false
        continue
    }
    if ($inPackages -and $line -match '^\s*-\s+(.+)') {
        $pkg = $matches[1].Trim().Trim('"', "'")
        if ($pkg) { $packages += $pkg }
    }
}

foreach ($pkg in $packages) {
    Install-Package -Package $pkg -Dir $PKG_DIR
}

Write-Host ""
Write-Host "Step 4: Installing QMD models"
Install-QmdModels

# Copy packages to target
if (Test-Path $PKG_DIR) {
    Copy-Item -Path "$PKG_DIR\*" -Destination $INSTALL_TARGET -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Host ""
Write-Host "Packages saved to: $INSTALL_TARGET"
Write-Host "QMD models saved to: $QMD_CACHE_DIR"
Write-Host "All done!"