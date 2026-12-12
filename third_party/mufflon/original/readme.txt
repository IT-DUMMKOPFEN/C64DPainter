MUFFLON v3.0 (modified v2.0)
High Quality Commodore 64 Imageconverter (command line tool that converts images to the NUFLI or MUIFLI format)

(c) 2008-2014 by Crest & Metalvotze

Made by: Bitbreaker/Metalvotze (Tobias Bindhammer)
         Crossbow/Crest (Roland Tögel)
         DeeKay/Crest (Daniel Kottmair)

modified in 2023 by: daddlerTL (Tobias Laßmann), compiler used: Code::Blocks 20.03

modifications: - added palettes Colodore, PALette and custom (repurposed "Faker" palette - meant to be used for testing own palettes by changing the values and compile the new code)
               - fixed broken image when saturation is set > 1 and gamma value changed by disallowing rgb values <0 at the point where the error occured without that limit
                 (error was caused by the attempt to calculate a negative number to the power of a fractional number with is mathematically not defined)

---------

Mufflon converter GUI

(c) 2010 Martin Wendt

modified in 2023 by daddlerTL (Tobias Laßmann) - added palettes "Colodore", "PALette" and "custom" and changed code to make it working in my Python 2.6 environment 
(e.g. changing syntax to work with newer versions of several libraries)

---------

The original source code of v2.0 has been downloaded from here: https://svn.sngs.de/metalvotze/svn/repo/mufflon/

The modified source code (v3.0) has been compiled to windows applications (the command line converter and the GUI).

The mufflon3.exe is the command line tool. You can see the options by just entering mufflon3 in the command line without giving parameters (navigate to its directory first).

The mufflon3gui.exe is the GUI that can be used to convert images without having to use the command line and to find the optimal parameters for batch conversion (e.g. if you want to
create a NUVIE video).

The folder "source" contains the modified source code.

All other files are required by the mufflon3gui to be able to run.


//--- example of a batch file for conversion of multiple 320x200 bmp files to the NUFLI format ---

@echo off

for %%f in (./*.bmp) do call :muffi "%%f"
goto done

:muffi
set Variable=%1
set Variable=%Variable:.bmp=%

mufflon3 ./%1 --itype bmp --otype nufli --solid --src-palette colodore --dest-palette colodore -p --dither --contrast 0.06  --brightness -0.03 --gamma 1.12 --saturation 0.85 --weight_u 0.76 --weight_v 0.50 --prep_mode yuv --flibug --no-truncate -o ./%Variable%.nuf

:done
del ..\%Variable%_errormap.bmp /s /q
del ..\%Variable%_result.bmp /s /q

//--- end of batch file ---

If you use the MufflonGUI for preview: the settings you made translate to the following options in the mufflon3 - line between "--solid" and -o "--no-truncate":

"--src-palette xxx" and "--dest-palette xxx": xxx = the palette you chose: pepto, deekay, palette, colodore or custom
"-p": if "Prepare" is checked (needed to convert a bmp image that does not already use the selected palette, e.g. a photo)
"--dither": if dither is checked (only available if "Prepare" is enabled)
"--lumaramp": if "Respect luma ramp" is checked
"--contrast 0.06": the Contrast you set divided by 100 (in this example set to 6 in the GUI), range: -1.00 ... 1.00, default: 0.00
"--brightness -0.03": the Brightness you set divided by 100 (in this example set to -3 in the GUI), range: -1.00 ... 1.00, default: 0.00
"--gamma 1.12": the Gamma you set divided by 100 (in this example set to 112 in the GUI), range: 0.00 ... 2.00, default: 1.00
"--saturation 0.85": the Saturation you set divided by 100 (in this example set to 85 in the GUI), range: 0.00 ... 2.00, default: 1.00
"--weight_u 0.76": the Weight U you set divided by 100 (in this example set to 76 in the GUI), range: 0.00 ... 1.00, default: 0.25
"--weight_v 0.50": the Weight V you set divided by 100 (in this example set to 50 in the GUI), range: 0.00 ... 1.00, default: 0.50
"--flibug": if "Render FLI-bug" is checked (highly recommended !)
"--multipass" if "FLI-bug Multiple Passes (slow)" is checked