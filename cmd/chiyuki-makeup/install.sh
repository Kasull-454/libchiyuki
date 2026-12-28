#!/usr/bin/env bash
# Installa Chiyuki MakeUp per l'utente: il programma, il launcher del menu e l'icona.
#
#   cmd/chiyuki-makeup/install.sh             # in ~/.local
#   PREFIX=/usr/local cmd/chiyuki-makeup/install.sh
#   cmd/chiyuki-makeup/install.sh --uninstall
#
# L'icona va nel tema hicolor come PNG, una per misura, presi da Chiyuki Look & Feel se c'è
# accanto (icons/chiyuki-makeup/png), altrimenti ricavati dall'SVG: l'SVG usa una maschera e il
# filtro dell'incisione, che Qt SVG (il menu di Plasma) non disegna.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
prefix="${PREFIX:-$HOME/.local}"
bin="$prefix/bin/chiyuki-makeup"
desktop="$prefix/share/applications/chiyuki-makeup.desktop"
icons="$prefix/share/icons/hicolor"
sizes=(16 22 24 32 48 64 128 256 512)
pngs="$root/../Chiyuki Look & Feel/icons/chiyuki-makeup/png"

refresh() {
	command -v update-desktop-database >/dev/null && update-desktop-database -q "$prefix/share/applications" || true
	command -v gtk-update-icon-cache >/dev/null && [ -f "$icons/index.theme" ] && gtk-update-icon-cache -q -t "$icons" || true
	command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true
}

if [ "${1:-}" = "--uninstall" ]; then
	rm -f "$bin" "$desktop"
	for n in "${sizes[@]}"; do rm -f "$icons/${n}x${n}/apps/chiyuki-makeup.png"; done
	refresh
	echo "Rimosso Chiyuki MakeUp da $prefix"
	exit 0
fi

echo "Compilo in $bin"
mkdir -p "$(dirname "$bin")"
(cd "$root" && go build -trimpath -o "$bin" ./cmd/chiyuki-makeup)

echo "Launcher in $desktop"
mkdir -p "$(dirname "$desktop")"
# Exec con il percorso completo: il menu lo trova anche se $prefix/bin non è nel PATH della sessione.
sed "s|^Exec=.*|Exec=$bin|" "$here/chiyuki-makeup.desktop" >"$desktop"
command -v desktop-file-validate >/dev/null && desktop-file-validate "$desktop"

echo "Icone in $icons"
for n in "${sizes[@]}"; do
	dir="$icons/${n}x${n}/apps"
	mkdir -p "$dir"
	if [ -f "$pngs/chiyuki-makeup-$n.png" ]; then
		cp "$pngs/chiyuki-makeup-$n.png" "$dir/chiyuki-makeup.png"
	elif command -v magick >/dev/null; then
		magick -background none -density 96 "$here/icons/chiyuki-makeup.svg" -resize "${n}x${n}" "$dir/chiyuki-makeup.png"
	else
		cp "$here/icons/chiyuki-makeup-256.png" "$dir/chiyuki-makeup.png" # una misura sola, scalata dal menu
	fi
done

refresh
echo "Fatto: Chiyuki MakeUp è nel menu, tra le Impostazioni."
