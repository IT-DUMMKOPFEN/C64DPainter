C64 DPainter – a paint program for C64 bitmap pictures (multicolor, hires and hires free). Created by IT-Dummköpfen · Free for private use. All changes are in `CHANGELOG.txt`.

**New in 1.3:** the **intro generator** (Tools → Intro generator …): logo, stable raster bars (with gradients after Daniel Krajzewicz, "Stretching the c64 Palette", CC BY 4.0), scroll text with speed codes and SID music, saved as a C64 program or ACME source.

## Which file?

| File | System |
|---|---|
| `C64DPainter-Windows.zip` | Windows 11 (64 bit): unpack and start C64DPainter.exe |
| `C64DPainter-macOS-Silicon.zip` | macOS 11 or newer, Macs with Apple silicon (M chips) |
| `C64DPainter-macOS-Intel.zip` | macOS 11 or newer, Macs with an Intel processor |
| `c64dpainter-linux-x86_64.tar.gz` | Linux on PCs (64 bit) |
| `c64dpainter-linux-arm64.tar.gz` | Linux on ARM (e.g. Raspberry Pi 4/5, 64-bit system) |
| `C64IntroGenerator-macOS-Silicon.zip` | The intro generator as a program of its own (macOS, Apple silicon); it is also in C64 DPainter under **Tools → Intro generator …** |

## First start

The program is not signed with a paid developer certificate, so Windows and macOS warn the first time. This is normal for small free programs.

- **Windows:** if "Windows protected your PC" appears, click **More info**, then **Run anyway**. Windows remembers this.
- **macOS:** drag "C64 DPainter.app" into Applications. Open Terminal once and run `xattr -cr "/Applications/C64 DPainter.app"`, then start the app normally. Without Terminal: try to open the app, then go to **System Settings → Privacy & Security**, scroll down and click **Open Anyway**.
- **Linux:** unpack the archive (`tar xzf c64dpainter-linux-*.tar.gz`) and start `./c64dpainter`. `./install.sh` adds a menu entry and an icon.
