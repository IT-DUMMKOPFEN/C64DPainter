package app

var helpTopics = []helpTopic{
	{id: "start", group: "Getting started", title: "First steps", body: `
# Welcome to C64 DPainter

C64 DPainter is a paint program for pictures in the **bitmap modes** of the Commodore 64: **multicolor**, **hires** and **hires free**. Everything you paint automatically follows the rules of the C64's VIC-II graphics chip. What you see on screen is exactly what a real C64 can display.

At the start and with **File → New** you choose the mode (see "Graphics modes").

## Your first picture in five steps

- Pick a tool in the toolbox on the right, for example **Freehand** (key ` + "`D`" + `).
- Click a color in the palette at the bottom right with the **left** mouse button – that is **color 1**. The **right** mouse button picks **color 2**.
- Paint with the left mouse button in color 1, with the right button in color 2.
- The mouse wheel zooms in and out. Hold **Space** and drag to move the view.
- Save with ` + "`Ctrl+S`" + ` as a Koala file (.kla), or use **File → Export** for PNG or a runnable C64 program (.prg).

> **Important:** every 4×8 pixel cell can contain at most 4 colors, and one of them is the background color, which is shared by the whole picture. If a cell is full and you paint a fifth color, the cell flashes red. See "Multicolor rules".

{MACNOTE}

-> rules | Understand the multicolor rules
-> modes | Multicolor, hires and hires free
-> import | Import and convert a 320×200 picture
-> ui | The user interface at a glance
-> keys | All keyboard shortcuts
`},
	{id: "ui", title: "The user interface", body: `
# The user interface

The layout follows **Deluxe Paint** and **PyDPainter**: the menu bar at the top, the toolbox with the palette on the right and the canvas in the middle. On the left there is a side panel with all settings (show or hide it with ` + "`Tab`" + `).

## Menu bar

File, edit, selection, layer, brush, animation, tools and view commands, options (palette, paint modes, color conflicts, theme, interface size) and this help. The sun/moon icon at the top right switches between the light and the dark theme.

## Language

The button with the language code at the top right (for example **EN**) left of the sun/moon icon chooses the language of the interface: English, Deutsch, Español, Français, Nederlands, Italiano, Dansk, Norsk, Suomi or Svenska. The choice is saved. The help and the About window are in German when German is chosen and in English for all other languages.

**Options → Interface size** makes the whole interface 100 %, 200 % or 300 % large; the window is resized to match. Sizes that do not fit on your screen are greyed out.

## Toolbox (right)

- At the top: twelve **brush presets** (round, square and diamond, different sizes).
- Below: the **tools**. Split buttons (rectangle, circle, ellipse): click the upper left half for an outline, the lower right half for a filled shape.
- **Right-clicking** a tool button opens its help or settings (grid, template, zoom, gradient).
- The **color 1 / color 2** display. Clicking it swaps both colors.
- The **palette** with the 16 C64 colors. "B" marks the background color (Ctrl+click a color to make it the background).

## Side panel (left)

- **Selection** (only with the select tool): rotate, scale, shear.
- **Symmetry** (while it is on): axes and mirror mode.
- **Dither brush** / **Smear** / **Shade** / **Gradient fill** (only with these tools): their settings.
- **Click a section title** (Brush, Patterns, Colors, Layers, Cell under the mouse, Navigator …) to fold the section in and out. That saves space and brings calm; at every start all sections are open.
- **Brush**: shape (round, square, diamond, custom), size 1–16, preview, airbrush settings.
- **Patterns**: fill patterns for all tools, a scrollable list with your own patterns at the end (hidden for the dither brush).
- **Colors**: background ($D021), border ($D020) and the behavior for color conflicts.
- **Layers**: the template (layer 1) and up to 15 paint layers (click = paint on it, eye = show/hide, **F** = free layer); buttons for new, delete, duplicate, move up/down, merge and rename.
- **Cell under the mouse**: the four colors of the cell and which bit pairs are free.
- **Navigator**: the whole picture in small; click or drag to choose the visible area.

## Dialog windows

All dialog windows (help, about, palette, grid, import, transform …) can be moved inside the program window: drag them by their **title bar**. A **double-click** on the title bar centers the window again. Each window remembers its place until you quit the program.

**Text fields** (text tool, test text of the font editor, the built-in file window): click to place the cursor, drag or ` + "`Shift+arrows`" + ` to select, double-click selects everything; ` + "`Home`" + ` / ` + "`End`" + `, ` + "`Backspace`" + `, ` + "`Del`" + ` and ` + "`Ctrl+A`" + ` work as usual.

The **Rotate, scale and shear** window does not darken the picture, so you can move it aside and watch the selection change.

## Undo history

**Edit → Undo history …** shows the last steps as small pictures, the oldest at the top. Click a state to go back to it – or forward again: grey entries are undone steps you can still redo. As long as you do not paint anything new, no step is lost.

## Status bar (bottom)

On the left you see hints for the active tool or messages. In the middle: position, cell, bit pair and color under the mouse. On the right: layer, zoom, palette and conflict mode.
`},
	{id: "rules", title: "Multicolor rules", body: `
# The multicolor rules

In multicolor bitmap mode the picture has **160 × 200 pixels**. Every pixel consists of two bits (a **bit pair**) and is therefore twice as wide as it is high. The picture is divided into **40 × 25 cells** of **4 × 8 pixels** each.

The bit pair of a pixel decides **where** its color comes from:

@cells

- ` + "`%00`" + ` – background color from register **$D021**. It is shared by the whole picture.
- ` + "`%01`" + ` – bits 4–7 of the matching byte in **screen RAM** (normally $0400–$07E7).
- ` + "`%10`" + ` – bits 0–3 of the same screen RAM byte.
- ` + "`%11`" + ` – the matching byte in **color RAM** ($D800–$DBE7).

So: **every cell can have at most 4 colors** – the shared background color plus three freely chosen colors.

## How the program keeps the rules

You just paint with one of the 16 colors. The program finds the right bit pair for every pixel automatically:

- If the color is the background color, ` + "`%00`" + ` is used.
- If the color already belongs to a bit pair of the cell, that bit pair is used.
- If a bit pair is free (no other pixel of the cell uses it), it gets the new color.
- Otherwise the cell is **full**. What happens then is set under "Color conflicts".

> When you paint over a pixel that was the only one using a color, its bit pair becomes free. So you can always "swap" a color by painting over all of its pixels in the cell.

## Changing the background color

Set the background color on the left under **Colors** (or ` + "`Ctrl`" + `+click a palette color). Just like on a real C64, **all** pixels with bit pair ` + "`%00`" + ` change at once.

-> conflict | Color conflict settings
-> tech | Technical background (memory, registers)
`},
	{id: "modes", title: "Graphics modes: hires", body: `
# Graphics modes: multicolor, hires and hires free

At the start of the program and with **File → New** a window asks for the mode of the new picture. Press **1**, **2** or **3** or click a card. Every page keeps its own mode; opening a file sets the mode of the file.

= Multicolor | 160 × 200 pixels, twice as wide; 4 × 8 cells with the background plus 3 colors (see "Multicolor rules")
= Hires | 320 × 200 pixels; 8 × 8 cells with **2 colors** each
= Hires free | 320 × 200 pixels with **all 16 colors everywhere**

## Hires (standard bitmap mode)

In the standard bitmap mode of the C64 every pixel is one bit. Each 8 × 8 cell takes its two colors from the screen RAM: the high nibble for the set bits, the low nibble for the clear bits. There is no common background color.

- The **paper** color (in the side panel where multicolor shows the background) is the color of empty pixels – where no layer has painted. It counts as one of the two colors of a cell as long as the cell still has empty pixels.
- When a cell already has two colors, a third one is handled as in multicolor: **block**, **replace the rarest color** or **use the nearest color** (side panel or Options). The paper is never replaced; **Protect other layers** works here too.
- The eraser only removes a pixel when the paper color still fits into the cell.
- The rules count all layers together, as if all were visible.
- All tools, patterns, the selection with all transformations and the perspective, text, gradients, smear, shade, symmetry, templates and the import work in hires. **Auto dither** and the **dither brush** are only for multicolor pictures.

## Hires free

Paint with all 16 colors without any cell rules – handy for sketches and for pictures you keep editing. Nothing is marked or blocked; the cell info in the side panel shows the colors of the cell under the mouse.

When you export for the C64 (Art Studio, Doodle, PRG), every cell keeps its two most frequent colors; the other pixels get the nearer of the two. PNG and the project file keep all colors. Use the **cell repair brush** to decide yourself beforehand which colors stay where.

## Files

- **Project (.c64dp)** keeps the mode, the layers and the template.
- **Art Studio hires (.art, .aas, .hpi)**: 9009 bytes, load address $2000: bitmap, screen RAM and border color.
- **Doodle (.dd, .ddl)**: 9218 bytes, load address $5C00: screen RAM at $5C00, bitmap at $6000.
- **PNG** 320 × 200, 384 × 272 with border, or 2× / 4× larger.
- **C64 program (.prg)**: a viewer for the hires picture (bitmap at $2000, screen RAM at $0400, $D016 = $08). **Space** resets the C64.

Koala and the 160 × 200 PNG are for multicolor pictures only.

-> sideborder | Side border sprites (multicolor, experimental)
`},
	{id: "sideborder", title: "Side border sprites (experimental)", body: `
# Side border sprites (experimental)

**Layer → Side border sprites** opens the side border of a multicolor picture: left and right of the picture you can paint into the border. On the C64 this is done with sprites – a trick from demos. This function is **experimental** and works on **PAL** machines only.

## What you can paint

- Each side has a strip of **12 × 200 multicolor pixels** (24 screen pixels wide, one sprite width) directly next to the picture.
- Each strip is made of **10 sprites** of 12 × 21 pixels, one below the other. The grid shows these blocks.
- Every block may use **3 colors**: its own sprite color plus **multicolor 1** and **multicolor 2**, which all sprites share. **Transparent** pixels show the **background color** ($D021) – the open border shows the background, not the border color.
- Painting with the background color makes pixels transparent; the eraser does the same.
- A new color first becomes the block's own color. A color that other blocks already use becomes a shared multicolor while one is free. When a block is full, the conflict mode decides (block, replace the block's own color, or use the nearest color), and the block flashes red.
- The **Side border sprites** section in the side panel shows the two shared colors: click one to set it to color 1 (right click: color 2) – all its pixels change with it. It also shows the color of the block under the mouse.
- The very **first line of the left strip** cannot be shown by the C64 (the border opens one line later on the left), so it stays empty.

Dots, freehand, lines, curves, shapes, fill, airbrush, eraser and the color picker work in the strips. Selections, gradients, smear, shade, dither and text work in the picture only.

## Saving and exporting

- **Project (.c64dp)** keeps the sprites; closing the side border keeps them too.
- **File → Export → PNG 384 × 272 with border** shows the open border exactly as the C64 does.
- **File → Export → C64 program with side border (.prg)** – a program that shows the picture with the open border. Start it like the normal program; **Space** resets the C64.
- **File → Export → ACME source with side border (.asm)** – the same program as commented assembler source: ` + "`acme --cpu 6510 --format cbm --outfile picture.prg picture.asm`" + `.

Koala, the normal PRG and the other PNGs contain the picture only.

## How the program works

= Memory | VIC bank 1: screen $4000 and a copy at $4400, sprites $4800, bitmap $6000
= Sprites | sprite 2 at x = 0 (left), sprite 3 at x = 344 (right), both multicolor
= Multiplexer | both sprites are moved down every 21 lines and get new pointers and colors
= Timing | a stable raster interrupt starts cycle-exact code for raster lines 29–250
= Border | in every line ` + "`sty $d016`" + ` switches to 38 columns in cycle 56 and ` + "`stx $d016`" + ` back to 40

On bad lines the processor stops in the middle of ` + "`sty $d016`" + ` and finishes it exactly in cycle 56. The sprite DMA stops the processor at the end of every line, so each line starts again in cycle 3. The program was checked in the emulator VICE (x64sc); please tell us how it runs on your real C64.
`},
	{id: "conflict", title: "Color conflicts", body: `
# Color conflicts

A conflict happens when you want to paint a **fifth** color into a cell that already uses the background plus 3 colors. The cell flashes red. Under **Options → Color conflict** or on the left under **Colors** you choose what happens:

## Block (strict, default)

The pixel is **not** set. Nothing else in the picture changes. This is the safest setting when you want exact control over which colors end up in which cell.

## Replace rarest cell color

The color used by the **fewest pixels** in the cell is replaced by the new color. The other pixels of that color in the cell change too. Handy for quick recoloring.

## Use nearest cell color

Instead of the requested color, the **most similar** of the four existing cell colors is painted. Good for shading and the airbrush.

> Whatever you choose: the picture never breaks the rules. The mode only decides how the conflict is resolved.

## Tips to avoid conflicts

- Use the most frequent color of your picture as the background.
- Turn on the 8×8 grid (` + "`G`" + `). Every square is exactly one cell.
- Watch **Cell under the mouse** on the left: you see right away which bit pairs are still free.
- Put color transitions on cell borders where possible.
- The **Stencil** mode (Options → Paint modes) protects finished colors from being painted over.
`},
	{id: "colors", title: "Colors & palettes", body: `
# Colors and palettes

The C64 has exactly **16 fixed colors**. The program cannot use any other colors.

@palette

## Color 1 and color 2

- **Left-click** a palette color to choose color 1 (painted with the left mouse button).
- **Right-click** chooses color 2 (painted with the right mouse button).
- ` + "`Ctrl`" + `+click sets the **background color** ($D021). The background color is marked with **B** in the palette.
- ` + "`[`" + ` and ` + "`]`" + ` step color 1 through the palette.
- The **color picker** (` + "`,`" + ` or ` + "`Alt`" + `+click) picks a color from the picture.

## Palettes

The 16 colors look a little different on every TV and in every emulator. That is why there are many **interpretations** of the palette (Pepto, Colodore, VICE, CCS64 and many more; source: c64gfx.com). Choose one with **Options → Choose palette** or the ` + "`P`" + ` key. The arrow keys move through the list and show the effect immediately.

> The palette only changes the **display** and the **PNG export**. KLA and PRG files store color numbers (0–15) – a C64 always shows its own colors.

**Importing** PNG/BMP files compares against the selected palette. A PNG exported with the same palette can therefore be opened again without any loss.

## Border color

The border color ($D020) is not part of the picture. It is only shown on screen and used for the "PNG with border" export and the C64 program (.prg).
`},
	{id: "tools", group: "Painting", title: "Tools", body: `
# Tools

@tools

## [dots] Dots (S)

Sets single brush dabs while the mouse button is held – without connecting lines. Fast movements leave gaps. Hold ` + "`Ctrl`" + ` for a straight row of dabs.

## [draw] Freehand (D)

Paints continuous lines. Left mouse button = color 1, right mouse button = color 2.

**Straight lines:** hold ` + "`Ctrl`" + ` while painting. A straight line runs from the point where you pressed ` + "`Ctrl`" + ` (or started the stroke) to the mouse and follows it until you let go. ` + "`Shift`" + ` additionally snaps it to horizontal, vertical or 45°. Release ` + "`Ctrl`" + ` during the stroke and you continue painting freehand from the end of the line.

## [line] Line (V)

Click and drag. Hold ` + "`Shift`" + ` to snap the line horizontally, vertically or to 45° (measured on screen).

## [curve] Curve (Q)

First drag the base line and release. Then move the mouse – the curve bends towards the pointer. A click fixes it, ` + "`Esc`" + ` cancels.

## [fill] Fill (F)

Fills the connected area of the same color (connected horizontally and vertically). The selected **pattern** is used. In full cells the conflict mode decides.

## [gradient] Gradient fill (Shift+F)

Fills the connected area of the same color with a **color gradient** (on the active layer). Clicking the tool button opens the **gradient window** with five tabs:

= 3 colors | 27 ramps light → dark (7 basic, 20 extended, e.g. Neon yellow, Mint, Sunset, Night sky)
= 4 colors | 14 ramps with four different colors, light → dark
= 5 colors | 13 ramps with five different colors, light → dark
= dark → light → dark | the 3-color ramps as 5 bands, dark at both ends
= light → dark → light | the 3-color ramps as 5 bands, light at both ends

> A C64 cell can only hold **3 colors plus the background color**. Gradients with 4 or 5 different colors work best with wide color bands: then only two colors meet in a cell. Narrow gradients or dithered transitions can put more colors into one cell – then the conflict mode decides. The background color does not count, so ramps that end in the background color (often black) are easier.

The last ramp of the 3-, 4- and 5-color tabs is **Custom** – your own ramp: select it, click one of its color fields and then a palette color (the next field is selected automatically). Your custom ramps are saved and are there again after a restart. The custom 3-color ramp also appears in the two five-band tabs, and the Shade brush can use all custom ramps.

In the window you also choose:

- **Shape**: Linear, Circle or Diamond.
- **Direction** for a single click with the linear shape (8 directions).
- **Reverse colors**.
- **Transition** (the **<** / **>** buttons): how two neighboring color bands blend – None (hard edges), Classic 25/50/75 %, Bayer 2×2, 4×4 and 8×8, Blue noise, Lines, Cluster dots, the artist styles Artist, Scanlines, Checker and Stripes, and the error diffusion methods Floyd-Steinberg, Stucki, Sierra, Atkinson and Jarvis.
- **Mix width** (0–100 %): how wide the mixed zone between two bands is. 0 % gives narrow transitions, 100 % blends across the whole band.

Close the window with **OK**; the side panel shows the chosen gradient and a button to open the window again.

- **Single click** into an area: the gradient starts at the click point. Linear runs in the chosen direction up to the far edge of the area; circle and diamond spread from the click point up to the farthest point of the area.
- **Click and drag**: the drag sets the direction and the width of the gradient. A line shows it while you drag. Beyond the end the last color continues.

A gradient uses at most three colors, so in empty cells it never runs into color conflicts. In cells that already hold other colors the conflict mode decides.

## [spray] Airbrush (A)

Sprays brush dabs into a round area while the mouse button is held. Set radius and density on the left in the brush panel while the airbrush is active.

## [dither] Dither brush (Shift+D) – experimental

Paint over the borders between flat color areas: they are blended with the chosen dither style (Artist, Scanlines, Checker or Stripes) in clean steps – outlines and object silhouettes stay sharp. With the style **Color** the brush darkens the colors you paint over instead. The style and its settings are on the left in the side panel; the pixels that would change are shown under the brush. Right-click the button for **Auto dither** of the whole picture. See "Dithering".

## [smear] Smear (Shift+S)

Smears the colors along the stroke, like the smudge tool of other paint programs: the brush picks up the colors under it and drags them along. **Strength** (side panel) sets how far: high values pull long streaks, low values blend softly. The brush shape and size come from the Brush panel. In full cells the nearest cell color is used, so the multicolor rules always hold.

## [eraser] Eraser (W)

Makes pixels of the **active layer** transparent again, so the layers below (or the background) show through. Brush shape and size come from the Brush panel; ` + "`Ctrl`" + ` gives a straight line. Without layers below, erasing gives the background color.

## [shade] Shade (Shift+W)

Lightens or darkens the colors under the brush by **one step**: left mouse button = lighter, right mouse button = darker. Each pixel changes only once per stroke, so you can paint over an area without it turning white or black – for the next step start a new stroke. In the side panel you choose the steps: **All colors by brightness** (the 16 C64 colors from black to white) or one of the **color ramps** of the gradient fill with 3, 4 or 5 colors (e.g. blue: blue → light blue → cyan) – ramps with more colors give finer steps; colors that are not in the chosen ramp stay as they are. In full cells the conflict mode decides.

## [cellswap] Cell color swap brush

Opens the swap window in brush mode: choose the color to replace and the new color, then paint over cells – in every 4 × 8 cell you touch, the first color becomes the second. A color can also become the **background** color (its pixels turn into ` + "`%00`" + `). Choose any tool or press ` + "`Esc`" + ` to stop. See "Swap colors".

## [rect|rectf] Rectangle (R / Shift+R)

Drag from corner to corner. Outlines use the brush, filled shapes use the pattern. ` + "`Shift`" + ` = square (on screen).

## [circle|circlef] Circle (C / Shift+C)

Drag from the center. The circle is round on screen – so in pixels it is twice as high as wide.

## [ellipse|ellipsef] Ellipse (E / Shift+E)

Drag from the center. Width and height follow the mouse. ` + "`Shift`" + ` = circle.

## [square|squaref] Square (N / Shift+N)

Drag from corner to corner. The square is square on screen (in pixels it is twice as high as wide).

## [triangle|trianglef] Triangle (I / Shift+I)

## [hexagon|hexagonf] Hexagon (O / Shift+O)

## [star|starf] Star (L / Shift+L)

For all three: drag from the center: the distance sets the size, the direction the rotation – the first corner points to the mouse. Hold ` + "`Shift`" + ` to keep the shape upright. Like the circle, the shapes are regular on screen. Outlines use the brush, filled shapes the pattern.

## [symmetry] Symmetry (Shift+X)

Everything you paint is also painted mirrored: **left ↔ right**, **top ↔ bottom** or **both** (four-fold). The dashed lines show the axes; by default they lie in the middle of the picture, in the side panel you can move them (**Axis X / Axis Y**, **Axis to the center**). Symmetry works with dots, freehand, lines, curves, the airbrush, the dither and shade brushes, the eraser, all shapes and both fill tools – not with the selection and the smear brush. Switch it on and off with ` + "`Shift+X`" + `, the toolbox button or **View → Symmetry**.

## [select] Select (B)

Drag a frame, then move, copy, flip, rotate, scale and shear. In the side panel you choose the shape of the selection: **Rectangle**, **Lasso** (draw around an area) or **Magic wand** (click an area of one color). See "Selection & transform".

## [repair] Cell repair brush

Paint over cells that have **too many colors** – for example after painting on a free layer or in hires free, or after an import. In every cell you touch, the most used colors stay and the other pixels take the nearest of them. **Tools → Repair all cells** does the same for the whole picture at once.

## [picker] Color picker (,)

A click picks the color (left = color 1, right = color 2) and returns to the previous tool. ` + "`Alt`" + `+click does the same with any tool.

## [hand] Pan

Moves the view. Faster: hold ` + "`Space`" + ` or drag with the middle mouse button.

## Paint modes

**Options → Paint modes …** (or the **Paint modes** section in the side panel while a paint tool is active) switches four modes that work with all paint tools:

= Stencil | **locked colors** are never painted over. Click the colors in the window to lock or unlock them; **Lock all but BG** protects everything that is already painted, so you only paint on the background. **Invert** and **Unlock all** help to choose quickly.
= Pixel-perfect | freehand with the 1-pixel brush leaves no double corners ("L" shapes) – clean, thin lines as pixel artists draw them.
= Tile mode | what you paint over one edge of the picture comes in again at the opposite edge – for seamless patterns and backgrounds that repeat.
= Cycle draw | the color steps through a **ramp** while you paint (the ramps of the gradient fill). **Dabs per color** sets how often it changes, **Back and forth** runs the ramp up and down – for rainbows, copper bars and glowing lines.

-> brushes | Brushes
-> patterns | Patterns
-> dither | Dithering
-> select | Selection & transform
-> anim | Animation
`},
	{id: "brushes", title: "Brushes", body: `
# Brushes

All tools except Fill and Select paint with the current brush.

## Shape and size

- **Round**, **Square** or **Diamond**, size **1 to 16 pixels** (on the left in the brush panel or at the top of the toolbox).
- **Diamond** is a square rotated by 45° – good for sharp corners, sparkles and calligraphic strokes. Very small diamonds (size 1–2, or 3–4 with "Round on screen") look like a square, because there are not enough pixels for the tips.
- ` + "`+`" + ` and ` + "`-`" + ` change the size, ` + "`.`" + ` selects the 1-pixel brush.
- The size is the **height** in pixels.

## Round on screen (2:1)

Multicolor pixels are twice as wide as high. With **"Round on screen"** turned on (default), the width is halved. A round size-16 brush is then 8 × 16 pixels and really looks round on screen. Without the option it is 16 × 16 pixels (twice as wide as high on screen). The same applies to square and diamond brushes: with the option, a diamond has equal sides on screen.

## Antialias (smooth edges)

For **dots, freehand, line, curve, circle, ellipse, triangle, hexagon and star** (also filled), the option **"Antialias (smooth edges)"** in the Brush section (or Options → Antialias) smooths the edges. The tool draws its pixels as always; then the pixels just outside the ideal shape get a color between the drawing color and the color below – the more the shape covers them, the closer to the drawing color. Lines and curves look softer, with fewer steps. The option is off by default.

The C64 has only 16 colors, so the in-between color is the one that lies best on the way from the background to the drawing color (from black to white: dark grey, grey, light grey). Antialias only uses colors that fit into the cell, so it never makes a color conflict. That is why it works best in multicolor and in free hires; in normal hires a cell has only 2 colors, so there is seldom room for an in-between color. With a pattern or a custom brush with its own colors, antialias is not used.

## Custom brush

Select an area with the select tool and click **"Use as brush"**. Now you paint with this part of the picture – just like in Deluxe Paint.

- **Brush keeps its own colors**: on = the area is stamped with its own colors; off = it is painted in color 1 (and the pattern).
- The **right** mouse button always paints the brush in color 2.
- ` + "`X`" + `, ` + "`Y`" + `, ` + "`Z`" + `, ` + "`H`" + ` also flip, rotate and shrink the custom brush.
- ` + "`Shift+B`" + ` returns to the standard brush.
- As in Deluxe Paint, **color 2** (the color you choose with the **right** mouse button in the palette) becomes **transparent** in the brush. Choose the color around your motif as color 2 before you click "Use as brush".
- With **"Background color transparent"** (Selection menu), background-colored pixels are skipped when stamping.
- **Brushes → Outline the brush (color 1)** draws a one-pixel outline in color 1 around the custom brush – handy for text and stamped objects that should stand out from the picture. **Remove the outline** takes it away again.

## Brushes menu

- **My brushes …** – your saved brushes (see below).
- **Load brush …** / **Save brush …** – brushes are PNG files with a transparent background. Every multicolor pixel is saved two pixels wide, as on screen, so the files can also be edited in other paint programs. Loading accepts both double-wide and single pixels; other colors become the nearest C64 color. The dialogs start in the folder ` + "`brushes`" + ` in the working folder. A one-color brush is saved in color 1.
- **Selection as brush**, **Standard brush** (` + "`Shift+B`" + `), flip, rotate and resize the brush, and **Brush keeps its own colors**.

## [text] Text

The text button in the toolbox (or **Brushes → Text …**) opens the text window. The text becomes the brush, so you place it like a stamp – and can flip and resize it with ` + "`X`" + `, ` + "`Y`" + `, ` + "`H`" + `. ` + "`Shift+Enter`" + ` starts a new line, ` + "`Enter`" + ` uses the text as brush.

### Fonts (left)

= C64 | the C64 ROM (upper or lower case set, also twice as high), **Narrow** (3 × 7 in one cell) and the **character set of the font editor**
= C64 DPainter | own pixel fonts: **Tiny 3×5** and **Classic 5×7** with lower case and umlauts
= Pixel fonts | 17 free pixel fonts (SIL Open Font License): Press Start 2P, Silkscreen, Tiny5, Micro 5, Bytesized, Bitcount Grid, Coral Pixels, VT323, Jersey 10 – 25, Handjet, Jacquarda Bastarda 9, Jacquard 12 and 24. They are drawn at the size where their pixels are sharp.
= Bitmap fonts | 32 more free fonts: unscii (8 × 8 and 8 × 16), Spleen, Tamzen, Cozette, Gohufont, Creep2, Scientifica, Micro, Matrix Sans Screen, Proggy Clean, Monocraft and the font sheets Intrepid, Pixel Font 7×9 and Terminal 12×16 (licenses: public domain, CC0, BSD, MIT, OFL – the license texts are included with the source code).
= Your fonts | **Add font …** adds a **TrueType / OpenType** file (.ttf, .otf; choose the pixel size), a **C64 character set** (.64c, .bin – hires or multicolor) or a **font sheet**: a picture with all characters in a grid, like the demo scene fonts. They stay in the list.

**Font sheets**: the window **Character grid and order** cuts the picture into characters: width and height of a character (guessed from the file name, e.g. "32X32", or from the picture), where the grid starts, and the **order** of the characters (ASCII from space, A–Z first, C64 screen codes or your own – type them row by row). The color of the top left pixel is transparent. Colored fonts keep their colors (**Keep the colors of the font** in the Fill section); fonts with one color are colored by the effects. **Proportional** trims the empty columns of every character.

### Fonts and the picture mode

The list only shows the fonts that suit the mode of the picture:

- **Multicolor**: every font is offered in its **multicolor version** – the font is halved in width so that it keeps its shape with the wide pixels; small fonts use one wide pixel per font pixel. Multicolor C64 character sets are only listed here.
- **Hires**: the fonts with their single pixels; multicolor character sets are not listed.

### Hires: strict and free

In a hires picture the text tool works in two ways:

- **Hires (strict)** – on a normal layer every 8 × 8 cell may only have **two colors**. The effects then use just the **text color** and the **background** chosen at the top of the effects; **Gaps and holes in the background color** fills the space between fill, inline and outlines (off: it stays transparent). So the text always fits into the cells.
- **Hires free** – in a hires free picture or on a free layer all effects and colors are available, as in multicolor.

### Layout (middle)

- **Size** 1× – 6×, **Spacing** between the letters, **Lines** between the lines, **Left / Center / Right**, **Bold**, **Italic** and, for C64 fonts, the **upper or lower case set**.
- **Pixels** (multicolor): **Wide** – every font pixel becomes one wide multicolor pixel (the classic look of C64 titles); **Even** – the font keeps its shape, at half the width (best at 2×, 4×, 6×); **Auto** – wide for small fonts, even for large ones.
- The **preview** shows the brush on the background color: **Fit** or 1× – 6×, drag to move it.

### Effects (right)

All effects can be combined; each one has an **On** switch and folds in with a click on its title. From the bottom to the top:

= Shadow | **Drop shadow** (direction and distance), **Long shadow (3D)** – the text extruded along the direction – or **Perspective shadow**: the text laid onto the **floor** in front of it or a **wall** behind it, with **Length** and **Lean**
= Outline 2 | a second outline around outline 1
= Outline 1 | around the text, with **Distance** (a transparent gap) and **Thickness**
= Fill | the letters themselves; **Direction**: top → bottom, every line on its own, left → right, diagonal or from the edge to the middle
= Inline | a line inside the letters, with **Distance** from the edge and **Thickness**
= Bevel | a light and a dark edge – the letters look raised; choose where the light comes from

Every layer has its own **color** and **Blend**:

- **Solid** with a **Density** – below 100 % the color is dithered with the transparent background (a semi-transparent shadow, for example).
- **Mix with color 2** – a dithered mix of two colors.
- **Fade to color 2** / **Fade out** – along the layer: across the outline, along the shadow, in the direction of the fill.
- **Color ramp** – all C64 ramps of the gradient fill.
- **Dither**: every method of the gradient fill – Bayer, blue noise, lines, cluster dots, the artist styles and the error diffusion methods. **Mix width** sets how soft the transitions are, **Reverse** turns the fade around.

**Outline shape**: **Round** or **Square**; distances are measured on the screen, so outlines are even although multicolor pixels are twice as wide (or **count in multicolor pixels**).

**Style**: 20 ready-made looks (Outline, Drop shadow, Chrome, Gold, Fire, Ice, Neon, Comic, 3D block, Long shadow, Perspective floor and wall, Embossed, Demo logo …) – choose one with **<** / **>** and change it as you like. **Save style …** keeps your own, **Delete style** removes it. Hires (strict) has its own styles.

### C64 check

Many colors in one cell are more than the C64 allows. **C64 check** shows the cells of the brush on the cell grid and marks cells with too many colors in red (multicolor: 3 colors plus the background, hires: 2 colors).

- **Fit to the C64 cells** reduces those cells: the most used colors stay, the others become the nearest of them.
- **Cell offset** moves the grid within a cell; **Snap to the cell grid when placing** makes the brush land exactly on this grid, so the picture gets the checked result. Without it, the conflict mode decides when a cell is full.

## [stamp] My brushes

The button in the toolbox (or **Brushes → My brushes …**) opens a window with all brushes you saved in the folder ` + "`brushes`" + ` of the working folder – your own little stamp collection. Click a brush and **Use as brush** (or double-click it): it becomes the brush and the tool switches to **Dots**, so every click stamps it once. **Reload** reads the folder again, e.g. after you copied PNG files into it.
`},
	{id: "patterns", title: "Patterns", body: `
# Patterns

Patterns decide **which pixels** are painted. They work with every tool: brushes, lines, shapes, fill and airbrush.

- Set pixels of the pattern are painted in the current color (color 1 with the left button, color 2 with the right button). Pixels in the **gaps stay unchanged** – so you can lay a pattern over existing artwork.
- To get a two-colored pattern, first fill the area with one color, then paint the pattern on top in the other color.

## The 42 patterns

The panel shows them in six rows of seven:

- **Density**: Solid, 1/16, 1/8, 1/4, 3/8, Checkerboard 1/2, 5/8
- **More density and dots**: 3/4, 7/8, 15/16, Stipple, Noise, Fine dots, Coarse dots
- **Lines**: horizontal, sparse horizontal, wide stripes, vertical, sparse vertical, wide columns, dashes
- **Diagonals**: diagonal / and \, wide diagonal / and \, zigzag, chevrons, stairs
- **Grids and checkers**: grid, cross-hatch, crosses, diamonds, checker 2×2, checker 4×4, bricks
- **Textures**: tiles, weave, basket weave, scales, waves, studs, rings

The density patterns from 1/16 to 15/16 are ideal for gradients with only a few colors. Hover over a pattern to see its name.

## Large patterns

After the 42 small patterns come **42 large patterns**: 20 of 16 × 16, 12 of 32 × 32 and 10 of 64 × 64 screen pixels (bricks, herringbone, scales, hearts, stars, honeycomb, wood, grass, clouds, chains, fades, rays and more). They are always **square on screen**: in multicolor a pattern is 8 × 16, 16 × 32 or 32 × 64 C64 pixels, in hires 16 × 16, 32 × 32 or 64 × 64. Your own patterns follow at the end of the list. The list scrolls with the mouse wheel.

## Your own patterns

- **New pattern …** (below the list) opens the **pattern editor**: choose the size (16, 32 or 64), paint with the left button, clear with the right button, and use Clear, Invert, flip, shift and rotate. The preview shows the pattern tiled. **Save** keeps it, **Save as new** makes a copy.
- **Edit …** or a **right-click** on a pattern opens it in the editor (a built-in pattern is saved as a new one).
- **Selection → Selection as pattern …** turns the selected area into a pattern: every pixel that is not the background color becomes a set pixel.
- The patterns are saved as small PNG files in a **pattern folder**. The first time you save, the program asks for this folder once and remembers it; **Options → Pattern folder …** changes it. All pictures share these patterns.

> Patterns are fixed to the pixel grid. That way neighboring areas fit together seamlessly.
`},
	{id: "swap", title: "Swap colors", body: `
# Swap colors

Two functions in the **Edit** menu exchange colors without breaking the multicolor rules. Both only change where a cell takes its colors from (screen RAM and color RAM), so the number of colors per cell never grows.

> The **background color** ($D021) is marked with "B". It can never be the color to **replace**, but it can be the **new** color: then the pixels become background pixels (` + "`%00`" + `) and follow later changes of $D021. "Exchange both colors" is not possible with the background. To change the background itself, use **Colors → Background** in the side panel.

## Swap color in picture

**Edit → Swap color in picture …** replaces one color by another in the whole picture.

- Choose the color to replace in the upper row and the new color in the lower row.
- The dialog shows how many pixels and cells use the color.
- **Exchange both colors (A ↔ B)**: A becomes B and at the same time B becomes A.
- If a cell already contains the new color, the pixels are moved to it and the old color slot becomes free.
- One step: ` + "`Ctrl+Z`" + ` undoes it.

## Swap color in cells (brush)

**Edit → Swap color in cells (brush) …** or the **cell swap button** in the toolbox asks for the two colors and then turns the mouse into a **cell brush**:

- Paint over the picture: in every **cell** (4 × 8 pixels) the brush touches, the first color becomes the second one. The whole cell changes, not only the pixels under the brush.
- The cells under the brush are highlighted before you click.
- Each cell is changed only once per stroke, so painting back and forth does no harm.
- The **right** mouse button swaps the other way round (second color → first color).
- The brush size from the brush panel decides how many cells you reach at once.
- The side panel shows both colors, with **Change colors …** and **Stop**.
- The brush ends as soon as you choose **any other tool** in the toolbox (or with its key), or press ` + "`Esc`" + `.
`},
	{id: "dither", title: "Dithering", body: `
# Auto dither and Dither brush

> Both functions are **experimental**. Check the result in the preview (or undo with ` + "`U`" + `) – they do not replace careful pixelling by hand.

Paint your picture with **flat colors** first – then let the program blend the borders between the colors, the way C64 artists do it by hand. Flat areas stay as they are; only the places where differently colored areas meet are mixed.

- **Edit → Auto dither …** (` + "`Shift+A`" + `) dithers the whole picture or the selection, with a live preview.
- The **Dither brush** (` + "`Shift+D`" + `, toolbox) does the same only where you paint. While you hover over the picture, the pixels the brush would change are shown under it.

## Where the styles come from

The dither styles were reconstructed from **16 hand-pixelled C64 multicolor pictures**. Every picture was turned back into its 160 × 200 multicolor pixels; then all 8 × 8 areas that mix exactly two colors (6381 of them) were collected and their patterns counted. For every group of pictures the fill order (dither matrix) was fitted to the patterns that occur most often.

What the analysis showed:

- Artists mix colors of **similar brightness**: 54 % of all mixed pairs are only one brightness step apart, 29 % two steps, almost never more. So C64 dithers run along **color ramps** like black → blue → purple → light red → yellow → white.
- Most dithers live on **every second row** ("interlaced") – the wide multicolor pixels look finer that way.
- Single pictures prefer clear families of patterns: scanlines, horizontal strokes, checkerboards, vertical columns or scattered dots.

## How it works

The program follows the rules pixel artists use for clean dithering:

- **Two colors per transition.** Where two areas meet, only these two colors are mixed – never three.
- **Few, clean steps.** The transition is built from bands of one pattern each: solid · 25 % · 50 % | 50 % · 25 % · solid. The pattern runs on across the border without a seam.
- **Only colors of similar brightness** that C64 artists actually mix are blended. Other borders – the silhouettes of objects – stay sharp.
- **Outlines and small details stay crisp.** Thin lines and small areas are never dithered, and nothing is dithered into them.
- **Narrow areas keep a solid core** – the transition never eats a whole area.

## The styles

= Artist | the most common technique of all pictures: 25 % = checker dots on every second row, 50 % = every second row
= Scanlines | alternate rows with spread dots – fine, calm gradients (portraits, shiny objects)
= Checker | the classic: 25 % = spread dots, 50 % = checkerboard – soft and even (skin, clouds)
= Stripes | lines that widen into stripes, always parallel to the border – graphic, poster-like
= Color | shading by darkening (see below)

## Color – shading by darkening

Instead of mixing two neighboring areas, **Color** darkens a color by dithering it with a **darker color**. It first looks for a darker color that is already in the 4 × 8 cell (or the background color); if there is none, it takes a darker color from the artists' color ramps that fits into a free slot of the cell (cell colors "Add").

- **Auto dither** darkens every area in clean steps towards its darker neighbors – like a soft shadow along edges and outlines.
- The **Dither brush** darkens everything you paint over. **Darkness** sets the share of the darker color (25 / 50 / 75 %); paint again to darken further.

## Settings

- **Width** – how far the transition reaches into each area, in pixel rows (a multicolor pixel counts as two rows wide).
- **Steps** – dither stages per side: 1 = only 50 %, 2 = 25 % and 50 % (recommended), 3 = 12 %, 25 % and 50 %. More steps need more width.
- **Keep edges** – higher = only colors of very similar brightness are blended; all other borders stay hard.
- **Details** – lines and areas thinner than this (outlines, eyes, highlights) are never dithered.
- **Artist pairs** – only color pairs that C64 artists mix are blended (measured in the 16 pictures). Higher = stricter. 0 = every pair of similar brightness.
- **In-between colors** – for strong contrasts: joins two colors that are too far apart with a color from the artists' ramps (for example black → dark grey → grey). Good for big gradients like skies, but it also puts color bands around objects, so it is off by default.

## Cell colors

Each 4 × 8 cell can only show four colors, so the program has to decide which colors a cell may use:

= Keep | every cell keeps exactly its colors. Where a cell lacks the other color (e.g. a border exactly on a cell border), nothing can be blended.
= Add | the existing colors always stay; in-between colors are only added in free slots. Never a color conflict. Recommended.
= Re-choose | (Auto dither only) the three colors of every cell are chosen anew – the smoothest blend, but small details may change color.

> The background color ($D021) is never changed.

## Color matching

Where a color has to be replaced because a cell is full, **Color matching** decides which of the allowed colors comes closest: RGB, YUV, XYZ, Lab, OkLab or only the brightness (see "Import & convert").

## Tips

- Paint big shapes with clean flat colors and outlines, then use **Auto dither** once, and refine single spots with the **Dither brush**.
- The **Changes** view of the dialog shows exactly which pixels change.
- Painting over the same place again with the Dither brush blends further – like a smudge tool.
- **Use settings for the brush** in the dialog hands style and settings over to the Dither brush.
- Use ` + "`Ctrl`" + ` with the Dither brush for a straight stroke.

-> import | Import & convert (dithering of photos)
-> tips | Tips for C64 graphics
`},
	{id: "select", title: "Selection & transform", body: `
# Selection and transform

## Selecting

Choose the select tool (` + "`B`" + `) and drag a frame. ` + "`Ctrl+A`" + ` selects the whole picture. Right-click or ` + "`Esc`" + ` drops the selection.

## Lasso and magic wand

The side panel of the select tool chooses the **shape**:

- **Rectangle** – the classic frame.
- **Lasso** – draw around any area; letting go closes the shape.
- **Magic wand** – click an area: all connected pixels of that color are selected. With ` + "`Shift`" + ` every pixel of that color in the whole picture.

Moving, copying, deleting, the transformations and **Use as brush** then only take the pixels inside the lasso or wand area; everything else in the frame stays transparent.

## Moving and copying

- Dragging inside the selection moves a **copy** of the content – the original stays in the picture.
- Hold ` + "`Shift`" + ` when you start dragging to **move** the content instead: the old place becomes transparent (background ` + "`%00`" + `).
- Dragging an already floating selection with ` + "`Ctrl`" + ` leaves a copy behind (stamping).
- The arrow keys move by 1 pixel, with ` + "`Shift`" + ` by 4 pixels.
- ` + "`Enter`" + ` applies the selection to the picture, ` + "`Esc`" + ` cancels and restores the previous state.

## Handles

- The eight white handles change the size (` + "`Shift`" + ` on a corner keeps the aspect ratio).
- The round handle above the selection **rotates** it (` + "`Shift`" + ` = 15° steps).

## Transformations

On the left in the side panel (with the select tool active) or with **Selection → Rotate, scale, shear …**:

- **↔ / ↕** flip (` + "`X`" + ` / ` + "`Y`" + `)
- **↻ / ↺** rotate by 90° (` + "`Z`" + ` / ` + "`Shift+Z`" + `)
- **½ / 2×** half or double size (` + "`H`" + ` / ` + "`Shift+H`" + `) – for quick shrinking
- **Rotate** by any angle (−180° to 180°)
- **Width / height** from 5 % to 400 %
- **Shear ↔ / ↕** – slant in both directions
- **Perspective (handles)** – see below

All values always refer to the **original** content, so trying things out never loses quality. Rotations are calculated on screen and take the wide multicolor pixels into account.

> The result of a transformation also follows the multicolor rules. In full cells the conflict mode decides.

## Perspective

Switch on **Perspective (handles)** in the side panel, in the transform window or with **Selection → Perspective handles**. The selection gets six handles: the four corners and one in the middle of two edges.

- **↔ Top / bottom**: the corners of the top and bottom edge move **left and right**.
- **↕ Left / right**: the corners of the left and right edge move **up and down**.
- **Opposite**: when you drag a corner, the other corner of the same edge moves the other way – the selection stays a symmetric trapezoid.
- **Free**: every corner moves on its own.
- The handle in the **middle** of an edge moves the whole edge (a slanted perspective).
- **Reset** removes the perspective; rotation, size and shear stay usable together with it.

The distortion is a real perspective: the far side becomes narrower and its rows come closer together.

To distort a **brush**, use **Brushes → Brush as selection**, transform it and click **Use as brush** again.

## Bend

Switch on **Bend (handles)** in the side panel (or **Selection → Bend handles**). Choose **Horizontal** or **Vertical**:

- **Horizontal**: the columns move up or down along a curve – the selection bends like an arch. The two handles sit on the **top and bottom edge**: drag one up or down to set how strong, left or right to move the highest point of the curve.
- **Vertical**: the rows move left or right – the selection bends sideways. The handles sit on the **left and right edge**: drag left or right for the strength, up or down for the highest point.
- **Straighten** removes the bend. Bend works together with rotation, size, shear and perspective.

**Brushes → Bend brush …** turns the brush into a selection with the bend handles switched on; click **Use as brush** when you are done.

## Snap to grid

With **Snap to grid** (side panel or Selection menu) a new selection always covers whole cells (8 × 8 pixels on screen) – ideal for copying cells exactly.

## Copy into the other page

**Copy into other page** (side panel, Selection menu or Edit menu) copies the selection – or the whole picture when nothing is selected – of the **active layer** to the **same place** and the **same layer** on the other page (` + "`J`" + `). Pixels in the **background color are left out**, so the other page shows through. Example: draw a logo with a hole in the middle, put a pattern on the other page and copy the logo onto it – the pattern stays visible in the hole. Undo on the other page brings back the old state.

## Clipboard

` + "`Ctrl+C`" + ` copies, ` + "`Ctrl+X`" + ` cuts, ` + "`Ctrl+V`" + ` pastes at the mouse position, ` + "`Del`" + ` deletes the content of the selection.
`},
	{id: "view", group: "View", title: "Zoom, view & grid", body: `
# Zoom, view and grid

## Zooming

- **Mouse wheel** over the picture: zoom in/out at the mouse position.
- ` + "`>`" + ` and ` + "`<`" + ` or the magnifier buttons in the toolbox.
- ` + "`0`" + `, ` + "`Ctrl+0`" + ` or ` + "`Home`" + `: fit to window. ` + "`Ctrl+1`" + `: 100 % (320 × 200 screen pixels).
- Zoom levels from 1× to 32×.

## Moving the view

- Hold ` + "`Space`" + ` and drag, drag with the **middle mouse button** or use the pan tool.
- ` + "`Shift`" + `+mouse wheel scrolls horizontally, ` + "`Ctrl`" + `+mouse wheel vertically.
- The arrow keys move the view when there is no selection.
- Click or drag in the **navigator** at the bottom left.

## Grid

` + "`G`" + ` (or the grid button) turns the grid on and off. The default **8 × 8** shows exactly the color cells of multicolor mode.

With **View → Grid settings …** (` + "`Shift+G`" + ` or right-click the grid button) you set:

- **Width and height in screen pixels** (320 × 200 grid). A multicolor pixel is 2 screen pixels wide, so the width changes in steps of 2.
- **Offset**, **opacity** and **color** (automatic = inverted, so it is visible on every color).
- Presets: 8×8 (cell), 16×16, 32×32, 2×1 (one pixel), 4×4 and **Sprite 24×21** (one multicolor sprite of 12 × 21 pixels).

**View → Sprite grid (24×21)** switches directly between the sprite grid and the cell grid. Draw sprites in it and take them into the **sprite editor** with Import (as a raster).

{MACNOTE}

## Mirrored view (Shift+M)

` + "`Shift+M`" + ` shows the picture mirrored left ↔ right. Looking at a picture mirrored for a moment shows mistakes in proportions you no longer notice. Only the **view** changes – the picture is not changed, and you can keep painting. "MIRRORED VIEW" is shown in the corner; ` + "`Shift+M`" + ` switches back.

## CRT preview (Shift+V)

A separate window shows the picture with its border like on a TV. It does not block the program: keep painting, the preview follows every change. Drag it by its title bar.

- **100 %** – 384 × 272 screen pixels, the real size of a C64 picture with border; **200 %** twice as large. When the window does not fit, the middle part is shown.
- **CRT** on: scanlines, the slightly soft picture and the PAL color bleed – good for judging dithering. Off: sharp pixels.

## Magnifier (F6)

**View → Magnifier** (` + "`F6`" + `) opens a small floating window that shows the area around the mouse much larger – while the picture itself stays at a zoom where you see the whole. You can **paint in the magnifier** like in the picture; while the mouse is inside the window the shown area stays where it is. The buttons in its title bar (or the mouse wheel over it) change the zoom. Drag the window by its title bar.

## More display aids

- **Pixel grid** (` + "`M`" + `): thin lines around every pixel from zoom 4×.
- **Highlight cell under the mouse**: dashed frame around the current cell.
- **Show border**: shows the C64 border in the border color ($D020), like on a TV.
`},
	{id: "layers", title: "Layers & template", body: `
# Layers

A picture has a **template** (layer 1) and up to **15 paint layers** (side panel **Layers** or the **Layer** menu). At the start there are three paint layers (2 at the bottom, 4 on top).

= Layer 1 | the **template**: any image for tracing, its colors do not matter
= Layer 2 | paint layer **at the bottom** – loaded and imported pictures go here
= further layers | each one lies above the one before; the list shows the top layer at the bottom of the list

## Paint layers

- At the start only **layer 2** is active; the upper layers are **switched off**. The switch next to the title of the Layers panel (or **Layer → Use layers 3 + 4**) turns them on and off. While they are on, every layer can be shown or hidden on its own.
- **Click a layer** (or press ` + "`2`" + `, ` + "`3`" + `, ` + "`4`" + ` for the first three) to paint on it. The active layer is highlighted and shown in the status bar. All tools paint into the active layer; the selection, Auto dither, the Dither brush, Smear and Gradient fill work on it too.
- **+ New** adds an empty layer above the active one (up to 15 paint layers, 16 with the template). **Delete**, **Duplicate**, **↑ Up** / **↓ Down** (change the order), **Merge ↓** (into the layer below) and **Rename …** work on the active layer. The same commands are in the **Layer** menu.
- Pixels you have not painted on a layer are **transparent**: the layers behind show through. Where no layer has a pixel, you see the background color.
- The **Eraser** (` + "`W`" + `) makes pixels of the active layer transparent again. **Clear layer** empties the whole active layer.
- The **eye icon** shows or hides a layer. Switched-off layers are hidden, but their colors still count for the cell rules.
- **Protect other layers on clashes** (in the Layers panel or the **Layer** menu): when a cell is full, only colors that are used by the **active** layer alone may be replaced. The other layers stay exactly as they are; if every color of the cell belongs to another layer, the pixel is blocked. This is useful with the conflict mode "Replace rarest color" while you edit one layer.

> **The multicolor rules apply to all normal layers together.** In every 4 × 8 cell, all layers together may use the background color plus at most three colors – **also when a layer is hidden**. So every combination of visible layers is always a valid C64 picture. The cell info marks colors that only come from hidden layers.

## Free layers

The **F** button of a layer (or **Layer → Free layer**) makes it a **free layer**: on this layer you can paint **every color everywhere**, the multicolor or hires rules do not apply. The other layers keep their rules, and a free layer **never changes the layers below it** – its colors do not count for their cells. Great for sketching, for details you want to place first, or for effects that are reduced later.

A picture with free layers is not a valid C64 picture yet. When you save it as KLA, Art Studio, Doodle or PRG, a window warns and shows a **preview**: all layers are merged and every cell gets its **most frequent colors**. Switch between **Converted**, **Picture** and **Split**, then **Save converted**. Your layers stay as they are. PNG and the project file keep everything as you see it. With the **cell repair brush** you can decide beforehand which colors stay.

What you see (the visible layers) is what you save as KLA, PNG or PRG. To keep the layers (with names, order and free flags), save as a **project (.c64dp)**.

Pixels painted in the background color follow the background: when you change $D021, they change too (like %00 pixels on a real C64).

## Layer 1: template

Load a PNG, BMP, JPG or GIF image as a template (**File → Load template …**, the button in the side panel or the **Layer** menu). The template does **not** become part of the C64 graphics – it is only for tracing.

- **Eye icon** or key ` + "`T`" + `: show/hide.
- **Opacity** 0–100 %.
- **Above picture**: the template lies semi-transparent over your drawing.
- **Below picture**: the template only shows through pixels with background bit pair ` + "`%00`" + `. So you see what has not been painted yet.
- **Stretch / Fit / Fill** decides how the template is mapped to 320 × 200.
- **Convert template to C64 picture …** opens the converter with all its settings. Like opening or importing a picture, this replaces all layers (undo brings them back).

## Spare page

Like Deluxe Paint there is a second page. ` + "`J`" + ` switches between both pages, **Edit → Copy picture to other page** keeps a backup. Each page has its own layers, undo history and animation.
`},
	{id: "formats", title: "Saving & file formats", body: `
# Saving and file formats

## C64 DPainter project (.c64dp) – keeps the layers

Saves **all layers** (also hidden ones), the active layer, the background and border color, the palette, the **template** with its settings, the frames of an **animation** and the **sprites over the picture**. Use it for work in progress; export KLA, PNG or PRG for the C64 – these contain the visible layers merged into one picture.

## Koala Painter (.kla / .koa) – standard format

The classic C64 format for multicolor pictures, 10 003 bytes:

= 2 bytes | load address $6000
= 8000 bytes | bitmap (bit pairs, in the VIC-II cell layout)
= 1000 bytes | screen RAM (colors %01 and %10)
= 1000 bytes | color RAM (color %11)
= 1 byte | background color

` + "`Ctrl+S`" + ` saves in the format of the current file; a new picture is saved as a project (.c64dp) – choose .kla, .png or .prg in the save dialog. Files without a load address (10 001 bytes) are also read.

## Working folder and quick save (F2)

At the start and with **File → New** the program asks for the **working folder** – the folder where your pictures and data are saved. The save and open dialogs start there. **File → Working folder …** changes it at any time.

` + "`F2`" + ` saves the picture at once, without a dialog, as a numbered PNG (320 × 200) into the working folder: ` + "`picture_0001.png`" + `, ` + "`picture_0002.png`" + ` … The numbers continue after the highest number already in the folder. When the picture already has a file name, that name is used instead of "picture". The status bar shows the file name.

## PNG

- **320 × 200**: as on screen (every pixel 2 pixels wide). Default for "Save as" with .png.
- **160 × 200**: one pixel per multicolor pixel.
- **384 × 272 with border**: like a PAL TV with border color.
- **640 × 400** and **1280 × 800** (File → Export): 2× or 4× larger with sharp pixels – for showing your pictures on the web.

PNGs are saved with the currently selected palette and 16 indexed colors.

## C64 program (.prg)

A **runnable program** with a built-in viewer. See "Running the C64 program".

## Other C64 formats

**File → Export → Other C64 formats …** lists the formats for the current mode; you can also pick them in **Save as** or type the file extension. They can be loaded again, and ` + "`Ctrl+S`" + ` saves in the same format.

= Advanced Art Studio (.ocp) | multicolor, 10 018 bytes, keeps the border color
= Amica Paint (.ami) | multicolor, packed
= Koala compressed (.gg) | multicolor, packed (load address $6000)
= Drazpaint (.drz) | multicolor, packed ("DRAZPAINT 1.4"); unpacked files are read too
= Image System (.ism) | multicolor, 10 218 bytes
= Vidcom 64 (.vid) | multicolor, 10 050 bytes
= Blazing Paddles (.pi) | multicolor, 10 242 bytes
= Hi-Eddi (.hed) | hires, 9 218 bytes
= Doodle compressed (.jj) | hires, packed

Only read: **Saracen Paint (.sar)**, **Run Paint (.rpm, .rph)**, **Interpaint (.ipt, .iph)**, **Face Painter (.fpt)** and **Image System hires (.ish)**.

The file layouts follow RECOIL by Piotr Fusik.

## C64 program and ACME program with data

Every picture – whatever file format it came from – can also be saved as a **C64 program (.prg)** with a viewer, or as **ACME program + data**: ` + "`name.asm`" + ` (the viewer), ` + "`name_data.asm`" + ` (colors, bitmap at $2000, screen RAM and color RAM as ` + "`!byte`" + ` lines) and ` + "`name.prg`" + ` (ready to run). ` + "`acme --cpu 6510 --format cbm --outfile name.prg name.asm`" + ` builds the same program. Both are in **File → Export** and in the window **Other C64 formats**.

## Raw data for programmers

**File → Export → Raw data + ACME source …** saves the picture as plain data without load addresses: ` + "`name_bitmap.bin`" + ` (8000 bytes), ` + "`name_screen.bin`" + ` (1000 bytes) and, for multicolor, ` + "`name_color.bin`" + ` (1000 bytes for $D800), plus ` + "`name.asm`" + ` with the border and background color and ` + "`!binary`" + ` lines that include the files.

## Loading

**C64 DPainter projects (.c64dp)**, **PNG**, **BMP** (1/4/8/16/24/32 bit, also RLE compressed), **KLA/KOA**, the hires formats **Art Studio hires (.art)** and **Doodle (.dd)** (see "Graphics modes") and all formats of the list above. Multicolor files, PNG and BMP go into layer 2.

## Recent files

The **File** menu lists the last 8 files you opened or saved. A click opens the file again; files that no longer exist are removed from the list. **Clear list** empties it.

## Auto backup

**Options → Auto backup** saves your work every 3 minutes into the working folder as ` + "`Backup.c64dp`" + ` (with all layers and the template) – and ` + "`Backup (page 2).c64dp`" + ` when the spare page is used. A backup is only written when the picture has changed; the file is overwritten each time. Auto backup is **off** at every start of the program; switch it on when you need it. Templates can also be JPG and GIF.

## Crash recovery

Independent of the auto backup, changed pictures (both pages) are saved quietly every minute next to the settings. When you quit normally, these files are removed. If the program or the computer crashed, the next start asks: **Restore the unsaved picture(s)?** – **Yes** brings them back with their file names (save them right away), **No** discards them. The editors (PETSCII, sprites, fonts, color cycling) are not part of the recovery; save them yourself.

-> prg | Running the C64 program
-> import | Import & convert
`},
	{id: "import", title: "Import & convert", body: `
# Import & convert

**File → Import image …** (` + "`Ctrl+I`" + `) turns any PNG, BMP, JPG or GIF image into a C64 picture – in multicolor, hires or hires free, and on request straight into a file format. A live preview shows the result while you change the settings: **Multicolor**, **Original** or **Split** (left original, right result). Hold the mouse button on the preview to see the original.

## Presets

Four small previews show the picture with each preset. One click on a preview sets dithering, color matching, cell colors and the automatic contrast together:

= Recommended | Bayer 4 × 4, YUV, best fit, automatic contrast – calm patterns and true colors (the default)
= Retropixels look | as the web version of Retropixels: Bayer 2 × 2, YUV, most frequent colors
= Smooth | Floyd–Steinberg error diffusion – soft transitions
= Sharp | no dithering – flat areas, good for graphics and logos

After a preset you can change every single setting. The program keeps your import settings for the next start (brightness, contrast and the other picture adjustments start at 0 for every new image).

## Convert to and save as

Below the preview:

- **Convert to**: Multicolor, Hires or Hires free. It starts with the mode of the current picture; another mode changes the picture's mode when you import.
- **Then save as** (**<** / **>** or a click on the name): after **Import** the picture is saved in this format at once – Koala, Advanced Art Studio, Amica Paint, Koala compressed, Drazpaint, Image System, Vidcom 64, Blazing Paddles, Art Studio hires, Doodle, Hi-Eddi, Doodle compressed, a C64 program, an ACME program with data or raw data. A file format chooses the matching mode by itself (Hi-Eddi → hires). The program asks for the file name; after that ` + "`Ctrl+S`" + ` saves into this file. **Only into the editor** saves nothing.

## Use as

**C64 picture** replaces the picture (layer 2), **Template** puts the image into layer 1 for tracing, **Both** does both.

## Size and pixel pairs

- **Stretch / Fit / Fill** map the image to 320 × 200. Images of exactly 320 × 200 or 160 × 200 pixels are taken 1:1.
- **Average / Left pixel / Right pixel** – two screen pixels become one wide multicolor pixel.

## Adjustments

- **Automatic contrast** stretches the picture to the full range first, as "normalize" in Retropixels. **Each channel** stretches red, green and blue from their darkest to their brightest value – best for dull or dark photos (default). **Brightness** stretches only the brightness, so the colors keep their hue. **Off** leaves the picture as it is – images of exactly 320 × 200 or 160 × 200 pixels (usually C64 pictures already) start with it off.
- Brightness, contrast, saturation, hue and gamma – often a little more contrast and saturation helps a lot with the 16 C64 colors. **Reset adjustments** keeps the automatic contrast.

## Dithering

16 methods, in three families:

- **Ordered patterns**: Bayer 2 × 2, 4 × 4, 8 × 8, clustered dot, line pattern, noise, **blue noise** (no visible grid, organic) and **cell pattern** (a 4 × 8 pattern that sits exactly on the color cells). As in Retropixels the pattern shifts the brightness of every pixel before the nearest color is chosen, so flat areas get calm, regular patterns. **Strength** 50 % is the amount Retropixels uses.
- **Error diffusion**: Floyd–Steinberg, Atkinson, Jarvis-Judice-Ninke, Stucki, Burkes, Sierra, Sierra Lite. The colors of the cells are chosen from the picture itself and the spread error is limited, so no stray colors appear.
- **Yliluoma (2 colors)**: for every pixel the two palette colors whose mix comes closest are found and laid out in a pattern – good for smooth color gradients.

## Color matching

How "the most similar C64 color" is measured. Each method suits other images – just try them in the preview:

= RGB | weighted RGB distance – quick and good for many images
= YUV | brightness and color difference as on a TV – keeps brightness steps and blue skies (used by the presets)
= XYZ | CIE XYZ – physical light, good for photos
= Lab | CIE Lab – close to how the eye sees differences
= OkLab | modern, even perception of hue and brightness
= Brightness | only the brightness counts – the colors follow the light and dark parts, a colorful, poster-like look

## Cell colors

= Best fit | every 4 × 8 cell gets the three colors that fit it best (default)
= Most frequent | every cell gets its three most frequent colors – often calmer, as in Retropixels
= Same in all cells | the whole picture uses the background color plus the same three colors – good for game graphics and charsets

## Background color ($D021)

**A** chooses it automatically (the program tries the most frequent colors), or pick one of the 16 colors.

In hires the cells have two colors (8 × 8); in hires free every pixel gets the nearest color.

> The result always follows the rules of the mode. The ideas for color matching, cell colors, the automatic contrast and the brightness patterns come from **Retropixels** by Michel de Bree (MIT license). Blue noise: void-and-cluster method by Robert Ulichney; Yliluoma: the pattern dithering idea by Joel Yliluoma.

-> dither | Dithering (Auto dither and Dither brush)
-> formats | Saving & file formats
`},
	{id: "prg", title: "Running the C64 program", body: `
# The C64 program (.prg)

**File → Export → C64 program** (` + "`Ctrl+E`" + `) creates a file that starts directly on a real C64 or in an emulator (e.g. VICE).

## Starting

- In the emulator: drag the file onto the window (autostart), or
- on the C64: ` + "`LOAD\"PICTURE\",8`" + ` and then ` + "`RUN`" + `.

The picture appears immediately. **Space** resets the C64.

## What is inside

= $0801 | BASIC line 2026 SYS2061
= $080D | viewer in machine code
= $2000 | bitmap (8000 bytes)
= $3F40 | screen colors – copied to $0400
= $4328 | color RAM data – copied to $D800

The viewer disables interrupts (` + "`SEI`" + `), sets border ($D020) and background ($D021), copies the colors and then switches:

= $D011 = $3B | bitmap mode on, screen on, 25 rows
= $D016 = $18 | multicolor on, 40 columns
= $D018 = $18 | screen at $0400, bitmap at $2000
= $DD00 | VIC bank 0 ($0000–$3FFF)
`},
	{id: "anim", title: "Animation", body: `
# Animation

A page can hold **up to 64 frames** – a small animation in the bitmap mode of the picture. The frame you see is the one you paint on; the **Animation** section in the side panel and the **Animation** menu manage the others.

- **New frame (copy of this one)** adds a copy behind the current frame – the usual way: copy, then change a little. **New empty frame** starts from an empty picture.
- **Delete frame**, **Move frame left / right** change the list. A click on a frame in the side panel shows it.
- ` + "`Page Up`" + ` / ` + "`Page Down`" + ` go to the previous / next frame.
- **Onion skin** shows the frame before (and after) faintly behind the current one, so movements are easy to draw.
- **Play** runs the animation at the chosen **Speed** (frames per second); a click on Play or any frame stops it.

Every frame is a complete picture with its own layers and its own undo steps. All frames share the mode; background and border come from the first frame. The project file (.c64dp) keeps all frames.

## Export

**Animation → C64 program (.prg)** writes a viewer that plays the animation on the C64 in a loop; **ACME source (.asm)** writes the same program as commented source. The first frame is stored in full; every further frame only stores the **cells that change** (bitmap, screen RAM and color RAM of the cell). So small movements need little memory, and the player switches frames in step with the raster beam without flicker. If the frames need more memory than the C64 has, the program says so – fewer frames or smaller changes help. **Space** resets the C64.

-> overlay | Sprites over the picture
`},
	{id: "overlay", title: "Sprites over the picture", body: `
# Sprites over the picture

**Tools → Sprites over the picture …** lays up to **8 sprites** from the sprite editor over the bitmap – as in many C64 pictures and games: **hires sprites** add fine detail (eyes, outlines, highlights) to a multicolor picture, and every sprite brings **one more color** into its area.

- The window has **8 places**. Click a place, then click a sprite in the list; **Sprites … in order** fills the places with the current sprite and the ones after it.
- Drag the sprites on the preview to place them. **Sprite 0 is in front**, as on the C64.
- The sprites come from the **sprite editor** (Tools → Sprite editor); their colors, multicolor and expand X / Y are taken from there. **Open the sprite editor …** jumps there.
- **Show the sprites on the canvas** shows them over your picture while you paint (they are not part of the bitmap and are not changed by the paint tools).

**Export picture with sprites** writes a C64 program (.prg) or ACME source (.asm) that shows the bitmap and switches the sprites on (sprite data at $0C00). The project file keeps the sprites and their places.
`},
	{id: "petscii", group: "C64 tools", title: "PETSCII editor", body: `
# PETSCII editor

**Tools → PETSCII editor …** opens an editor for **PETSCII** pictures: the normal text mode of the C64 with 40 × 25 characters from the character ROM. Every character has its own color, the background ($D021) is shared. PETSCII is independent of the multicolor rules. The editor fills the whole window; **Close PETSCII editor** brings back the multicolor editor. Your PETSCII picture stays in the editor until you quit the program.

## The window

The editor looks like the paint program: the **menu bar** at the top (with the light / dark switch, the help button and the close button), **sections** on the left and right that fold in with a click on their title, the **tool icons** on the far right and the **status bar** at the bottom. All commands are in the menus; the most used ones also as icons and buttons.

## Convert a picture

**File → Convert the picture or an image …** turns the multicolor picture – or any image (**Load an image …**) – into PETSCII. For every 8 × 8 cell the character and color that match it best are chosen.

- **Character set**: upper case (with graphics characters) or lower case.
- **Characters**: all, no letters (only graphic characters), or only blocks and shades. **Also inverted characters** doubles the choice.
- **Color matching**: RGB, YUV, XYZ, Lab, OkLab or brightness (see "Import & convert").
- **Brightness / contrast** and the **background color** (A = automatic).

**New** starts with an empty screen.

## Tools

= 1  Draw | sets the character in the chosen color – right mouse button: erase
= 2  Colorize | only changes the color of the characters
= 3  Character only | only changes the characters, their colors stay
= 4  Eraser | sets spaces
= 5  Brush | drag a rectangle to copy it, then click to stamp it; right-click or ` + "`Esc`" + ` drops it
= 6  Text | click a cell and type; arrows move, Enter jumps to the next line
= 7  Select | drag a rectangle of cells; drag inside it to place a copy elsewhere
= 8  Block pen 2 × 2 | paints with quarter blocks: every cell is 2 × 2 blocks, the right block character is chosen by itself; the right button erases

- ` + "`Alt`" + `+click picks the character and color under the mouse.
- Hold ` + "`Shift`" + ` while drawing for a straight horizontal or vertical line.
- ` + "`Alt`" + `+arrow keys shift the whole screen by one character.

## Selection

With the select tool (**7**) drag a rectangle of cells. The **Selection** section on the left then offers **Invert** (` + "`I`" + `), **Delete** (` + "`Del`" + `), **Mirror ↔** (` + "`X`" + `) and **Mirror ↕** (` + "`Y`" + `), **Turn 180°** and **Use as brush**. Mirroring also swaps the characters for their mirrored partners, so slopes and frames stay right. Drag inside the selection to place a copy elsewhere; ` + "`Ctrl+A`" + ` selects the whole screen.

## Block pen 2 × 2

The block pen (**8**) paints with a resolution of **80 × 50** "pixels": every character cell is divided into 2 × 2 quarters, and the matching PETSCII block character is set automatically. Ideal for big letters and simple drawings in text mode. The right button clears quarters.

## Characters and colors

- On the right you see the 256 characters. The dropdown changes their **arrangement**: **Standard PETSCII** (the order of the character ROM, always the first), sorted by shape (as in Petmate), letters & digits, lines & frames, blocks & shades, curves & symbols.
- ` + "`W A S D`" + ` move in the characters, ` + "`F`" + ` inverts the character, ` + "`Q`" + ` / ` + "`E`" + ` choose the previous / next color.
- On the left: grid (` + "`G`" + `), upper or lower case set, background and border color.

## Keys

= 1 – 8 | tools
= Ctrl+Z / Ctrl+Y | undo / redo (also U / Shift+U)
= Ctrl+S / Ctrl+O | save / open a Petmate file
= G | grid
= F | invert the character
= W A S D | move in the characters
= Q / E | previous / next color
= Alt+arrows | shift the screen
= Esc | drop the brush or selection, end text input

## Files and export

- **Save / Open**: Petmate workspace files (` + "`.petmate`" + `) – you can go on working in Petmate.
- **File → Export → C64 program**: a runnable C64 program. It shows the picture until you press a key, then resets the C64.
- **File → Export → ACME source**: source code for the **ACME** cross assembler with the screen codes and colors as ` + "`!byte`" + ` lines and the display code. Assemble it with ` + "`acme --cpu 6510 --format cbm --outfile picture.prg picture.asm`" + `.
- **File → Export → PNG with border**: 384 × 272 pixels.

> Ideas from **Petmate** (nurpax, MIT license – also the "sorted by shape" order), **petsciirender** (gnacu), **PETSCII editor** (Marq, ventti/petscii, WTFPL) and **Image-to-PETSCII** (amb; only the idea, no code). The characters are the original C64 character ROM © Commodore.
`},
	{id: "sprites", title: "Sprite editor", body: `
# Sprite editor

**Tools → Sprite editor …** opens an editor for up to **64 C64 sprites**. It fills the whole window like the PETSCII editor; **Close sprite editor** brings back the multicolor editor. The sprites stay in the editor until you quit the program.

## The window

The editor looks like the paint program: the **menu bar** at the top (with the light / dark switch, the help button and the close button), **sections** on the left and right that fold in with a click on their title, the **tool icons** on the far right and the **status bar** at the bottom. All commands are in the menus; the most used ones also as icons and buttons.

## Sprites on the C64

A sprite is 24 × 21 pixels (63 bytes). Every sprite is either

- **Hires**: 24 × 21 pixels in the sprite color, or
- **Multicolor**: 12 × 21 double wide pixels in three colors: the **sprite color** (own for every sprite, $D027+n) and **multicolor 1 and 2** ($D025, $D026), which all sprites share.

Transparent pixels show the background ($D021). Switching between hires and multicolor keeps the bits, exactly as on the C64 – the sprite looks different afterwards.

## Drawing

- Tools: **Pencil** (` + "`D`" + `), **Line** (` + "`L`" + `), **Rectangle** (` + "`R`" + `), **Filled box** (` + "`B`" + `), **Fill** (` + "`F`" + `).
- The **left** button paints with the chosen color, the **right** button paints transparent. **Alt+click** picks the color under the mouse, **Shift** draws a straight line with the pencil.
- Choose the color with ` + "`0`" + ` – ` + "`3`" + ` or on the right: 0 transparent, 1 sprite color, 2 multicolor 1, 3 multicolor 2. Click a color of the palette to change the chosen color (0 changes the background).
- **Mirror left/right** (` + "`M`" + `) paints both halves at once.
- **Overlay sprite** (` + "`O`" + `) shows a second sprite faded behind the one you draw – for example a hires outline over a multicolor sprite. The previews show both as on the C64 (the lower sprite number is in front).
- **Edit**: flip, shift (also ` + "`Alt+arrows`" + `), invert, clear, copy and paste.

## Rotate

**Edit → Rotate …**, the rotate icon or ` + "`Shift+R`" + ` turns the sprite by **any angle**:

- **Direction**: clockwise or counter-clockwise.
- **Angle**: 1° to 359° with the slider, or 15°, 30°, 45°, 90° and 180° with one click.
- The turn works on the screen: multicolor pixels are twice as wide, and Expand X / Y counts too, so the shape is not distorted. Each new pixel takes the color that covers it most; what leaves the 24 × 21 area is cut off.
- **Also as animation in the next sprites**: the following sprites get the sprite turned one, two, three … steps further (**Steps**; **One full turn** fills 360°). The window shows which sprites are written, which are new and which are overwritten. The animation range is set to them – press ` + "`Space`" + ` to watch it turn. Undo takes the whole animation back.
- **Expand X / Y** doubles width or height (only in the preview and the export).
- **Use as brush** hands a multicolor sprite to the multicolor editor as brush.

## Sprite groups

Big objects are often made of several sprites side by side. In the **Sprite group** section choose a size from **1 × 2** up to **4 × 4**: with **Edit the group in the middle** the canvas shows the sprites of the group as **one large picture**, and lines, rectangles and fills run across the sprite borders.

- The places of the group are filled with the current sprite and the ones after it (new sprites are added when needed). Click a place in the small group plan, then a sprite in the list, to put another sprite there.
- All sprites of a group should have the same mode; in multicolor a pixel covers two hires columns, as on the C64.
- **Off** switches back to single sprites. The group is saved with the sprite project.

## Sprite list and animation

On the right are all sprites. **Add**, **Duplicate**, **Delete** and **Move** change the list; the arrow keys, ` + "`Page Up`" + ` / ` + "`Page Down`" + ` or ` + "`,`" + ` / ` + "`.`" + ` choose the sprite.

On the left: a **preview** at 1× and 2×, and the **animation**: from sprite, to sprite, speed in frames per second and **Ping-pong** (forward and back). **Play** (` + "`Space`" + `) starts and stops it.

## Import from a picture

**File → Import from the picture or an image …** takes sprites from the **multicolor picture** or from an **image of 320 × 200 pixels**:

- Click or drag on the picture to place the frame (it snaps to the sprite grid; the arrow keys move it pixel by pixel).
- **Columns / Rows** take a whole raster of sprites at once, **Gap** is the space between them.
- **Hires** or **Multicolor**, the **background** (transparent, A = the most frequent color), and the shared multicolors: found automatically (the two colors used in the most sprites) or kept.
- **Target**: replace from the current sprite on, or append.

Tip: in the multicolor editor, **View → Sprite grid (24×21)** shows a grid of exactly one multicolor sprite (12 × 21 pixels). Draw your sprites in the grid and import them here as a raster.

## Files and export

- **Save / Open**: sprite project (` + "`.c64sprites`" + `) with all sprites, colors, animation settings and the group.
- **Open** also reads sprites from other programs: **Spritemate** (` + "`.spm`" + `), **SpritePad** 1.x and 2.x (` + "`.spd`" + `, ` + "`.spr`" + `) and raw data (` + "`.bin`" + `, ` + "`.raw`" + `, ` + "`.prg`" + `: 64 bytes per sprite, the 64th byte with multicolor flag and color). Background, multicolor 1 and 2, the sprite colors and (Spritemate) the expand flags are taken over. Saving writes a ` + "`.c64sprites`" + ` project. You can also drop such files on the window.
- **File → Add sprites from a file**: appends the sprites of one of these files to the bank (up to 64 sprites); the colors of the bank stay.
- **File → Export → ACME source**: source code for the **ACME** assembler: constants for the background, multicolor 1 and 2 and the animation, every sprite as 21 lines of ` + "`!byte`" + ` (hires drawn with ` + "`.`" + ` and ` + "`#`" + `), the 64th byte with multicolor flag and color (as in SpritePad), and tables of colors, multicolor and expand flags. ` + "`acme --cpu 6510 sprites.asm`" + ` writes ` + "`sprites.prg`" + `. The data starts at $2000; change ` + "`*`" + ` to place it elsewhere (a multiple of 64).
- **File → Export → Raw data**: 64 bytes per sprite. **PNG sheet**: all sprites as one picture.

## Keys

= D L R B F | pencil, line, rectangle, filled box, fill
= 0 – 3 | color: transparent, sprite color, multicolor 1, multicolor 2
= C | hires ↔ multicolor
= X / Y | flip horizontally / vertically
= I | invert
= M / O / G | mirror, overlay, grid
= Alt+arrows | shift the sprite
= ← → / Page Up / Page Down | previous / next sprite
= Space | play / stop the animation
= Ctrl+C / Ctrl+V | copy / paste the sprite
= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+S / Ctrl+O | save / open

> Ideas from **Spritemate** (Ingo Hinterding, MIT), **MagSpriteEd** (Magnar Harestad, MIT) and **Sprite Studio 64** (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Font editor", body: `
# Font editor

**Tools → Font editor …** opens an editor for **C64 character sets**: 256 characters of 8 × 8 pixels (2048 bytes), in **hires** or **multicolor**. It starts with the C64 font; **Close font editor** brings back the multicolor editor.

## The window

The editor looks like the paint program: the **menu bar** at the top (with the light / dark switch, the help button and the close button), **sections** on the left and right that fold in with a click on their title, the **tool icons** on the far right and the **status bar** at the bottom. All commands are in the menus; the most used ones also as icons and buttons.

## Hires or multicolor

**Mode** on the left (or ` + "`C`" + `) switches the whole character set. The bits stay, as on the C64 – the characters look different afterwards.

- **Hires**: 8 × 8 pixels in the character color on the background.
- **Multicolor**: 4 × 8 double wide pixels in four colors: background ($D021, bit pair %00), **multicolor 1** ($D022, %01), **multicolor 2** ($D023, %10) and the **character color** (%11, color RAM). The character color can only be 0–7 – on the C64 bit 3 of the color RAM switches a character to multicolor.
- On the right choose the drawing color with ` + "`0`" + ` – ` + "`3`" + ` (hires: 0 and 1) and set its C64 color with the palette.
- In multicolor the left button paints the chosen color, the right button the background. Rotate and Compare with ROM are for hires only.

## Drawing

- Tools: **Pencil** (` + "`D`" + `), **Line** (` + "`L`" + `), **Rectangle** (` + "`R`" + `), **Fill** (` + "`F`" + `).
- The **left** button sets pixels – starting on a set pixel it clears them. The **right** button clears. **Shift** draws a straight line with the pencil.
- Choose the character on the right or with the **arrow keys**.
- **Tile size** 1×1, 2×1, 1×2 or 2×2 edits several characters as one big character. **Neighbors**: the next character to the right (+1) and below (+16, as in the grid). **Quarters**: right +64, below +128 – the classic layout of 2×2 fonts.
- **Edit**: flip, rotate (square tiles), invert, shift (` + "`Alt+arrows`" + `), copy and paste, clear and **Original** (back to the character of the C64 ROM).
- **Compare with ROM** (` + "`B`" + `) shows new pixels green and removed ones red.
- **Several characters**: drag over the character grid on the right (or ` + "`Shift`" + `+click) to select a **rectangle of characters**. Clear, invert, flip, copy, paste and Original then work on all of them – for example to copy a whole 2 × 2 letter at once.
- **Inverse half** fills the characters 128–255 with the inverted characters 0–127, as in the C64 ROM.
- **Reference ROM**: upper or lower case – used by Original, Compare and the test text.
- **Test text**: click the field and type; the text is shown in your font (as tiles when a tile size is chosen).
- The colors are saved with the project and written into the ACME source.

## New and import

- **File → New …**: the C64 font (upper or lower case) or an empty set.
- **File → Import characters …** reads characters from the **multicolor picture**, an **image of 320 × 200 pixels**, or the **C64 font** (upper or lower case). The picture is cut into 8 × 8 cells, read row by row: choose the **first cell** (or click it), the **number** and the **first character** to fill. Hires: every pixel that is not the background color becomes a set pixel (multicolor pixels count as two). **Multicolor**: every pixel pair gets the nearest of the four colors; **Find colors** takes the most frequent colors of the cells (the character color from 0–7), **Keep colors** uses the colors of the set.

## Picture → characters

**Picture → chars …** (File menu or left panel) turns a whole **320 × 200 picture** into a character set plus a **40 × 25 screen map** and the cell colors – the way C64 games and demos show big pictures with characters.

- **Load image …** (PNG, BMP, JPG, GIF, scaled to 320 × 200) or **Current picture**.
- **Hires** or **Multicolor**. **Background**, **$D022** and **$D023** are found automatically (**Auto**) or chosen by you; every cell gets its best character color.
- Equal characters are stored **only once**. When the picture needs more than **Max chars** (at most 256), the most similar characters are merged – a warning tells you how many were needed. **Similar** also merges characters that differ in only a few pixels. A lower limit leaves room for text characters.
- **Adjust the image**: automatic contrast, brightness, contrast, saturation, hue and gamma. Calmer pictures need fewer characters. There is no dithering – it would only create more characters.
- **Result / Original / Split** compare the result with the picture.
- **Use as character set** puts the characters into the editor; **Export picture …** (left panel or File menu) saves the map later.
- **Export ASM + PRG …** writes three files: ` + "`name.asm`" + ` (a small viewer program for ACME), ` + "`name_data.asm`" + ` (the colors, the map, the color RAM and the character set as ` + "`!byte`" + ` lines) and ` + "`name.prg`" + ` (ready to run on the C64 or in VICE). ` + "`acme --cpu 6510 name.asm`" + ` builds the same program.

## Files and export

- **Save / Open**: font project (` + "`.c64font`" + `). **Open** also reads raw character sets (` + "`.bin`" + `, ` + "`.64c`" + `, 2048 or 4096 bytes, with or without load address).
- **File → Export → ACME source**: source code for the **ACME** assembler: all 256 characters as ` + "`!byte`" + ` lines (hires drawn with ` + "`.`" + ` and ` + "`#`" + `, multicolor as bit pairs), with comments, the mode, all colors ($D021, $D022, $D023, the color RAM value) and the value for $D018. ` + "`acme --cpu 6510 font.asm`" + ` writes ` + "`font.prg`" + ` (data at $3000, a multiple of $800).
- **File → Export → Raw character set**: the 2048 bytes. **PNG**: all characters as 128 × 128 pixels.
- **File → Export → Picture of the characters** (also in the left panel, always available) saves **all 256 characters** one after another, 40 per row, as a picture of 320 × 200 – as **PNG** or as a C64 bitmap (**Art Studio** .art for hires, **Koala** .kla for multicolor). You can then paint with your characters in the paint program.

## Keys

= D L R F | pencil, line, rectangle, fill
= arrows | choose the character
= Alt+arrows | shift the tile
= X / Y / T | flip / rotate
= I | invert
= B | compare with the ROM
= G | grid
= Del | clear
= Ctrl+C / Ctrl+V | copy / paste
= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+S / Ctrl+O | save / open

> Ideas from **KANJI** (AMID64, MIT) and the **C64 BDF font editor** (garymeg, MIT). The start font is the original C64 character ROM © Commodore.
`},
	{id: "cycling", title: "Color cycling", body: `
# Color cycling

**Tools → Color cycling …** brings parts of a multicolor picture to life: water flows, torches flicker, neon glows. The idea comes from Deluxe Paint on the Amiga: the colors of a chain are switched on in turn. The C64 has no palette that could be changed – so the program changes the color values directly in **screen RAM and color RAM**. The bitmap is never touched, which costs very little CPU time. The color cycling window fills the whole program window; **Close color cycling** brings back the paint program.

## The workflow

- **Take the picture**: the window starts with the multicolor picture of the paint program. **File → Load Koala picture** opens a .kla file; **Take the paint program's picture** fetches the picture again later (the regions stay).
- **Make a region** (**New region**, or **New region from a preset**) and mark the area that should move with the tools on the right.
- **Set the color chain** or the steps, the speed and the direction – the preview plays it at once (**Space**).
- **Check the analysis**: cells with problems are marked; **Repair** usually solves them.
- **Export** a ready-to-run **C64 program (.prg)** or **ACME source (.asm)**.

## Tools for the mask

= Lasso | draw around an area; a click marks one pixel
= Rectangle | drag a rectangle
= Magic wand | click: the area of the animated colors (or of one color)
= Cells | mark whole 4 × 8 cells – the cleanest choice, because the C64 keeps colors per cell
= Mask brush | paint the mask (size 1 = exactly one pixel)
= Eraser | erase the mask; **Brush marks whole cells** removes whole cells

Hold ` + "`Alt`" + ` to remove from the mask. **Clean up** removes small islands and nearly empty cells, **Snap to cells** rounds the area to whole cells (cells at least half marked become full). **Expand** adds the pixels that would move anyway – ideal for water.

## Regions

Up to 8 regions run independently, for example one for water and one for fire. Each has its own mode, colors and speed; the switch turns a region on or off.

- **Color chain** – the colors run round a chain: water, waves, fire, neon. Click a palette color to add it, a chain color to remove it. Only pixels in the region whose color is in the chain move; a grey rock in the waterfall stays grey.
- **Steps** – fixed states one after another, each with its own length in frames: blink, flicker, chaser, police lights, traffic light, neon tube … For every animated color you set the color of each step.
- **Speed** (frames per step, 50 frames = 1 second on PAL), **Direction**: forward, backward, ping-pong or **Flicker (fire)**.
- **Offsets**: per cell row or column the chain starts a step later – waves and falling water; **Streaks** give every cell column a random offset (the **Random seed** chooses another arrangement). **Start offset** shifts the phase, so two regions can blink alternately.
- **Presets** in groups – water, fire, light, colorful – set chain, speed and offsets with one click.

## Analysis and repair

Each cell can only change the colors of its own slots. The analysis shows when that is not enough:

- **Pixels outside would move too** – a slot has pixels inside and outside the region. **Repair** moves the outside pixels to a free slot with the same color.
- **Background color in the region** – $D021 is the same for the whole screen; Repair moves the pixels to a free local slot.
- **Slot used by two regions** – the upper region in the list wins; change the masks.

**Force** frees a slot in full cells; a few pixels then get a similar cell color. After a repair the cell colors changed: **Put the picture into the paint program** takes it over (undo there with Ctrl+Z).

## Export and projects

- **C64 program (.prg)** – runs on PAL (50 Hz) or NTSC (60 Hz); **Pack the picture data (CCPack)** makes the file smaller. The status line shows the measured **raster time** of the cycle code.
- **ACME source (.asm)** – the same program as commented source.
- **Projects (.d64cc)** keep the picture and all regions; they are compatible with the C64 Color Cycling app.

> A port of **C64 Color Cycling** by IT-Dummköpfen into C64 DPainter.
`},
	{id: "flipperj", title: "FlipperJ: FLI converter", body: `
# FlipperJ: FLI converter

**Tools → FlipperJ: FLI converter …** turns any picture into an **FLI, AFLI, IFLI, NUFLI, MUFLI or MUIFLI** picture for the C64 and writes it as a runnable **C64 program (.prg)**, as **ACME source (.asm)** and as raw or editor files. Every change is shown at once in the preview. The window fills the whole program window; **Close FlipperJ** brings back the paint program.

FlipperJ was written by **nanzee73** (github.com/nanzee73/FlipperJ). C64 DPainter contains a port of it: the converter gives exactly the same C64 data as the original.

## Quick start

- **Open a picture**: **File → Open picture** (` + "`Ctrl+O`" + `), the **Open …** button, or drop a file onto the window. **Paint picture** takes the picture of the paint program.
- Pictures that are not 320×200 (or 160×200) open **Crop & scale** first: choose the part you want and press **OK**.
- Choose the **mode** on the left. With **Live preview** on, the result appears after every change.
- Try the dithering and the prepare sliders until you like the result.
- Press **Convert & save** (` + "`Ctrl+Enter`" + `): the .prg, the .asm and – if switched on – the raw data are written next to each other.
- On the C64 or in VICE: LOAD"NAME",8 and RUN (or SYS 2061).

## The modes

= FLI (multicolor) | 160×200 double-wide pixels. Per 4×8 cell: one color from the color RAM, two colors per cell and pixel line, one background color for the whole picture.
= AFLI (hires FLI) | 320×200, two colors per 8×1 cell.
= IFLI (multicolor interlace) | two FLI pictures shown alternately, the second one shifted by one pixel: the eye mixes more colors and finer detail; it flickers slightly.
= NUFLI (hires + sprites) | hires FLI (two colors per 8×2 cell) over six double-wide sprites that add a third color per 48-pixel strip and line pair; even the FLI bug area gets colors from two more sprites.
= MUFLI (hires + sprites) | like NUFLI, but the sprites can be multicolor per line pair; the FLI bug area stays black.
= MUIFLI (MUFLI interlace) | two MUFLI pictures shown alternately for more colors.

**The FLI bug:** on a real C64 the three leftmost character columns of every FLI line cannot show the picture's colors. The converter knows this and uses only the background color there; **Render FLI bug** shows these columns as the C64 does. Lines 197–199 repeat the colors of line 196 (no bad lines are possible there).

NUFLI, MUFLI and MUIFLI are always written as files of the **NUFLI Editor (.nuf)**, **MUFLI Editor (.muf)** and **MUIFLI Editor (.mui)**. NUFLI and MUFLI also get a runnable .prg with FlipperJ's own displayer; MUIFLI has no displayer yet. The preview shows exactly what the displayer shows.

## Opening pictures

PNG, JPEG, GIF and BMP, and C64 pictures: Koala, Art Studio, Advanced Art Studio, Drazpaint, Drazlace, FLI, FLI Designer, FLI Graph, FLI Editor, AFLI, Gunpaint, Funpaint, NUFLI, MUFLI, MUIFLI and FlipperJ's raw files. C64 pictures are drawn with the **source palette**; interlace pictures are mixed as the eye sees them.

## Crop & scale

**Crop & scale …** (` + "`Ctrl+K`" + `):

- **Frame**: drag inside to move it, drag the corner handle to resize, drag outside to draw a new frame. X, Y, Width and Height set it exactly; **Whole picture** and **Largest centred frame** are shortcuts.
- **Display aspect**: C64 PAL (about 1.50:1) is right for a PAL monitor, Square pixels (1.60:1) keeps the picture as on the PC, NTSC (about 1.20:1), Free = no rule. **Lock the frame to the display aspect** keeps the frame in that shape.
- **Scale mode**: Stretch fills 320×200 and may distort, Fit (letterbox) keeps the whole frame and adds borders in the **border color**, Fill (crop) fills the screen and cuts off what sticks out, 1:1 takes exactly 320×200 pixels without scaling.
- **Filter**: Area average (smooth) is best for photos, Nearest neighbour keeps hard pixel edges (pixel art).

**Reframe in the preview**: right-click the left preview (or ` + "`Ctrl+R`" + `) to choose another part of the original directly there: mouse wheel = size, drag = move, right click or Enter = apply, Esc = cancel.

## Source palette and matching

The **source palette** tells the converter which RGB colors the 16 C64 colors have when it compares them with your picture. **Custom palette …** changes single colors, loads .vpl, .gpl or hex files and saves .vpl files.

= YUV | brightness apart from color, like a TV (default). **Weight U** and **Weight V** set how much the color differences count compared with brightness – lower values make brightness more important.
= RGB | RGB distance weighted by how bright each channel looks.
= HSL | hue, saturation and lightness.

**Respect luma ramp** also punishes colors that are too bright or too dark: gradients and faces keep the right order of brightness.

## Prepare

These sliders change the picture before the conversion (see the **Pre-convert** view): **Contrast** and **Brightness** (−100 to 100), **Gamma %** (below 100 = brighter middle tones) and **Saturation %** (0 = grey). The C64 has few dark and few saturated colors, so a little more contrast and saturation often helps.

Every group has a **Defaults** button. On the sliders a small mark shows the default value, the knob snaps to it and a double click puts it back.

## Dithering and color selection

- **Dither**: None = flat areas. Floyd-Steinberg, Atkinson, Jarvis-Judice-Ninke, Stucki and Sierra Lite spread the error to the neighbours (natural, grainy). Bayer 2×2/4×4/8×8 use a fixed pattern (regular, retro look).
- **Strength %**: how much error is spread.
- **Bleeding**: on = the error may run into the neighbouring cells (smoother); off = every cell is dithered on its own (cleaner cell edges).
- **Serpentine**: every second line from right to left – avoids diagonal "worm" patterns.
- **Passes**: after the first run the colors of each cell are chosen again from what the dithering wanted; the best run is kept. More = better, but slower.
- **Background**: the one color all cells share; Auto picks the best one.

## Destination palette and previews

The **destination palette** is only used to show the result – choose the one that looks like your monitor or emulator; the C64 data stay the same. **PAL pixel aspect** shows the pictures slightly narrower, as on a PAL monitor.

Left: **Original** or **Pre-convert** (cropped and prepared). Right: **Result** or **Error map** (bright = big difference). Mouse wheel = zoom, drag = pan, double click = fit; the buttons −, +, Fit and 4× do the same. **Link** zooms and pans both previews together, the **grid** shows pixel and 8×8 cell lines when zoomed in. The status bar shows the position and the C64 color under the mouse.

## Output

**Convert & save** writes into the folder of the output file (**Output file …**; by default next to the picture):

= Runnable .prg | the picture and its displayer in one file, start with RUN or SYS 2061.
= ACME source (.asm) | the same program as source for the ACME cross assembler: ` + "`acme -f cbm -o name.prg name.asm`" + ` gives exactly the same .prg. Comments explain the displayer.
= Raw data | per frame (IFLI: _a and _b) NAME_bitmap.bin (8000 bytes), NAME_screens.bin (8 × 1024 bytes, picture line y uses screen y AND 7), NAME_colorram.bin (1000 bytes, multicolor) and NAME_bg.bin (1 byte), plus one combined file NAME.fli / .afl / .ifl with load address $3C00.

Memory map of the .prg: $0801 BASIC line, $0900–$0BFF tables and displayer, $3C00–$3FE7 color RAM data, $4000–$5FFF eight screens, $6000–$7F3F bitmap, IFLI: frame B from $8000 (copied to $C000 at start).

**File → Export** saves each kind on its own: .prg, ACME source, raw data or editor file, the result, the error map or the pre-converted picture as PNG.

## Projects

A project keeps the picture with all settings. **Save project** (` + "`Ctrl+S`" + `) creates a folder named after the picture in **Documents/FlipperJ/Projects** – the same place and format as FlipperJ itself, so projects can be opened in both programs. Inside are the project file (name.flipperj), **import/** with a copy of the picture and **export/** with all results (.prg, .asm, raw or editor files, PNG), written anew on every save. **Open project**, **Open recent**, **Save project as …**, **Close project** and **New project** are in the File menu; the title shows • while there are unsaved changes.

**Undo** (` + "`Ctrl+Z`" + `) and **Redo** (` + "`Ctrl+Y`" + `) take back changes of the settings and of the frame – up to 100 steps; the menu names the setting. A slider drag counts as one step.

**File → Settings …**: live preview, grid, linked previews, PAL aspect, which outputs new projects write and the output folder for new pictures.

## FLI test picture for VICE

**Help → FLI test picture for VICE …** writes a test program, its ACME source and a PNG of how the screen must look. Start it in VICE (PAL) or on a real C64 and compare: the three left columns are black in line 0 and light grey below, the color bar has its own color in every line without gaps.

## Command line

The converter also runs without a window: ` + "`c64dpainter --flipperj [options] picture.png out.prg`" + ` writes out.prg and out.asm (NUFLI/MUFLI/MUIFLI also the editor file). The options are those of FlipperJ: --mode, --palette, --space, --weight-u, --weight-v, --luma, --dither, --strength, --no-bleeding, --serpentine, --no-fli-bug, --passes, --bg, --brightness, --contrast, --gamma, --saturation, --scale, --raw, --no-prg, --no-asm and --preview FILE.png; ` + "`--help`" + ` lists them all. ` + "`c64dpainter --flipperj --test-picture out.prg`" + ` writes the FLI test picture.

## Tips

- Start with **YUV**, **Floyd-Steinberg** at 60–80 %, two passes.
- Faces and skies: switch on **Respect luma ramp**, raise contrast a little.
- Pixel art: **Nearest neighbour** and **Dither None**.
- Fine patterns calm down with lower strength or **Bayer 4×4**.

## License and thanks

FlipperJ and C64GfxLib by **nanzee73** are licensed under the **PolyForm Noncommercial License 1.0.0** (polyformproject.org/licenses/noncommercial/1.0.0); the license texts come with the program (folder Licenses).

Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/FlipperJ)

Required Notice: Copyright (c) 2026 nanzee73 (https://github.com/nanzee73/C64GfxLib)

Commercial use needs the permission of nanzee73. **A big thank you to nanzee73** for FlipperJ and C64GfxLib, for all the work in them and for making them available!

-> about | About C64 DPainter
`},
	{id: "mufflon", title: "Mufflon: NUFLI/MUIFLI converter", body: `
# Mufflon: NUFLI/MUIFLI converter

**Tools → Mufflon: NUFLI/MUIFLI converter …** is **Mufflon 3.0**, the high quality NUFLI and MUIFLI converter of the C64 scene by Bitbreaker, Crossbow and DeeKay, built into C64 DPainter. It gives the same files as the original program and writes every picture as a file of the **NUFLI Editor (.nuf)** or **MUIFLI Editor (.mui)**, as a runnable **C64 program (.prg)** and as **ACME source (.asm)**. The window fills the whole program window; **Close Mufflon** brings back the paint program.

## The two modes

- **NUFLI** – hires FLI over x-expanded sprites: every 8×2 block has two colours, the sprites add a third colour per 48-pixel strip, and with **Fill the FLI bug area** even the leftmost 24 pixels get colours. One picture, no flicker.
- **MUIFLI** – two hires FLI pictures over sprites, shown alternately in every frame. The eye mixes the colours of both (interlace), so there are many more colours; the converter keeps the flicker low.

The tabs **NUFLI** and **MUIFLI** at the top of the left panel switch between them; each tab keeps its own settings, as in the original program.

## Picture

**Open …** (` + "`Ctrl+O`" + `) or drop a file onto the window: any PC picture (PNG, JPEG, GIF, BMP), any C64 picture, or an interlace picture that Mufflon reads itself – **Gunpaint** (.gun), **Funpaint** (.fun, .fp2) and **Drazlace** (.drl). **Paint picture** takes the picture of the paint program.

Like the original GUI, Mufflon stretches pictures of another size to 320×200 with nearest neighbour. **Crop & scale …** (` + "`Ctrl+K`" + `) chooses the part of the picture and the scaling instead.

For interlace pictures, **Input interlace processing** decides how the two frames become one picture: **Rastered** (alternating pixel columns, best for NUFLI) or **Blended**. Their source palette is the destination palette, and they are not prepared.

## Palettes

**Source palette** is the palette the picture was made with, **Destination palette** the palette the converter matches the C64 colours with and that shows the result: **Pepto**, **DeeKay**, **PALette**, **Colodore** and **Custom** (the palettes of Mufflon 3.0).

## Prepare

A photo or a painting with many colours must first be fitted to colours the C64 can show. Switch on **Prepare** and choose the mode: **RGB** or **YUV** (nearest colours; YUV with the weights U and V) or **HSL** (picks one of seven C64 colour gradients by hue). **Dither** spreads the error with Floyd-Steinberg, **Respect luma ramp** keeps the brightness steps of the C64. **Contrast**, **Brightness**, **Gamma** and **Saturation** are applied before.

The upper preview shows the **Pre-convert** picture at once after every change; **Original** shows the picture as it was loaded.

## NUFLI settings

- **Fill the FLI bug area** – the extra sprites also cover the leftmost 24 pixels. Highly recommended.
- **FLI bug multiple passes (slow)** – tries all orders of the sprite colours there.
- **Don't use for sprites** – the sprites never get this colour.
- **Deblock (very slow)** – spreads the error between neighbouring pixels while choosing.

## MUIFLI settings

- **Different inks / papers / sprites** – the two frames may use different colours. This increases render time and flicker, but reduces bugs.
- **FLI bug colour** – the colour of the leftmost 24 pixels.
- **Deflicker** – sorts the pixel combinations of the two frames so that the picture flickers less.
- **Brute force sprite colours** – tries all sprite colours: slow, but better.

## Convert & save

**Convert & save** (` + "`Ctrl+Enter`" + `) converts the picture and writes the files next to the picture (or into the folder chosen with **Output file …**). Converting can take from a few seconds to many minutes (multiple passes, deblock); the progress bar shows how far it is and the button becomes **Cancel**.

- **name.nuf / name.mui** – always written. The NUFLI Editor and the MUIFLI Editor open it; on the C64 it starts with ` + "`SYS 12288`" + `, because Mufflon puts a displayer into every file.
- **name.prg** – the same picture with a BASIC line in front: LOAD and RUN.
- **name.asm** – ACME source; ` + "`acme -f cbm -o name.prg name.asm`" + ` gives exactly the .prg.

The lower preview shows the **Result**, the **Error map** (red: where the C64 cannot show the picture exactly) and, for MUIFLI, the **Flicker map**. The overall error and the number of erroneous pixels are shown under the button. **Export** saves every file and map on its own, and **Command line …** shows the same conversion as a command.

## View

The mouse wheel zooms, dragging moves the picture, a double click fits it. **Link** in the tool column zooms and moves both previews together; **4×** shows 4 screen pixels per C64 pixel. Undo and redo (` + "`Ctrl+Z`" + `, ` + "`Ctrl+Y`" + `) cover all settings.

## Command line

Mufflon also runs without a window, with the options of the original mufflon3: ` + "`c64dpainter --mufflon --otype nufli --solid -p --flibug picture.png -o out.nuf`" + ` writes out.nuf, out.prg, out.asm and out_result.bmp, out_errormap.bmp (MUIFLI also out_flickermap.bmp). --no-prg, --no-asm and --no-maps leave files out; ` + "`--help`" + ` lists all options.

## License and thanks

Mufflon v2.0 (c) 2008-2014 by Crest & Metalvotze: **Bitbreaker/Metalvotze** (Tobias Bindhammer, converter code), **Crossbow/Crest** (Roland Tögel, NUFLI and MUIFLI formats and editors) and **DeeKay/Crest** (Daniel Kottmair, idea, strategies, GUI design, readme). GUI (c) 2010 **enthusi/Onslaught** (Martin Wendt); **Mr.SID/HVSC** (MacOS X GUI); **A Life in Hell** (Windows EXE). Version 3.0 modified in 2023 by **daddlerTL** (Tobias Laßmann: palettes PALette, Colodore and custom, bug fix).

Mufflon is free to use under a zlib-style license; the license text comes with the program (folder Licenses). **This is an altered version:** the converter was ported to Go (it gives the same files as the original), the window was built anew after the original GUI, and the .prg and ACME source are new. The source of the altered version is part of the source code of C64 DPainter.

**A big thank you** to Bitbreaker, Crossbow, DeeKay, enthusi, Mr.SID, A Life in Hell and daddlerTL for Mufflon and for making it free to use!

-> flipperj | FlipperJ: FLI converter
-> about | About C64 DPainter
`},
	{id: "mapeditor", title: "Map editors (Hires and MC)", body: `
# Map-Editor-Hires and Map-Editor-MC

**Tools → Map-Editor-Hires …** and **Tools → Map-Editor-MC …** make maps of characters for games and demos: a character set (one colour per character), **blocks** (tiles) of characters and a large **map**. Both editors work the same; **Map-Editor-MC** makes multicolour maps (see below). Each editor keeps its own project. **Close the map editor** brings back the paint program.

- **Character (left, top):** the pixel editor of the character: the left button draws, the right button erases; the buttons beside it mirror, turn (hires only), invert and shift the character (around the edge); **Copy** / **Paste** take pixels and colour to another character. Every change is shown at once everywhere on the map.
- **Character set (left):** click a character to draw with it; above it its colour (it is the colour of this character everywhere on the map). **Load …** takes a font made with C64 DPainter (.c64font), the characters of a CharPad project or a C64 character set (.64c, .bin, .chr); **C64 set** puts in the upper case set of the C64. Like CharPad Pro, a project can have more than 256 characters (**Characters**, in pages of 256; ◂ ▸ turns the pages); one C64 screen shows 256 of them at a time.
- **Map (middle):** draw with the tools on the right: character (1), block (2), eraser (3), rectangle (4), fill (5), pick (6), select (7), move the view (8). Mouse wheel scrolls (Shift: across, Ctrl: zoom), the middle button or Space with the left button drags the map, arrow keys move by a character (Shift: by a screen). The yellow lines show the C64 screens (40 × 25 characters).
- **Blocks (right):** all blocks have the same size (1 × 1 to 16 × 16 characters). **New block** makes an empty one, **From selection** (Ctrl+B) makes blocks from a selection on the map. Click a block to stamp it; in the block editor below, click puts the character into the block. **Blocks on the block raster** makes blocks snap to the raster; switched off, blocks go anywhere.
- **Selection:** Ctrl+C copies, Ctrl+X cuts, Ctrl+V pastes (click to place), Del deletes.
- **Map:** size in characters and the **empty character** (eraser, new rows, padding).
- **Block name and flags:** in the block editor every block gets a name and 8 flag bits (e.g. solid, deadly, ladder – their meaning is up to your game). They are saved in CharPad 9 and exported in the ACME source.
- **Events (9):** a layer of its own with one byte per map cell for enemies, doors, triggers … Choose the number (1–255) on the right and click into the map; the right button erases. **Show events** shows the layer over the map. It is exported as **Event layer (.bin)** and in the ACME source.
- **Animated characters:** under **Animation** a character and the following ones become an animation (**Frames**) with a **Speed** in 1/50 s. The map shows the animation (View → Animate characters), and the C64 viewer animates too.

## Multicolour (Map-Editor-MC)

In multicolour every character with colour 8–15 shows pairs of pixels in four colours: **background** ($D021), **multicolour 1** ($D022), **multicolour 2** ($D023) and the colour of the character (0–7, from the colour RAM). Characters with colour 0–7 stay hires (**Multicolour character** switched off). In the pixel editor choose the pen (BG, MC1, MC2, Char) for the left button; the right button draws background. Hires projects opened in Map-Editor-MC go to Map-Editor-Hires and the other way round. **Picture → map** in Map-Editor-MC takes multicolour pictures (Koala, Advanced Art Studio …): the two colours found in most cells become MC1 and MC2.

## Flags, level tester and scrolling viewer

- **Flags of the characters:** under **Flags (collision)** every character has 8 flag bits (in CharPad the low 4 bits are the "material"). **Block flags → characters** gives every character the flags of the blocks it is used in. View → **Show collision flags** tints the map: solid grey, deadly red, ladder yellow, goal green.
- **Level tester** (right panel, the eye button or View → Play the level): a circle walks through the map. **Jump & run**: gravity, fire (Ctrl or Enter on the PC) jumps, up and down on ladders; **Top view**: 8 directions. Which flag bit means solid, deadly, ladder and goal is set there, as are speed and jump height. On a deadly character the circle blinks red and starts again; at the goal it blinks green. It starts at **event 1** (else at the first free place). With up to 256 different characters on the map the map scrolls with the circle; with more the screen changes when the circle leaves it. Export → **Level tester (.prg)** makes it a C64 program.
- **Scrolling viewer:** the joystick in port 2 scrolls the map pixel by pixel in 8 directions (speed 1, 2 or 4 pixels per frame; 38 × 24 characters are visible). It needs one character set: at most 256 different characters on the map. Export → **Scrolling viewer (.prg)**.

**Extras file:** events, animations, block names and flags are also saved beside the .ctm as "name.ctm.extras" (CharPad has no place for events and animations); it is read again when the project is opened.

**CharPad:** **Open CharPad project** reads .ctm files of version 4, 5, 7 (CharPad 2.x) and 9 (CharPad Pro / Free 2.8), hires and multicolour. **Save as CharPad 9** or **5**: the map is cut into blocks; your blocks are used where they fit, other parts become new blocks. With 1 × 1 blocks the map is saved as characters.

**Picture → map** makes the character set and the map from a picture: an Art Studio or other C64 picture, a PNG (any size, one pixel per pixel) or the current picture. The most common colour becomes the background; equal characters are used once; with more than 256 characters, rare ones are replaced by similar ones.

**Export:** a **viewer for the C64** (.prg: the joystick in port 2 moves one screen up, down, left or right; space ends it with a reset; maps with up to 256 characters and 42 screens use a simple viewer, bigger maps or more characters a block viewer that builds its own character set for every screen – one screen can show 255 different characters), an ACME source with everything, the map as PNG and binary files (character set, colours, map, blocks and map of blocks). The play button shows the viewer as on the C64; the cursor keys are the joystick.

The CharPad format follows VChar64 by Ricardo Quesada (Apache License 2.0).

-> d64 | D64 disk manager
-> intro | Intro generator
-> petscii | PETSCII editor
`},
	{id: "d64", title: "D64 disk manager", body: `
# D64 disk manager

**Tools → D64 disk manager …** makes and changes C64 disk images (.d64, 1541, 35 tracks) for emulators and real C64s.

- **The directory** in the middle looks like LOAD"$",8 and LIST on the C64. Click a line to choose it; the top line is the disk name. Type to change the name (letters and digits), ← → move the cursor, Backspace and Del delete, ↑ ↓ choose the line, Alt+↑ ↓ move the entry.
- **Files:** **Add …** puts files from the PC on the disk (.prg as PRG, other files as SEQ; you can also drop them on the window). **Save on PC …** takes a file off the disk. **Up**, **Down** and **Delete** sort and remove. **Type** changes PRG, SEQ, USR or DEL. **ID** is the disk ID (2 characters; "2A" is added).
- **From the map editor:** the viewer, the scrolling viewer and the level tester of the open map editor go straight on the disk.
- **Directory art:** **Art line** adds a DEL entry; give it a name with the PETSCII characters on the right (they go to the cursor). Reversed characters are control codes that the C64 shows reversed inside quotes. **Blocks shown** is the number in front of the name (often 0 in directory art).

**Saving** writes the disk new: all files are kept, the free blocks are counted again; special formats with their own loaders are not kept. A disk holds 664 blocks of 254 bytes and 144 entries.

-> mapeditor | Map editors
`},
	{id: "intro", title: "Intro generator", body: `
# Intro generator

**Tools → Intro generator …** makes a small C64 intro: a logo made of characters, stable raster bars, a scroll text and a SID tune (1x speed). The result is a C64 program (.prg, LOAD and RUN) or ACME source (.asm). The preview in the middle runs the generated program in an emulator, as on the C64 (without sound). **Close the intro generator** brings back the paint program.

- **Logo:** **Open logo …** reads a Koala (multicolour) or Art Studio (hires) picture, another C64 picture or a PNG of 320 × 200; **Use the current picture** takes the picture you are painting. The logo becomes a character set (up to 40 × 12 characters); cells that need other colours are marked red in the logo conversion.
- **Scroll text:** typed letters become capitals. The buttons **0 1 +1 … +5** insert speed codes: 0 stops the text, 1 is the normal speed, +1 … +5 are faster.
- **Scroller:** a font made with C64 DPainter (.c64font) or a C64 character set, colours from many sources (also the colours of the raster bars), an edge fade and moving colours.
- **Raster bars:** presets and the gradients and patterns after Daniel Krajzewicz, "Stretching the c64 Palette" (CC BY 4.0); empty lines between the colour lines, bar height, rolling.
- On the C64 the **space key** or the **fire button** of the joystick in port 2 ends the intro; then the C64 makes a reset.

The intro generator is also a program of its own for macOS (C64 Intro Generator).

-> mufflon | Mufflon: NUFLI/MUIFLI converter
-> about | About C64 DPainter
`},
	{id: "keys", group: "Reference", title: "Keyboard shortcuts", body: `
# Keyboard shortcuts

As in Deluxe Paint, letter keys work directly, without Ctrl.

## Tools

= S | Dots
= D | Freehand
= V | Line
= Q | Curve
= F | Fill
= Shift+F | Gradient fill (opens the gradient window)
= Shift+W | Shade (left lighter, right darker)
= N / Shift+N | Square / filled
= I / Shift+I | Triangle / filled
= O / Shift+O | Hexagon / filled
= L / Shift+L | Star / filled
= Shift+X | Symmetry on/off
= A | Airbrush
= Shift+D | Dither brush (experimental)
= Shift+S | Smear
= W | Eraser (active layer)
= R / Shift+R | Rectangle / filled
= C / Shift+C | Circle / filled
= E / Shift+E | Ellipse / filled
= B | Select
= , | Color picker (also Alt+click)
= Space | hold: move the view
= Ctrl | while painting (freehand, dots): straight line, with Shift at 45°

## Layers

= 2 / 3 / 4 | paint on layer 2 / 3 / 4
= T | template (layer 1) on/off

## Animation

= Page Up / Page Down | previous / next frame

## Brush, colors, patterns

= + / - | brush larger / smaller
= . | 1-pixel brush
= Shift+B | standard brush (instead of custom brush)
= [ / ] | color 1 back / forward
= P | choose palette

## Selection and custom brush

= X / Y | flip horizontally / vertically
= Z / Shift+Z | rotate 90° / back
= H / Shift+H | half / double size
= Enter | apply selection
= Esc | cancel selection, curve or shape
= Del | delete the content of the selection
= Arrow keys | move selection (Shift = 4 pixels)
= Ctrl+C / Ctrl+X / Ctrl+V | copy / cut / paste
= Ctrl+A | select all

## View

= Mouse wheel | zoom at the mouse position
= > / < | zoom in / out
= 0, Ctrl+0 or Home | fit to window
= Ctrl+1 | 100 %
= G / Shift+G | grid on/off / settings
= M | pixel grid
= Shift+M | mirrored view on/off
= Shift+V | CRT preview window
= F6 | magnifier
= Tab | side panel on/off

## Edit and files

= U or Ctrl+Z | undo
= Shift+U or Ctrl+Y | redo
= J | swap page (spare page)
= Shift+A | Auto dither (experimental)
= Shift+K | clear picture
= Ctrl+N | new
= Ctrl+O | open (also .c64dp projects)
= Ctrl+I | import & convert image
= Ctrl+S / Ctrl+Shift+S | save / save as
= F2 | quick save: numbered PNG into the working folder
= Ctrl+E | export as C64 program
= F1 / ? | help / keyboard shortcuts
= Ctrl+Q | exit
`},
	{id: "tech", title: "Technical background", body: `
# Technical background

## Memory areas

= Bitmap | 8000 bytes, default $2000–$3F3F (configurable)
= Screen RAM | 1000 bytes, default $0400–$07E7 (configurable)
= Color RAM | 1000 nibbles, fixed at $D800–$DBE7
= Background | register $D021

## Bitmap layout

The bitmap is not stored line by line but **cell by cell**: 8 bytes for cell 0 (top left), then 8 bytes for cell 1 next to it, and so on. One row of cells takes 40 × 8 = 320 bytes. For a pixel (X = 0–159, Y = 0–199):

= Address | base + (Y / 8) × 320 + (X / 4) × 8 + (Y AND 7)
= Bit pair | bits 7–6 for X AND 3 = 0, bits 5–4 for 1, bits 3–2 for 2, bits 1–0 for 3

The matching byte in screen and color RAM has the index (Y / 8) × 40 + (X / 4).

## Registers

= $D011 bit 5 | bitmap mode (BMM) on
= $D011 bit 6 | extended background mode off (must be 0)
= $D016 bit 4 | multicolor (MCM) on
= $D018 | bits 4–7: screen RAM location, bit 3: bitmap at $0000 or $2000 (inside the bank)
= $DD00 bits 0–1 | VIC bank (inverted: %11 = bank 0)

In BASIC you can turn the mode on with ` + "`POKE 53265,PEEK(53265) OR 32`" + ` and ` + "`POKE 53270,PEEK(53270) OR 16`" + `.

## Simons' BASIC

The command ` + "`MULTI c1,c2,c3`" + ` sets the colors for ` + "`%01`" + `, ` + "`%10`" + ` and ` + "`%11`" + `; the background color ` + "`%00`" + ` is set with ` + "`COLOUR`" + `.

## Sprites

When sprites are combined with the picture, bit pairs ` + "`%00`" + ` and ` + "`%01`" + ` count as background and ` + "`%10`" + `/` + "`%11`" + ` as foreground (for sprite priority and collisions).
`},
	{id: "tips", title: "Tips for C64 graphics", body: `
# Tips for C64 graphics

- **Choose the background first.** The background color is the only color that is free in every cell. Use the most frequent color of your subject.
- **Think in cells.** Turn on the 8×8 grid. Plan color changes on cell borders.
- **Few colors, many dither patterns.** The density patterns (1/16 … 15/16) create soft transitions without adding new colors to the cell.
- **Use luminance pairs.** The C64 has color pairs of similar brightness: blue/brown, red/dark grey, purple/orange, grey/light blue, green/light red, cyan/light grey and yellow/light green. They are great for smooth dithered transitions.
- **Flat first, dither later.** Paint shapes in clean flat colors, then blend the borders with **Edit → Auto dither** or the **Dither brush** (both experimental), and shade with the style **Color**.
- **Smear for soft forms.** The **Smear** brush pulls colors into each other – handy for clouds, hair and fabric folds.
- **Protect finished colors.** With the **Stencil** (Options → Paint modes) you paint behind outlines without hitting them.
- **Trace a template.** Load a photo as a template, set 40–60 % opacity and trace the outlines. Or let the converter do it and touch up the result.
- **Convert with care.** In the converter, raise the contrast a little and try Bayer 4×4 or Floyd–Steinberg at 40–70 % strength.
- **Use the spare page.** With ` + "`J`" + ` you have a second picture for experiments or as a parts bin for brushes.
- **Play with the conflict setting.** "Block" for clean work, "Use nearest color" for quick shading with the airbrush.
- **Check on the real thing.** Export a PRG and start it in an emulator. Depending on the palette, colors can look different.
`},
	{id: "about", title: "About C64 DPainter", body: `
# About C64 DPainter

**Version 1.6.3** – a paint program for C64 bitmap pictures (multicolor and hires).

Runs on **Windows 11** (Windows 10 may crash), **macOS** (Apple silicon and Intel) and **Linux**.

Created by **IT-Dummköpfen**. Free for private use.

Inspired by **Deluxe Paint** (Electronic Arts, 1985), **PyDPainter** and **Multipaint**. Controls and keyboard shortcuts follow these programs.

I was also inspired by many comments from users. Thank you so much! ❤

## Why This Software Is Free for Personal Use

When I develop software using artificial intelligence, I don’t view AI as a replacement for human work or merely as an automated tool. To me, AI is like a brilliant colleague—a partner who helps me develop ideas and brings them to life exactly as I envision them.

Since this software was created through this collaborative process, I firmly believe that it belongs to the community. When code is developed side by side with AI, it shouldn’t be hidden behind paywalls or kept strictly to oneself. Technology should empower people, and software developed with the help of artificial intelligence should be free for personal, non-commercial use.

This project is my contribution to this way of thinking. I hope you enjoy using it as much as I’ve enjoyed developing it over the past few weeks!

## Sources and thanks

Thank you all for making your work available and letting us use it:

- **Palettes:** collection from c64gfx.com/palettes. Two palettes were missing one color on the source page; it was taken from Pepto's palette and is marked with * in the palette dialog.
- **Technical basics:** C64-Wiki (multicolor bitmap mode, MULTI) and retro-programming.de (VIC-II graphics modes).
- **Font:** DejaVu Sans (Bitstream Vera / DejaVu fonts license).
- **Text tool fonts:** from Google Fonts, all under the SIL Open Font License 1.1 (the license texts are included with the source code): Press Start 2P (The Press Start 2P Project Authors), Silkscreen (The Silkscreen Project Authors), Tiny5 (Gissio), Micro 5, Jersey 10 – 25, Jacquard 12 and 24 and Jacquarda Bastarda 9 (The Soft Type Project), Bytesized (balt-dev), Bitcount Grid (Petr van Blokland), Coral Pixels (tanukifont), VT323 (Peter Hull) and Handjet (Rosetta).
- **TrueType:** golang.org/x/image (font, sfnt, vector) and golang.org/x/text by The Go Authors (BSD) – reading and rasterizing fonts.
- **Font sheets:** the demo scene font collection BitmapFonts (github.com/ianhan/BitmapFonts) can be loaded as font sheets; the fonts themselves are not included.
- **macOS:** purego by Ebitengine (Apache 2.0) – the Cocoa window without cgo.
- **Linux:** xgb by BurntSushi and jezek (BSD) – the X11 connection.
- **Windows:** rsrc by akavel (MIT) – the program icon resource.
- **Language:** Go and its standard library (BSD), The Go Authors.
- **Dithering:** articles and guides on pixelparmesan.com, pixel-editor.com, pixnote.net, divoom.com and pixie.haus.
- **File formats:** the layouts of Advanced Art Studio, Amica Paint, Koala compressed, Drazpaint, Image System, Vidcom 64, Blazing Paddles, Saracen Paint, Run Paint, Interpaint, Face Painter, Hi-Eddi and Doodle compressed files from RECOIL by Piotr Fusik (MIT license).
- **Side border:** the timing rules of the VIC-II from "The MOS 6567/6569 video controller (VIC-II) and its application in the Commodore 64" by Christian Bauer; the program was checked in **VICE** (x64sc, GPL) and compared with the **ACME** cross assembler (GPL) – no code of either is included.
- **Import:** the ideas for color matching and cell colors from Retropixels by Michel de Bree (MIT license).
- **PETSCII editor:** ideas and the "sorted by shape" character order from Petmate by nurpax (MIT license); ideas from petsciirender by gnacu, PETSCII editor by Marq (ventti/petscii, WTFPL) and Image-to-PETSCII by amb (GPL-3, only the idea, no code).
- **Sprite editor:** ideas from Spritemate by Ingo Hinterding, MagSpriteEd by Magnar Harestad and Sprite Studio 64 by Tobiasz Stamborski (all MIT license).
- **Font editor:** ideas from KANJI by AMID64 and the C64 BDF font editor by garymeg (both MIT license).
- **C64 character ROM** © Commodore – used by the PETSCII editor, the font editor and the text tool, as in Petmate and most PETSCII editors.
- **Dither styles:** 16 hand-pixelled C64 scene pictures, analyzed pattern by pattern.
- **Gradients:** color ramp table by IT-Dummköpfen, extended with more C64 ramps.
- **Bitmap fonts of the text tool:** unscii by Viznut (public domain / CC0), Spleen by Frederic Cambus (BSD), Tamzen (based on Tamsyn by Scott Fial), Cozette by Samhain (MIT), Gohufont by Hugo Chargois (WTFPL), Creep2 by Romeo Van Snick (MIT), Scientifica by Akshay Oppiliappan (OFL), Micro (public domain), Matrix Sans by The Matrix Sans Project Authors (OFL), Proggy Clean by Tristan Grimmer (MIT), Monocraft by Idrees Hassan (OFL) and the font sheets Intrepid, Pixel Font 7×9 and Terminal 12×16 (CC0). The license texts are included with the source code (fonts/ext).
- **Color cycling:** a port of C64 Color Cycling by IT-Dummköpfen; the idea comes from Deluxe Paint on the Amiga.
- **FLI converter:** FlipperJ and C64GfxLib by nanzee73 (github.com/nanzee73/FlipperJ, github.com/nanzee73/C64GfxLib), PolyForm Noncommercial License 1.0.0 – ported to Go; the license texts and the Required Notices are included with the program (folder Licenses). Thank you, nanzee73, for all the work!
- **NUFLI/MUIFLI converter:** Mufflon 3.0 by Bitbreaker/Metalvotze, Crossbow/Crest and DeeKay/Crest, GUI by enthusi/Onslaught, Mr.SID/HVSC and A Life in Hell, version 3.0 by daddlerTL – free to use (zlib-style license); an altered version, ported to Go. The license text is included with the program (folder Licenses). Thank you all for Mufflon!
- **Map editor, CharPad files (.ctm):** the file layout follows VChar64 by Ricardo Quesada (Apache License 2.0); CharPad is by Subchrist Software.
- **Intro generator, raster bar gradients:** the color gradients and bar patterns after Daniel Krajzewicz, "Stretching the c64 Palette" (Dilettante Habits, 2017, krajzewicz.de), CC BY 4.0 – the color sequences were read from the figures of the article.
- **Translations** of the interface: made with the help of AI – corrections are welcome.
- **Inspiration:** Deluxe Paint (Electronic Arts, 1985), PyDPainter and Multipaint (Marq/Kameli).

## Settings

Settings (theme, language, palette, grid, conflict mode, import settings, window position and size …) are stored in ` + "`{SETTINGS}`" + `.

-> start | Back to "First steps"
`},
}
