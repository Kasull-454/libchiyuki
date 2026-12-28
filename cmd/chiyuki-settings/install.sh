#!/usr/bin/env bash
# Installa Impostazioni Chiyuki per l'utente: il programma, il launcher del menu e l'icona.
#
#   cmd/chiyuki-settings/install.sh             # in ~/.local
#   PREFIX=/usr/local cmd/chiyuki-settings/install.sh
#   cmd/chiyuki-settings/install.sh --uninstall
#
# L'icona va nel tema hicolor come PNG, una per misura: l'SVG usa una maschera e il filtro
# dell'incisione, che Qt SVG (il menu di Plasma) non disegna.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
prefix="${PREFIX:-$HOME/.local}"
bin="$prefix/bin/chiyuki-settings"
desktop="$prefix/share/applications/chiyuki-settings.desktop"
icons="$prefix/share/icons/hicolor"
sizes=(16 22 24 32 48 64 128 256 512)

refresh() {
	command -v update-desktop-database >/dev/null && update-desktop-database -q "$prefix/share/applications" || true
	command -v gtk-update-icon-cache >/dev/null && [ -f "$icons/index.theme" ] && gtk-update-icon-cache -q -t "$icons" || true
	command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true
}

if [ "${1:-}" = "--uninstall" ]; then
	rm -f "$bin" "$desktop"
	for n in "${sizes[@]}"; do rm -f "$icons/${n}x${n}/apps/chiyuki-settings.png"; done
	refresh
	echo "Rimossa Impostazioni Chiyuki da $prefix"
	exit 0
fi

echo "Compilo in $bin"
mkdir -p "$(dirname "$bin")"
(cd "$root" && go build -trimpath -o "$bin" ./cmd/chiyuki-settings)

echo "Launcher in $desktop"
mkdir -p "$(dirname "$desktop")"
# Exec con il percorso completo: il menu lo trova anche se $prefix/bin non è nel PATH della sessione.
sed "s|^Exec=.*|Exec=$bin|" "$here/chiyuki-settings.desktop" >"$desktop"
command -v desktop-file-validate >/dev/null && desktop-file-validate "$desktop"

echo "Icone in $icons"
for n in "${sizes[@]}"; do
	dir="$icons/${n}x${n}/apps"
	mkdir -p "$dir"
	if command -v magick >/dev/null; then
		magick -background none -density 96 "$here/icons/chiyuki-settings.svg" -resize "${n}x${n}" "$dir/chiyuki-settings.png"
	else
		cp "$here/icons/chiyuki-settings-256.png" "$dir/chiyuki-settings.png" # una misura sola, scalata dal menu
	fi
done

refresh
echo "Fatto: Impostazioni Chiyuki è nel menu, tra le Impostazioni."
