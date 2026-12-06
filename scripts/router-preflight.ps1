[CmdletBinding()]
param()

# Read-only inventory. Do not include profile names, addresses or executable paths.
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = New-Object Security.Principal.WindowsPrincipal($identity)
$vpn = @(Get-VpnConnection -ErrorAction SilentlyContinue) +
       @(Get-VpnConnection -AllUserConnection -ErrorAction SilentlyContinue)
$adapters = @(Get-NetAdapter -IncludeHidden -ErrorAction SilentlyContinue)
[pscustomobject]@{
    Schema = 1
    WindowsBuild = [Environment]::OSVersion.Version.Build
    Architecture = [Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
    Elevated = $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
    PacketMonitor = [bool](Get-Command pktmon.exe -ErrorAction SilentlyContinue)
    Curl = [bool](Get-Command curl.exe -ErrorAction SilentlyContinue)
    BFE = [string](Get-Service BFE -ErrorAction SilentlyContinue).Status
    Router = [string](Get-Service KarnizeDeviceRouter -ErrorAction SilentlyContinue).Status
    PhysicalUp = @($adapters | Where-Object { $_.HardwareInterface -and $_.Status -eq 'Up' }).Count
    VirtualUp = @($adapters | Where-Object { !$_.HardwareInterface -and $_.Status -eq 'Up' }).Count
    WindowsVPNConnected = @($vpn | Where-Object ConnectionStatus -eq 'Connected').Count
}
