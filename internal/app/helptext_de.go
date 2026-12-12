package app

// helpTopicsDE: die Hilfe auf Deutsch (gleiche ids wie helpTopics).
var helpTopicsDE = joinHelp(helpDE1, helpDE2, helpDE3)

func joinHelp(parts ...[]helpTopic) []helpTopic {
	var out []helpTopic
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

var helpDE1 = []helpTopic{
	{id: "start", group: "Erste Schritte", title: "Erste Schritte", body: `
# Willkommen bei C64 DPainter

C64 DPainter ist ein Malprogramm für Bilder in den **Bitmap-Modi** des Commodore 64: **Multicolor**, **Hires** und **Hires frei**. Alles, was du malst, hält sich automatisch an die Regeln des Grafikchips VIC-II. Was du auf dem Bildschirm siehst, kann ein echter C64 genau so anzeigen.

Beim Start und mit **Datei → Neu** wählst du den Modus (siehe „Grafikmodi“).

## Dein erstes Bild in fünf Schritten

- Wähle rechts in der Werkzeugleiste ein Werkzeug, zum Beispiel **Freihand** (Taste ` + "`D`" + `).
- Klicke mit der **linken** Maustaste eine Farbe in der Palette unten rechts an – das ist **Farbe 1**. Die **rechte** Maustaste wählt **Farbe 2**.
- Male mit der linken Maustaste in Farbe 1, mit der rechten in Farbe 2.
- Das Mausrad zoomt hinein und heraus. Halte die **Leertaste** und ziehe, um die Ansicht zu verschieben.
- Speichere mit ` + "`Strg+S`" + ` als Koala-Datei (.kla) oder nutze **Datei → Exportieren** für PNG oder ein startbares C64-Programm (.prg).

> **Wichtig:** Jede Zelle aus 4×8 Pixeln kann höchstens 4 Farben enthalten, und eine davon ist die Hintergrundfarbe, die das ganze Bild teilt. Ist eine Zelle voll und du malst eine fünfte Farbe, blinkt die Zelle rot. Siehe „Multicolor-Regeln“.

{MACNOTE}

-> rules | Die Multicolor-Regeln verstehen
-> modes | Multicolor, Hires und Hires frei
-> import | Ein 320×200-Bild importieren und umwandeln
-> ui | Die Oberfläche im Überblick
-> keys | Alle Tastenkürzel
`},
	{id: "ui", title: "Die Oberfläche", body: `
# Die Oberfläche

Der Aufbau folgt **Deluxe Paint** und **PyDPainter**: oben die Menüleiste, rechts die Werkzeugleiste mit der Palette, in der Mitte die Zeichenfläche. Links liegt eine Seitenleiste mit allen Einstellungen (ein- und ausblenden mit ` + "`Tab`" + `).

## Menüleiste

Befehle für Datei, Bearbeiten, Auswahl, Ebenen, Pinsel, Animation, Werkzeuge und Ansicht, die Optionen (Palette, Malmodi, Farbkonflikte, Thema, Größe der Oberfläche) und diese Hilfe. Das Sonne/Mond-Symbol oben rechts wechselt zwischen hellem und dunklem Thema.

## Sprache

Der Knopf mit dem Sprachkürzel oben rechts (zum Beispiel **DE**) links neben dem Sonne/Mond-Symbol wählt die Sprache der Oberfläche: English, Deutsch, Español, Français, Nederlands, Italiano, Dansk, Norsk, Suomi oder Svenska. Die Wahl wird gespeichert. Die Hilfe und das Fenster „Über“ sind auf Deutsch, wenn Deutsch gewählt ist, und für alle anderen Sprachen auf Englisch.

**Optionen → Größe der Oberfläche** macht die ganze Oberfläche 100 %, 200 % oder 300 % groß; das Fenster passt sich an. Größen, die nicht auf deinen Bildschirm passen, sind ausgegraut.

## Werkzeugleiste (rechts)

- Oben: zwölf **Pinsel-Vorgaben** (rund, eckig und Raute, verschiedene Größen).
- Darunter: die **Werkzeuge**. Geteilte Knöpfe (Rechteck, Kreis, Ellipse): die obere linke Hälfte für die Umrandung, die untere rechte Hälfte für die gefüllte Form.
- Ein **Rechtsklick** auf einen Werkzeugknopf öffnet seine Hilfe oder Einstellungen (Raster, Vorlage, Zoom, Farbverlauf).
- Die Anzeige von **Farbe 1 / Farbe 2**. Ein Klick darauf tauscht beide Farben.
- Die **Palette** mit den 16 C64-Farben. „B“ markiert die Hintergrundfarbe (Strg+Klick auf eine Farbe macht sie zum Hintergrund).

## Seitenleiste (links)

- **Auswahl** (nur mit dem Auswahlwerkzeug): drehen, skalieren, scheren.
- **Symmetrie** (solange sie an ist): Achsen und Spiegelmodus.
- **Dither-Pinsel** / **Verschmieren** / **Schattieren** / **Farbverlauf** (nur mit diesen Werkzeugen): ihre Einstellungen.
- **Klick auf einen Abschnittstitel** (Pinsel, Muster, Farben, Ebenen, Zelle unter der Maus, Navigator …) klappt den Abschnitt ein und aus. Das spart Platz und bringt Ruhe; bei jedem Start sind alle Abschnitte offen.
- **Pinsel**: Form (rund, eckig, Raute, eigener), Größe 1–16, Vorschau, Einstellungen der Sprühdose.
- **Muster**: Füllmuster für alle Werkzeuge, eine rollbare Liste mit deinen eigenen Mustern am Ende (beim Dither-Pinsel ausgeblendet).
- **Farben**: Hintergrund ($D021), Rahmen ($D020) und das Verhalten bei Farbkonflikten.
- **Ebenen**: die Vorlage (Ebene 1) und bis zu 15 Malebenen (Klick = darauf malen, Auge = zeigen/verbergen, **F** = freie Ebene); Knöpfe für neu, löschen, duplizieren, nach oben/unten, zusammenfügen und umbenennen.
- **Zelle unter der Maus**: die vier Farben der Zelle und welche Bitpaare frei sind.
- **Navigator**: das ganze Bild in klein; klicken oder ziehen wählt den sichtbaren Bereich.

## Dialogfenster

Alle Dialogfenster (Hilfe, Über, Palette, Raster, Import, Transformieren …) lassen sich im Programmfenster verschieben: an der **Titelleiste** ziehen. Ein **Doppelklick** auf die Titelleiste zentriert das Fenster wieder. Jedes Fenster merkt sich seinen Platz, bis du das Programm beendest.

**Textfelder** (Textwerkzeug, Testtext des Schrift-Editors, das eingebaute Dateifenster): Klick setzt den Cursor, Ziehen oder ` + "`Umschalt+Pfeile`" + ` markiert, Doppelklick markiert alles; ` + "`Home`" + ` / ` + "`End`" + `, ` + "`Backspace`" + `, ` + "`Del`" + ` und ` + "`Strg+A`" + ` funktionieren wie gewohnt.

Das Fenster **Drehen, skalieren und scheren** dunkelt das Bild nicht ab – du kannst es zur Seite schieben und zusehen, wie sich die Auswahl ändert.

## Verlauf der Schritte

**Bearbeiten → Verlauf der Schritte …** zeigt die letzten Schritte als kleine Bilder, den ältesten oben. Ein Klick auf einen Zustand geht dorthin zurück – oder wieder vor: graue Einträge sind rückgängig gemachte Schritte, die du wiederherstellen kannst. Solange du nichts Neues malst, geht kein Schritt verloren.

## Statusleiste (unten)

Links stehen Hinweise zum aktiven Werkzeug oder Meldungen. In der Mitte: Position, Zelle, Bitpaar und Farbe unter der Maus. Rechts: Ebene, Zoom, Palette und Konfliktmodus.
`},
	{id: "rules", title: "Multicolor-Regeln", body: `
# Die Multicolor-Regeln

Im Multicolor-Bitmap-Modus hat das Bild **160 × 200 Pixel**. Jeder Pixel besteht aus zwei Bits (einem **Bitpaar**) und ist deshalb doppelt so breit wie hoch. Das Bild ist in **40 × 25 Zellen** zu je **4 × 8 Pixeln** eingeteilt.

Das Bitpaar eines Pixels entscheidet, **woher** seine Farbe kommt:

@cells

- ` + "`%00`" + ` – Hintergrundfarbe aus Register **$D021**. Sie gilt für das ganze Bild.
- ` + "`%01`" + ` – Bits 4–7 des passenden Bytes im **Bildschirmspeicher** (normalerweise $0400–$07E7).
- ` + "`%10`" + ` – Bits 0–3 desselben Bytes im Bildschirmspeicher.
- ` + "`%11`" + ` – das passende Byte im **Farb-RAM** ($D800–$DBE7).

Also: **Jede Zelle kann höchstens 4 Farben haben** – die gemeinsame Hintergrundfarbe und drei frei gewählte Farben.

## Wie das Programm die Regeln einhält

Du malst einfach mit einer der 16 Farben. Das Programm findet für jeden Pixel automatisch das passende Bitpaar:

- Ist die Farbe die Hintergrundfarbe, wird ` + "`%00`" + ` verwendet.
- Gehört die Farbe schon zu einem Bitpaar der Zelle, wird dieses Bitpaar verwendet.
- Ist ein Bitpaar frei (kein anderer Pixel der Zelle benutzt es), bekommt es die neue Farbe.
- Sonst ist die Zelle **voll**. Was dann passiert, stellst du unter „Farbkonflikte“ ein.

> Übermalst du den einzigen Pixel, der eine Farbe benutzt, wird sein Bitpaar frei. So kannst du eine Farbe immer „tauschen“, indem du alle ihre Pixel in der Zelle übermalst.

## Die Hintergrundfarbe ändern

Die Hintergrundfarbe stellst du links unter **Farben** ein (oder ` + "`Strg`" + `+Klick auf eine Palettenfarbe). Wie auf einem echten C64 ändern sich dabei **alle** Pixel mit dem Bitpaar ` + "`%00`" + ` auf einmal.

-> conflict | Einstellungen für Farbkonflikte
-> tech | Technischer Hintergrund (Speicher, Register)
`},
	{id: "modes", title: "Grafikmodi: Hires", body: `
# Grafikmodi: Multicolor, Hires und Hires frei

Beim Programmstart und mit **Datei → Neu** fragt ein Fenster nach dem Modus des neuen Bildes. Drücke **1**, **2** oder **3** oder klicke eine Karte an. Jede Seite hat ihren eigenen Modus; beim Öffnen einer Datei gilt der Modus der Datei.

= Multicolor | 160 × 200 Pixel, doppelt so breit; 4 × 8-Zellen mit dem Hintergrund und 3 Farben (siehe „Multicolor-Regeln“)
= Hires | 320 × 200 Pixel; 8 × 8-Zellen mit je **2 Farben**
= Hires frei | 320 × 200 Pixel mit **allen 16 Farben überall**

## Hires (Standard-Bitmap-Modus)

Im Standard-Bitmap-Modus des C64 ist jeder Pixel ein Bit. Jede 8 × 8-Zelle holt ihre zwei Farben aus dem Bildschirmspeicher: das obere Nibble für die gesetzten Bits, das untere für die gelöschten. Eine gemeinsame Hintergrundfarbe gibt es nicht.

- Die Farbe **Papier** (in der Seitenleiste dort, wo Multicolor den Hintergrund zeigt) ist die Farbe leerer Pixel – wo keine Ebene etwas gemalt hat. Sie zählt als eine der zwei Farben einer Zelle, solange die Zelle noch leere Pixel hat.
- Hat eine Zelle schon zwei Farben, wird eine dritte wie bei Multicolor behandelt: **blockieren**, **die seltenste Farbe ersetzen** oder **die ähnlichste Farbe nehmen** (Seitenleiste oder Optionen). Das Papier wird nie ersetzt; **Andere Ebenen schützen** wirkt auch hier.
- Der Radierer entfernt einen Pixel nur, wenn die Papierfarbe noch in die Zelle passt.
- Die Regeln zählen alle Ebenen zusammen, als wären alle sichtbar.
- Alle Werkzeuge, Muster, die Auswahl mit allen Transformationen und der Perspektive, Text, Farbverläufe, Verschmieren, Schattieren, Symmetrie, Vorlagen und der Import funktionieren in Hires. **Auto-Dithering** und der **Dither-Pinsel** gibt es nur für Multicolor-Bilder.

## Hires frei

Male mit allen 16 Farben ohne Zellregeln – praktisch für Skizzen und für Bilder, an denen du noch arbeitest. Nichts wird markiert oder blockiert; die Zellinfo in der Seitenleiste zeigt die Farben der Zelle unter der Maus.

Beim Export für den C64 (Art Studio, Doodle, PRG) behält jede Zelle ihre zwei häufigsten Farben; die anderen Pixel bekommen die nähere der beiden. PNG und die Projektdatei behalten alle Farben. Den **Zellen-Reparaturpinsel** kannst du nutzen, um vorher selbst zu entscheiden, wo welche Farben bleiben.

## Dateien

- **Projekt (.c64dp)** behält den Modus, die Ebenen und die Vorlage.
- **Art Studio Hires (.art, .aas, .hpi)**: 9009 Bytes, Ladeadresse $2000: Bitmap, Bildschirmspeicher und Rahmenfarbe.
- **Doodle (.dd, .ddl)**: 9218 Bytes, Ladeadresse $5C00: Bildschirmspeicher bei $5C00, Bitmap bei $6000.
- **PNG** 320 × 200, 384 × 272 mit Rahmen oder 2× / 4× größer.
- **C64-Programm (.prg)**: ein Betrachter für das Hires-Bild (Bitmap bei $2000, Bildschirmspeicher bei $0400, $D016 = $08). Die **Leertaste** setzt den C64 zurück.

Koala und das PNG mit 160 × 200 gibt es nur für Multicolor-Bilder.

-> sideborder | Seitenrand-Sprites (Multicolor, experimentell)
`},
	{id: "sideborder", title: "Seitenrand-Sprites (experimentell)", body: `
# Seitenrand-Sprites (experimentell)

**Ebene → Seitenrand-Sprites** öffnet den Seitenrand eines Multicolor-Bildes: Links und rechts vom Bild kannst du in den Rahmen malen. Auf dem C64 geht das mit Sprites – ein Trick aus Demos. Die Funktion ist **experimentell** und läuft nur auf **PAL**-Rechnern.

## Was du malen kannst

- Jede Seite hat einen Streifen von **12 × 200 Multicolor-Pixeln** (24 Bildschirmpixel breit, eine Spritebreite) direkt neben dem Bild.
- Jeder Streifen besteht aus **10 Sprites** von 12 × 21 Pixeln untereinander. Das Raster zeigt diese Blöcke.
- Jeder Block darf **3 Farben** benutzen: seine eigene Spritefarbe sowie **Multicolor 1** und **Multicolor 2**, die alle Sprites teilen. **Transparente** Pixel zeigen die **Hintergrundfarbe** ($D021) – der offene Rahmen zeigt den Hintergrund, nicht die Rahmenfarbe.
- Malen mit der Hintergrundfarbe macht Pixel transparent; der Radierer ebenso.
- Eine neue Farbe wird zuerst die eigene Farbe des Blocks. Eine Farbe, die andere Blöcke schon benutzen, wird eine gemeinsame Multicolor-Farbe, solange eine frei ist. Ist ein Block voll, entscheidet der Konfliktmodus (blockieren, die eigene Farbe des Blocks ersetzen oder die ähnlichste Farbe nehmen), und der Block blinkt rot.
- Der Abschnitt **Seitenrand-Sprites** in der Seitenleiste zeigt die beiden gemeinsamen Farben: Klick setzt sie auf Farbe 1 (Rechtsklick: Farbe 2) – alle ihre Pixel ändern sich mit. Er zeigt auch die Farbe des Blocks unter der Maus.
- Die allererste **Zeile des linken Streifens** kann der C64 nicht anzeigen (der Rahmen öffnet links eine Zeile später), sie bleibt also leer.

Punkte, Freihand, Linien, Kurven, Formen, Füllen, Sprühdose, Radierer und Pipette funktionieren in den Streifen. Auswahl, Farbverläufe, Verschmieren, Schattieren, Dithering und Text wirken nur im Bild.

## Speichern und exportieren

- **Projekt (.c64dp)** behält die Sprites; auch beim Schließen des Seitenrands bleiben sie erhalten.
- **Datei → Exportieren → PNG 384 × 272 mit Rahmen** zeigt den offenen Rahmen genau wie der C64.
- **Datei → Exportieren → C64-Programm mit Seitenrand (.prg)** – ein Programm, das das Bild mit offenem Rahmen zeigt. Starten wie das normale Programm; die **Leertaste** setzt den C64 zurück.
- **Datei → Exportieren → ACME-Quelltext mit Seitenrand (.asm)** – dasselbe Programm als kommentierter Assembler-Quelltext: ` + "`acme --cpu 6510 --format cbm --outfile picture.prg picture.asm`" + `.

Koala, das normale PRG und die anderen PNGs enthalten nur das Bild.

## So arbeitet das Programm

= Speicher | VIC-Bank 1: Bildschirm $4000 und eine Kopie bei $4400, Sprites $4800, Bitmap $6000
= Sprites | Sprite 2 bei x = 0 (links), Sprite 3 bei x = 344 (rechts), beide Multicolor
= Multiplexer | beide Sprites werden alle 21 Zeilen nach unten versetzt und bekommen neue Zeiger und Farben
= Timing | ein stabiler Raster-Interrupt startet zyklusgenauen Code für die Rasterzeilen 29–250
= Rahmen | in jeder Zeile schaltet ` + "`sty $d016`" + ` in Zyklus 56 auf 38 Spalten und ` + "`stx $d016`" + ` zurück auf 40

In Badlines hält der Prozessor mitten in ` + "`sty $d016`" + ` an und beendet den Befehl genau in Zyklus 56. Die Sprite-DMA hält den Prozessor am Ende jeder Zeile an, deshalb beginnt jede Zeile wieder in Zyklus 3. Das Programm wurde im Emulator VICE (x64sc) geprüft; bitte erzähl uns, wie es auf deinem echten C64 läuft.
`},
	{id: "conflict", title: "Farbkonflikte", body: `
# Farbkonflikte

Ein Konflikt entsteht, wenn du eine **fünfte** Farbe in eine Zelle malen willst, die schon den Hintergrund und 3 Farben benutzt. Die Zelle blinkt rot. Unter **Optionen → Farbkonflikt** oder links unter **Farben** wählst du, was passiert:

## Blockieren (streng, Standard)

Der Pixel wird **nicht** gesetzt. Sonst ändert sich nichts im Bild. Das ist die sicherste Einstellung, wenn du genau bestimmen willst, welche Farben in welcher Zelle landen.

## Seltenste Zellfarbe ersetzen

Die Farbe, die in der Zelle von den **wenigsten Pixeln** benutzt wird, wird durch die neue Farbe ersetzt. Die anderen Pixel dieser Farbe in der Zelle ändern sich mit. Praktisch zum schnellen Umfärben.

## Ähnlichste Zellfarbe nehmen

Statt der gewünschten Farbe wird die **ähnlichste** der vier vorhandenen Zellfarben gemalt. Gut zum Schattieren und für die Sprühdose.

> Egal, was du wählst: Das Bild verletzt nie die Regeln. Der Modus entscheidet nur, wie der Konflikt gelöst wird.

## Tipps gegen Konflikte

- Nimm die häufigste Farbe deines Bildes als Hintergrund.
- Schalte das 8×8-Raster ein (` + "`G`" + `). Jedes Quadrat ist genau eine Zelle.
- Achte links auf **Zelle unter der Maus**: Du siehst sofort, welche Bitpaare noch frei sind.
- Lege Farbübergänge möglichst auf Zellgrenzen.
- Mit dem **Schablonen**-Modus (Optionen → Malmodi) schützt du fertige Farben vor dem Übermalen.
`},
	{id: "colors", title: "Farben & Paletten", body: `
# Farben und Paletten

Der C64 hat genau **16 feste Farben**. Andere Farben kann das Programm nicht verwenden.

@palette

## Farbe 1 und Farbe 2

- **Linksklick** auf eine Palettenfarbe wählt Farbe 1 (gemalt mit der linken Maustaste).
- **Rechtsklick** wählt Farbe 2 (gemalt mit der rechten Maustaste).
- ` + "`Strg`" + `+Klick setzt die **Hintergrundfarbe** ($D021). Sie ist in der Palette mit **B** markiert.
- ` + "`[`" + ` und ` + "`]`" + ` schalten Farbe 1 durch die Palette.
- Die **Pipette** (` + "`,`" + ` oder ` + "`Alt`" + `+Klick) nimmt eine Farbe aus dem Bild.

## Paletten

Die 16 Farben sehen auf jedem Fernseher und in jedem Emulator etwas anders aus. Deshalb gibt es viele **Deutungen** der Palette (Pepto, Colodore, VICE, CCS64 und viele mehr; Quelle: c64gfx.com). Wähle eine mit **Optionen → Palette wählen** oder der Taste ` + "`P`" + `. Die Pfeiltasten gehen durch die Liste und zeigen die Wirkung sofort.

> Die Palette ändert nur die **Anzeige** und den **PNG-Export**. KLA- und PRG-Dateien speichern Farbnummern (0–15) – ein C64 zeigt immer seine eigenen Farben.

Beim **Import** von PNG/BMP wird mit der gewählten Palette verglichen. Ein PNG, das mit derselben Palette exportiert wurde, lässt sich deshalb ohne Verlust wieder öffnen.

## Rahmenfarbe

Die Rahmenfarbe ($D020) gehört nicht zum Bild. Sie wird nur auf dem Bildschirm gezeigt und für den Export „PNG mit Rahmen“ und das C64-Programm (.prg) verwendet.
`},
}
