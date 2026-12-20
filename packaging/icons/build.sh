#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../.."
src=packaging/icons/Rnc.png
out=dist/Rnc.iconset
mkdir -p "$out" dist/windows
for n in 16 32 128 256 512; do
  sips -z "$n" "$n" "$src" --out "$out/icon_${n}x${n}.png" >/dev/null
  sips -z "$((n*2))" "$((n*2))" "$src" --out "$out/icon_${n}x${n}@2x.png" >/dev/null
done
iconutil -c icns "$out" -o packaging/icons/Rnc.icns
for n in 16 20 24 32 40 48 64 96 128 256; do
  sips -z "$n" "$n" "$src" --out "dist/icon-$n.png" >/dev/null
done
node <<'JS'
const fs=require('node:fs')
const sizes=[16,20,24,32,40,48,64,96,128,256]
const dir=Buffer.alloc(6+16*sizes.length)
dir.writeUInt16LE(1,2)
dir.writeUInt16LE(sizes.length,4)
let offset=dir.length
const images=sizes.map((n,i)=>{
 const png=fs.readFileSync('dist/icon-'+n+'.png'),pos=6+16*i
 dir[pos]=dir[pos+1]=n%256
 dir.writeUInt16LE(1,pos+4)
 dir.writeUInt16LE(32,pos+6)
 dir.writeUInt32LE(png.length,pos+8)
 dir.writeUInt32LE(offset,pos+12)
 offset+=png.length
 return png
})
fs.writeFileSync('packaging/icons/Rnc.ico',Buffer.concat([dir,...images]))
JS
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -ico packaging/icons/Rnc.ico -o rnc_windows_amd64.syso
node packaging/icons/wails-icon.cjs rnc_windows_amd64.syso
