package app

var helpDE3 = []helpTopic{
	{id: "formats", title: "Speichern & Dateiformate", body: `
# Speichern und Dateiformate

## C64-DPainter-Projekt (.c64dp) – behält die Ebenen

Speichert **alle Ebenen** (auch verborgene), die aktive Ebene, Hintergrund- und Rahmenfarbe, die Palette, die **Vorlage** mit ihren Einstellungen, die Bilder einer **Animation** und die **Sprites über dem Bild**. Nimm es für Arbeiten, die noch nicht fertig sind; für den C64 exportierst du KLA, PNG oder PRG – diese enthalten die sichtbaren Ebenen zu einem Bild zusammengeführt.

## Koala Painter (.kla / .koa) – das Standardformat

Das klassische C64-Format für Multicolor-Bilder, 10 003 Bytes:

= 2 Bytes | Ladeadresse $6000
= 8000 Bytes | Bitmap (Bitpaare, in der Zellanordnung des VIC-II)
= 1000 Bytes | Bildschirmspeicher (Farben %01 und %10)
= 1000 Bytes | Farb-RAM (Farbe %11)
= 1 Byte | Hintergrundfarbe

` + "`Strg+S`" + ` speichert im Format der aktuellen Datei; ein neues Bild wird als Projekt (.c64dp) gespeichert – wähle im Speichern-Fenster .kla, .png oder .prg. Dateien ohne Ladeadresse (10 001 Bytes) werden ebenfalls gelesen.

## Arbeitsordner und Schnellspeichern (F2)

Beim Start und mit **Datei → Neu** fragt das Programm nach dem **Arbeitsordner** – dem Ordner, in dem deine Bilder und Daten gespeichert werden. Die Fenster zum Speichern und Öffnen beginnen dort. **Datei → Arbeitsordner …** ändert ihn jederzeit.

` + "`F2`" + ` speichert das Bild sofort, ohne Fenster, als nummeriertes PNG (320 × 200) im Arbeitsordner: ` + "`picture_0001.png`" + `, ` + "`picture_0002.png`" + ` … Die Nummern zählen nach der höchsten Nummer im Ordner weiter. Hat das Bild schon einen Dateinamen, wird dieser statt „picture“ verwendet. Die Statusleiste zeigt den Dateinamen.

## PNG

- **320 × 200**: wie auf dem Bildschirm (jeder Pixel 2 Pixel breit). Standard bei „Speichern unter“ mit .png.
- **160 × 200**: ein Pixel pro Multicolor-Pixel.
- **384 × 272 mit Rahmen**: wie ein PAL-Fernseher mit Rahmenfarbe.
- **640 × 400** und **1280 × 800** (Datei → Exportieren): 2× oder 4× größer mit scharfen Pixeln – um deine Bilder im Netz zu zeigen.

PNGs werden mit der gerade gewählten Palette und 16 indizierten Farben gespeichert.

## C64-Programm (.prg)

Ein **startbares Programm** mit eingebautem Betrachter. Siehe „Das C64-Programm starten“.

## Weitere C64-Formate

**Datei → Exportieren → Weitere C64-Formate …** listet die Formate für den aktuellen Modus; du kannst sie auch bei **Speichern unter** wählen oder die Dateiendung eintippen. Sie lassen sich wieder laden, und ` + "`Strg+S`" + ` speichert im selben Format.

= Advanced Art Studio (.ocp) | Multicolor, 10 018 Bytes, behält die Rahmenfarbe
= Amica Paint (.ami) | Multicolor, gepackt
= Koala gepackt (.gg) | Multicolor, gepackt (Ladeadresse $6000)
= Drazpaint (.drz) | Multicolor, gepackt („DRAZPAINT 1.4“); ungepackte Dateien werden auch gelesen
= Image System (.ism) | Multicolor, 10 218 Bytes
= Vidcom 64 (.vid) | Multicolor, 10 050 Bytes
= Blazing Paddles (.pi) | Multicolor, 10 242 Bytes
= Hi-Eddi (.hed) | Hires, 9 218 Bytes
= Doodle gepackt (.jj) | Hires, gepackt

Nur lesen: **Saracen Paint (.sar)**, **Run Paint (.rpm, .rph)**, **Interpaint (.ipt, .iph)**, **Face Painter (.fpt)** und **Image System Hires (.ish)**.

Die Dateiaufbauten folgen RECOIL von Piotr Fusik.

## C64-Programm und ACME-Programm mit Daten

Jedes Bild – egal aus welchem Dateiformat – lässt sich auch als **C64-Programm (.prg)** mit Betrachter speichern oder als **ACME-Programm + Daten**: ` + "`name.asm`" + ` (der Betrachter), ` + "`name_data.asm`" + ` (Farben, Bitmap bei $2000, Bildschirmspeicher und Farb-RAM als ` + "`!byte`" + `-Zeilen) und ` + "`name.prg`" + ` (startfertig). ` + "`acme --cpu 6510 --format cbm --outfile name.prg name.asm`" + ` baut dasselbe Programm. Beides steht unter **Datei → Exportieren** und im Fenster **Weitere C64-Formate**.

## Rohdaten für Programmierer

**Datei → Exportieren → Rohdaten + ACME-Quelltext …** speichert das Bild als reine Daten ohne Ladeadressen: ` + "`name_bitmap.bin`" + ` (8000 Bytes), ` + "`name_screen.bin`" + ` (1000 Bytes) und bei Multicolor ` + "`name_color.bin`" + ` (1000 Bytes für $D800), dazu ` + "`name.asm`" + ` mit Rahmen- und Hintergrundfarbe und ` + "`!binary`" + `-Zeilen, die die Dateien einbinden.

## Laden

**C64-DPainter-Projekte (.c64dp)**, **PNG**, **BMP** (1/4/8/16/24/32 Bit, auch RLE-gepackt), **KLA/KOA**, die Hires-Formate **Art Studio Hires (.art)** und **Doodle (.dd)** (siehe „Grafikmodi“) und alle Formate der Liste oben. Multicolor-Dateien, PNG und BMP landen in Ebene 2.

## Zuletzt benutzte Dateien

Das Menü **Datei** listet die letzten 8 Dateien, die du geöffnet oder gespeichert hast. Ein Klick öffnet die Datei wieder; Dateien, die es nicht mehr gibt, werden aus der Liste entfernt. **Liste leeren** leert sie.

## Automatische Sicherung

**Optionen → Automatische Sicherung** speichert deine Arbeit alle 3 Minuten im Arbeitsordner als ` + "`Backup.c64dp`" + ` (mit allen Ebenen und der Vorlage) – und ` + "`Backup (page 2).c64dp`" + `, wenn die Reserveseite benutzt wird. Eine Sicherung wird nur geschrieben, wenn sich das Bild geändert hat; die Datei wird jedes Mal überschrieben. Die automatische Sicherung ist bei jedem Programmstart **aus**; schalte sie ein, wenn du sie brauchst. Vorlagen dürfen auch JPG und GIF sein.

## Wiederherstellung nach einem Absturz

Unabhängig von der automatischen Sicherung werden geänderte Bilder (beide Seiten) jede Minute still neben den Einstellungen gespeichert. Beendest du das Programm normal, werden diese Dateien entfernt. Ist das Programm oder der Computer abgestürzt, fragt der nächste Start: **Ungespeicherte Bilder wiederherstellen?** – **Ja** holt sie mit ihren Dateinamen zurück (speichere sie gleich), **Nein** verwirft sie. Die Editoren (PETSCII, Sprites, Schriften, Color Cycling) gehören nicht zur Wiederherstellung; speichere sie selbst.

-> prg | Das C64-Programm starten
-> import | Import & Umwandeln
`},
	{id: "import", title: "Import & Umwandeln", body: `
# Import & Umwandeln

**Datei → Bild importieren …** (` + "`Strg+I`" + `) macht aus jedem PNG-, BMP-, JPG- oder GIF-Bild ein C64-Bild – in Multicolor, Hires oder Hires frei und auf Wunsch gleich in einem Dateiformat. Eine Live-Vorschau zeigt das Ergebnis, während du die Einstellungen änderst: **Multicolor**, **Original** oder **Geteilt** (links Original, rechts Ergebnis). Halte die Maustaste auf der Vorschau gedrückt, um das Original zu sehen.

## Voreinstellungen

Vier kleine Vorschauen zeigen das Bild mit jeder Voreinstellung. Ein Klick auf eine Vorschau setzt Rasterung, Farbabgleich, Zellfarben und den automatischen Kontrast zusammen:

= Empfohlen | Bayer 4 × 4, YUV, beste Wahl, automatischer Kontrast – ruhige Muster und echte Farben (Standard)
= Retropixels-Look | wie die Webversion von Retropixels: Bayer 2 × 2, YUV, häufigste Farben
= Weich | Fehlerverteilung nach Floyd–Steinberg – weiche Übergänge
= Scharf | keine Rasterung – flache Flächen, gut für Grafiken und Logos

Nach einer Voreinstellung kannst du jede einzelne Einstellung ändern. Das Programm merkt sich deine Import-Einstellungen für den nächsten Start (Helligkeit, Kontrast und die anderen Bildanpassungen beginnen bei jedem neuen Bild bei 0).

## Umwandeln in und speichern als

Unter der Vorschau:

- **Umwandeln in**: Multicolor, Hires oder Hires frei. Es beginnt mit dem Modus des aktuellen Bildes; ein anderer Modus ändert beim Import den Modus des Bildes.
- **Dann speichern als** (**<** / **>** oder ein Klick auf den Namen): Nach **Importieren** wird das Bild sofort in diesem Format gespeichert – Koala, Advanced Art Studio, Amica Paint, Koala gepackt, Drazpaint, Image System, Vidcom 64, Blazing Paddles, Art Studio Hires, Doodle, Hi-Eddi, Doodle gepackt, ein C64-Programm, ein ACME-Programm mit Daten oder Rohdaten. Ein Dateiformat wählt den passenden Modus selbst (Hi-Eddi → Hires). Das Programm fragt nach dem Dateinamen; danach speichert ` + "`Strg+S`" + ` in diese Datei. **Nur in den Editor** speichert nichts.

## Verwenden als

**C64-Bild** ersetzt das Bild (Ebene 2), **Vorlage** legt das Bild zum Abzeichnen in Ebene 1, **Beides** macht beides.

## Größe und Pixelpaare

- **Strecken / Einpassen / Füllen** bilden das Bild auf 320 × 200 ab. Bilder mit genau 320 × 200 oder 160 × 200 Pixeln werden 1:1 übernommen.
- **Mittelwert / Linker Pixel / Rechter Pixel** – zwei Bildschirmpixel werden ein breiter Multicolor-Pixel.

## Anpassungen

- **Automatischer Kontrast** streckt das Bild zuerst auf den vollen Umfang, wie „normalize“ in Retropixels. **Jeder Kanal** streckt Rot, Grün und Blau von ihrem dunkelsten bis zu ihrem hellsten Wert – am besten für flaue oder dunkle Fotos (Standard). **Helligkeit** streckt nur die Helligkeit, die Farben behalten also ihren Farbton. **Aus** lässt das Bild, wie es ist – Bilder mit genau 320 × 200 oder 160 × 200 Pixeln (meist schon C64-Bilder) beginnen mit „Aus“.
- Helligkeit, Kontrast, Sättigung, Farbton und Gamma – oft hilft etwas mehr Kontrast und Sättigung viel bei den 16 C64-Farben. **Anpassungen zurücksetzen** behält den automatischen Kontrast.

## Rasterung (Dithering)

16 Verfahren in drei Familien:

- **Geordnete Muster**: Bayer 2 × 2, 4 × 4, 8 × 8, Punktgruppen, Linienmuster, Rauschen, **Blaues Rauschen** (kein sichtbares Raster, organisch) und **Zellmuster** (ein 4 × 8-Muster, das genau auf den Farbzellen sitzt). Wie in Retropixels verschiebt das Muster die Helligkeit jedes Pixels, bevor die nächste Farbe gewählt wird – flache Flächen bekommen so ruhige, regelmäßige Muster. **Stärke** 50 % ist der Wert, den Retropixels benutzt.
- **Fehlerverteilung**: Floyd–Steinberg, Atkinson, Jarvis-Judice-Ninke, Stucki, Burkes, Sierra, Sierra Lite. Die Farben der Zellen werden aus dem Bild selbst gewählt und der verteilte Fehler wird begrenzt, damit keine verirrten Farben entstehen.
- **Yliluoma (2 Farben)**: Für jeden Pixel werden die zwei Palettenfarben gesucht, deren Mischung am nächsten kommt, und in einem Muster verteilt – gut für weiche Farbverläufe.

## Farbabgleich

Wie „die ähnlichste C64-Farbe“ gemessen wird. Jedes Verfahren passt zu anderen Bildern – probiere sie einfach in der Vorschau:

= RGB | gewichteter RGB-Abstand – schnell und gut für viele Bilder
= YUV | Helligkeit und Farbdifferenz wie beim Fernseher – erhält Helligkeitsstufen und blaue Himmel (von den Voreinstellungen benutzt)
= XYZ | CIE XYZ – physikalisches Licht, gut für Fotos
= Lab | CIE Lab – nahe daran, wie das Auge Unterschiede sieht
= OkLab | modern, gleichmäßige Wahrnehmung von Farbton und Helligkeit
= Helligkeit | nur die Helligkeit zählt – die Farben folgen den hellen und dunklen Stellen, ein bunter, plakativer Look

## Zellfarben

= Beste Wahl | jede 4 × 8-Zelle bekommt die drei Farben, die am besten passen (Standard)
= Häufigste | jede Zelle bekommt ihre drei häufigsten Farben – oft ruhiger, wie in Retropixels
= Gleich in allen Zellen | das ganze Bild benutzt die Hintergrundfarbe und dieselben drei Farben – gut für Spielgrafik und Zeichensätze

## Hintergrundfarbe ($D021)

**A** wählt sie automatisch (das Programm probiert die häufigsten Farben), oder wähle eine der 16 Farben.

In Hires haben die Zellen zwei Farben (8 × 8); in Hires frei bekommt jeder Pixel die nächste Farbe.

> Das Ergebnis hält immer die Regeln des Modus ein. Die Ideen für Farbabgleich, Zellfarben, den automatischen Kontrast und die Helligkeitsmuster stammen aus **Retropixels** von Michel de Bree (MIT-Lizenz). Blaues Rauschen: Void-and-Cluster-Verfahren von Robert Ulichney; Yliluoma: die Idee des Muster-Ditherings von Joel Yliluoma.

-> dither | Dithering (Auto-Dithering und Dither-Pinsel)
-> formats | Speichern & Dateiformate
`},
	{id: "prg", title: "Das C64-Programm starten", body: `
# Das C64-Programm (.prg)

**Datei → Exportieren → C64-Programm** (` + "`Strg+E`" + `) erzeugt eine Datei, die direkt auf einem echten C64 oder in einem Emulator (z. B. VICE) startet.

## Starten

- Im Emulator: die Datei auf das Fenster ziehen (Autostart), oder
- auf dem C64: ` + "`LOAD\"PICTURE\",8`" + ` und dann ` + "`RUN`" + `.

Das Bild erscheint sofort. Die **Leertaste** setzt den C64 zurück.

## Was drin ist

= $0801 | BASIC-Zeile 2026 SYS2061
= $080D | Betrachter in Maschinensprache
= $2000 | Bitmap (8000 Bytes)
= $3F40 | Bildschirmfarben – werden nach $0400 kopiert
= $4328 | Farb-RAM-Daten – werden nach $D800 kopiert

Der Betrachter sperrt die Interrupts (` + "`SEI`" + `), setzt Rahmen ($D020) und Hintergrund ($D021), kopiert die Farben und schaltet dann um:

= $D011 = $3B | Bitmap-Modus an, Bildschirm an, 25 Zeilen
= $D016 = $18 | Multicolor an, 40 Spalten
= $D018 = $18 | Bildschirm bei $0400, Bitmap bei $2000
= $DD00 | VIC-Bank 0 ($0000–$3FFF)
`},
	{id: "anim", title: "Animation", body: `
# Animation

Eine Seite kann **bis zu 64 Bilder** (Frames) enthalten – eine kleine Animation im Bitmap-Modus des Bildes. Das Bild, das du siehst, ist das, auf dem du malst; der Abschnitt **Animation** in der Seitenleiste und das Menü **Animation** verwalten die anderen.

- **Neues Bild (Kopie von diesem)** fügt eine Kopie hinter dem aktuellen Bild ein – der übliche Weg: kopieren, dann ein wenig ändern. **Neues leeres Bild** beginnt mit einem leeren Bild.
- **Bild löschen**, **Bild nach links / rechts** ändern die Liste. Ein Klick auf ein Bild in der Seitenleiste zeigt es.
- ` + "`Page Up`" + ` / ` + "`Page Down`" + ` gehen zum vorigen / nächsten Bild.
- **Zwiebelhaut** zeigt das Bild davor (und danach) blass hinter dem aktuellen – so lassen sich Bewegungen leicht zeichnen.
- **Abspielen** lässt die Animation mit der gewählten **Geschwindigkeit** (Bilder pro Sekunde) laufen; ein Klick auf Abspielen oder ein Bild hält sie an.

Jedes Bild ist ein vollständiges Bild mit eigenen Ebenen und eigenen Rückgängig-Schritten. Alle Bilder teilen den Modus; Hintergrund und Rahmen kommen vom ersten Bild. Die Projektdatei (.c64dp) behält alle Bilder.

## Exportieren

**Animation → C64-Programm (.prg)** schreibt einen Betrachter, der die Animation auf dem C64 in einer Schleife abspielt; **ACME-Quelltext (.asm)** schreibt dasselbe Programm als kommentierten Quelltext. Das erste Bild wird vollständig gespeichert; jedes weitere Bild speichert nur die **Zellen, die sich ändern** (Bitmap, Bildschirmspeicher und Farb-RAM der Zelle). So brauchen kleine Bewegungen wenig Speicher, und der Abspieler wechselt die Bilder im Takt des Rasterstrahls ohne Flackern. Brauchen die Bilder mehr Speicher, als der C64 hat, sagt das Programm Bescheid – weniger Bilder oder kleinere Änderungen helfen. Die **Leertaste** setzt den C64 zurück.

-> overlay | Sprites über dem Bild
`},
	{id: "overlay", title: "Sprites über dem Bild", body: `
# Sprites über dem Bild

**Werkzeuge → Sprites über dem Bild …** legt bis zu **8 Sprites** aus dem Sprite-Editor über die Bitmap – wie in vielen C64-Bildern und Spielen: **Hires-Sprites** bringen feine Details (Augen, Umrisse, Glanzlichter) in ein Multicolor-Bild, und jedes Sprite bringt **eine Farbe mehr** in seinen Bereich.

- Das Fenster hat **8 Plätze**. Klicke einen Platz an, dann ein Sprite in der Liste; **Sprites … der Reihe nach** füllt die Plätze mit dem aktuellen Sprite und den folgenden.
- Ziehe die Sprites in der Vorschau an ihren Platz. **Sprite 0 liegt vorn**, wie auf dem C64.
- Die Sprites kommen aus dem **Sprite-Editor** (Werkzeuge → Sprite-Editor); ihre Farben, Multicolor und Vergrößerung X / Y werden von dort übernommen. **Den Sprite-Editor öffnen …** springt dorthin.
- **Die Sprites auf der Zeichenfläche zeigen** zeigt sie über deinem Bild, während du malst (sie gehören nicht zur Bitmap und werden von den Malwerkzeugen nicht verändert).

**Bild mit Sprites exportieren** schreibt ein C64-Programm (.prg) oder einen ACME-Quelltext (.asm), der die Bitmap zeigt und die Sprites einschaltet (Spritedaten bei $0C00). Die Projektdatei behält die Sprites und ihre Plätze.
`},
	{id: "petscii", group: "C64-Werkzeuge", title: "PETSCII-Editor", body: `
# PETSCII-Editor

**Werkzeuge → PETSCII-Editor …** öffnet einen Editor für **PETSCII**-Bilder: den normalen Textmodus des C64 mit 40 × 25 Zeichen aus dem Zeichen-ROM. Jedes Zeichen hat seine eigene Farbe, der Hintergrund ($D021) ist gemeinsam. PETSCII hängt nicht von den Multicolor-Regeln ab. Der Editor füllt das ganze Fenster; **PETSCII-Editor schließen** bringt das Malprogramm zurück. Dein PETSCII-Bild bleibt im Editor, bis du das Programm beendest.

## Das Fenster

Der Editor sieht aus wie das Malprogramm: oben die **Menüleiste** (mit dem Hell/Dunkel-Schalter, dem Hilfeknopf und dem Schließen-Knopf), links und rechts **Abschnitte**, die sich mit einem Klick auf ihren Titel einklappen, ganz rechts die **Werkzeugsymbole** und unten die **Statusleiste**. Alle Befehle stehen in den Menüs, die häufigsten auch als Symbole und Knöpfe.

## Ein Bild umwandeln

**Datei → Bild oder Foto umwandeln …** macht aus dem Multicolor-Bild – oder einem beliebigen Bild (**Ein Bild laden …**) – PETSCII. Für jede 8 × 8-Zelle werden das passendste Zeichen und die passendste Farbe gewählt.

- **Zeichensatz**: Großbuchstaben (mit Grafikzeichen) oder Kleinbuchstaben.
- **Zeichen**: alle, keine Buchstaben (nur Grafikzeichen) oder nur Blöcke und Schattierungen. **Auch inverse Zeichen** verdoppelt die Auswahl.
- **Farbabgleich**: RGB, YUV, XYZ, Lab, OkLab oder Helligkeit (siehe „Import & Umwandeln“).
- **Helligkeit / Kontrast** und die **Hintergrundfarbe** (A = automatisch).

**Neu** beginnt mit einem leeren Bildschirm.

## Werkzeuge

= 1  Zeichnen | setzt das Zeichen in der gewählten Farbe – rechte Maustaste: löschen
= 2  Einfärben | ändert nur die Farbe der Zeichen
= 3  Nur Zeichen | ändert nur die Zeichen, ihre Farben bleiben
= 4  Radierer | setzt Leerzeichen
= 5  Pinsel | ein Rechteck ziehen, um es zu kopieren, dann klicken, um es zu stempeln; Rechtsklick oder ` + "`Esc`" + ` lässt es los
= 6  Text | eine Zelle anklicken und tippen; Pfeile bewegen, Enter springt in die nächste Zeile
= 7  Auswahl | ein Rechteck aus Zellen ziehen; innerhalb ziehen setzt eine Kopie an eine andere Stelle
= 8  Blockstift 2 × 2 | malt mit Viertelblöcken: jede Zelle besteht aus 2 × 2 Blöcken, das passende Blockzeichen wird selbst gewählt; die rechte Taste löscht

- ` + "`Alt`" + `+Klick nimmt Zeichen und Farbe unter der Maus.
- Halte beim Zeichnen ` + "`Umschalt`" + ` für eine gerade waagerechte oder senkrechte Linie.
- ` + "`Alt`" + `+Pfeiltasten verschieben den ganzen Bildschirm um ein Zeichen.

## Auswahl

Mit dem Auswahlwerkzeug (**7**) ziehst du ein Rechteck aus Zellen. Der Abschnitt **Auswahl** links bietet dann **Invertieren** (` + "`I`" + `), **Löschen** (` + "`Del`" + `), **Spiegeln ↔** (` + "`X`" + `) und **Spiegeln ↕** (` + "`Y`" + `), **180° drehen** und **Als Pinsel**. Beim Spiegeln werden die Zeichen auch gegen ihre gespiegelten Partner getauscht, damit Schrägen und Rahmen stimmen. Ziehe innerhalb der Auswahl, um eine Kopie an eine andere Stelle zu setzen; ` + "`Strg+A`" + ` wählt den ganzen Bildschirm.

## Blockstift 2 × 2

Der Blockstift (**8**) malt mit einer Auflösung von **80 × 50** „Pixeln“: Jede Zeichenzelle ist in 2 × 2 Viertel geteilt, und das passende PETSCII-Blockzeichen wird automatisch gesetzt. Ideal für große Buchstaben und einfache Zeichnungen im Textmodus. Die rechte Taste löscht Viertel.

## Zeichen und Farben

- Rechts siehst du die 256 Zeichen. Die Auswahlliste ändert ihre **Anordnung**: **Standard-PETSCII** (die Reihenfolge des Zeichen-ROMs, immer die erste), nach Form sortiert (wie in Petmate), Buchstaben & Ziffern, Linien & Rahmen, Blöcke & Schattierungen, Kurven & Symbole.
- ` + "`W A S D`" + ` bewegen sich in den Zeichen, ` + "`F`" + ` invertiert das Zeichen, ` + "`Q`" + ` / ` + "`E`" + ` wählen die vorige / nächste Farbe.
- Links: Raster (` + "`G`" + `), Groß- oder Kleinbuchstaben-Satz, Hintergrund- und Rahmenfarbe.

## Tasten

= 1 – 8 | Werkzeuge
= Strg+Z / Strg+Y | rückgängig / wiederherstellen (auch U / Umschalt+U)
= Strg+S / Strg+O | Petmate-Datei speichern / öffnen
= G | Raster
= F | Zeichen invertieren
= W A S D | in den Zeichen bewegen
= Q / E | vorige / nächste Farbe
= Alt+Pfeile | Bildschirm verschieben
= Esc | Pinsel oder Auswahl loslassen, Texteingabe beenden

## Dateien und Export

- **Speichern / Öffnen**: Petmate-Arbeitsdateien (` + "`.petmate`" + `) – du kannst in Petmate weiterarbeiten.
- **Datei → Exportieren → C64-Programm**: ein startbares C64-Programm. Es zeigt das Bild, bis du eine Taste drückst, und setzt den C64 dann zurück.
- **Datei → Exportieren → ACME-Quelltext**: Quelltext für den Cross-Assembler **ACME** mit den Bildschirmcodes und Farben als ` + "`!byte`" + `-Zeilen und dem Anzeigecode. Übersetzen mit ` + "`acme --cpu 6510 --format cbm --outfile picture.prg picture.asm`" + `.
- **Datei → Exportieren → PNG mit Rahmen**: 384 × 272 Pixel.

> Ideen aus **Petmate** (nurpax, MIT-Lizenz – auch die Reihenfolge „nach Form sortiert“), **petsciirender** (gnacu), **PETSCII editor** (Marq, ventti/petscii, WTFPL) und **Image-to-PETSCII** (amb; nur die Idee, kein Code). Die Zeichen sind das originale Zeichen-ROM des C64 © Commodore.
`},
	{id: "sprites", title: "Sprite-Editor", body: `
# Sprite-Editor

**Werkzeuge → Sprite-Editor …** öffnet einen Editor für bis zu **64 C64-Sprites**. Er füllt das ganze Fenster wie der PETSCII-Editor; **Sprite-Editor schließen** bringt das Malprogramm zurück. Die Sprites bleiben im Editor, bis du das Programm beendest.

## Das Fenster

Der Editor sieht aus wie das Malprogramm: oben die **Menüleiste** (mit dem Hell/Dunkel-Schalter, dem Hilfeknopf und dem Schließen-Knopf), links und rechts **Abschnitte**, die sich mit einem Klick auf ihren Titel einklappen, ganz rechts die **Werkzeugsymbole** und unten die **Statusleiste**. Alle Befehle stehen in den Menüs, die häufigsten auch als Symbole und Knöpfe.

## Sprites auf dem C64

Ein Sprite ist 24 × 21 Pixel groß (63 Bytes). Jedes Sprite ist entweder

- **Hires**: 24 × 21 Pixel in der Spritefarbe, oder
- **Multicolor**: 12 × 21 doppelt breite Pixel in drei Farben: der **Spritefarbe** (eigene für jedes Sprite, $D027+n) und **Multicolor 1 und 2** ($D025, $D026), die alle Sprites teilen.

Transparente Pixel zeigen den Hintergrund ($D021). Beim Wechsel zwischen Hires und Multicolor bleiben die Bits erhalten, genau wie auf dem C64 – das Sprite sieht danach anders aus.

## Zeichnen

- Werkzeuge: **Stift** (` + "`D`" + `), **Linie** (` + "`L`" + `), **Rechteck** (` + "`R`" + `), **Gefülltes Rechteck** (` + "`B`" + `), **Füllen** (` + "`F`" + `).
- Die **linke** Taste malt mit der gewählten Farbe, die **rechte** transparent. **Alt+Klick** nimmt die Farbe unter der Maus, **Umschalt** zeichnet mit dem Stift eine gerade Linie.
- Wähle die Farbe mit ` + "`0`" + ` – ` + "`3`" + ` oder rechts: 0 transparent, 1 Spritefarbe, 2 Multicolor 1, 3 Multicolor 2. Ein Klick auf eine Palettenfarbe ändert die gewählte Farbe (0 ändert den Hintergrund).
- **Links/rechts spiegeln** (` + "`M`" + `) malt beide Hälften gleichzeitig.
- **Überlagerungs-Sprite** (` + "`O`" + `) zeigt ein zweites Sprite blass hinter dem, das du zeichnest – zum Beispiel eine Hires-Umrandung über einem Multicolor-Sprite. Die Vorschauen zeigen beide wie auf dem C64 (die kleinere Spritenummer liegt vorn).
- **Bearbeiten**: spiegeln, verschieben (auch ` + "`Alt+Pfeile`" + `), invertieren, löschen, kopieren und einfügen.

## Drehen

**Bearbeiten → Drehen …**, das Dreh-Symbol oder ` + "`Umschalt+R`" + ` dreht das Sprite um **jeden Winkel**:

- **Richtung**: im oder gegen den Uhrzeigersinn.
- **Winkel**: 1° bis 359° mit dem Schieberegler oder 15°, 30°, 45°, 90° und 180° mit einem Klick.
- Die Drehung arbeitet auf dem Bildschirm: Multicolor-Pixel sind doppelt so breit, und Vergrößern X / Y zählt mit, die Form wird also nicht verzerrt. Jeder neue Pixel bekommt die Farbe, die ihn am meisten bedeckt; was die Fläche 24 × 21 verlässt, wird abgeschnitten.
- **Auch als Animation in den nächsten Sprites**: Die folgenden Sprites bekommen das Sprite um einen, zwei, drei … Schritte weiter gedreht (**Schritte**; **Eine volle Umdrehung** füllt 360°). Das Fenster zeigt, welche Sprites geschrieben werden, welche neu sind und welche überschrieben werden. Der Animationsbereich wird auf sie gesetzt – drücke die ` + "`Leertaste`" + `, um es drehen zu sehen. Rückgängig nimmt die ganze Animation zurück.
- **Vergrößern X / Y** verdoppelt Breite oder Höhe (nur in der Vorschau und im Export).
- **Als Pinsel** gibt ein Multicolor-Sprite als Pinsel an das Malprogramm.

## Sprite-Gruppen

Große Objekte bestehen oft aus mehreren Sprites nebeneinander. Wähle im Abschnitt **Sprite-Gruppe** eine Größe von **1 × 2** bis **4 × 4**: Mit **Die Gruppe in der Mitte bearbeiten** zeigt die Zeichenfläche die Sprites der Gruppe als **ein großes Bild**, und Linien, Rechtecke und Füllungen laufen über die Spritegrenzen hinweg.

- Die Plätze der Gruppe werden mit dem aktuellen Sprite und den folgenden gefüllt (neue Sprites werden bei Bedarf angelegt). Klicke im kleinen Gruppenplan einen Platz an, dann ein Sprite in der Liste, um dort ein anderes Sprite einzusetzen.
- Alle Sprites einer Gruppe sollten denselben Modus haben; in Multicolor bedeckt ein Pixel zwei Hires-Spalten, wie auf dem C64.
- **Aus** schaltet zurück auf einzelne Sprites. Die Gruppe wird mit dem Sprite-Projekt gespeichert.

## Spriteliste und Animation

Rechts stehen alle Sprites. **Hinzufügen**, **Duplizieren**, **Löschen** und **Verschieben** ändern die Liste; die Pfeiltasten, ` + "`Page Up`" + ` / ` + "`Page Down`" + ` oder ` + "`,`" + ` / ` + "`.`" + ` wählen das Sprite.

Links: eine **Vorschau** in 1× und 2× und die **Animation**: von Sprite, bis Sprite, Geschwindigkeit in Bildern pro Sekunde und **Ping-Pong** (vor und zurück). **Abspielen** (` + "`Leertaste`" + `) startet und stoppt sie.

## Aus einem Bild importieren

**Datei → Aus dem Bild oder einem Foto importieren …** übernimmt Sprites aus dem **Multicolor-Bild** oder aus einem **Bild mit 320 × 200 Pixeln**:

- Klicke oder ziehe im Bild, um den Rahmen zu setzen (er rastet am Sprite-Raster ein; die Pfeiltasten verschieben ihn pixelweise).
- **Spalten / Zeilen** übernehmen ein ganzes Raster von Sprites auf einmal, **Abstand** ist der Raum dazwischen.
- **Hires** oder **Multicolor**, der **Hintergrund** (transparent, A = die häufigste Farbe) und die gemeinsamen Multicolor-Farben: automatisch gefunden (die zwei Farben, die in den meisten Sprites vorkommen) oder beibehalten.
- **Ziel**: ab dem aktuellen Sprite ersetzen oder anhängen.

Tipp: Im Malprogramm zeigt **Ansicht → Sprite-Raster (24×21)** ein Raster von genau einem Multicolor-Sprite (12 × 21 Pixel). Zeichne deine Sprites im Raster und importiere sie hier als Raster.

## Dateien und Export

- **Speichern / Öffnen**: Sprite-Projekt (` + "`.c64sprites`" + `) mit allen Sprites, Farben, Animations-Einstellungen und der Gruppe.
- **Öffnen** liest auch Sprites aus anderen Programmen: **Spritemate** (` + "`.spm`" + `), **SpritePad** 1.x und 2.x (` + "`.spd`" + `, ` + "`.spr`" + `) und Rohdaten (` + "`.bin`" + `, ` + "`.raw`" + `, ` + "`.prg`" + `: 64 Bytes pro Sprite, das 64. Byte mit Multicolor-Flag und Farbe). Hintergrund, Multicolor 1 und 2, die Sprite-Farben und (Spritemate) die Vergrößerung werden übernommen. Speichern schreibt ein ` + "`.c64sprites`" + `-Projekt. Solche Dateien lassen sich auch auf das Fenster ziehen.
- **Datei → Sprites aus einer Datei hinzufügen**: hängt die Sprites einer dieser Dateien an die Bank an (bis zu 64 Sprites); die Farben der Bank bleiben.
- **Datei → Exportieren → ACME-Quelltext**: Quelltext für den Assembler **ACME**: Konstanten für Hintergrund, Multicolor 1 und 2 und die Animation, jedes Sprite als 21 Zeilen ` + "`!byte`" + ` (Hires gezeichnet mit ` + "`.`" + ` und ` + "`#`" + `), das 64. Byte mit Multicolor-Flag und Farbe (wie in SpritePad) und Tabellen mit Farben, Multicolor- und Vergrößerungs-Flags. ` + "`acme --cpu 6510 sprites.asm`" + ` schreibt ` + "`sprites.prg`" + `. Die Daten beginnen bei $2000; ändere ` + "`*`" + `, um sie woanders hinzulegen (ein Vielfaches von 64).
- **Datei → Exportieren → Rohdaten**: 64 Bytes pro Sprite. **PNG-Bogen**: alle Sprites als ein Bild.

## Tasten

= D L R B F | Stift, Linie, Rechteck, gefülltes Rechteck, Füllen
= 0 – 3 | Farbe: transparent, Spritefarbe, Multicolor 1, Multicolor 2
= C | Hires ↔ Multicolor
= X / Y | waagerecht / senkrecht spiegeln
= I | invertieren
= M / O / G | Spiegeln, Überlagerung, Raster
= Alt+Pfeile | Sprite verschieben
= ← → / Page Up / Page Down | voriges / nächstes Sprite
= Leertaste | Animation abspielen / anhalten
= Strg+C / Strg+V | Sprite kopieren / einfügen
= Strg+Z / Strg+Y | rückgängig / wiederherstellen
= Strg+S / Strg+O | speichern / öffnen

> Ideen aus **Spritemate** (Ingo Hinterding, MIT), **MagSpriteEd** (Magnar Harestad, MIT) und **Sprite Studio 64** (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Schrift-Editor", body: `
# Schrift-Editor

**Werkzeuge → Schrift-Editor …** öffnet einen Editor für **C64-Zeichensätze**: 256 Zeichen zu 8 × 8 Pixeln (2048 Bytes), in **Hires** oder **Multicolor**. Er beginnt mit der C64-Schrift; **Schrift-Editor schließen** bringt das Malprogramm zurück.

## Das Fenster

Der Editor sieht aus wie das Malprogramm: oben die **Menüleiste** (mit dem Hell/Dunkel-Schalter, dem Hilfeknopf und dem Schließen-Knopf), links und rechts **Abschnitte**, die sich mit einem Klick auf ihren Titel einklappen, ganz rechts die **Werkzeugsymbole** und unten die **Statusleiste**. Alle Befehle stehen in den Menüs, die häufigsten auch als Symbole und Knöpfe.

## Hires oder Multicolor

**Modus** links (oder ` + "`C`" + `) schaltet den ganzen Zeichensatz um. Die Bits bleiben, wie auf dem C64 – die Zeichen sehen danach anders aus.

- **Hires**: 8 × 8 Pixel in der Zeichenfarbe auf dem Hintergrund.
- **Multicolor**: 4 × 8 doppelt breite Pixel in vier Farben: Hintergrund ($D021, Bitpaar %00), **Multicolor 1** ($D022, %01), **Multicolor 2** ($D023, %10) und die **Zeichenfarbe** (%11, Farb-RAM). Die Zeichenfarbe kann nur 0–7 sein – auf dem C64 schaltet Bit 3 des Farb-RAMs ein Zeichen auf Multicolor.
- Rechts wählst du die Zeichenfarbe mit ` + "`0`" + ` – ` + "`3`" + ` (Hires: 0 und 1) und setzt ihre C64-Farbe mit der Palette.
- In Multicolor malt die linke Taste die gewählte Farbe, die rechte den Hintergrund. Drehen und Vergleich mit dem ROM gibt es nur für Hires.

## Zeichnen

- Werkzeuge: **Stift** (` + "`D`" + `), **Linie** (` + "`L`" + `), **Rechteck** (` + "`R`" + `), **Füllen** (` + "`F`" + `).
- Die **linke** Taste setzt Pixel – beginnt sie auf einem gesetzten Pixel, löscht sie. Die **rechte** Taste löscht. **Umschalt** zeichnet mit dem Stift eine gerade Linie.
- Wähle das Zeichen rechts oder mit den **Pfeiltasten**.
- **Kachelgröße** 1×1, 2×1, 1×2 oder 2×2 bearbeitet mehrere Zeichen als ein großes Zeichen. **Nachbarn**: das nächste Zeichen rechts (+1) und darunter (+16, wie im Raster). **Viertel**: rechts +64, darunter +128 – die klassische Anordnung von 2×2-Schriften.
- **Bearbeiten**: spiegeln, drehen (quadratische Kacheln), invertieren, verschieben (` + "`Alt+Pfeile`" + `), kopieren und einfügen, löschen und **Original** (zurück zum Zeichen aus dem C64-ROM).
- **Mit dem ROM vergleichen** (` + "`B`" + `) zeigt neue Pixel grün und entfernte rot.
- **Mehrere Zeichen**: Ziehe über das Zeichenraster rechts (oder ` + "`Umschalt`" + `+Klick), um ein **Rechteck aus Zeichen** zu wählen. Löschen, Invertieren, Spiegeln, Kopieren, Einfügen und Original wirken dann auf alle – zum Beispiel, um einen ganzen 2 × 2-Buchstaben auf einmal zu kopieren.
- **Inverse Hälfte** füllt die Zeichen 128–255 mit den invertierten Zeichen 0–127, wie im C64-ROM.
- **Referenz-ROM**: Groß- oder Kleinbuchstaben – benutzt von Original, Vergleich und dem Testtext.
- **Testtext**: das Feld anklicken und tippen; der Text wird in deiner Schrift gezeigt (als Kacheln, wenn eine Kachelgröße gewählt ist).
- Die Farben werden mit dem Projekt gespeichert und in den ACME-Quelltext geschrieben.

## Neu und Import

- **Datei → Neu …**: die C64-Schrift (Groß- oder Kleinbuchstaben) oder ein leerer Satz.
- **Datei → Zeichen importieren …** liest Zeichen aus dem **Multicolor-Bild**, einem **Bild mit 320 × 200 Pixeln** oder der **C64-Schrift** (Groß- oder Kleinbuchstaben). Das Bild wird in 8 × 8-Zellen geschnitten und zeilenweise gelesen: Wähle die **erste Zelle** (oder klicke sie an), die **Anzahl** und das **erste Zeichen**, das gefüllt wird. Hires: Jeder Pixel, der nicht die Hintergrundfarbe hat, wird ein gesetzter Pixel (Multicolor-Pixel zählen doppelt). **Multicolor**: Jedes Pixelpaar bekommt die nächste der vier Farben; **Farben suchen** nimmt die häufigsten Farben der Zellen (die Zeichenfarbe aus 0–7), **Farben behalten** benutzt die Farben des Satzes.

## Bild → Zeichen

**Bild → Zeichen …** (Menü Datei oder linker Abschnitt) macht aus einem ganzen **Bild mit 320 × 200** einen Zeichensatz plus eine **Bildschirmkarte 40 × 25** und die Zellfarben – so zeigen C64-Spiele und -Demos große Bilder mit Zeichen.

- **Ein Bild laden …** (PNG, BMP, JPG, GIF, skaliert auf 320 × 200) oder **Aktuelles Bild**.
- **Hires** oder **Multicolor**. **Hintergrund**, **$D022** und **$D023** werden automatisch gefunden (**Auto**) oder von dir gewählt; jede Zelle bekommt ihre beste Zeichenfarbe.
- Gleiche Zeichen werden **nur einmal** gespeichert. Braucht das Bild mehr als **Max. Zeichen** (höchstens 256), werden die ähnlichsten Zeichen zusammengelegt – eine Warnung sagt, wie viele nötig waren. **Ähnlich** legt auch Zeichen zusammen, die sich nur in wenigen Pixeln unterscheiden. Eine niedrigere Grenze lässt Platz für Textzeichen.
- **Bild anpassen**: automatischer Kontrast, Helligkeit, Kontrast, Sättigung, Farbton und Gamma. Ruhigere Bilder brauchen weniger Zeichen. Es gibt keine Rasterung – sie würde nur mehr Zeichen erzeugen.
- **Ergebnis / Original / Geteilt** vergleichen das Ergebnis mit dem Bild.
- **Als Zeichensatz verwenden** legt die Zeichen in den Editor; **Karte exportieren** (linker Abschnitt oder Menü Datei) speichert die Karte später.
- **ASM + PRG exportieren …** schreibt drei Dateien: ` + "`name.asm`" + ` (ein kleines Betrachterprogramm für ACME), ` + "`name_data.asm`" + ` (die Farben, die Karte, das Farb-RAM und den Zeichensatz als ` + "`!byte`" + `-Zeilen) und ` + "`name.prg`" + ` (startfertig auf dem C64 oder in VICE). ` + "`acme --cpu 6510 name.asm`" + ` baut dasselbe Programm.

## Dateien und Export

- **Speichern / Öffnen**: Schrift-Projekt (` + "`.c64font`" + `). **Öffnen** liest auch rohe Zeichensätze (` + "`.bin`" + `, ` + "`.64c`" + `, 2048 oder 4096 Bytes, mit oder ohne Ladeadresse).
- **Datei → Exportieren → ACME-Quelltext**: Quelltext für den Assembler **ACME**: alle 256 Zeichen als ` + "`!byte`" + `-Zeilen (Hires gezeichnet mit ` + "`.`" + ` und ` + "`#`" + `, Multicolor als Bitpaare), mit Kommentaren, dem Modus, allen Farben ($D021, $D022, $D023, dem Farb-RAM-Wert) und dem Wert für $D018. ` + "`acme --cpu 6510 font.asm`" + ` schreibt ` + "`font.prg`" + ` (Daten bei $3000, ein Vielfaches von $800).
- **Datei → Exportieren → Roher Zeichensatz**: die 2048 Bytes. **PNG**: alle Zeichen als 128 × 128 Pixel.
- **Datei → Exportieren → Bild der Zeichen** (auch im linken Abschnitt, immer verfügbar) speichert **alle 256 Zeichen** hintereinander, 40 pro Zeile, als Bild mit 320 × 200 – als **PNG** oder als C64-Bitmap (**Art Studio** .art für Hires, **Koala** .kla für Multicolor). Dann kannst du im Malprogramm mit deinen Zeichen malen.

## Tasten

= D L R F | Stift, Linie, Rechteck, Füllen
= Pfeile | Zeichen wählen
= Alt+Pfeile | Kachel verschieben
= X / Y / T | spiegeln / drehen
= I | invertieren
= B | mit dem ROM vergleichen
= G | Raster
= Del | löschen
= Strg+C / Strg+V | kopieren / einfügen
= Strg+Z / Strg+Y | rückgängig / wiederherstellen
= Strg+S / Strg+O | speichern / öffnen

> Ideen aus **KANJI** (AMID64, MIT) und dem **C64 BDF font editor** (garymeg, MIT). Die Startschrift ist das originale Zeichen-ROM des C64 © Commodore.
`},
	{id: "cycling", title: "Color Cycling", body: `
# Color Cycling

**Werkzeuge → Color Cycling …** erweckt Teile eines Multicolor-Bildes zum Leben: Wasser fließt, Fackeln flackern, Neon leuchtet. Die Idee stammt aus Deluxe Paint auf dem Amiga: Die Farben einer Kette werden reihum weitergeschaltet. Der C64 hat keine Palette, die man umschreiben könnte – deshalb ändert das Programm die Farbwerte direkt im **Bildschirmspeicher und Farb-RAM**. Die Bitmap wird nie angefasst, das kostet sehr wenig Rechenzeit. Das Fenster füllt das ganze Programmfenster; **Color Cycling schließen** bringt das Malprogramm zurück.

## Der Ablauf

- **Das Bild übernehmen**: Das Fenster beginnt mit dem Multicolor-Bild des Malprogramms. **Datei → Koala-Bild laden** öffnet eine .kla-Datei; **Das Bild des Malprogramms übernehmen** holt das Bild später erneut (die Bereiche bleiben).
- **Einen Bereich anlegen** (**Neuer Bereich** oder **Neuer Bereich aus einer Vorgabe**) und mit den Werkzeugen rechts die Fläche markieren, die sich bewegen soll.
- **Die Farbkette** oder die Schritte, die Geschwindigkeit und die Richtung einstellen – die Vorschau spielt es sofort ab (**Leertaste**).
- **Die Analyse prüfen**: Zellen mit Problemen werden markiert; **Reparieren** löst sie meistens.
- Ein startfertiges **C64-Programm (.prg)** oder einen **ACME-Quelltext (.asm)** **exportieren**.

## Werkzeuge für die Maske

= Lasso | um eine Fläche herumzeichnen; ein Klick markiert einen Pixel
= Rechteck | ein Rechteck ziehen
= Zauberstab | Klick: die Fläche der animierten Farben (oder einer Farbe)
= Zellen | ganze 4 × 8-Zellen markieren – die sauberste Wahl, weil der C64 Farben pro Zelle verwaltet
= Maskenpinsel | die Maske malen (Größe 1 = genau ein Pixel)
= Radierer | die Maske löschen; **Pinsel markiert ganze Zellen** entfernt ganze Zellen

Halte ` + "`Alt`" + `, um von der Maske abzuziehen. **Aufräumen** entfernt kleine Inseln und fast leere Zellen, **An Zellen ausrichten** rundet die Fläche auf ganze Zellen (Zellen, die mindestens zur Hälfte markiert sind, werden voll). **Erweitern** fügt die Pixel hinzu, die sich ohnehin bewegen würden – ideal für Wasser.

## Bereiche

Bis zu 8 Bereiche laufen unabhängig voneinander, zum Beispiel einer für Wasser und einer für Feuer. Jeder hat seinen eigenen Modus, seine Farben und seine Geschwindigkeit; der Schalter schaltet einen Bereich ein oder aus.

- **Farbkette** – die Farben laufen im Kreis durch eine Kette: Wasser, Wellen, Feuer, Neon. Ein Klick auf eine Palettenfarbe fügt sie hinzu, ein Klick auf eine Kettenfarbe entfernt sie. Nur Pixel im Bereich, deren Farbe in der Kette ist, bewegen sich; ein grauer Fels im Wasserfall bleibt grau.
- **Schritte** – feste Zustände nacheinander, jeder mit eigener Dauer in Frames: Blinken, Flackern, Lauflicht, Blaulicht, Ampel, Neonröhre … Für jede animierte Farbe stellst du die Farbe jedes Schritts ein.
- **Geschwindigkeit** (Frames pro Schritt, 50 Frames = 1 Sekunde bei PAL), **Richtung**: vorwärts, rückwärts, Ping-Pong oder **Flackern (Feuer)**.
- **Versätze**: Pro Zellzeile oder Zellspalte beginnt die Kette einen Schritt später – Wellen und fallendes Wasser; **Schlieren** geben jeder Zellspalte einen zufälligen Versatz (die **Zufallszahl** wählt eine andere Anordnung). **Startversatz** verschiebt die Phase, so können zwei Bereiche abwechselnd blinken.
- **Vorgaben** in Gruppen – Wasser, Feuer, Licht, Bunt – setzen Kette, Geschwindigkeit und Versätze mit einem Klick.

## Analyse und Reparatur

Jede Zelle kann nur die Farben ihrer eigenen Plätze ändern. Die Analyse zeigt, wenn das nicht reicht:

- **Pixel außerhalb würden sich mitbewegen** – ein Platz hat Pixel innerhalb und außerhalb des Bereichs. **Reparieren** verschiebt die Pixel außerhalb auf einen freien Platz mit derselben Farbe.
- **Hintergrundfarbe im Bereich** – $D021 gilt für den ganzen Bildschirm; Reparieren verschiebt die Pixel auf einen freien lokalen Platz.
- **Platz von zwei Bereichen benutzt** – der obere Bereich in der Liste gewinnt; ändere die Masken.

**Erzwingen** macht in vollen Zellen einen Platz frei; ein paar Pixel bekommen dann eine ähnliche Zellfarbe. Nach einer Reparatur haben sich die Zellfarben geändert: **Das Bild ins Malprogramm übernehmen** übernimmt es (dort rückgängig mit Strg+Z).

## Export und Projekte

- **C64-Programm (.prg)** – läuft mit PAL (50 Hz) oder NTSC (60 Hz); **Bilddaten packen (CCPack)** macht die Datei kleiner. Die Statuszeile zeigt die gemessene **Rasterzeit** des Cycling-Codes.
- **ACME-Quelltext (.asm)** – dasselbe Programm als kommentierter Quelltext.
- **Projekte (.d64cc)** behalten das Bild und alle Bereiche; sie passen zur App C64 Color Cycling.

> Eine Portierung von **C64 Color Cycling** von IT-Dummköpfen in C64 DPainter.
`},
	{id: "flipperj", title: "FlipperJ: FLI-Umwandler", body: `
# FlipperJ: FLI-Umwandler

**Werkzeuge → FlipperJ: FLI-Umwandler …** macht aus jedem Bild ein **FLI-, AFLI-, IFLI-, NUFLI-, MUFLI- oder MUIFLI-Bild** für den C64 und schreibt es als startbares **C64-Programm (.prg)**, als **ACME-Quelltext (.asm)** und als Roh- oder Editor-Dateien. Jede Änderung ist sofort in der Vorschau zu sehen. Das Fenster füllt das ganze Programmfenster; **FlipperJ schließen** bringt das Malprogramm zurück.

FlipperJ stammt von **nanzee73** (github.com/nanzee73/FlipperJ). C64 DPainter enthält eine Portierung davon: der Umwandler liefert genau dieselben C64-Daten wie das Original.

## Schnellstart

- **Bild öffnen**: **Datei → Bild öffnen** (` + "`Strg+O`" + `), die Schaltfläche **Öffnen …** oder eine Datei auf das Fenster ziehen. **Malbild** nimmt das Bild des Malprogramms.
- Bilder, die nicht 320×200 (oder 160×200) groß sind, öffnen zuerst **Zuschneiden & Skalieren**: den gewünschten Ausschnitt wählen und **OK** drücken.
- Links den **Modus** wählen. Mit eingeschalteter **Live-Vorschau** erscheint das Ergebnis nach jeder Änderung.
- Dithering und die Regler unter Vorbereiten ausprobieren, bis das Ergebnis gefällt.
- **Umwandeln & speichern** (` + "`Strg+Enter`" + `) drücken: .prg, .asm und – wenn eingeschaltet – die Rohdaten werden nebeneinander geschrieben.
- Auf dem C64 oder in VICE: LOAD"NAME",8 und RUN (oder SYS 2061).

## Die Modi

= FLI (Multicolor) | 160×200 doppelt breite Pixel. Pro 4×8-Zelle: eine Farbe aus dem Farb-RAM, zwei Farben pro Zelle und Pixelzeile, eine Hintergrundfarbe für das ganze Bild.
= AFLI (Hires-FLI) | 320×200, zwei Farben pro 8×1-Zelle.
= IFLI (Multicolor-Interlace) | zwei FLI-Bilder im Wechsel, das zweite um einen Pixel verschoben: das Auge mischt mehr Farben und feinere Details; es flimmert leicht.
= NUFLI (Hires + Sprites) | Hires-FLI (zwei Farben pro 8×2-Zelle) über sechs doppelt breiten Sprites, die pro 48-Pixel-Streifen und Zeilenpaar eine dritte Farbe hinzufügen; sogar der FLI-Fehler-Bereich bekommt Farben von zwei weiteren Sprites.
= MUFLI (Hires + Sprites) | wie NUFLI, aber die Sprites können pro Zeilenpaar Multicolor sein; der FLI-Fehler-Bereich bleibt schwarz.
= MUIFLI (MUFLI-Interlace) | zwei MUFLI-Bilder im Wechsel für mehr Farben.

**Der FLI-Fehler:** Auf einem echten C64 können die drei linken Zeichenspalten jeder FLI-Zeile die Farben des Bildes nicht zeigen. Der Umwandler weiß das und nutzt dort nur die Hintergrundfarbe; **FLI-Fehler zeigen** stellt diese Spalten so dar wie der C64. Die Zeilen 197–199 wiederholen die Farben von Zeile 196 (dort sind keine Badlines möglich).

NUFLI, MUFLI und MUIFLI werden immer als Dateien des **NUFLI Editor (.nuf)**, **MUFLI Editor (.muf)** und **MUIFLI Editor (.mui)** geschrieben. NUFLI und MUFLI bekommen zusätzlich eine startbare .prg mit dem eigenen Anzeigeprogramm von FlipperJ; für MUIFLI gibt es noch keins. Die Vorschau zeigt genau, was das Anzeigeprogramm zeigt.

## Bilder öffnen

PNG, JPEG, GIF und BMP sowie C64-Bilder: Koala, Art Studio, Advanced Art Studio, Drazpaint, Drazlace, FLI, FLI Designer, FLI Graph, FLI Editor, AFLI, Gunpaint, Funpaint, NUFLI, MUFLI, MUIFLI und die Rohdateien von FlipperJ. C64-Bilder werden mit der **Quellpalette** gezeichnet; Interlace-Bilder werden so gemischt, wie das Auge sie sieht.

## Zuschneiden & Skalieren

**Zuschneiden & Skalieren …** (` + "`Strg+K`" + `):

- **Rahmen**: innen ziehen verschiebt ihn, am Eckgriff ziehen ändert die Größe, außerhalb ziehen zieht einen neuen Rahmen auf. X, Y, Breite und Höhe stellen ihn genau ein; **Ganzes Bild** und **Größter mittiger Ausschnitt** sind Abkürzungen.
- **Bildformat**: C64 PAL (etwa 1,50:1) passt zu einem PAL-Monitor, Quadratische Pixel (1,60:1) lässt das Bild wie am PC, NTSC (etwa 1,20:1), Frei = keine Vorgabe. **Rahmen an das Bildformat binden** hält den Rahmen in dieser Form.
- **Skalierung**: Strecken füllt 320×200 und kann verzerren, Einpassen (mit Rand) behält den ganzen Rahmen und fügt Ränder in der **Randfarbe** hinzu, Füllen (beschneiden) füllt den Bildschirm und schneidet Überstehendes ab, 1:1 nimmt genau 320×200 Pixel ohne Skalierung.
- **Filter**: Flächenmittel (weich) ist am besten für Fotos, Nächster Nachbar behält harte Pixelkanten (Pixel-Art).

**Ausschnitt in der Vorschau wählen**: Rechtsklick in die linke Vorschau (oder ` + "`Strg+R`" + `) wählt einen anderen Teil des Originals direkt dort: Mausrad = Größe, Ziehen = Verschieben, Rechtsklick oder Enter = Übernehmen, Esc = Abbrechen.

## Quellpalette und Farbvergleich

Die **Quellpalette** sagt dem Umwandler, welche RGB-Farben die 16 C64-Farben haben, wenn er sie mit deinem Bild vergleicht. **Eigene Palette …** ändert einzelne Farben, lädt .vpl-, .gpl- oder Hex-Dateien und speichert .vpl-Dateien.

= YUV | Helligkeit getrennt von der Farbe, wie beim Fernseher (Voreinstellung). **Gewicht U** und **Gewicht V** legen fest, wie stark die Farbunterschiede im Vergleich zur Helligkeit zählen – kleinere Werte machen die Helligkeit wichtiger.
= RGB | RGB-Abstand, gewichtet danach, wie hell jeder Kanal wirkt.
= HSL | Farbton, Sättigung und Helligkeit.

**Helligkeitsstufen beachten** bestraft zusätzlich zu helle oder zu dunkle Farben: Verläufe und Gesichter behalten die richtige Reihenfolge der Helligkeit.

## Vorbereiten

Diese Regler ändern das Bild vor der Umwandlung (siehe Ansicht **Vorbereitet**): **Kontrast** und **Helligkeit** (−100 bis 100), **Gamma %** (unter 100 = hellere Mitteltöne) und **Sättigung %** (0 = grau). Der C64 hat wenige dunkle und wenige satte Farben, deshalb hilft oft etwas mehr Kontrast und Sättigung.

Jede Gruppe hat eine Schaltfläche **Voreinstellung**. Auf den Reglern zeigt eine kleine Marke den voreingestellten Wert, der Knopf rastet dort ein, und ein Doppelklick stellt ihn zurück.

## Dithering und Farbwahl

- **Dithering**: Keins = glatte Flächen. Floyd-Steinberg, Atkinson, Jarvis-Judice-Ninke, Stucki und Sierra Lite verteilen den Fehler auf die Nachbarn (natürlich, körnig). Bayer 2×2/4×4/8×8 nutzen ein festes Muster (regelmäßig, Retro-Look).
- **Stärke %**: wie viel Fehler verteilt wird.
- **Ausbluten**: an = der Fehler darf in die Nachbarzellen laufen (weicher); aus = jede Zelle wird für sich gedithert (sauberere Zellkanten).
- **Schlangenlinie**: jede zweite Zeile von rechts nach links – vermeidet schräge „Wurm“-Muster.
- **Durchgänge**: nach dem ersten Lauf werden die Farben jeder Zelle aus dem, was das Dithering wollte, neu gewählt; der beste Lauf bleibt. Mehr = besser, aber langsamer.
- **Hintergrund**: die eine Farbe, die alle Zellen teilen; Auto wählt die beste.

## Zielpalette und Vorschauen

Die **Zielpalette** dient nur der Anzeige des Ergebnisses – wähle die, die wie dein Monitor oder Emulator aussieht; die C64-Daten bleiben gleich. **PAL-Pixelformat** zeigt die Bilder etwas schmaler, wie auf einem PAL-Monitor.

Links: **Original** oder **Vorbereitet** (zugeschnitten und vorbereitet). Rechts: **Ergebnis** oder **Fehlerkarte** (hell = großer Unterschied). Mausrad = Zoom, Ziehen = Verschieben, Doppelklick = Einpassen; die Schaltflächen −, +, Alles und 4× tun dasselbe. **Koppeln** zoomt und verschiebt beide Vorschauen zusammen, das **Raster** zeigt beim Vergrößern Pixel- und 8×8-Zellenlinien. Die Statuszeile zeigt die Position und die C64-Farbe unter der Maus.

## Ausgabe

**Umwandeln & speichern** schreibt in den Ordner der Ausgabedatei (**Ausgabedatei …**; sonst neben das Bild):

= Startbare .prg | das Bild und sein Anzeigeprogramm in einer Datei, Start mit RUN oder SYS 2061.
= ACME-Quelltext (.asm) | dasselbe Programm als Quelltext für den ACME-Cross-Assembler: ` + "`acme -f cbm -o name.prg name.asm`" + ` ergibt genau dieselbe .prg. Kommentare erklären das Anzeigeprogramm.
= Rohdaten | pro Bild (IFLI: _a und _b) NAME_bitmap.bin (8000 Bytes), NAME_screens.bin (8 × 1024 Bytes, Bildzeile y nutzt Screen y AND 7), NAME_colorram.bin (1000 Bytes, Multicolor) und NAME_bg.bin (1 Byte), dazu eine Gesamtdatei NAME.fli / .afl / .ifl mit Ladeadresse $3C00.

Speicheraufteilung der .prg: $0801 BASIC-Zeile, $0900–$0BFF Tabellen und Anzeigeprogramm, $3C00–$3FE7 Farb-RAM-Daten, $4000–$5FFF acht Screens, $6000–$7F3F Bitmap, IFLI: Bild B ab $8000 (beim Start nach $C000 kopiert).

**Datei → Exportieren** speichert jede Art einzeln: .prg, ACME-Quelltext, Rohdaten oder Editor-Datei, das Ergebnis, die Fehlerkarte oder das vorbereitete Bild als PNG.

## Projekte

Ein Projekt hält das Bild mit allen Einstellungen zusammen. **Projekt speichern** (` + "`Strg+S`" + `) legt einen Ordner mit dem Namen des Bildes in **Dokumente/FlipperJ/Projects** an – derselbe Ort und dasselbe Format wie bei FlipperJ selbst, Projekte lassen sich also in beiden Programmen öffnen. Darin liegen die Projektdatei (name.flipperj), **import/** mit einer Kopie des Bildes und **export/** mit allen Ergebnissen (.prg, .asm, Roh- oder Editor-Dateien, PNG), die bei jedem Speichern neu geschrieben werden. **Projekt öffnen**, **Zuletzt geöffnet**, **Projekt speichern unter …**, **Projekt schließen** und **Neues Projekt** stehen im Menü Datei; solange es ungespeicherte Änderungen gibt, zeigt der Titel •.

**Rückgängig** (` + "`Strg+Z`" + `) und **Wiederholen** (` + "`Strg+Y`" + `) nehmen Änderungen der Einstellungen und des Ausschnitts zurück – bis zu 100 Schritte; das Menü nennt die Einstellung. Ein Reglerzug zählt als ein Schritt.

**Datei → Einstellungen …**: Live-Vorschau, Raster, gekoppelte Vorschauen, PAL-Format, welche Ausgaben neue Projekte schreiben und der Ausgabeordner für neue Bilder.

## FLI-Testbild für VICE

**Hilfe → FLI-Testbild für VICE …** schreibt ein Testprogramm, seinen ACME-Quelltext und ein PNG, wie der Bildschirm aussehen muss. Starte es in VICE (PAL) oder auf einem echten C64 und vergleiche: die drei linken Spalten sind in Zeile 0 schwarz und darunter hellgrau, der Farbbalken hat in jeder Zeile eine eigene Farbe ohne Lücken.

## Kommandozeile

Der Umwandler läuft auch ohne Fenster: ` + "`c64dpainter --flipperj [Optionen] bild.png out.prg`" + ` schreibt out.prg und out.asm (NUFLI/MUFLI/MUIFLI auch die Editor-Datei). Die Optionen sind die von FlipperJ: --mode, --palette, --space, --weight-u, --weight-v, --luma, --dither, --strength, --no-bleeding, --serpentine, --no-fli-bug, --passes, --bg, --brightness, --contrast, --gamma, --saturation, --scale, --raw, --no-prg, --no-asm und --preview DATEI.png; ` + "`--help`" + ` zeigt alle. ` + "`c64dpainter --flipperj --test-picture out.prg`" + ` schreibt das FLI-Testbild.

## Tipps

- Beginne mit **YUV**, **Floyd-Steinberg** bei 60–80 % und zwei Durchgängen.
- Gesichter und Himmel: **Helligkeitsstufen beachten** einschalten, den Kontrast etwas erhöhen.
- Pixel-Art: **Nächster Nachbar** und **Dithering Keins**.
- Unruhige Muster werden mit weniger Stärke oder **Bayer 4×4** ruhiger.

## Lizenz und Dank

FlipperJ und C64GfxLib von **nanzee73** stehen unter der **PolyForm Noncommercial License 1.0.0** (polyformproject.org/licenses/noncommercial/1.0.0); die Lizenztexte liegen dem Programm bei (Ordner Licenses).

Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/FlipperJ)

Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/C64GfxLib)

Für eine kommerzielle Nutzung ist die Erlaubnis von nanzee73 nötig. **Ein großes Dankeschön an nanzee73** für FlipperJ und C64GfxLib, für die viele Arbeit darin und dafür, dass sie frei verfügbar sind!

-> about | Über C64 DPainter
`},
	{id: "mufflon", title: "Mufflon: NUFLI/MUIFLI-Umwandler", body: `
# Mufflon: NUFLI/MUIFLI-Umwandler

**Werkzeuge → Mufflon: NUFLI/MUIFLI-Umwandler …** ist **Mufflon 3.0**, der hochwertige NUFLI- und MUIFLI-Umwandler der C64-Szene von Bitbreaker, Crossbow und DeeKay, eingebaut in C64 DPainter. Er liefert dieselben Dateien wie das Originalprogramm und schreibt jedes Bild als Datei des **NUFLI Editors (.nuf)** oder **MUIFLI Editors (.mui)**, als startbares **C64-Programm (.prg)** und als **ACME-Quelltext (.asm)**. Das Fenster füllt das ganze Programmfenster; **Mufflon schließen** bringt das Malprogramm zurück.

## Die zwei Modi

- **NUFLI** – Hires-FLI über x-gedehnten Sprites: Jeder 8×2-Block hat zwei Farben, die Sprites bringen je 48-Pixel-Streifen eine dritte Farbe, und mit **FLI-Bug-Bereich füllen** bekommen sogar die linken 24 Pixel Farben. Ein Bild, kein Flimmern.
- **MUIFLI** – zwei Hires-FLI-Bilder über Sprites, in jedem Frame abwechselnd gezeigt. Das Auge mischt die Farben beider (Interlace), so gibt es viel mehr Farben; der Umwandler hält das Flimmern gering.

Die Reiter **NUFLI** und **MUIFLI** oben im linken Bereich wechseln zwischen ihnen; jeder Reiter behält seine eigenen Einstellungen, wie im Originalprogramm.

## Bild

**Öffnen …** (` + "`Strg+O`" + `) oder eine Datei auf das Fenster ziehen: jedes PC-Bild (PNG, JPEG, GIF, BMP), jedes C64-Bild oder ein Interlace-Bild, das Mufflon selbst liest – **Gunpaint** (.gun), **Funpaint** (.fun, .fp2) und **Drazlace** (.drl). **Malbild** nimmt das Bild des Malprogramms.

Wie die Original-GUI streckt Mufflon Bilder anderer Größe mit „nächster Nachbar“ auf 320×200. **Zuschneiden …** (` + "`Strg+K`" + `) wählt stattdessen den Bildausschnitt und die Skalierung.

Bei Interlace-Bildern entscheidet **Interlace-Eingabe verarbeiten**, wie aus den zwei Bildern eines wird: **Gerastert** (abwechselnde Pixelspalten, am besten für NUFLI) oder **Gemischt**. Ihre Quellpalette ist die Zielpalette, und sie werden nicht vorbereitet.

## Paletten

**Quellpalette** ist die Palette, mit der das Bild gemacht wurde, **Zielpalette** die Palette, mit der der Umwandler die C64-Farben vergleicht und die das Ergebnis zeigt: **Pepto**, **DeeKay**, **PALette**, **Colodore** und **Custom** (die Paletten von Mufflon 3.0).

## Vorbereiten

Ein Foto oder ein Gemälde mit vielen Farben muss erst an Farben angepasst werden, die der C64 zeigen kann. **Vorbereiten** einschalten und den Modus wählen: **RGB** oder **YUV** (nächste Farben; YUV mit den Gewichten U und V) oder **HSL** (wählt nach dem Farbton einen von sieben C64-Farbverläufen). **Dithering** verteilt den Fehler nach Floyd-Steinberg, **Helligkeitsstufen beachten** hält die Helligkeitsstufen des C64 ein. **Kontrast**, **Helligkeit**, **Gamma** und **Sättigung** wirken vorher.

Die obere Vorschau zeigt nach jeder Änderung sofort das **vorbereitete** Bild; **Original** zeigt das Bild, wie es geladen wurde.

## NUFLI-Einstellungen

- **FLI-Bug-Bereich füllen** – die zusätzlichen Sprites decken auch die linken 24 Pixel ab. Sehr empfohlen.
- **FLI-Bug in mehreren Durchgängen (langsam)** – probiert dort alle Reihenfolgen der Spritefarben aus.
- **Nicht für Sprites verwenden** – die Sprites bekommen nie diese Farbe.
- **Entblocken (sehr langsam)** – verteilt den Fehler beim Wählen zwischen benachbarten Pixeln.

## MUIFLI-Einstellungen

- **Verschiedene Vordergrundfarben / Hintergrundfarben / Sprites** – die zwei Bilder dürfen verschiedene Farben haben. Das verlängert die Rechenzeit und erhöht das Flimmern, verringert aber Fehler.
- **FLI-Bug-Farbe** – die Farbe der linken 24 Pixel.
- **Entflimmern** – sortiert die Pixel-Kombinationen der zwei Bilder so, dass das Bild weniger flimmert.
- **Spritefarben durchprobieren (Brute Force)** – probiert alle Spritefarben: langsam, aber besser.

## Umwandeln & speichern

**Umwandeln & speichern** (` + "`Strg+Enter`" + `) wandelt das Bild um und schreibt die Dateien neben das Bild (oder in den mit **Ausgabedatei …** gewählten Ordner). Das Umwandeln dauert von einigen Sekunden bis zu vielen Minuten (mehrere Durchgänge, Entblocken); der Fortschrittsbalken zeigt, wie weit es ist, und der Knopf wird zu **Abbrechen**.

- **name.nuf / name.mui** – wird immer geschrieben. Der NUFLI Editor und der MUIFLI Editor öffnen sie; auf dem C64 startet sie mit ` + "`SYS 12288`" + `, weil Mufflon in jede Datei einen Anzeiger legt.
- **name.prg** – dasselbe Bild mit einer BASIC-Zeile davor: LOAD und RUN.
- **name.asm** – ACME-Quelltext; ` + "`acme -f cbm -o name.prg name.asm`" + ` ergibt genau das .prg.

Die untere Vorschau zeigt das **Ergebnis**, die **Fehlerkarte** (rot: wo der C64 das Bild nicht genau zeigen kann) und bei MUIFLI die **Flimmerkarte**. Der Gesamtfehler und die Zahl der fehlerhaften Pixel stehen unter dem Knopf. **Exportieren** speichert jede Datei und Karte einzeln, und **Befehlszeile …** zeigt dieselbe Umwandlung als Befehl.

## Ansicht

Das Mausrad zoomt, Ziehen verschiebt das Bild, ein Doppelklick passt es ein. **Koppeln** in der Werkzeugspalte zoomt und verschiebt beide Vorschauen gemeinsam; **4×** zeigt 4 Bildschirmpixel je C64-Pixel. Rückgängig und Wiederholen (` + "`Strg+Z`" + `, ` + "`Strg+Y`" + `) umfassen alle Einstellungen.

## Befehlszeile

Mufflon läuft auch ohne Fenster, mit den Optionen des originalen mufflon3: ` + "`c64dpainter --mufflon --otype nufli --solid -p --flibug bild.png -o out.nuf`" + ` schreibt out.nuf, out.prg, out.asm sowie out_result.bmp, out_errormap.bmp (MUIFLI auch out_flickermap.bmp). --no-prg, --no-asm und --no-maps lassen Dateien weg; ` + "`--help`" + ` zeigt alle Optionen.

## Lizenz und Dank

Mufflon v2.0 (c) 2008-2014 von Crest & Metalvotze: **Bitbreaker/Metalvotze** (Tobias Bindhammer, Code des Umwandlers), **Crossbow/Crest** (Roland Tögel, NUFLI- und MUIFLI-Formate und Editoren) und **DeeKay/Crest** (Daniel Kottmair, Idee, Strategien, GUI-Entwurf, Readme). GUI (c) 2010 **enthusi/Onslaught** (Martin Wendt); **Mr.SID/HVSC** (MacOS-X-GUI); **A Life in Hell** (Windows-EXE). Version 3.0 2023 geändert von **daddlerTL** (Tobias Laßmann: Paletten PALette, Colodore und eigene, Fehlerbehebung).

Mufflon ist frei nutzbar unter einer Lizenz im zlib-Stil; der Lizenztext liegt dem Programm bei (Ordner Licenses). **Dies ist eine veränderte Version:** Der Umwandler wurde nach Go portiert (er liefert dieselben Dateien wie das Original), das Fenster wurde nach der Original-GUI neu gebaut, und .prg und ACME-Quelltext sind neu. Der Quelltext der veränderten Version ist Teil des Quelltexts von C64 DPainter.

**Ein großes Dankeschön** an Bitbreaker, Crossbow, DeeKay, enthusi, Mr.SID, A Life in Hell und daddlerTL für Mufflon und dafür, dass es frei nutzbar ist!

-> flipperj | FlipperJ: FLI-Umwandler
-> about | Über C64 DPainter
`},
	{id: "mapeditor", title: "Map-Editoren (Hires und MC)", body: `
# Map-Editor-Hires und Map-Editor-MC

**Werkzeuge → Map-Editor-Hires …** und **Werkzeuge → Map-Editor-MC …** erstellen Karten aus Zeichen für Spiele und Demos: einen Zeichensatz (eine Farbe pro Zeichen), **Blöcke** (Tiles) aus Zeichen und eine große **Karte**. Beide Editoren arbeiten gleich; **Map-Editor-MC** macht Multicolor-Karten (siehe unten). Jeder Editor behält sein eigenes Projekt. **Map-Editor schließen** bringt das Malprogramm zurück.

- **Zeichen (links oben):** der Pixel-Editor des Zeichens: die linke Taste malt, die rechte löscht; die Knöpfe daneben spiegeln, drehen (nur Hires), invertieren und verschieben das Zeichen (rundherum); **Kopieren** / **Einfügen** übertragen Pixel und Farbe auf ein anderes Zeichen. Jede Änderung ist sofort überall auf der Karte zu sehen.
- **Zeichensatz (links):** Klick auf ein Zeichen = damit malen; darüber seine Farbe (sie gilt für dieses Zeichen überall auf der Karte). **Laden …** nimmt einen mit C64 DPainter erstellten Zeichensatz (.c64font), die Zeichen eines CharPad-Projekts oder einen C64-Zeichensatz (.64c, .bin, .chr); **C64-Satz** setzt den Großbuchstaben-Satz des C64 ein. Wie bei CharPad Pro kann ein Projekt mehr als 256 Zeichen haben (**Zeichen**, in Seiten zu 256; ◂ ▸ blättert); ein C64-Bildschirm zeigt davon 256 auf einmal.
- **Karte (Mitte):** gemalt wird mit den Werkzeugen rechts: Zeichen (1), Block (2), Radierer (3), Rechteck (4), Füllen (5), Pipette (6), Auswahl (7), Ansicht verschieben (8). Das Mausrad scrollt (Shift: quer, Strg: Zoom), die mittlere Taste oder Leertaste mit linker Taste verschiebt die Karte, Pfeiltasten bewegen um ein Zeichen (Shift: um einen Bildschirm). Die gelben Linien zeigen die C64-Bildschirme (40 × 25 Zeichen).
- **Blöcke (rechts):** alle Blöcke sind gleich groß (1 × 1 bis 16 × 16 Zeichen). **Neuer Block** legt einen leeren an, **Aus Auswahl** (Strg+B) macht Blöcke aus einer Auswahl auf der Karte. Klick auf einen Block = ihn stempeln; im Blockeditor darunter setzt ein Klick das Zeichen in den Block. **Blöcke am Blockraster einrasten** lässt Blöcke am Raster einrasten; ausgeschaltet gehen Blöcke überall hin.
- **Auswahl:** Strg+C kopiert, Strg+X schneidet aus, Strg+V fügt ein (Klick setzt), Entf löscht.
- **Karte:** Größe in Zeichen und das **Leerzeichen** (Radierer, neue Zeilen, Auffüllen).
- **Block-Name und Flags:** im Blockeditor bekommt jeder Block einen Namen und 8 Flag-Bits (z. B. fest, tödlich, Leiter – was sie bedeuten, bestimmt dein Spiel). Sie werden in CharPad 9 gespeichert und im ACME-Quelltext exportiert.
- **Ereignisse (9):** eine eigene Ebene mit einem Byte pro Kartenzelle für Gegner, Türen, Auslöser … Rechts die Nummer (1–255) wählen und in die Karte klicken; die rechte Taste löscht. **Ereignisse zeigen** blendet die Ebene über der Karte ein. Exportiert wird sie als **Ereignis-Ebene (.bin)** und im ACME-Quelltext.
- **Animierte Zeichen:** unter **Animation** werden ein Zeichen und die folgenden zu einer Animation (**Bilder**) mit einem **Tempo** in 1/50 s. Die Karte zeigt die Animation (Ansicht → Zeichen animieren), und der C64-Betrachter animiert auch.

## Multicolor (Map-Editor-MC)

In Multicolor zeigt jedes Zeichen mit Farbe 8–15 Pixelpaare in vier Farben: **Hintergrund** ($D021), **Multicolor 1** ($D022), **Multicolor 2** ($D023) und die Farbe des Zeichens (0–7, aus dem Farb-RAM). Zeichen mit Farbe 0–7 bleiben Hires (**Multicolor-Zeichen** aus). Im Pixel-Editor wählst du den Stift (HG, MC1, MC2, Zeichen) für die linke Taste; die rechte malt Hintergrund. Hires-Projekte, die im Map-Editor-MC geöffnet werden, kommen in den Map-Editor-Hires und umgekehrt. **Bild → Karte** nimmt im Map-Editor-MC Multicolor-Bilder (Koala, Advanced Art Studio …): die zwei Farben, die in den meisten Zellen vorkommen, werden MC1 und MC2.

## Flags, Level-Tester und scrollender Betrachter

- **Flags der Zeichen:** unter **Flags (Kollision)** hat jedes Zeichen 8 Flag-Bits (in CharPad sind die unteren 4 Bits das „Material“). **Block-Flags → Zeichen** gibt jedem Zeichen die Flags der Blöcke, in denen es vorkommt. Ansicht → **Kollisions-Flags zeigen** färbt die Karte: fest grau, tödlich rot, Leiter gelb, Ziel grün.
- **Level-Tester** (rechte Leiste, der Augen-Knopf oder Ansicht → Level spielen): ein Kreis läuft durch die Karte. **Jump & Run**: Schwerkraft, Feuer (am PC Strg oder Enter) springt, auf Leitern hoch und runter; **Draufsicht**: 8 Richtungen. Welches Flag-Bit fest, tödlich, Leiter und Ziel bedeutet, stellst du dort ein, ebenso Tempo und Sprunghöhe. Auf einem tödlichen Zeichen blinkt der Kreis rot und beginnt von vorn; am Ziel blinkt er grün. Er startet bei **Ereignis 1** (sonst an der ersten freien Stelle). Mit bis zu 256 verschiedenen Zeichen auf der Karte scrollt die Karte mit dem Kreis; mit mehr wechselt der Bildschirm, wenn der Kreis ihn verlässt. Export → **Level-Tester (.prg)** macht daraus ein C64-Programm.
- **Scrollender Betrachter:** der Joystick in Port 2 scrollt die Karte pixelweise in 8 Richtungen (Tempo 1, 2 oder 4 Pixel pro Bild; 38 × 24 Zeichen sind sichtbar). Er braucht einen Zeichensatz: höchstens 256 verschiedene Zeichen auf der Karte. Export → **Scrollender Betrachter (.prg)**.

**Extras-Datei:** Ereignisse, Animationen, Block-Namen und Flags werden zusätzlich neben der .ctm als „name.ctm.extras" gespeichert (CharPad hat keinen Platz für Ereignisse und Animationen); beim Öffnen des Projekts wird sie wieder gelesen.

**CharPad:** **CharPad-Projekt öffnen** liest .ctm-Dateien der Versionen 4, 5, 7 (CharPad 2.x) und 9 (CharPad Pro / Free 2.8), Hires und Multicolor. **Als CharPad 9** oder **5 speichern**: die Karte wird in Blöcke zerlegt; deine Blöcke werden genommen, wo sie passen, andere Teile werden neue Blöcke. Mit 1 × 1 großen Blöcken wird die Karte als Zeichen gespeichert.

**Bild → Karte** macht Zeichensatz und Karte aus einem Bild: einem Art-Studio- oder anderen C64-Bild, einem PNG (jede Größe, ein Pixel pro Bildpunkt) oder dem aktuellen Bild. Die häufigste Farbe wird Hintergrund; gleiche Zeichen werden nur einmal angelegt; bei mehr als 256 Zeichen werden seltene durch ähnliche ersetzt.

**Export:** ein **Betrachter für den C64** (.prg: der Joystick in Port 2 geht einen Bildschirm nach oben, unten, links oder rechts; die Leertaste beendet ihn mit einem Reset; Karten mit bis zu 256 Zeichen und 42 Bildschirmen bekommen einen einfachen Betrachter, größere Karten oder mehr Zeichen einen Block-Betrachter, der für jeden Bildschirm einen eigenen Zeichensatz baut – ein Bildschirm kann 255 verschiedene Zeichen zeigen), ein ACME-Quelltext mit allem, die Karte als PNG und Binärdateien (Zeichensatz, Farben, Karte, Blöcke und Blockkarte). Der Play-Knopf zeigt den Betrachter wie am C64; die Cursortasten sind der Joystick.

Das CharPad-Format folgt VChar64 von Ricardo Quesada (Apache License 2.0).

-> d64 | D64-Disk-Manager
-> intro | Intro-Generator
-> petscii | PETSCII-Editor
`},
	{id: "d64", title: "D64-Disk-Manager", body: `
# D64-Disk-Manager

**Werkzeuge → D64-Disk-Manager …** erstellt und ändert C64-Disk-Images (.d64, 1541, 35 Spuren) für Emulatoren und echte C64.

- **Das Verzeichnis** in der Mitte sieht aus wie LOAD"$",8 und LIST am C64. Klick auf eine Zeile wählt sie; die oberste Zeile ist der Diskname. Tippen ändert den Namen (Buchstaben und Ziffern), ← → bewegen den Cursor, Rücktaste und Entf löschen, ↑ ↓ wählen die Zeile, Alt+↑ ↓ verschieben den Eintrag.
- **Dateien:** **Hinzufügen …** legt Dateien vom PC auf die Diskette (.prg als PRG, andere als SEQ; du kannst sie auch auf das Fenster ziehen). **Auf PC speichern …** holt eine Datei herunter. **Hoch**, **Runter** und **Löschen** sortieren und entfernen. **Typ** wechselt PRG, SEQ, USR oder DEL. **ID** ist die Disk-ID (2 Zeichen; „2A“ wird angehängt).
- **Aus dem Map-Editor:** der Betrachter, der scrollende Betrachter und der Level-Tester des offenen Map-Editors kommen direkt auf die Diskette.
- **Directory-Art:** **Art-Zeile** legt einen DEL-Eintrag an; gib ihm einen Namen mit den PETSCII-Zeichen rechts (sie kommen an den Cursor). Reverse Zeichen sind Steuercodes, die der C64 in Anführungszeichen revers zeigt. **Angezeigte Blöcke** ist die Zahl vor dem Namen (bei Directory-Art oft 0).

**Speichern** schreibt die Diskette neu: alle Dateien bleiben, die freien Blöcke werden neu gezählt; Spezialformate mit eigenen Ladern bleiben nicht erhalten. Eine Diskette fasst 664 Blöcke zu 254 Bytes und 144 Einträge.

-> mapeditor | Map-Editoren
`},
	{id: "intro", title: "Intro-Generator", body: `
# Intro-Generator

**Werkzeuge → Intro-Generator …** erstellt ein kleines C64-Intro: ein Logo aus Zeichen, stabile Rasterbalken, einen Scrolltext und eine SID-Musik (1x Speed). Das Ergebnis ist ein C64-Programm (.prg, LOAD und RUN) oder ACME-Quelltext (.asm). Die Vorschau in der Mitte lässt das erzeugte Programm in einem Emulator laufen, so wie auf dem C64 (ohne Ton). **Intro-Generator schließen** bringt das Malprogramm zurück.

- **Logo:** **Logo öffnen …** liest ein Koala-Bild (Multicolor) oder Art-Studio-Bild (Hires), ein anderes C64-Bild oder ein PNG mit 320 × 200; **Aktuelles Bild übernehmen** nimmt das Bild, an dem du malst. Das Logo wird zum Zeichensatz (bis 40 × 12 Zeichen); Zellen, die andere Farben brauchen, sind in der Logo-Umwandlung rot markiert.
- **Scrolltext:** getippte Buchstaben werden zu Großbuchstaben. Die Buttons **0 1 +1 … +5** fügen Tempo-Codes ein: 0 hält den Text an, 1 ist das normale Tempo, +1 … +5 sind schneller.
- **Scroller:** ein mit C64 DPainter erstellter Zeichensatz (.c64font) oder ein C64-Zeichensatz, Farben aus vielen Quellen (auch die Farben der Rasterbalken), ein Randverlauf und bewegte Farben.
- **Rasterbalken:** Vorlagen und die Farbverläufe und Muster nach Daniel Krajzewicz, „Stretching the c64 Palette“ (CC BY 4.0); Leerzeilen zwischen den Farbzeilen, Balkenhöhe, Rollen.
- Am C64 beenden die **Leertaste** oder der **Feuerknopf** des Joysticks in Port 2 das Intro; danach macht der C64 einen Reset.

Den Intro-Generator gibt es auch als eigenes Programm für macOS (C64 Intro Generator).

-> mufflon | Mufflon: NUFLI/MUIFLI-Umwandler
-> about | Über C64 DPainter
`},
	{id: "keys", group: "Nachschlagen", title: "Tastenkürzel", body: `
# Tastenkürzel

Wie in Deluxe Paint wirken Buchstabentasten direkt, ohne Strg.

## Werkzeuge

= S | Punkte
= D | Freihand
= V | Linie
= Q | Kurve
= F | Füllen
= Umschalt+F | Farbverlauf (öffnet das Verlaufsfenster)
= Umschalt+W | Schattieren (links heller, rechts dunkler)
= N / Umschalt+N | Quadrat / gefüllt
= I / Umschalt+I | Dreieck / gefüllt
= O / Umschalt+O | Sechseck / gefüllt
= L / Umschalt+L | Stern / gefüllt
= Umschalt+X | Symmetrie an/aus
= A | Sprühdose
= Umschalt+D | Dither-Pinsel (experimentell)
= Umschalt+S | Verschmieren
= W | Radierer (aktive Ebene)
= R / Umschalt+R | Rechteck / gefüllt
= C / Umschalt+C | Kreis / gefüllt
= E / Umschalt+E | Ellipse / gefüllt
= B | Auswahl
= , | Pipette (auch Alt+Klick)
= Leertaste | halten: Ansicht verschieben
= Strg | beim Malen (Freihand, Punkte): gerade Linie, mit Umschalt auf 45°

## Ebenen

= 2 / 3 / 4 | auf Ebene 2 / 3 / 4 malen
= T | Vorlage (Ebene 1) an/aus

## Animation

= Page Up / Page Down | voriges / nächstes Bild

## Pinsel, Farben, Muster

= + / - | Pinsel größer / kleiner
= . | 1-Pixel-Pinsel
= Umschalt+B | Standardpinsel (statt eigenem Pinsel)
= [ / ] | Farbe 1 zurück / vor
= P | Palette wählen

## Auswahl und eigener Pinsel

= X / Y | waagerecht / senkrecht spiegeln
= Z / Umschalt+Z | um 90° drehen / zurück
= H / Umschalt+H | halbe / doppelte Größe
= Enter | Auswahl setzen
= Esc | Auswahl, Kurve oder Form abbrechen
= Del | Inhalt der Auswahl löschen
= Pfeiltasten | Auswahl verschieben (Umschalt = 4 Pixel)
= Strg+C / Strg+X / Strg+V | kopieren / ausschneiden / einfügen
= Strg+A | alles auswählen

## Ansicht

= Mausrad | an der Mausposition zoomen
= > / < | hinein / heraus zoomen
= 0, Strg+0 oder Home | ins Fenster einpassen
= Strg+1 | 100 %
= G / Umschalt+G | Raster an/aus / Einstellungen
= M | Pixelraster
= Umschalt+M | gespiegelte Ansicht an/aus
= Umschalt+V | CRT-Vorschaufenster
= F6 | Lupe
= Tab | Seitenleiste an/aus

## Bearbeiten und Dateien

= U oder Strg+Z | rückgängig
= Umschalt+U oder Strg+Y | wiederherstellen
= J | Seite wechseln (Reserveseite)
= Umschalt+A | Auto-Dithering (experimentell)
= Umschalt+K | Bild löschen
= Strg+N | neu
= Strg+O | öffnen (auch .c64dp-Projekte)
= Strg+I | Bild importieren & umwandeln
= Strg+S / Strg+Umschalt+S | speichern / speichern unter
= F2 | Schnellspeichern: nummeriertes PNG im Arbeitsordner
= Strg+E | als C64-Programm exportieren
= F1 / ? | Hilfe / Tastenkürzel
= Strg+Q | beenden
`},
	{id: "tech", title: "Technischer Hintergrund", body: `
# Technischer Hintergrund

## Speicherbereiche

= Bitmap | 8000 Bytes, standardmäßig $2000–$3F3F (einstellbar)
= Bildschirmspeicher | 1000 Bytes, standardmäßig $0400–$07E7 (einstellbar)
= Farb-RAM | 1000 Nibbles, fest bei $D800–$DBE7
= Hintergrund | Register $D021

## Aufbau der Bitmap

Die Bitmap ist nicht Zeile für Zeile gespeichert, sondern **Zelle für Zelle**: 8 Bytes für Zelle 0 (oben links), dann 8 Bytes für Zelle 1 daneben und so weiter. Eine Zellzeile belegt 40 × 8 = 320 Bytes. Für einen Pixel (X = 0–159, Y = 0–199):

= Adresse | Basis + (Y / 8) × 320 + (X / 4) × 8 + (Y AND 7)
= Bitpaar | Bits 7–6 für X AND 3 = 0, Bits 5–4 für 1, Bits 3–2 für 2, Bits 1–0 für 3

Das passende Byte in Bildschirmspeicher und Farb-RAM hat den Index (Y / 8) × 40 + (X / 4).

## Register

= $D011 Bit 5 | Bitmap-Modus (BMM) an
= $D011 Bit 6 | Extended-Background-Modus aus (muss 0 sein)
= $D016 Bit 4 | Multicolor (MCM) an
= $D018 | Bits 4–7: Lage des Bildschirmspeichers, Bit 3: Bitmap bei $0000 oder $2000 (innerhalb der Bank)
= $DD00 Bits 0–1 | VIC-Bank (invertiert: %11 = Bank 0)

In BASIC schaltest du den Modus mit ` + "`POKE 53265,PEEK(53265) OR 32`" + ` und ` + "`POKE 53270,PEEK(53270) OR 16`" + ` ein.

## Simons' BASIC

Der Befehl ` + "`MULTI c1,c2,c3`" + ` setzt die Farben für ` + "`%01`" + `, ` + "`%10`" + ` und ` + "`%11`" + `; die Hintergrundfarbe ` + "`%00`" + ` wird mit ` + "`COLOUR`" + ` gesetzt.

## Sprites

Werden Sprites mit dem Bild kombiniert, zählen die Bitpaare ` + "`%00`" + ` und ` + "`%01`" + ` als Hintergrund und ` + "`%10`" + `/` + "`%11`" + ` als Vordergrund (für die Sprite-Priorität und Kollisionen).
`},
	{id: "tips", title: "Tipps für C64-Grafik", body: `
# Tipps für C64-Grafik

- **Wähle zuerst den Hintergrund.** Die Hintergrundfarbe ist die einzige Farbe, die in jeder Zelle frei ist. Nimm die häufigste Farbe deines Motivs.
- **Denk in Zellen.** Schalte das 8×8-Raster ein. Plane Farbwechsel auf Zellgrenzen.
- **Wenige Farben, viele Rastermuster.** Die Dichte-Muster (1/16 … 15/16) schaffen weiche Übergänge, ohne der Zelle neue Farben hinzuzufügen.
- **Nutze Helligkeitspaare.** Der C64 hat Farbpaare ähnlicher Helligkeit: Blau/Braun, Rot/Dunkelgrau, Lila/Orange, Grau/Hellblau, Grün/Hellrot, Cyan/Hellgrau und Gelb/Hellgrün. Sie eignen sich hervorragend für weiche gerasterte Übergänge.
- **Erst flach, dann rastern.** Male Formen in sauberen Flächen, mische dann die Grenzen mit **Bearbeiten → Auto-Dithering** oder dem **Dither-Pinsel** (beide experimentell) und schattiere mit dem Stil **Farbe**.
- **Verschmieren für weiche Formen.** Der Pinsel **Verschmieren** zieht Farben ineinander – praktisch für Wolken, Haare und Stofffalten.
- **Schütze fertige Farben.** Mit der **Schablone** (Optionen → Malmodi) malst du hinter Umrissen weiter, ohne sie zu treffen.
- **Zeichne eine Vorlage ab.** Lade ein Foto als Vorlage, stelle 40–60 % Deckkraft ein und zeichne die Umrisse nach. Oder lass den Umwandler die Arbeit machen und bessere das Ergebnis aus.
- **Wandle mit Bedacht um.** Erhöhe im Umwandler den Kontrast etwas und probiere Bayer 4×4 oder Floyd–Steinberg mit 40–70 % Stärke.
- **Nutze die Reserveseite.** Mit ` + "`J`" + ` hast du ein zweites Bild für Experimente oder als Teilelager für Pinsel.
- **Spiel mit der Konflikt-Einstellung.** „Blockieren“ für sauberes Arbeiten, „Ähnlichste Farbe nehmen“ für schnelles Schattieren mit der Sprühdose.
- **Prüfe am echten Gerät.** Exportiere ein PRG und starte es in einem Emulator. Je nach Palette können Farben anders aussehen.
`},
	{id: "about", title: "Über C64 DPainter", body: `
# Über C64 DPainter

**Version 1.6.3** – ein Malprogramm für C64-Bitmap-Bilder (Multicolor und Hires).

Läuft unter **Windows 11** (Windows 10 kann abstürzen), **macOS** (Apple Silicon und Intel) und **Linux**.

Created by **IT-Dummköpfen**. Free for private use.

Inspiriert von **Deluxe Paint** (Electronic Arts, 1985), **PyDPainter** und **Multipaint**. Bedienung und Tastenkürzel folgen diesen Programmen.

Inspiriert haben mich auch viele Kommentare von Nutzern. Vielen herzlichen Dank! ❤

## Warum diese Software für den privaten Gebrauch kostenlos ist

Wenn ich Software mit künstlicher Intelligenz entwickle, sehe ich KI nicht als Ersatz für menschliche Arbeit oder bloß als automatisiertes Werkzeug. Für mich ist KI wie ein brillanter Kollege – ein Partner, der mir hilft, Ideen zu entwickeln und sie genau so umzusetzen, wie ich sie mir vorstelle.

Weil diese Software in dieser Zusammenarbeit entstanden ist, bin ich fest überzeugt, dass sie der Gemeinschaft gehört. Wenn Code Seite an Seite mit KI entsteht, sollte er nicht hinter Bezahlschranken versteckt oder für sich behalten werden. Technik soll Menschen stärken, und Software, die mit Hilfe künstlicher Intelligenz entwickelt wurde, sollte für den privaten, nicht kommerziellen Gebrauch kostenlos sein.

Dieses Projekt ist mein Beitrag zu dieser Denkweise. Ich hoffe, du hast so viel Freude daran, es zu benutzen, wie ich in den letzten Wochen beim Entwickeln hatte!

## Quellen und Dank

Danke euch allen, dass ihr eure Arbeit zur Verfügung stellt und wir sie nutzen dürfen:

- **Paletten:** Sammlung von c64gfx.com/palettes. Zwei Paletten fehlte auf der Quellseite eine Farbe; sie stammt aus der Palette von Pepto und ist im Palettenfenster mit * markiert.
- **Technische Grundlagen:** C64-Wiki (Multicolor-Bitmap-Modus, MULTI) und retro-programming.de (Grafikmodi des VIC-II).
- **Schrift:** DejaVu Sans (Bitstream-Vera- / DejaVu-Schriftlizenz).
- **Schriften des Textwerkzeugs:** von Google Fonts, alle unter der SIL Open Font License 1.1 (die Lizenztexte liegen dem Quellcode bei): Press Start 2P (The Press Start 2P Project Authors), Silkscreen (The Silkscreen Project Authors), Tiny5 (Gissio), Micro 5, Jersey 10 – 25, Jacquard 12 und 24 sowie Jacquarda Bastarda 9 (The Soft Type Project), Bytesized (balt-dev), Bitcount Grid (Petr van Blokland), Coral Pixels (tanukifont), VT323 (Peter Hull) und Handjet (Rosetta).
- **Bitmap-Schriften des Textwerkzeugs:** unscii von Viznut (gemeinfrei / CC0), Spleen von Frederic Cambus (BSD), Tamzen (nach Tamsyn von Scott Fial), Cozette von Samhain (MIT), Gohufont von Hugo Chargois (WTFPL), Creep2 von Romeo Van Snick (MIT), Scientifica von Akshay Oppiliappan (OFL), Micro (gemeinfrei), Matrix Sans von The Matrix Sans Project Authors (OFL), Proggy Clean von Tristan Grimmer (MIT), Monocraft von Idrees Hassan (OFL) und die Schriftbögen Intrepid, Pixel Font 7×9 und Terminal 12×16 (CC0). Die Lizenztexte liegen dem Quellcode bei (fonts/ext).
- **TrueType:** golang.org/x/image (font, sfnt, vector) und golang.org/x/text von The Go Authors (BSD) – Lesen und Rastern von Schriften.
- **Schriftbögen:** die Schriftsammlung BitmapFonts der Demoszene (github.com/ianhan/BitmapFonts) lässt sich als Schriftbögen laden; die Schriften selbst sind nicht enthalten.
- **macOS:** purego von Ebitengine (Apache 2.0) – das Cocoa-Fenster ohne cgo.
- **Linux:** xgb von BurntSushi und jezek (BSD) – die X11-Verbindung.
- **Windows:** rsrc von akavel (MIT) – die Ressource für das Programmsymbol.
- **Sprache:** Go und seine Standardbibliothek (BSD), The Go Authors.
- **Dithering:** Artikel und Anleitungen auf pixelparmesan.com, pixel-editor.com, pixnote.net, divoom.com und pixie.haus.
- **Dateiformate:** die Aufbauten der Dateien von Advanced Art Studio, Amica Paint, Koala gepackt, Drazpaint, Image System, Vidcom 64, Blazing Paddles, Saracen Paint, Run Paint, Interpaint, Face Painter, Hi-Eddi und Doodle gepackt aus RECOIL von Piotr Fusik (MIT-Lizenz).
- **Seitenrand:** die Timing-Regeln des VIC-II aus „The MOS 6567/6569 video controller (VIC-II) and its application in the Commodore 64“ von Christian Bauer; das Programm wurde in **VICE** (x64sc, GPL) geprüft und mit dem Cross-Assembler **ACME** (GPL) verglichen – von beiden ist kein Code enthalten.
- **Import:** die Ideen für Farbabgleich und Zellfarben aus Retropixels von Michel de Bree (MIT-Lizenz).
- **PETSCII-Editor:** Ideen und die Zeichenreihenfolge „nach Form sortiert“ aus Petmate von nurpax (MIT-Lizenz); Ideen aus petsciirender von gnacu, PETSCII editor von Marq (ventti/petscii, WTFPL) und Image-to-PETSCII von amb (GPL-3, nur die Idee, kein Code).
- **Sprite-Editor:** Ideen aus Spritemate von Ingo Hinterding, MagSpriteEd von Magnar Harestad und Sprite Studio 64 von Tobiasz Stamborski (alle MIT-Lizenz).
- **Schrift-Editor:** Ideen aus KANJI von AMID64 und dem C64 BDF font editor von garymeg (beide MIT-Lizenz).
- **C64-Zeichen-ROM** © Commodore – benutzt vom PETSCII-Editor, dem Schrift-Editor und dem Textwerkzeug, wie in Petmate und den meisten PETSCII-Editoren.
- **Color Cycling:** eine Portierung von C64 Color Cycling von IT-Dummköpfen; die Idee stammt aus Deluxe Paint auf dem Amiga.
- **FLI-Umwandler:** FlipperJ und C64GfxLib von nanzee73 (github.com/nanzee73/FlipperJ, github.com/nanzee73/C64GfxLib), PolyForm Noncommercial License 1.0.0 – nach Go portiert; die Lizenztexte und die Required Notices liegen dem Programm bei (Ordner Licenses). Danke, nanzee73, für die viele Arbeit!
- **NUFLI/MUIFLI-Umwandler:** Mufflon 3.0 von Bitbreaker/Metalvotze, Crossbow/Crest und DeeKay/Crest, GUI von enthusi/Onslaught, Mr.SID/HVSC und A Life in Hell, Version 3.0 von daddlerTL – frei nutzbar (Lizenz im zlib-Stil); eine veränderte Version, nach Go portiert. Der Lizenztext liegt dem Programm bei (Ordner Licenses). Danke euch allen für Mufflon!
- **Map-Editor, CharPad-Dateien (.ctm):** der Dateiaufbau folgt VChar64 von Ricardo Quesada (Apache License 2.0); CharPad ist von Subchrist Software.
- **Intro-Generator, Farbverläufe der Rasterbalken:** die Farbverläufe und Balkenmuster nach Daniel Krajzewicz, „Stretching the c64 Palette“ (Dilettante Habits, 2017, krajzewicz.de), CC BY 4.0 – die Farbfolgen wurden aus den Abbildungen des Artikels gelesen.
- **Übersetzungen** der Oberfläche: mit Hilfe von KI erstellt – Verbesserungen sind willkommen.
- **Dither-Stile:** 16 von Hand gepixelte C64-Szenebilder, Muster für Muster analysiert.
- **Farbverläufe:** Farbreihen-Tabelle von IT-Dummköpfen, erweitert um weitere C64-Reihen.
- **Inspiration:** Deluxe Paint (Electronic Arts, 1985), PyDPainter und Multipaint (Marq/Kameli).

## Einstellungen

Die Einstellungen (Thema, Sprache, Palette, Raster, Konfliktmodus, Import-Einstellungen, Fensterposition und -größe …) werden in ` + "`{SETTINGS}`" + ` gespeichert.

-> start | Zurück zu „Erste Schritte“
`},
}
