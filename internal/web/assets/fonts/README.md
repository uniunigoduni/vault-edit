# Bundled web fonts

These font files are bundled into the vault-edit executable and served only by the local vault-edit web server. They are not fetched from a CDN at runtime.

Google Fonts sources are pinned to commit `73fc2ff52147e34a74804b500cf89ca219eac55d`:

- Noto Sans Mono variable
- Shippori Mincho Regular
- Noto Sans JP variable
- Noto Serif JP variable
- Zen Kaku Gothic New Regular
- Zen Maru Gothic Regular
- Zen Old Mincho Regular

The KH Dot Font Series uses the official `khdotfont-20150527.zip` archive from `https://jikasei.me/font/kh-dotfont/` and includes its 15 TrueType faces, converted without subsetting to WOFF2.

All families are distributed under the SIL Open Font License 1.1. The corresponding license files are in `licenses/`. Run `scripts/fetch_web_fonts.ps1` to reproduce the WOFF2 assets and print their SHA-256 hashes.
