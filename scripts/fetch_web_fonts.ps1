param(
    [string]$Python = "python",
    [switch]$Force
)

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$assetRoot = Join-Path $repoRoot "internal\web\assets\fonts"
$licenseRoot = Join-Path $assetRoot "licenses"
$tempRoot = Join-Path ([System.IO.Path]::GetTempPath()) ("vault-edit-fonts-" + [guid]::NewGuid().ToString("N"))
$googleFontsCommit = "73fc2ff52147e34a74804b500cf89ca219eac55d"
$googleFontsBase = "https://raw.githubusercontent.com/google/fonts/$googleFontsCommit/ofl"
$khArchiveURL = "https://ftp.iij.ad.jp/pub/osdn.jp/users/8/8546/khdotfont-20150527.zip"

$googleFonts = @(
    @{ Family = "notosansmono"; Source = "NotoSansMono[wdth,wght].ttf"; Output = "noto-sans-mono.woff2" },
    @{ Family = "shipporimincho"; Source = "ShipporiMincho-Regular.ttf"; Output = "shippori-mincho.woff2" },
    @{ Family = "notosansjp"; Source = "NotoSansJP[wght].ttf"; Output = "noto-sans-jp.woff2" },
    @{ Family = "notoserifjp"; Source = "NotoSerifJP[wght].ttf"; Output = "noto-serif-jp.woff2" },
    @{ Family = "zenkakugothicnew"; Source = "ZenKakuGothicNew-Regular.ttf"; Output = "zen-kaku-gothic-new.woff2" },
    @{ Family = "zenmarugothic"; Source = "ZenMaruGothic-Regular.ttf"; Output = "zen-maru-gothic.woff2" },
    @{ Family = "zenoldmincho"; Source = "ZenOldMincho-Regular.ttf"; Output = "zen-old-mincho.woff2" }
)

$khFonts = @(
    "KH-Dot-Akihabara-16.ttf",
    "KH-Dot-Dougenzaka-12.ttf",
    "KH-Dot-Dougenzaka-16.ttf",
    "KH-Dot-Hatchoubori-16.ttf",
    "KH-Dot-Kabutochou-16.ttf",
    "KH-Dot-Kagurazaka-12.ttf",
    "KH-Dot-Kagurazaka-16.ttf",
    "KH-Dot-Kodenmachou-12.ttf",
    "KH-Dot-Kodenmachou-12-Ki.ttf",
    "KH-Dot-Kodenmachou-12-Ko.ttf",
    "KH-Dot-Kodenmachou-16.ttf",
    "KH-Dot-Kodenmachou-16-Ki.ttf",
    "KH-Dot-Ningyouchou-16.ttf"
)

function Convert-ToWoff2([string]$Source, [string]$Destination) {
    & $Python -m fontTools.ttLib.woff2 compress $Source -o $Destination
    if ($LASTEXITCODE -ne 0) {
        throw "WOFF2 conversion failed: $Source"
    }
}

New-Item -ItemType Directory -Force -Path $assetRoot, $licenseRoot, $tempRoot | Out-Null

try {
    foreach ($font in $googleFonts) {
        $familyTemp = Join-Path $tempRoot $font.Family
        New-Item -ItemType Directory -Force -Path $familyTemp | Out-Null
        $sourcePath = Join-Path $familyTemp "source.ttf"
        $outputPath = Join-Path $assetRoot $font.Output
        if ($Force -or -not (Test-Path -LiteralPath $outputPath)) {
            $encodedSource = [uri]::EscapeDataString($font.Source).Replace("%2F", "/")
            Invoke-WebRequest -UseBasicParsing -Uri "$googleFontsBase/$($font.Family)/$encodedSource" -OutFile $sourcePath
            Convert-ToWoff2 $sourcePath $outputPath
        }
        $licensePath = Join-Path $licenseRoot "$($font.Family)-OFL.txt"
        if ($Force -or -not (Test-Path -LiteralPath $licensePath)) {
            Invoke-WebRequest -UseBasicParsing -Uri "$googleFontsBase/$($font.Family)/OFL.txt" -OutFile $licensePath
        }
    }

    $khZip = Join-Path $tempRoot "khdotfont-20150527.zip"
    $khExpanded = Join-Path $tempRoot "kh"
    Invoke-WebRequest -UseBasicParsing -Uri $khArchiveURL -OutFile $khZip
    Expand-Archive -LiteralPath $khZip -DestinationPath $khExpanded
    foreach ($fileName in $khFonts) {
        $sourcePath = Get-ChildItem -LiteralPath $khExpanded -Recurse -File -Filter $fileName | Select-Object -First 1 -ExpandProperty FullName
        if (-not $sourcePath) {
            throw "KH font missing from archive: $fileName"
        }
        $outputName = [System.IO.Path]::GetFileNameWithoutExtension($fileName).ToLowerInvariant() + ".woff2"
        $outputPath = Join-Path $assetRoot $outputName
        if ($Force -or -not (Test-Path -LiteralPath $outputPath)) {
            Convert-ToWoff2 $sourcePath $outputPath
        }
    }
    $khLicense = Get-ChildItem -LiteralPath $khExpanded -Recurse -File | Where-Object { $_.Name -match "(OFL|Open_Font_License|LICENSE).*\.txt$" } | Select-Object -First 1
    if (-not $khLicense) {
        throw "KH font license file missing from archive"
    }
    Copy-Item -LiteralPath $khLicense.FullName -Destination (Join-Path $licenseRoot "kh-dot-OFL.txt") -Force
}
finally {
    if (Test-Path -LiteralPath $tempRoot) {
        Remove-Item -LiteralPath $tempRoot -Recurse -Force
    }
}

Get-ChildItem -LiteralPath $assetRoot -File -Filter *.woff2 |
    Sort-Object Name |
    Select-Object Name, Length, @{ Name = "SHA256"; Expression = { (Get-FileHash -Algorithm SHA256 -LiteralPath $_.FullName).Hash.ToLowerInvariant() } }
