# Run from x64 Native Tools for Visual Studio with Windows 11 SDK.
param([Parameter(Mandatory)][string]$Thumbprint)
$ErrorActionPreference = 'Stop'
$cert = Get-Item "Cert:\CurrentUser\My\$Thumbprint"
if (!$cert.HasPrivateKey) { throw 'A code-signing identity with a private key is required.' }
Set-Location $PSScriptRoot
$dir = Join-Path $PSScriptRoot '../../dist/msix'
New-Item -ItemType Directory -Force $dir | Out-Null
Copy-Item ../../dist/windows/Rnc.exe,../systray-LICENSE.txt,*.png $dir
[xml]$manifest = Get-Content -Encoding UTF8 -Raw AppxManifest.xml
$manifest.Package.Identity.Publisher = $cert.Subject
$manifest.Save("$dir/AppxManifest.xml")
cl /nologo /utf-8 /std:c++17 /EHsc /MT /LD Command.cpp /Fo"../../dist/Command.obj" /link /OUT:"$dir/RncCommand.dll" /IMPLIB:"../../dist/Command.lib" shlwapi.lib ole32.lib advapi32.lib runtimeobject.lib
if ($LASTEXITCODE) {throw "COM build failed"}
makeappx pack /o /d $dir /p ../../dist/Rnc-x64.msix
if ($LASTEXITCODE) {throw "MSIX build failed"}
signtool sign /fd SHA256 /sha1 $Thumbprint ../../dist/Rnc-x64.msix
if ($LASTEXITCODE) {throw "Signing failed"}
