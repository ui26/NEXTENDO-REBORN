Set-Location $PSScriptRoot
$dotnet = 'dotnet'
if (Test-Path ../local/dotnet/dotnet.exe) {
    $env:DOTNET_ROOT=(Resolve-Path ../local/dotnet).Path
    $dotnet="$env:DOTNET_ROOT/dotnet.exe"
}
$env:DOTNET_CLI_TELEMETRY_OPTOUT='1'
$env:DOTNET_CLI_UI_LANGUAGE='en'
$env:DOTNET_CLI_HOME="$PSScriptRoot/../local/dotnet/home"
$env:NUGET_PACKAGES="$PSScriptRoot/../local/dotnet/packages"
& $dotnet publish src/Ryujinx/Ryujinx.csproj -c Release -r win-x64 --self-contained true -p:RuntimeIdentifiers=win-x64 -p:PublishTrimmed=false -p:PublishSingleFile=false -m:4 -o ../Ryujinx-loopback *> ../local/ry-loopback.log
Get-Content ../local/ry-loopback.log -Tail 6


if ($LASTEXITCODE) { throw 'Publish failed' }
