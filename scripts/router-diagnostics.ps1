[CmdletBinding()]
param([switch]$LocalDetails)

& (Join-Path $PSScriptRoot 'router-preflight.ps1')
if (!$LocalDetails) { return }
Write-Warning 'Local details include network identifiers. Use router-report.ps1 for sharing.'

& {
    '=== ipconfig /all ==='
    & "$env:SystemRoot\System32\ipconfig.exe" /all
    '=== route print ==='
    & "$env:SystemRoot\System32\route.exe" print
    '=== Get-NetAdapter ==='
    Get-NetAdapter -IncludeHidden | Select-Object Name, InterfaceDescription, ifIndex, Status | Format-Table -AutoSize
    '=== Get-NetIPConfiguration ==='
    Get-NetIPConfiguration -Detailed
    '=== Get-NetRoute ==='
    Get-NetRoute | Sort-Object InterfaceIndex, DestinationPrefix | Format-Table -AutoSize
    '=== Get-VpnConnection ==='
    Get-VpnConnection | Select-Object Name, TunnelType, ConnectionStatus
    Get-VpnConnection -AllUserConnection | Select-Object Name, TunnelType, ConnectionStatus
    '=== Karnize device router ==='
    Get-Service 'KarnizeDeviceRouter' -ErrorAction SilentlyContinue
}
