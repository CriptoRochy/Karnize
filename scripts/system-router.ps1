#Requires -RunAsAdministrator
[CmdletBinding(SupportsShouldProcess, ConfirmImpact='High', DefaultParameterSetName='Enable')]
param(
    [Parameter(Mandatory, ParameterSetName='Enable')][switch]$Enable,
    [Parameter(Mandatory, ParameterSetName='Update')][switch]$Update,
    [Parameter(Mandatory, ParameterSetName='Disable')][switch]$Disable,
    [Parameter(Mandatory, ParameterSetName='Enable')]
    [Parameter(Mandatory, ParameterSetName='Update')][string]$Config,
    [Parameter(Mandatory, ParameterSetName='Enable')][string]$Karnize,
    [Parameter(Mandatory, ParameterSetName='Enable')][string]$SingBox,
    [string]$Recovery = (Join-Path $PSScriptRoot 'Karnize-Recover.exe')
)

$ErrorActionPreference = 'Stop'
$name = 'KarnizeDeviceRouter'
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'Karnize System Router'
$exe = Join-Path $root 'Karnize-Router.exe'
$settings = Join-Path $root 'router.json'
$backup = Join-Path $root 'router.previous.json'
$installedRecovery = Join-Path $root 'Karnize-Recover.exe'
$command = '"' + $exe + '" router service'

function Invoke-CheckedProcess($Path, $Arguments) {
    $process = Start-Process -FilePath $Path -ArgumentList $Arguments -Wait -PassThru
    if ($process.ExitCode -ne 0) { throw "$Path exited with code $($process.ExitCode)" }
}

function Assert-OwnedService {
    $registered = Get-CimInstance Win32_Service -Filter "Name='$name'"
    if (!$registered -or $registered.PathName -ne $command) {
        throw 'Karnize service is missing or has an unexpected executable path'
    }
}

function Stop-Router {
    Set-Service $name -StartupType Disabled
    Stop-Service $name
    (Get-Service $name).WaitForStatus('Stopped', [TimeSpan]::FromSeconds(35))
}

function Start-Router {
    Set-Service $name -StartupType Manual
    Start-Service $name
    (Get-Service $name).WaitForStatus('Running', [TimeSpan]::FromSeconds(55))
    Set-Service $name -StartupType Automatic
    Clear-DnsClientCache
}

function Remove-Router {
    if (Get-Service $name -ErrorAction SilentlyContinue) {
        Assert-OwnedService
        Stop-Router
    }
    $tool = if (Test-Path -LiteralPath $installedRecovery) { $installedRecovery } else { $Recovery }
    Invoke-CheckedProcess $tool '--apply'
    if (Get-Service $name -ErrorAction SilentlyContinue) {
        & sc.exe delete $name
        if ($LASTEXITCODE -ne 0) { throw 'Could not remove the Karnize service registration' }
    }
}

if ($Disable) {
    if ($PSCmdlet.ShouldProcess($name, 'Remove Karnize filters and restore ordinary network routes')) {
        Remove-Router
    }
    return
}

$configFile = (Resolve-Path -LiteralPath $Config).Path
if ($Update) {
    Assert-OwnedService
    if (!$PSCmdlet.ShouldProcess($name, 'Change routing configuration with automatic rollback')) { return }
    $candidate = Join-Path $root 'router.next.json'
    Copy-Item -LiteralPath $configFile -Destination $candidate -Force
    Copy-Item -LiteralPath $settings -Destination $backup -Force
    Stop-Router
    try {
        [IO.File]::Replace($candidate, $settings, $null)
        Invoke-CheckedProcess $exe @('router', 'check')
        Start-Router
    } catch {
        Stop-Router
        Copy-Item -LiteralPath $backup -Destination $candidate -Force
        [IO.File]::Replace($candidate, $settings, $null)
        Start-Router
        throw
    }
    return
}

if (Get-Service $name -ErrorAction SilentlyContinue) { throw 'Karnize system routing is already installed. Use -Update.' }
if (Get-Service 'KarnizeRouter' -ErrorAction SilentlyContinue) { throw 'Remove the legacy KarnizeRouter service before installing.' }
if (Test-Path -LiteralPath $root) { throw "Move the previous installation directory aside first: $root" }
$appFile = (Resolve-Path -LiteralPath $Karnize).Path
$engineFile = (Resolve-Path -LiteralPath $SingBox).Path
$recoveryFile = (Resolve-Path -LiteralPath $Recovery).Path
if (!$PSCmdlet.ShouldProcess($name, 'Install persistent network filtering on this computer')) { return }
New-Item -ItemType Directory -Path $root | Out-Null
& icacls.exe $root /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F'
if ($LASTEXITCODE -ne 0) { throw 'Could not secure the installation directory' }
Copy-Item -LiteralPath $appFile -Destination $exe
Copy-Item -LiteralPath $engineFile -Destination (Join-Path $root 'sing-box.exe')
Copy-Item -LiteralPath $engineFile -Destination (Join-Path $root 'karnize-native.exe')
Copy-Item -LiteralPath $recoveryFile -Destination $installedRecovery
Copy-Item -LiteralPath $configFile -Destination $settings
Invoke-CheckedProcess $exe @('router', 'check')
New-Service -Name $name -BinaryPathName $command -DisplayName 'Karnize System Router' -DependsOn BFE -StartupType Manual | Out-Null
try {
    & sc.exe failure $name reset= 86400 actions= restart/5000/restart/5000/restart/10000
    if ($LASTEXITCODE -ne 0) { throw 'Could not enable service restart' }
    & sc.exe failureflag $name 1
    if ($LASTEXITCODE -ne 0) { throw 'Could not enable restart after a service error' }
    Start-Router
} catch {
    Remove-Router
    throw
}
