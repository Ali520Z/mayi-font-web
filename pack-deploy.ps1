# 打包静态部署目录（OSS / CDN / 任意静态服务器）
$ErrorActionPreference = 'Stop'
$dst = Join-Path $PSScriptRoot 'deploy'
Remove-Item $dst -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force (Join-Path $dst 'data'), (Join-Path $dst 'assets') | Out-Null
Copy-Item (Join-Path $PSScriptRoot 'index.html') $dst
Copy-Item (Join-Path $PSScriptRoot 'data\fonts.js') (Join-Path $dst 'data')
foreach ($f in 'logo.png','favicon.ico','favicon.png','apple-touch-icon.png') {
  Copy-Item (Join-Path $PSScriptRoot "assets\$f") (Join-Path $dst 'assets')
}
$files = Get-ChildItem $dst -Recurse -File
"打包完成：$($files.Count) 个文件，$([math]::Round(($files | Measure-Object Length -Sum).Sum/1MB,2)) MB"
$files | ForEach-Object { $_.FullName.Replace($dst + '\','') }
