package app

var helpDE2 = []helpTopic{
	{id: "tools", group: "Malen", title: "Werkzeuge", body: `
# Werkzeuge

@tools

## [dots] Punkte (S)

Setzt einzelne Pinseltupfer, solange die Maustaste gedrückt ist – ohne Verbindungslinien. Schnelle Bewegungen lassen Lücken. Halte ` + "`Strg`" + ` für eine gerade Reihe von Tupfern.

## [draw] Freihand (D)

Malt durchgehende Linien. Linke Maustaste = Farbe 1, rechte Maustaste = Farbe 2.

**Gerade Linien:** halte beim Malen ` + "`Strg`" + `. Eine gerade Linie läuft von dem Punkt, an dem du ` + "`Strg`" + ` gedrückt (oder den Strich begonnen) hast, zur Maus und folgt ihr, bis du loslässt. ` + "`Umschalt`" + ` rastet sie zusätzlich waagerecht, senkrecht oder auf 45° ein. Lässt du ` + "`Strg`" + ` während des Strichs los, malst du vom Ende der Linie aus frei weiter.

## [line] Linie (V)

Klicken und ziehen. Mit ` + "`Umschalt`" + ` rastet die Linie waagerecht, senkrecht oder auf 45° ein (auf dem Bildschirm gemessen).

## [curve] Kurve (Q)

Zuerst die Grundlinie ziehen und loslassen. Dann die Maus bewegen – die Kurve biegt sich zum Zeiger. Ein Klick legt sie fest, ` + "`Esc`" + ` bricht ab.

## [fill] Füllen (F)

Füllt die zusammenhängende Fläche gleicher Farbe (waagerecht und senkrecht verbunden). Das gewählte **Muster** wird verwendet. In vollen Zellen entscheidet der Konfliktmodus.

## [gradient] Farbverlauf (Umschalt+F)

Füllt die zusammenhängende Fläche gleicher Farbe mit einem **Farbverlauf** (auf der aktiven Ebene). Ein Klick auf den Werkzeugknopf öffnet das **Verlaufsfenster** mit fünf Reitern:

= 3 Farben | 27 Reihen hell → dunkel (7 einfache, 20 erweiterte, z. B. Neongelb, Minze, Sonnenuntergang, Nachthimmel)
= 4 Farben | 14 Reihen mit vier verschiedenen Farben, hell → dunkel
= 5 Farben | 13 Reihen mit fünf verschiedenen Farben, hell → dunkel
= dunkel → hell → dunkel | die 3-Farben-Reihen als 5 Bänder, an beiden Enden dunkel
= hell → dunkel → hell | die 3-Farben-Reihen als 5 Bänder, an beiden Enden hell

> Eine C64-Zelle kann nur **3 Farben und die Hintergrundfarbe** enthalten. Verläufe mit 4 oder 5 verschiedenen Farben gelingen am besten mit breiten Farbbändern: Dann treffen in einer Zelle nur zwei Farben aufeinander. Schmale Verläufe oder gerasterte Übergänge können mehr Farben in eine Zelle bringen – dann entscheidet der Konfliktmodus. Die Hintergrundfarbe zählt nicht mit, deshalb sind Reihen, die in der Hintergrundfarbe (oft Schwarz) enden, einfacher.

Die letzte Reihe der Reiter mit 3, 4 und 5 Farben ist **Eigene** – deine eigene Reihe: wähle sie aus, klicke eines ihrer Farbfelder und dann eine Palettenfarbe an (das nächste Feld wird automatisch gewählt). Deine eigenen Reihen werden gespeichert und sind nach einem Neustart wieder da. Die eigene 3-Farben-Reihe erscheint auch in den beiden Reitern mit fünf Bändern, und der Schattieren-Pinsel kann alle eigenen Reihen nutzen.

Im Fenster wählst du außerdem:

- **Form**: Linear, Kreis oder Raute.
- **Richtung** für einen einfachen Klick bei der linearen Form (8 Richtungen).
- **Farben umkehren**.
- **Übergang** (die Knöpfe **<** / **>**): wie zwei benachbarte Farbbänder ineinander übergehen – Keiner (harte Kanten), Klassisch 25/50/75 %, Bayer 2×2, 4×4 und 8×8, Blaues Rauschen, Linien, Punktgruppen, die Künstler-Stile Künstler, Scanlines, Schachbrett und Streifen sowie die Fehlerverteilungen Floyd-Steinberg, Stucki, Sierra, Atkinson und Jarvis.
- **Mischbreite** (0–100 %): wie breit die gemischte Zone zwischen zwei Bändern ist. 0 % gibt schmale Übergänge, 100 % mischt über das ganze Band.

Schließe das Fenster mit **OK**; die Seitenleiste zeigt den gewählten Verlauf und einen Knopf, um das Fenster wieder zu öffnen.

- **Einfacher Klick** in eine Fläche: Der Verlauf beginnt am Klickpunkt. Linear läuft er in der gewählten Richtung bis zum fernen Rand der Fläche; Kreis und Raute breiten sich vom Klickpunkt bis zum entferntesten Punkt der Fläche aus.
- **Klicken und ziehen**: Das Ziehen bestimmt Richtung und Breite des Verlaufs. Eine Linie zeigt sie beim Ziehen. Hinter dem Ende geht die letzte Farbe weiter.

Ein Verlauf benutzt höchstens drei Farben, deshalb gerät er in leeren Zellen nie in Farbkonflikte. In Zellen mit anderen Farben entscheidet der Konfliktmodus.

## [spray] Sprühdose (A)

Sprüht Pinseltupfer in einen runden Bereich, solange die Maustaste gedrückt ist. Radius und Dichte stellst du links im Pinsel-Abschnitt ein, während die Sprühdose aktiv ist.

## [dither] Dither-Pinsel (Umschalt+D) – experimentell

Male über die Grenzen zwischen einfarbigen Flächen: Sie werden im gewählten Dither-Stil (Künstler, Scanlines, Schachbrett oder Streifen) in sauberen Stufen gemischt – Umrisse und Silhouetten bleiben scharf. Mit dem Stil **Farbe** dunkelt der Pinsel die übermalten Farben stattdessen ab. Stil und Einstellungen stehen links in der Seitenleiste; die Pixel, die sich ändern würden, werden unter dem Pinsel angezeigt. Rechtsklick auf den Knopf öffnet das **Auto-Dithering** für das ganze Bild. Siehe „Dithering“.

## [smear] Verschmieren (Umschalt+S)

Verschmiert die Farben entlang des Strichs, wie das Wischwerkzeug anderer Malprogramme: Der Pinsel nimmt die Farben unter sich auf und zieht sie mit. **Stärke** (Seitenleiste) bestimmt, wie weit: hohe Werte ziehen lange Schlieren, niedrige mischen sanft. Form und Größe kommen aus dem Pinsel-Abschnitt. In vollen Zellen wird die ähnlichste Zellfarbe genommen, die Multicolor-Regeln gelten also immer.

## [eraser] Radierer (W)

Macht Pixel der **aktiven Ebene** wieder transparent, sodass die Ebenen darunter (oder der Hintergrund) durchscheinen. Form und Größe kommen aus dem Pinsel-Abschnitt; ` + "`Strg`" + ` gibt eine gerade Linie. Ohne Ebenen darunter ergibt Radieren die Hintergrundfarbe.

## [shade] Schattieren (Umschalt+W)

Hellt die Farben unter dem Pinsel um **eine Stufe** auf oder dunkelt sie ab: linke Maustaste = heller, rechte Maustaste = dunkler. Jeder Pixel ändert sich nur einmal pro Strich – du kannst also über eine Fläche malen, ohne dass sie weiß oder schwarz wird; für die nächste Stufe beginne einen neuen Strich. In der Seitenleiste wählst du die Stufen: **Alle Farben nach Helligkeit** (die 16 C64-Farben von Schwarz bis Weiß) oder eine der **Farbreihen** des Farbverlaufs mit 3, 4 oder 5 Farben (z. B. Blau: Blau → Hellblau → Cyan) – Reihen mit mehr Farben geben feinere Stufen; Farben, die nicht in der gewählten Reihe sind, bleiben unverändert. In vollen Zellen entscheidet der Konfliktmodus.

## [cellswap] Zellfarben-Tausch-Pinsel

Öffnet das Tauschfenster im Pinselmodus: Wähle die zu ersetzende und die neue Farbe und male dann über Zellen – in jeder 4 × 8-Zelle, die du berührst, wird die erste Farbe zur zweiten. Eine Farbe kann auch zur **Hintergrundfarbe** werden (ihre Pixel werden zu ` + "`%00`" + `). Ein beliebiges Werkzeug oder ` + "`Esc`" + ` beendet den Pinsel. Siehe „Farben tauschen“.

## [rect|rectf] Rechteck (R / Umschalt+R)

Von Ecke zu Ecke ziehen. Umrandungen benutzen den Pinsel, gefüllte Formen das Muster. ` + "`Umschalt`" + ` = Quadrat (auf dem Bildschirm).

## [circle|circlef] Kreis (C / Umschalt+C)

Von der Mitte aus ziehen. Der Kreis ist auf dem Bildschirm rund – in Pixeln ist er also doppelt so hoch wie breit.

## [ellipse|ellipsef] Ellipse (E / Umschalt+E)

Von der Mitte aus ziehen. Breite und Höhe folgen der Maus. ` + "`Umschalt`" + ` = Kreis.

## [square|squaref] Quadrat (N / Umschalt+N)

Von Ecke zu Ecke ziehen. Das Quadrat ist auf dem Bildschirm quadratisch (in Pixeln doppelt so hoch wie breit).

## [triangle|trianglef] Dreieck (I / Umschalt+I)

## [hexagon|hexagonf] Sechseck (O / Umschalt+O)

## [star|starf] Stern (L / Umschalt+L)

Für alle drei: von der Mitte aus ziehen – der Abstand bestimmt die Größe, die Richtung die Drehung; die erste Ecke zeigt zur Maus. Mit ` + "`Umschalt`" + ` bleibt die Form aufrecht. Wie der Kreis sind die Formen auf dem Bildschirm regelmäßig. Umrandungen benutzen den Pinsel, gefüllte Formen das Muster.

## [symmetry] Symmetrie (Umschalt+X)

Alles, was du malst, wird zusätzlich gespiegelt gemalt: **links ↔ rechts**, **oben ↔ unten** oder **beides** (vierfach). Die gestrichelten Linien zeigen die Achsen; sie liegen zunächst in der Bildmitte, in der Seitenleiste kannst du sie verschieben (**Achse X / Achse Y**, **Achse in die Mitte**). Symmetrie wirkt mit Punkten, Freihand, Linien, Kurven, Sprühdose, Dither- und Schattieren-Pinsel, Radierer, allen Formen und beiden Füllwerkzeugen – nicht mit der Auswahl und dem Verschmieren. Ein- und ausschalten mit ` + "`Umschalt+X`" + `, dem Knopf in der Werkzeugleiste oder **Ansicht → Symmetrie**.

## [select] Auswahl (B)

Einen Rahmen ziehen, dann verschieben, kopieren, spiegeln, drehen, skalieren und scheren. In der Seitenleiste wählst du die Form der Auswahl: **Rechteck**, **Lasso** (um eine Fläche herumzeichnen) oder **Zauberstab** (eine einfarbige Fläche anklicken). Siehe „Auswahl & Transformieren“.

## [repair] Zellen-Reparaturpinsel

Male über Zellen mit **zu vielen Farben** – zum Beispiel nach dem Malen auf einer freien Ebene oder in Hires frei oder nach einem Import. In jeder berührten Zelle bleiben die meistbenutzten Farben, die anderen Pixel bekommen die ähnlichste davon. **Werkzeuge → Alle Zellen reparieren** erledigt das für das ganze Bild auf einmal.

## [picker] Pipette (,)

Ein Klick nimmt die Farbe (links = Farbe 1, rechts = Farbe 2) und kehrt zum vorigen Werkzeug zurück. ` + "`Alt`" + `+Klick macht dasselbe mit jedem Werkzeug.

## [hand] Verschieben

Verschiebt die Ansicht. Schneller: ` + "`Leertaste`" + ` halten oder mit der mittleren Maustaste ziehen.

## Malmodi

**Optionen → Malmodi …** (oder der Abschnitt **Malmodi** in der Seitenleiste, solange ein Malwerkzeug aktiv ist) schaltet vier Modi, die mit allen Malwerkzeugen wirken:

= Schablone | **gesperrte Farben** werden nie übermalt. Klicke die Farben im Fenster an, um sie zu sperren oder freizugeben; **Alle außer Hintergrund sperren** schützt alles schon Gemalte, du malst dann nur noch auf den Hintergrund. **Invertieren** und **Alle entsperren** helfen beim schnellen Wählen.
= Pixelgenau | Freihand mit dem 1-Pixel-Pinsel hinterlässt keine doppelten Ecken („L“-Formen) – saubere, dünne Linien, wie Pixelkünstler sie zeichnen.
= Kachelmodus | was du über einen Bildrand malst, kommt am gegenüberliegenden Rand wieder herein – für nahtlose Muster und Hintergründe, die sich wiederholen.
= Farbwechsel beim Malen | die Farbe läuft beim Malen durch eine **Farbreihe** (die Reihen des Farbverlaufs). **Abdrücke pro Farbe** bestimmt, wie oft sie wechselt, **Hin und zurück** läuft die Reihe auf und ab – für Regenbögen, Copper-Balken und leuchtende Linien.

-> brushes | Pinsel
-> patterns | Muster
-> dither | Dithering
-> select | Auswahl & Transformieren
-> anim | Animation
`},
	{id: "brushes", title: "Pinsel", body: `
# Pinsel

Alle Werkzeuge außer Füllen und Auswahl malen mit dem aktuellen Pinsel.

## Form und Größe

- **Rund**, **Eckig** oder **Raute**, Größe **1 bis 16 Pixel** (links im Pinsel-Abschnitt oder oben in der Werkzeugleiste).
- Die **Raute** ist ein um 45° gedrehtes Quadrat – gut für spitze Ecken, Glanzlichter und kalligrafische Striche. Sehr kleine Rauten (Größe 1–2 oder 3–4 mit „Rund auf dem Bildschirm“) sehen wie ein Quadrat aus, weil die Pixel für die Spitzen nicht reichen.
- ` + "`+`" + ` und ` + "`-`" + ` ändern die Größe, ` + "`.`" + ` wählt den 1-Pixel-Pinsel.
- Die Größe ist die **Höhe** in Pixeln.

## Rund auf dem Bildschirm (2:1)

Multicolor-Pixel sind doppelt so breit wie hoch. Mit **„Rund auf dem Bildschirm“** (Standard) wird die Breite halbiert. Ein runder Pinsel der Größe 16 ist dann 8 × 16 Pixel groß und sieht auf dem Bildschirm wirklich rund aus. Ohne die Option ist er 16 × 16 Pixel (auf dem Bildschirm doppelt so breit wie hoch). Für eckige und Rauten-Pinsel gilt dasselbe: Mit der Option hat eine Raute auf dem Bildschirm gleich lange Seiten.

## Antialias (Kanten glätten)

Bei **Punkten, Freihand, Linie, Kurve, Kreis, Ellipse, Dreieck, Sechseck und Stern** (auch gefüllt) glättet die Option **„Antialias (Kanten glätten)“** im Bereich Pinsel (oder Optionen → Antialias) die Kanten. Das Werkzeug malt seine Bildpunkte wie immer; danach bekommen die Bildpunkte direkt außerhalb der idealen Form eine Farbe zwischen der Malfarbe und der Farbe darunter – je mehr die Form sie bedeckt, desto näher an der Malfarbe. Linien und Kurven wirken weicher, mit weniger Treppenstufen. Die Option ist am Anfang ausgeschaltet.

Der C64 hat nur 16 Farben, deshalb ist die Zwischenfarbe die, die am besten auf dem Weg von der Hintergrund- zur Malfarbe liegt (von Schwarz zu Weiß: Dunkelgrau, Grau, Hellgrau). Antialias nimmt nur Farben, die in die Zelle passen, und macht so nie einen Farbkonflikt. Darum wirkt es am besten in Multicolor und in Hires frei; im normalen Hires hat eine Zelle nur 2 Farben, da ist selten Platz für eine Zwischenfarbe. Mit einem Muster oder einem eigenen Pinsel mit eigenen Farben wird Antialias nicht verwendet.

## Eigener Pinsel

Wähle mit dem Auswahlwerkzeug einen Bereich und klicke **„Als Pinsel verwenden“**. Jetzt malst du mit diesem Bildteil – genau wie in Deluxe Paint.

- **Originalfarben des Pinsels**: an = der Bereich wird mit seinen eigenen Farben gestempelt; aus = er wird in Farbe 1 (und dem Muster) gemalt.
- Die **rechte** Maustaste malt den Pinsel immer in Farbe 2.
- ` + "`X`" + `, ` + "`Y`" + `, ` + "`Z`" + `, ` + "`H`" + ` spiegeln, drehen und verkleinern auch den eigenen Pinsel.
- ` + "`Umschalt+B`" + ` kehrt zum Standardpinsel zurück.
- Wie in Deluxe Paint wird **Farbe 2** (die Farbe, die du mit der **rechten** Maustaste in der Palette wählst) im Pinsel **transparent**. Wähle die Farbe um dein Motiv herum als Farbe 2, bevor du „Als Pinsel verwenden“ klickst.
- Mit **„Hintergrundfarbe durchsichtig“** (Menü Auswahl) werden Pixel in der Hintergrundfarbe beim Stempeln übersprungen.
- **Pinsel → Den Pinsel umranden (Farbe 1)** zeichnet eine Umrandung von einem Pixel in Farbe 1 um den eigenen Pinsel – praktisch für Text und gestempelte Objekte, die sich vom Bild abheben sollen. **Die Kontur entfernen** nimmt sie wieder weg.

## Menü Pinsel

- **Meine Pinsel …** – deine gespeicherten Pinsel (siehe unten).
- **Pinsel laden …** / **Pinsel speichern …** – Pinsel sind PNG-Dateien mit transparentem Hintergrund. Jeder Multicolor-Pixel wird wie auf dem Bildschirm zwei Pixel breit gespeichert, die Dateien lassen sich also auch in anderen Malprogrammen bearbeiten. Beim Laden werden doppelt breite und einfache Pixel erkannt; andere Farben werden zur nächsten C64-Farbe. Die Dialoge beginnen im Ordner ` + "`brushes`" + ` im Arbeitsordner. Ein einfarbiger Pinsel wird in Farbe 1 gespeichert.
- **Auswahl als Pinsel**, **Standardpinsel** (` + "`Umschalt+B`" + `), Pinsel spiegeln, drehen und in der Größe ändern sowie **Originalfarben des Pinsels**.

## [text] Text

Der Textknopf in der Werkzeugleiste (oder **Pinsel → Text …**) öffnet das Textfenster. Der Text wird zum Pinsel, du setzt ihn also wie einen Stempel – und kannst ihn mit ` + "`X`" + `, ` + "`Y`" + `, ` + "`H`" + ` spiegeln und in der Größe ändern. ` + "`Umschalt+Enter`" + ` beginnt eine neue Zeile, ` + "`Enter`" + ` verwendet den Text als Pinsel.

### Schriften (links)

= C64 | das C64-ROM (Groß- oder Kleinbuchstaben-Satz, auch doppelt hoch), **Schmal** (3 × 7 in einer Zelle) und der **Zeichensatz des Schrift-Editors**
= C64 DPainter | eigene Pixelschriften: **Winzig 3×5** und **Klassisch 5×7** mit Kleinbuchstaben und Umlauten
= Pixelschriften | 17 freie Pixelschriften (SIL Open Font License): Press Start 2P, Silkscreen, Tiny5, Micro 5, Bytesized, Bitcount Grid, Coral Pixels, VT323, Jersey 10 – 25, Handjet, Jacquarda Bastarda 9, Jacquard 12 und 24. Sie werden in der Größe gezeichnet, in der ihre Pixel scharf sind.
= Bitmap-Schriften | 32 weitere freie Schriften: unscii (8 × 8 und 8 × 16), Spleen, Tamzen, Cozette, Gohufont, Creep2, Scientifica, Micro, Matrix Sans Screen, Proggy Clean, Monocraft und die Schriftbögen Intrepid, Pixel Font 7×9 und Terminal 12×16 (Lizenzen: gemeinfrei, CC0, BSD, MIT, OFL – die Lizenztexte liegen dem Quellcode bei).
= Deine Schriften | **Schrift hinzufügen …** fügt eine **TrueType- / OpenType**-Datei (.ttf, .otf; Pixelgröße wählen), einen **C64-Zeichensatz** (.64c, .bin – Hires oder Multicolor) oder einen **Schriftbogen** hinzu: ein Bild mit allen Zeichen in einem Raster, wie die Schriften der Demoszene. Sie bleiben in der Liste.

**Schriftbögen**: Das Fenster **Zeichenraster und Reihenfolge** schneidet das Bild in Zeichen: Breite und Höhe eines Zeichens (aus dem Dateinamen geraten, z. B. „32X32“, oder aus dem Bild), wo das Raster beginnt, und die **Reihenfolge** der Zeichen (ASCII ab Leerzeichen, A–Z zuerst, C64-Bildschirmcodes oder eigene – Zeile für Zeile eintippen). Die Farbe des Pixels oben links ist transparent. Farbige Schriften behalten ihre Farben (**Farben der Schrift behalten** im Abschnitt Füllung); einfarbige Schriften werden von den Effekten gefärbt. **Proportional** schneidet die leeren Spalten jedes Zeichens ab.

### Schriften und der Bildmodus

Die Liste zeigt nur die Schriften, die zum Modus des Bildes passen:

- **Multicolor**: Jede Schrift wird in ihrer **Multicolor-Fassung** angeboten – die Schrift wird in der Breite halbiert, damit sie mit den breiten Pixeln ihre Form behält; kleine Schriften nehmen einen breiten Pixel pro Schriftpixel. Multicolor-Zeichensätze des C64 stehen nur hier in der Liste.
- **Hires**: die Schriften mit ihren einfachen Pixeln; Multicolor-Zeichensätze werden nicht angeboten.

### Hires: streng und frei

In einem Hires-Bild arbeitet das Textwerkzeug auf zwei Arten:

- **Hires (streng)** – auf einer normalen Ebene darf jede 8 × 8-Zelle nur **zwei Farben** haben. Die Effekte verwenden dann nur die **Textfarbe** und den **Hintergrund**, die oben bei den Effekten gewählt werden; **Lücken und Löcher in der Hintergrundfarbe** füllt den Raum zwischen Füllung, Innenlinie und Umrandungen (aus: er bleibt transparent). So passt der Text immer in die Zellen.
- **Hires frei** – in einem Hires-frei-Bild oder auf einer freien Ebene stehen alle Effekte und Farben zur Verfügung, wie bei Multicolor.

### Gestaltung (Mitte)

- **Größe** 1× – 6×, **Abstand** zwischen den Buchstaben, **Zeilen**abstand, **Links / Mitte / Rechts**, **Fett**, **Kursiv** und bei C64-Schriften der **Groß- oder Kleinbuchstaben-Satz**.
- **Pixel** (Multicolor): **Breit** – jeder Schriftpixel wird ein breiter Multicolor-Pixel (der klassische Look von C64-Titeln); **Gerade** – die Schrift behält ihre Form, in halber Breite (am besten bei 2×, 4×, 6×); **Auto** – breit für kleine Schriften, gerade für große.
- Die **Vorschau** zeigt den Pinsel auf der Hintergrundfarbe: **Einpassen** oder 1× – 6×, ziehen verschiebt ihn.

### Effekte (rechts)

Alle Effekte lassen sich kombinieren; jeder hat einen Schalter **An** und klappt mit einem Klick auf seinen Titel ein. Von unten nach oben:

= Schatten | **Schlagschatten** (Richtung und Abstand), **Langer Schatten (3D)** – der Text entlang der Richtung extrudiert – oder **Perspektivischer Schatten**: der Text auf den **Boden** davor oder eine **Wand** dahinter gelegt, mit **Länge** und **Neigung**
= Umrandung 2 | eine zweite Umrandung um Umrandung 1
= Umrandung 1 | um den Text, mit **Abstand** (eine transparente Lücke) und **Dicke**
= Füllung | die Buchstaben selbst; **Richtung**: oben → unten, jede Zeile für sich, links → rechts, diagonal oder vom Rand zur Mitte
= Innenlinie | eine Linie in den Buchstaben, mit **Abstand** vom Rand und **Dicke**
= Relief | eine helle und eine dunkle Kante – die Buchstaben wirken erhaben; wähle, woher das Licht kommt

Jede Schicht hat ihre eigene **Farbe** und **Mischung**:

- **Voll** mit einer **Dichte** – unter 100 % wird die Farbe mit dem transparenten Hintergrund gerastert (zum Beispiel ein halbdurchsichtiger Schatten).
- **Mit Farbe 2 mischen** – eine gerasterte Mischung aus zwei Farben.
- **Zu Farbe 2 überblenden** / **Ausblenden** – entlang der Schicht: über die Umrandung, den Schatten entlang, in Richtung der Füllung.
- **Farbreihe** – alle C64-Reihen des Farbverlaufs.
- **Dithering**: jedes Verfahren des Farbverlaufs – Bayer, Blaues Rauschen, Linien, Punktgruppen, die Künstler-Stile und die Fehlerverteilungen. **Mischbreite** bestimmt, wie weich die Übergänge sind, **Umkehren** dreht die Überblendung um.

**Form der Umrandung**: **Rund** oder **Eckig**; Abstände werden auf dem Bildschirm gemessen, Umrandungen sind also gleichmäßig, obwohl Multicolor-Pixel doppelt so breit sind (oder **in Multicolor-Pixeln zählen**).

**Stil**: 20 fertige Looks (Umrandung, Schlagschatten, Chrom, Gold, Feuer, Eis, Neon, Comic, 3D-Block, Langer Schatten, Perspektive Boden und Wand, Geprägt, Demo-Logo …) – wähle einen mit **<** / **>** und ändere ihn nach Belieben. **Stil speichern …** behält deinen eigenen, **Stil löschen** entfernt ihn. Hires (streng) hat eigene Stile.

### C64-Prüfung

Viele Farben in einer Zelle sind mehr, als der C64 erlaubt. Die **C64-Prüfung** zeigt die Zellen des Pinsels auf dem Zellraster und markiert Zellen mit zu vielen Farben rot (Multicolor: 3 Farben und der Hintergrund, Hires: 2 Farben).

- **An die C64-Zellen anpassen** reduziert diese Zellen: Die meistbenutzten Farben bleiben, die anderen werden zur ähnlichsten davon.
- **Zellversatz** verschiebt das Raster innerhalb einer Zelle; **Beim Setzen am Zellraster einrasten** lässt den Pinsel genau auf diesem Raster landen, das Bild bekommt also das geprüfte Ergebnis. Ohne diese Option entscheidet der Konfliktmodus, wenn eine Zelle voll ist.

## [stamp] Meine Pinsel

Der Knopf in der Werkzeugleiste (oder **Pinsel → Meine Pinsel …**) öffnet ein Fenster mit allen Pinseln, die du im Ordner ` + "`brushes`" + ` des Arbeitsordners gespeichert hast – deine kleine Stempelsammlung. Klicke einen Pinsel an und **Als Pinsel verwenden** (oder doppelklicke ihn): Er wird zum Pinsel, und das Werkzeug wechselt zu **Punkte**, sodass jeder Klick ihn einmal stempelt. **Neu laden** liest den Ordner neu ein, z. B. nachdem du PNG-Dateien hineinkopiert hast.
`},
	{id: "patterns", title: "Muster", body: `
# Muster

Muster bestimmen, **welche Pixel** gemalt werden. Sie wirken mit jedem Werkzeug: Pinsel, Linien, Formen, Füllen und Sprühdose.

- Gesetzte Pixel des Musters werden in der aktuellen Farbe gemalt (Farbe 1 mit der linken, Farbe 2 mit der rechten Taste). Pixel in den **Lücken bleiben unverändert** – so kannst du ein Muster über vorhandene Grafik legen.
- Für ein zweifarbiges Muster füllst du die Fläche zuerst mit einer Farbe und malst dann das Muster in der anderen Farbe darüber.

## Die 42 Muster

Der Abschnitt zeigt sie in sechs Reihen zu je sieben:

- **Dichte**: Voll, 1/16, 1/8, 1/4, 3/8, Schachbrett 1/2, 5/8
- **Mehr Dichte und Punkte**: 3/4, 7/8, 15/16, Tupfen, Rauschen, feine Punkte, grobe Punkte
- **Linien**: waagerecht, lockere waagerechte, breite Streifen, senkrecht, lockere senkrechte, breite Spalten, Striche
- **Diagonalen**: Diagonale / und \, breite Diagonale / und \, Zickzack, Winkel, Treppen
- **Gitter und Karos**: Gitter, Kreuzschraffur, Kreuze, Rauten, Karo 2×2, Karo 4×4, Ziegel
- **Strukturen**: Fliesen, Gewebe, Korbgeflecht, Schuppen, Wellen, Noppen, Ringe

Die Dichte-Muster von 1/16 bis 15/16 sind ideal für Verläufe mit nur wenigen Farben. Fahre mit der Maus über ein Muster, um seinen Namen zu sehen.

## Große Muster

Nach den 42 kleinen Mustern folgen **42 große Muster**: 20 mit 16 × 16, 12 mit 32 × 32 und 10 mit 64 × 64 Bildschirmpixeln (Ziegel, Fischgrät, Schuppen, Herzen, Sterne, Waben, Holz, Gras, Wolken, Ketten, Verläufe, Strahlen und mehr). Sie sind immer **quadratisch auf dem Bildschirm**: in Multicolor ist ein Muster 8 × 16, 16 × 32 oder 32 × 64 C64-Pixel groß, in Hires 16 × 16, 32 × 32 oder 64 × 64. Deine eigenen Muster folgen am Ende der Liste. Die Liste rollt mit dem Mausrad.

## Deine eigenen Muster

- **Neues Muster …** (unter der Liste) öffnet den **Muster-Editor**: Größe wählen (16, 32 oder 64), mit der linken Taste malen, mit der rechten löschen, dazu Leeren, Umkehren, Spiegeln, Verschieben und Drehen. Die Vorschau zeigt das Muster gekachelt. **Speichern** behält es, **Als neu speichern** macht eine Kopie.
- **Bearbeiten …** oder ein **Rechtsklick** auf ein Muster öffnet es im Editor (ein eingebautes Muster wird als neues gespeichert).
- **Auswahl → Auswahl als Muster …** macht aus dem gewählten Bereich ein Muster: Jeder Pixel, der nicht die Hintergrundfarbe hat, wird ein gesetzter Pixel.
- Die Muster werden als kleine PNG-Dateien in einem **Musterordner** gespeichert. Beim ersten Speichern fragt das Programm einmal nach diesem Ordner und merkt ihn sich; **Optionen → Musterordner …** ändert ihn. Alle Bilder teilen sich diese Muster.

> Muster sind fest am Pixelraster ausgerichtet. So passen benachbarte Flächen nahtlos zusammen.
`},
	{id: "swap", title: "Farben tauschen", body: `
# Farben tauschen

Zwei Funktionen im Menü **Bearbeiten** tauschen Farben, ohne die Multicolor-Regeln zu verletzen. Beide ändern nur, woher eine Zelle ihre Farben holt (Bildschirmspeicher und Farb-RAM), die Zahl der Farben pro Zelle wächst also nie.

> Die **Hintergrundfarbe** ($D021) ist mit „B“ markiert. Sie kann nie die **zu ersetzende** Farbe sein, aber die **neue**: Dann werden die Pixel zu Hintergrundpixeln (` + "`%00`" + `) und folgen späteren Änderungen von $D021. „Beide Farben tauschen“ geht mit dem Hintergrund nicht. Um den Hintergrund selbst zu ändern, nimm **Farben → Hintergrund** in der Seitenleiste.

## Farbe im Bild tauschen

**Bearbeiten → Farbe im Bild tauschen …** ersetzt eine Farbe im ganzen Bild durch eine andere.

- Wähle die zu ersetzende Farbe in der oberen Reihe und die neue Farbe in der unteren.
- Das Fenster zeigt, wie viele Pixel und Zellen die Farbe benutzen.
- **Beide Farben tauschen (A ↔ B)**: A wird zu B und gleichzeitig B zu A.
- Enthält eine Zelle die neue Farbe schon, werden die Pixel zu ihr verschoben, und der alte Farbplatz wird frei.
- Ein Schritt: ` + "`Strg+Z`" + ` macht ihn rückgängig.

## Farbe in Zellen tauschen (Pinsel)

**Bearbeiten → Farbe in Zellen tauschen (Pinsel) …** oder der **Zelltausch-Knopf** in der Werkzeugleiste fragt nach den zwei Farben und macht die Maus dann zu einem **Zellpinsel**:

- Male über das Bild: In jeder **Zelle** (4 × 8 Pixel), die der Pinsel berührt, wird die erste Farbe zur zweiten. Die ganze Zelle ändert sich, nicht nur die Pixel unter dem Pinsel.
- Die Zellen unter dem Pinsel werden vor dem Klick hervorgehoben.
- Jede Zelle ändert sich nur einmal pro Strich, Hin-und-her-Malen schadet also nicht.
- Die **rechte** Maustaste tauscht andersherum (zweite Farbe → erste Farbe).
- Die Pinselgröße aus dem Pinsel-Abschnitt bestimmt, wie viele Zellen du auf einmal erreichst.
- Die Seitenleiste zeigt beide Farben, mit **Farben ändern …** und **Stopp**.
- Der Pinsel endet, sobald du **ein anderes Werkzeug** wählst (in der Werkzeugleiste oder mit seiner Taste) oder ` + "`Esc`" + ` drückst.
`},
	{id: "dither", title: "Dithering", body: `
# Auto-Dithering und Dither-Pinsel

> Beide Funktionen sind **experimentell**. Prüfe das Ergebnis in der Vorschau (oder mache es mit ` + "`U`" + ` rückgängig) – sie ersetzen kein sorgfältiges Pixeln von Hand.

Male dein Bild zuerst mit **einfarbigen Flächen** – dann lass das Programm die Grenzen zwischen den Farben mischen, so wie C64-Künstler es von Hand machen. Einfarbige Flächen bleiben, wie sie sind; nur die Stellen, an denen verschiedenfarbige Flächen aufeinandertreffen, werden gemischt.

- **Bearbeiten → Auto-Dithering …** (` + "`Umschalt+A`" + `) rastert das ganze Bild oder die Auswahl, mit Live-Vorschau.
- Der **Dither-Pinsel** (` + "`Umschalt+D`" + `, Werkzeugleiste) macht dasselbe nur dort, wo du malst. Fährst du über das Bild, werden die Pixel, die der Pinsel ändern würde, unter ihm angezeigt.

## Woher die Stile kommen

Die Dither-Stile wurden aus **16 von Hand gepixelten C64-Multicolor-Bildern** rekonstruiert. Jedes Bild wurde in seine 160 × 200 Multicolor-Pixel zurückverwandelt; dann wurden alle 8 × 8-Bereiche, die genau zwei Farben mischen (6381 Stück), gesammelt und ihre Muster gezählt. Für jede Gruppe von Bildern wurde die Füllreihenfolge (Dither-Matrix) an die häufigsten Muster angepasst.

Was die Analyse zeigte:

- Künstler mischen Farben **ähnlicher Helligkeit**: 54 % aller gemischten Paare liegen nur eine Helligkeitsstufe auseinander, 29 % zwei Stufen, mehr fast nie. C64-Dithering läuft also entlang von **Farbreihen** wie Schwarz → Blau → Lila → Hellrot → Gelb → Weiß.
- Das meiste Dithering liegt auf **jeder zweiten Zeile** („interlaced“) – so wirken die breiten Multicolor-Pixel feiner.
- Einzelne Bilder bevorzugen klare Musterfamilien: Scanlines, waagerechte Striche, Schachbretter, senkrechte Spalten oder verstreute Punkte.

## So funktioniert es

Das Programm folgt den Regeln, die Pixelkünstler für sauberes Dithering benutzen:

- **Zwei Farben pro Übergang.** Wo zwei Flächen aufeinandertreffen, werden nur diese beiden Farben gemischt – nie drei.
- **Wenige, saubere Stufen.** Der Übergang besteht aus Bändern mit je einem Muster: voll · 25 % · 50 % | 50 % · 25 % · voll. Das Muster läuft ohne Naht über die Grenze weiter.
- **Nur Farben ähnlicher Helligkeit**, die C64-Künstler wirklich mischen, werden verbunden. Andere Grenzen – die Silhouetten von Objekten – bleiben scharf.
- **Umrisse und kleine Details bleiben klar.** Dünne Linien und kleine Flächen werden nie gerastert, und in sie wird nichts hineingerastert.
- **Schmale Flächen behalten einen vollen Kern** – der Übergang frisst nie eine ganze Fläche.

## Die Stile

= Künstler | die häufigste Technik aller Bilder: 25 % = Schachbrettpunkte auf jeder zweiten Zeile, 50 % = jede zweite Zeile
= Scanlines | abwechselnde Zeilen mit verteilten Punkten – feine, ruhige Verläufe (Porträts, glänzende Objekte)
= Schachbrett | der Klassiker: 25 % = verteilte Punkte, 50 % = Schachbrett – weich und gleichmäßig (Haut, Wolken)
= Streifen | Linien, die sich zu Streifen verbreitern, immer parallel zur Grenze – grafisch, plakativ
= Farbe | Schattieren durch Abdunkeln (siehe unten)

## Farbe – Schattieren durch Abdunkeln

Statt zwei benachbarte Flächen zu mischen, dunkelt **Farbe** eine Farbe ab, indem sie sie mit einer **dunkleren Farbe** rastert. Zuerst sucht sie eine dunklere Farbe, die schon in der 4 × 8-Zelle ist (oder die Hintergrundfarbe); gibt es keine, nimmt sie eine dunklere Farbe aus den Farbreihen der Künstler, die in einen freien Platz der Zelle passt (Zellfarben „Ergänzen“).

- **Auto-Dithering** dunkelt jede Fläche in sauberen Stufen zu ihren dunkleren Nachbarn hin ab – wie ein weicher Schatten entlang von Kanten und Umrissen.
- Der **Dither-Pinsel** dunkelt alles ab, worüber du malst. **Dunkelheit** bestimmt den Anteil der dunkleren Farbe (25 / 50 / 75 %); male noch einmal darüber, um weiter abzudunkeln.

## Einstellungen

- **Breite** – wie weit der Übergang in jede Fläche reicht, in Pixelzeilen (ein Multicolor-Pixel zählt zwei Zeilen breit).
- **Stufen** – Dither-Stufen pro Seite: 1 = nur 50 %, 2 = 25 % und 50 % (empfohlen), 3 = 12 %, 25 % und 50 %. Mehr Stufen brauchen mehr Breite.
- **Kanten behalten** – höher = nur Farben sehr ähnlicher Helligkeit werden gemischt; alle anderen Grenzen bleiben hart.
- **Details** – Linien und Flächen, die dünner sind (Umrisse, Augen, Glanzlichter), werden nie gerastert.
- **Künstlerpaare** – nur Farbpaare, die C64-Künstler mischen, werden verbunden (gemessen in den 16 Bildern). Höher = strenger. 0 = jedes Paar ähnlicher Helligkeit.
- **Zwischenfarben** – für starke Kontraste: verbindet zwei zu weit auseinanderliegende Farben mit einer Farbe aus den Reihen der Künstler (zum Beispiel Schwarz → Dunkelgrau → Grau). Gut für große Verläufe wie Himmel, legt aber auch Farbbänder um Objekte, deshalb ist es standardmäßig aus.

## Zellfarben

Jede 4 × 8-Zelle kann nur vier Farben zeigen, das Programm muss also entscheiden, welche Farben eine Zelle benutzen darf:

= Behalten | jede Zelle behält genau ihre Farben. Fehlt einer Zelle die andere Farbe (z. B. eine Grenze genau auf einer Zellgrenze), kann nichts gemischt werden.
= Ergänzen | die vorhandenen Farben bleiben immer; Zwischenfarben kommen nur in freie Plätze. Nie ein Farbkonflikt. Empfohlen.
= Neu wählen | (nur Auto-Dithering) die drei Farben jeder Zelle werden neu gewählt – die weichste Mischung, aber kleine Details können die Farbe wechseln.

> Die Hintergrundfarbe ($D021) wird nie geändert.

## Farbabgleich

Wo eine Farbe ersetzt werden muss, weil eine Zelle voll ist, entscheidet der **Farbabgleich**, welche der erlaubten Farben am nächsten kommt: RGB, YUV, XYZ, Lab, OkLab oder nur die Helligkeit (siehe „Import & Umwandeln“).

## Tipps

- Male große Formen mit sauberen Flächen und Umrissen, nutze dann einmal das **Auto-Dithering** und verfeinere einzelne Stellen mit dem **Dither-Pinsel**.
- Die Ansicht **Änderungen** im Fenster zeigt genau, welche Pixel sich ändern.
- Malst du mit dem Dither-Pinsel noch einmal über dieselbe Stelle, wird weiter gemischt – wie mit einem Wischwerkzeug.
- **Einstellungen für den Pinsel verwenden** im Fenster übergibt Stil und Einstellungen an den Dither-Pinsel.
- Mit ` + "`Strg`" + ` malt der Dither-Pinsel einen geraden Strich.

-> import | Import & Umwandeln (Dithering von Fotos)
-> tips | Tipps für C64-Grafik
`},
	{id: "select", title: "Auswahl & Transformieren", body: `
# Auswahl und Transformieren

## Auswählen

Wähle das Auswahlwerkzeug (` + "`B`" + `) und ziehe einen Rahmen. ` + "`Strg+A`" + ` wählt das ganze Bild. Rechtsklick oder ` + "`Esc`" + ` hebt die Auswahl auf.

## Lasso und Zauberstab

Die Seitenleiste des Auswahlwerkzeugs wählt die **Form**:

- **Rechteck** – der klassische Rahmen.
- **Lasso** – um eine beliebige Fläche herumzeichnen; beim Loslassen schließt sich die Form.
- **Zauberstab** – eine Fläche anklicken: Alle verbundenen Pixel dieser Farbe werden gewählt. Mit ` + "`Umschalt`" + ` jeder Pixel dieser Farbe im ganzen Bild.

Verschieben, Kopieren, Löschen, die Transformationen und **Als Pinsel verwenden** nehmen dann nur die Pixel innerhalb der Lasso- oder Zauberstab-Fläche; alles andere im Rahmen bleibt transparent.

## Verschieben und kopieren

- Ziehen innerhalb der Auswahl verschiebt eine **Kopie** des Inhalts – das Original bleibt im Bild.
- Hältst du beim Ziehen ` + "`Umschalt`" + `, wird der Inhalt stattdessen **verschoben**: Die alte Stelle wird transparent (Hintergrund ` + "`%00`" + `).
- Ziehen einer schon schwebenden Auswahl mit ` + "`Strg`" + ` lässt eine Kopie zurück (Stempeln).
- Die Pfeiltasten verschieben um 1 Pixel, mit ` + "`Umschalt`" + ` um 4 Pixel.
- ` + "`Enter`" + ` setzt die Auswahl ins Bild, ` + "`Esc`" + ` bricht ab und stellt den vorigen Zustand wieder her.

## Griffe

- Die acht weißen Griffe ändern die Größe (` + "`Umschalt`" + ` an einer Ecke behält das Seitenverhältnis).
- Der runde Griffe über der Auswahl **dreht** sie (` + "`Umschalt`" + ` = 15°-Schritte).

## Transformationen

Links in der Seitenleiste (bei aktivem Auswahlwerkzeug) oder mit **Auswahl → Drehen, skalieren, scheren, Perspektive …**:

- **↔ / ↕** spiegeln (` + "`X`" + ` / ` + "`Y`" + `)
- **↻ / ↺** um 90° drehen (` + "`Z`" + ` / ` + "`Umschalt+Z`" + `)
- **½ / 2×** halbe oder doppelte Größe (` + "`H`" + ` / ` + "`Umschalt+H`" + `) – zum schnellen Verkleinern
- **Drehen** um jeden Winkel (−180° bis 180°)
- **Breite / Höhe** von 5 % bis 400 %
- **Scheren ↔ / ↕** – schräg stellen in beide Richtungen
- **Perspektive (Griffe)** – siehe unten

Alle Werte beziehen sich immer auf den **ursprünglichen** Inhalt, Ausprobieren kostet also nie Qualität. Drehungen werden auf dem Bildschirm berechnet und berücksichtigen die breiten Multicolor-Pixel.

> Auch das Ergebnis einer Transformation hält die Multicolor-Regeln ein. In vollen Zellen entscheidet der Konfliktmodus.

## Perspektive

Schalte **Perspektive (Griffe)** in der Seitenleiste, im Transformationsfenster oder mit **Auswahl → Perspektivgriffe** ein. Die Auswahl bekommt sechs Griffe: die vier Ecken und je einen in der Mitte zweier Kanten.

- **↔ Oben / unten**: Die Ecken der oberen und unteren Kante bewegen sich **nach links und rechts**.
- **↕ Links / rechts**: Die Ecken der linken und rechten Kante bewegen sich **nach oben und unten**.
- **Gegenläufig**: Ziehst du eine Ecke, bewegt sich die andere Ecke derselben Kante in die Gegenrichtung – die Auswahl bleibt ein symmetrisches Trapez.
- **Frei**: Jede Ecke bewegt sich für sich.
- Der Griffe in der **Mitte** einer Kante verschiebt die ganze Kante (eine schräge Perspektive).
- **Zurücksetzen** entfernt die Perspektive; Drehen, Größe und Scheren bleiben zusammen mit ihr nutzbar.

Die Verzerrung ist eine echte Perspektive: Die ferne Seite wird schmaler, und ihre Zeilen rücken näher zusammen.

Um einen **Pinsel** zu verzerren, nimm **Pinsel → Pinsel als Auswahl**, transformiere ihn und klicke wieder **Als Pinsel verwenden**.

## Biegen

Schalte **Biegen (Griffe)** in der Seitenleiste ein (oder **Auswahl → Biegegriffe**). Wähle **Waagerecht** oder **Senkrecht**:

- **Waagerecht**: Die Spalten bewegen sich entlang einer Kurve nach oben oder unten – die Auswahl biegt sich wie ein Bogen. Die zwei Griffe sitzen an der **oberen und unteren Kante**: nach oben oder unten ziehen bestimmt die Stärke, nach links oder rechts verschiebt den höchsten Punkt der Kurve.
- **Senkrecht**: Die Zeilen bewegen sich nach links oder rechts – die Auswahl biegt sich zur Seite. Die Griffe sitzen an der **linken und rechten Kante**: nach links oder rechts für die Stärke, nach oben oder unten für den höchsten Punkt.
- **Gerade richten** entfernt die Biegung. Biegen wirkt zusammen mit Drehen, Größe, Scheren und Perspektive.

**Pinsel → Pinsel biegen …** macht den Pinsel zur Auswahl mit eingeschalteten Biegegriffen; klicke **Als Pinsel verwenden**, wenn du fertig bist.

## Am Raster ausrichten

Mit **Am Raster ausrichten** (Seitenleiste oder Menü Auswahl) umfasst eine neue Auswahl immer ganze Zellen (8 × 8 Pixel auf dem Bildschirm) – ideal, um Zellen genau zu kopieren.

## In die andere Seite kopieren

**In die andere Seite kopieren** (Seitenleiste, Menü Auswahl oder Bearbeiten) kopiert die Auswahl – oder das ganze Bild, wenn nichts gewählt ist – der **aktiven Ebene** an **dieselbe Stelle** und auf **dieselbe Ebene** der anderen Seite (` + "`J`" + `). Pixel in der **Hintergrundfarbe werden ausgelassen**, die andere Seite scheint dort also durch. Beispiel: Zeichne ein Logo mit einem Loch in der Mitte, lege ein Muster auf die andere Seite und kopiere das Logo darauf – im Loch bleibt das Muster sichtbar. Rückgängig auf der anderen Seite holt den alten Zustand zurück.

## Zwischenablage

` + "`Strg+C`" + ` kopiert, ` + "`Strg+X`" + ` schneidet aus, ` + "`Strg+V`" + ` fügt an der Mausposition ein, ` + "`Del`" + ` löscht den Inhalt der Auswahl.
`},
	{id: "view", group: "Ansicht", title: "Zoom, Ansicht & Raster", body: `
# Zoom, Ansicht und Raster

## Zoomen

- **Mausrad** über dem Bild: an der Mausposition hinein-/herauszoomen.
- ` + "`>`" + ` und ` + "`<`" + ` oder die Lupen-Knöpfe in der Werkzeugleiste.
- ` + "`0`" + `, ` + "`Strg+0`" + ` oder ` + "`Home`" + `: ins Fenster einpassen. ` + "`Strg+1`" + `: 100 % (320 × 200 Bildschirmpixel).
- Zoomstufen von 1× bis 32×.

## Ansicht verschieben

- ` + "`Leertaste`" + ` halten und ziehen, mit der **mittleren Maustaste** ziehen oder das Verschiebe-Werkzeug nutzen.
- ` + "`Umschalt`" + `+Mausrad rollt waagerecht, ` + "`Strg`" + `+Mausrad senkrecht.
- Die Pfeiltasten verschieben die Ansicht, wenn keine Auswahl besteht.
- Klicken oder ziehen im **Navigator** unten links.

## Raster

` + "`G`" + ` (oder der Raster-Knopf) schaltet das Raster ein und aus. Das Standardraster **8 × 8** zeigt genau die Farbzellen des Multicolor-Modus.

Mit **Ansicht → Gitter einstellen …** (` + "`Umschalt+G`" + ` oder Rechtsklick auf den Raster-Knopf) stellst du ein:

- **Breite und Höhe in Bildschirmpixeln** (Raster über 320 × 200). Ein Multicolor-Pixel ist 2 Bildschirmpixel breit, die Breite ändert sich also in Zweierschritten.
- **Versatz**, **Deckkraft** und **Farbe** (automatisch = invertiert, damit es auf jeder Farbe sichtbar ist).
- Vorgaben: 8×8 (Zelle), 16×16, 32×32, 2×1 (ein Pixel), 4×4 und **Sprite 24×21** (ein Multicolor-Sprite mit 12 × 21 Pixeln).

**Ansicht → Sprite-Raster (24×21)** wechselt direkt zwischen Sprite-Raster und Zellraster. Zeichne Sprites darin und übernimm sie mit Import (als Raster) in den **Sprite-Editor**.

{MACNOTE}

## Gespiegelte Ansicht (Umschalt+M)

` + "`Umschalt+M`" + ` zeigt das Bild links ↔ rechts gespiegelt. Ein kurzer Blick auf das gespiegelte Bild zeigt Fehler in den Proportionen, die du nicht mehr bemerkst. Nur die **Ansicht** ändert sich – das Bild bleibt unverändert, und du kannst weitermalen. In der Ecke steht „GESPIEGELTE ANSICHT“; ` + "`Umschalt+M`" + ` schaltet zurück.

## CRT-Vorschau (Umschalt+V)

Ein eigenes Fenster zeigt das Bild mit Rahmen wie auf einem Fernseher. Es blockiert das Programm nicht: Male weiter, die Vorschau folgt jeder Änderung. Ziehe es an seiner Titelleiste.

- **100 %** – 384 × 272 Bildschirmpixel, die echte Größe eines C64-Bildes mit Rahmen; **200 %** doppelt so groß. Passt das Fenster nicht, wird der mittlere Teil gezeigt.
- **CRT** an: Scanlines, das leicht weiche Bild und das Farbbluten von PAL – gut zum Beurteilen von Dithering. Aus: scharfe Pixel.

## Lupe (F6)

**Ansicht → Lupe** (` + "`F6`" + `) öffnet ein kleines schwebendes Fenster, das den Bereich um die Maus stark vergrößert zeigt – während das Bild selbst in einem Zoom bleibt, in dem du das Ganze siehst. Du kannst **in der Lupe malen** wie im Bild; solange die Maus im Fenster ist, bleibt der gezeigte Bereich stehen. Die Knöpfe in ihrer Titelleiste (oder das Mausrad darüber) ändern den Zoom. Ziehe das Fenster an seiner Titelleiste.

## Weitere Anzeigehilfen

- **Pixelraster** (` + "`M`" + `): dünne Linien um jeden Pixel ab Zoom 4×.
- **Zelle unter der Maus hervorheben**: gestrichelter Rahmen um die aktuelle Zelle.
- **Rahmen zeigen**: zeigt den C64-Rahmen in der Rahmenfarbe ($D020), wie auf einem Fernseher.
`},
	{id: "layers", title: "Ebenen & Vorlage", body: `
# Ebenen

Ein Bild hat eine **Vorlage** (Ebene 1) und bis zu **15 Malebenen** (Seitenleiste **Ebenen** oder Menü **Ebene**). Am Anfang gibt es drei Malebenen (2 unten, 4 oben).

= Ebene 1 | die **Vorlage**: ein beliebiges Bild zum Abzeichnen, ihre Farben spielen keine Rolle
= Ebene 2 | Malebene **ganz unten** – geladene und importierte Bilder landen hier
= weitere Ebenen | jede liegt über der vorigen; die Liste zeigt die oberste Ebene unten in der Liste

## Malebenen

- Am Anfang ist nur **Ebene 2** aktiv; die oberen Ebenen sind **ausgeschaltet**. Der Schalter neben dem Titel des Ebenen-Abschnitts (oder **Ebene → Obere Ebenen benutzen (3+)**) schaltet sie ein und aus. Solange sie an sind, lässt sich jede Ebene einzeln zeigen oder verbergen.
- **Klicke eine Ebene an** (oder drücke ` + "`2`" + `, ` + "`3`" + `, ` + "`4`" + ` für die ersten drei), um auf ihr zu malen. Die aktive Ebene ist hervorgehoben und steht in der Statusleiste. Alle Werkzeuge malen in die aktive Ebene; Auswahl, Auto-Dithering, Dither-Pinsel, Verschmieren und Farbverlauf wirken ebenfalls auf sie.
- **+ Neu** fügt eine leere Ebene über der aktiven hinzu (bis zu 15 Malebenen, 16 mit der Vorlage). **Löschen**, **Duplizieren**, **↑ Hoch** / **↓ Runter** (Reihenfolge ändern), **Zusammenführen ↓** (in die Ebene darunter) und **Umbenennen …** wirken auf die aktive Ebene. Dieselben Befehle stehen im Menü **Ebene**.
- Pixel, die du auf einer Ebene nicht bemalt hast, sind **transparent**: Die Ebenen dahinter scheinen durch. Wo keine Ebene einen Pixel hat, siehst du die Hintergrundfarbe.
- Der **Radierer** (` + "`W`" + `) macht Pixel der aktiven Ebene wieder transparent. **Aktive Ebene leeren** leert die ganze aktive Ebene.
- Das **Augen-Symbol** zeigt oder verbirgt eine Ebene. Ausgeschaltete Ebenen sind unsichtbar, ihre Farben zählen aber weiter für die Zellregeln.
- **Andere Ebenen bei Konflikten schützen** (im Ebenen-Abschnitt oder Menü **Ebene**): Ist eine Zelle voll, dürfen nur Farben ersetzt werden, die allein die **aktive** Ebene benutzt. Die anderen Ebenen bleiben genau, wie sie sind; gehört jede Farbe der Zelle einer anderen Ebene, wird der Pixel blockiert. Das ist nützlich mit dem Konfliktmodus „Seltenste Farbe ersetzen“, während du an einer Ebene arbeitest.

> **Die Multicolor-Regeln gelten für alle normalen Ebenen zusammen.** In jeder 4 × 8-Zelle dürfen alle Ebenen zusammen die Hintergrundfarbe und höchstens drei Farben benutzen – **auch wenn eine Ebene verborgen ist**. Jede Kombination sichtbarer Ebenen ist so immer ein gültiges C64-Bild. Die Zellinfo markiert Farben, die nur aus verborgenen Ebenen kommen.

## Freie Ebenen

Der Knopf **F** einer Ebene (oder **Ebene → Freie Ebene**) macht sie zu einer **freien Ebene**: Auf ihr kannst du **jede Farbe überall** malen, die Multicolor- oder Hires-Regeln gelten nicht. Die anderen Ebenen behalten ihre Regeln, und eine freie Ebene **ändert nie die Ebenen darunter** – ihre Farben zählen nicht für deren Zellen. Ideal zum Skizzieren, für Details, die du zuerst platzieren willst, oder für Effekte, die später reduziert werden.

Ein Bild mit freien Ebenen ist noch kein gültiges C64-Bild. Speicherst du es als KLA, Art Studio, Doodle oder PRG, warnt ein Fenster und zeigt eine **Vorschau**: Alle Ebenen werden zusammengeführt, und jede Zelle bekommt ihre **häufigsten Farben**. Wechsle zwischen **Umgewandelt**, **Bild** und **Geteilt**, dann **Umgewandelt speichern**. Deine Ebenen bleiben, wie sie sind. PNG und die Projektdatei behalten alles so, wie du es siehst. Mit dem **Zellen-Reparaturpinsel** kannst du vorher selbst bestimmen, welche Farben bleiben.

Was du siehst (die sichtbaren Ebenen), speicherst du als KLA, PNG oder PRG. Um die Ebenen (mit Namen, Reihenfolge und Frei-Markierung) zu behalten, speichere als **Projekt (.c64dp)**.

Pixel, die in der Hintergrundfarbe gemalt sind, folgen dem Hintergrund: Änderst du $D021, ändern sie sich mit (wie %00-Pixel auf einem echten C64).

## Ebene 1: Vorlage

Lade ein PNG-, BMP-, JPG- oder GIF-Bild als Vorlage (**Datei → Vorlage laden …**, der Knopf in der Seitenleiste oder das Menü **Ebene**). Die Vorlage wird **nicht** Teil der C64-Grafik – sie dient nur zum Abzeichnen.

- **Augen-Symbol** oder Taste ` + "`T`" + `: zeigen/verbergen.
- **Deckkraft** 0–100 %.
- **Über dem Bild**: Die Vorlage liegt halbdurchsichtig über deiner Zeichnung.
- **Unter dem Bild**: Die Vorlage scheint nur durch Pixel mit dem Hintergrund-Bitpaar ` + "`%00`" + ` durch. So siehst du, was noch nicht bemalt ist.
- **Strecken / Einpassen / Füllen** bestimmt, wie die Vorlage auf 320 × 200 abgebildet wird.
- **Vorlage in C64-Bild umwandeln …** öffnet den Umwandler mit allen Einstellungen. Wie beim Öffnen oder Importieren eines Bildes ersetzt das alle Ebenen (Rückgängig holt sie zurück).

## Reserveseite

Wie in Deluxe Paint gibt es eine zweite Seite. ` + "`J`" + ` wechselt zwischen beiden Seiten, **Bearbeiten → Bild auf andere Seite kopieren** hält eine Sicherung bereit. Jede Seite hat ihre eigenen Ebenen, ihren eigenen Verlauf der Schritte und ihre eigene Animation.
`},
}
