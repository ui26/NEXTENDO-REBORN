Set-Location $PSScriptRoot
Get-ChildItem -Path */pid | ForEach-Object {
 $process=Get-Process -Id ([int](Get-Content $_)) -ErrorAction SilentlyContinue
 if($process -and $process.Path -eq (Join-Path $_.DirectoryName 'server.exe')){Stop-Process -InputObject $process}
}
