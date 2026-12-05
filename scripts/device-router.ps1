#Requires -RunAsAdministrator
[CmdletBinding(DefaultParameterSetName='Native')]
param(
    [Parameter(Mandatory, ParameterSetName='Remove')][switch]$Remove,
    [Parameter(Mandatory, ParameterSetName='Native')][string]$VpnName,
    [Parameter(Mandatory, ParameterSetName='Proxy')][string]$Socks,
    [Parameter(Mandatory, ParameterSetName='Proxy')][string]$ProxyExecutable,
    [Parameter(Mandatory, ParameterSetName='Native')]
    [Parameter(Mandatory, ParameterSetName='Proxy')][ipaddress]$EndpointIP,
    [Parameter(Mandatory, ParameterSetName='Native')]
    [Parameter(Mandatory, ParameterSetName='Proxy')][string]$Physical,
    [Parameter(Mandatory, ParameterSetName='Native')]
    [Parameter(Mandatory, ParameterSetName='Proxy')][string]$Karnize,
    [Parameter(Mandatory, ParameterSetName='Native')]
    [Parameter(Mandatory, ParameterSetName='Proxy')][string]$SingBox
)

$ErrorActionPreference = 'Stop'
$root = Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'Karnize Device Router'
$exe = Join-Path $root 'karnize.exe'
$name = 'KarnizeRouter'
function Invoke-Router([string]$operation) {
    $proc = Start-Process -FilePath $exe -ArgumentList @('router', $operation) -Wait -PassThru
    if ($proc.ExitCode -ne 0) { throw "karnize router $operation failed ($($proc.ExitCode))" }
}
function Remove-Router {
    $service = Get-Service -Name $name -ErrorAction SilentlyContinue
    if ($service) {
        Set-Service $name -StartupType Disabled
        Stop-Service $name
        $service.WaitForStatus('Stopped', [TimeSpan]::FromSeconds(30))
    }
    Invoke-Router 'unlock'
    if ($service) {
        & sc.exe delete $name
        if ($LASTEXITCODE -ne 0) { throw 'Could not remove KarnizeRouter' }
    }
}
if ($Remove) {
    if (!(Test-Path -LiteralPath $exe)) { throw "Missing recovery executable: $exe" }
    Remove-Router
    return
}

if (Get-Service $name -ErrorAction SilentlyContinue) { throw 'KarnizeRouter is already installed.' }
$adapter = @(Get-NetAdapter -Physical | Where-Object Name -eq $Physical)
if ($adapter.Count -ne 1) { throw "No physical network adapter named $Physical" }
$settings = @{physical=$Physical; endpoint_ip=$EndpointIP.ToString()}
if ($PSCmdlet.ParameterSetName -eq 'Native') {
    $vpn = Get-VpnConnection -Name $VpnName -ErrorAction SilentlyContinue
    if (!$vpn) { $vpn = Get-VpnConnection -AllUserConnection -Name $VpnName }
    if ($vpn.ServerAddress -ne $EndpointIP.ToString()) {
        throw 'Use the numeric server address in the Windows VPN profile so it can reconnect without external DNS.'
    }
    $settings.vpn_interface = $VpnName
} else {
    $settings.socks = $Socks
    $settings.proxy_executable = (Get-Item -LiteralPath $ProxyExecutable).FullName
}
$source = (Get-Item -LiteralPath $SingBox).FullName
$app = (Get-Item -LiteralPath $Karnize).FullName
$driver = Join-Path (Split-Path $source) 'wintun.dll'

# Install only in a new directory. Never run a user-writable executable as SYSTEM.
if (Test-Path -LiteralPath $root) { throw "Archive or rename the previous installation first: $root" }
New-Item -Type Directory -Path $root | Out-Null
& icacls.exe $root /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F'
if ($LASTEXITCODE -ne 0) { throw 'Could not secure the installation directory.' }
Copy-Item -LiteralPath $app -Destination $exe
Copy-Item -LiteralPath $source -Destination (Join-Path $root 'sing-box.exe')
if ($VpnName) { Copy-Item -LiteralPath $source -Destination (Join-Path $root 'karnize-native.exe') }
if (Test-Path -LiteralPath $driver) { Copy-Item -LiteralPath $driver -Destination $root }
[IO.File]::WriteAllText((Join-Path $root 'router.json'), ($settings | ConvertTo-Json), [Text.UTF8Encoding]::new($false))
Invoke-Router 'check'
New-Service -Name $name -BinaryPathName ('"' + $exe + '" router service') -DisplayName 'Karnize Device Router' -DependsOn BFE -StartupType Automatic | Out-Null
try {
    & sc.exe failure $name reset= 86400 actions= restart/5000/restart/5000/restart/5000
    if ($LASTEXITCODE -ne 0) { throw 'Could not configure service recovery.' }
    & sc.exe failureflag $name 1
    if ($LASTEXITCODE -ne 0) { throw 'Could not configure service recovery on error.' }
    Start-Service $name
    (Get-Service $name).WaitForStatus('Running', [TimeSpan]::FromSeconds(50))
    Clear-DnsClientCache
} catch {
    Remove-Router
    throw
}
Get-Service $name
