#!/bin/sh
# Builds the stand-alone C64 Intro Generator for macOS (Apple silicon) into dist/.
set -eu
cd "$(dirname "$0")/.."
DIST=${DIST:-dist}
WORK="$DIST/.work-intro"
VERSION=${VERSION:-0.5}
rm -rf "$WORK"
mkdir -p "$WORK/mac/Licenses"
export CGO_ENABLED=0
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o "$WORK/C64IntroGenerator" ./cmd/c64intro
python3 tools/macbundle_intro.py "$WORK/C64IntroGenerator" res/c64intro.png "$WORK/mac" "$VERSION" >/dev/null
cp packaging/macos/intro-how-to-open.txt "$WORK/mac/How to open.txt"
cp third_party/flipperj/LICENSE-FlipperJ.txt third_party/flipperj/LICENSE-C64GfxLib.txt "$WORK/mac/Licenses/"
cp third_party/flipperj/README.txt "$WORK/mac/Licenses/FlipperJ-README.txt"
cp third_party/mufflon/LICENSE.txt "$WORK/mac/Licenses/LICENSE-Mufflon.txt"
cp third_party/mufflon/README.txt "$WORK/mac/Licenses/Mufflon-README.txt"
cp third_party/krajzewicz/NOTICE.txt "$WORK/mac/Licenses/Raster-gradients-Krajzewicz-NOTICE.txt"
cp CHANGELOG-Intro.txt "$WORK/mac/Changelog.txt"
cp internal/c64/charset/NOTICE.txt "$WORK/mac/Licenses/C64-charset-NOTICE.txt" 2>/dev/null || true
rm -f "$DIST/C64IntroGenerator-macOS-Silicon.zip"
(cd "$WORK/mac" && zip -qry "../../C64IntroGenerator-macOS-Silicon.zip" .)
rm -rf "$WORK"
ls -l "$DIST/C64IntroGenerator-macOS-Silicon.zip"
