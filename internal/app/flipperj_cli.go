package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"c64dpainter/internal/fli"
)

// FlipperJCLI is the command line of FlipperJ: c64dpainter --flipperj [options] <picture> <output.prg>.
// It returns the exit code.
func FlipperJCLI(args []string, out io.Writer) int {
	if err := fjCLI(args, out); err != nil {
		fmt.Fprintln(out, "Error:", err)
		return 1
	}
	return 0
}

const fjUsage = `FlipperJ (C64 DPainter) - FLI/AFLI/IFLI/NUFLI/MUFLI/MUIFLI converter for the Commodore 64

Usage: c64dpainter --flipperj [options] <input picture> <output.prg>

Options:
  --mode fli|afli|ifli|nufli|mufli|muifli   default: fli
                              (NUFLI/MUFLI/MUIFLI: also written as editor file .nuf/.muf/.mui;
                               no .prg for MUIFLI yet)
  --palette NAME|FILE         source palette (default: Pepto); built-in names:
                              pepto, colodore, deekay, palette, community, ptoing,
                              c64hq, ccs64, c64s, vice
  --space rgb|yuv|hsl         matching color space (default: yuv)
  --weight-u N --weight-v N   YUV weights 0..100 (default: 25 / 50)
  --luma                      respect luma ramp
  --dither NAME               none, fs, atkinson, jarvis, stucki, sierra, bayer2, bayer4, bayer8
  --strength N                dither strength 0..100 (default: 80)
  --no-bleeding               keep diffused error inside each cell
  --serpentine                serpentine scanning
  --no-fli-bug                ignore the FLI bug (e.g. when you cover it with sprites)
  --passes N                  refinement passes 1..5 (default: 2)
  --bg N                      fixed background color 0..15
  --brightness N --contrast N --gamma N --saturation N   (gamma/saturation in percent)
  --scale stretch|fit|fill    for images that are not 320x200/160x200 (default: fit)
  --raw                       additionally write raw data files
  --no-prg                    do not write the .prg
  --no-asm                    do not write the ACME source (.asm)
  --preview FILE.png          write a PNG preview of the result

c64dpainter --flipperj --test-picture [out.prg]   FLI test picture to check the displayer timing in VICE,
                                                  plus out.asm and out_expected.png showing how it must look
`

var fjCLIPalettes = map[string]string{"pepto": "Pepto", "colodore": "Colodore", "deekay": "DeeKay", "palette": "PALette",
	"community": "Community", "ptoing": "Ptoing", "c64hq": "C64HQ", "ccs64": "CCS64", "c64s": "C64S", "vice": "VICE"}

func fjCLIPalette(n string) (*fli.Palette, error) {
	if pref, ok := fjCLIPalettes[strings.ToLower(n)]; ok {
		for _, p := range fli.BuiltIns() {
			if strings.HasPrefix(strings.ToLower(p.Name), strings.ToLower(pref)) {
				return p, nil
			}
		}
	}
	return fli.LoadPalette(n)
}

func fjWrite(out io.Writer, p string, data []byte) error {
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return err
	}
	fmt.Fprintln(out, "Wrote", p)
	return nil
}

func fjCLI(args []string, out io.Writer) error {
	if len(args) >= 1 && args[0] == "--test-picture" {
		p := "fli-test.prg"
		if len(args) > 1 {
			p = args[1]
		}
		r := fli.TestPicture()
		base := strings.TrimSuffix(p, filepath.Ext(p))
		prog, err := fli.BuildProgram(r, filepath.Base(base))
		if err != nil {
			return err
		}
		png, err := fjPNG(r.Perceived(fli.Pepto))
		if err != nil {
			return err
		}
		for _, f := range []struct {
			p string
			d []byte
		}{{p, prog.PRG}, {base + ".asm", []byte(prog.ACME)}, {base + "_expected.png", png}} {
			if err := fjWrite(out, f.p, f.d); err != nil {
				return err
			}
		}
		return nil
	}
	s := fli.DefaultSettings()
	adj := fli.NeutralAdjust
	fit := fli.DefaultFit()
	raw, prg, asm := false, true, true
	preview := ""
	var in, outp string
	num := func(i *int, v *int) error {
		*i++
		if *i >= len(args) {
			return fmt.Errorf("%s needs a value", args[*i-1])
		}
		n, err := strconv.Atoi(args[*i])
		if err != nil {
			return fmt.Errorf("%s: %v", args[*i-1], err)
		}
		*v = n
		return nil
	}
	str := func(i *int) (string, error) {
		*i++
		if *i >= len(args) {
			return "", fmt.Errorf("%s needs a value", args[*i-1])
		}
		return args[*i], nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		var err error
		var v string
		switch a {
		case "-h", "--help":
			fmt.Fprint(out, fjUsage)
			return nil
		case "--mode":
			if v, err = str(&i); err == nil {
				if k := fjIndex(fli.ModeNames, strings.ToUpper(v)); k >= 0 {
					s.Mode = fli.Mode(k)
				} else {
					err = fmt.Errorf("unknown mode %q", v)
				}
			}
		case "--palette":
			if v, err = str(&i); err == nil {
				s.SourcePalette, err = fjCLIPalette(v)
			}
		case "--space":
			if v, err = str(&i); err == nil {
				switch strings.ToLower(v) {
				case "rgb":
					s.Space = fli.RGB
				case "yuv":
					s.Space = fli.YUV
				case "hsl":
					s.Space = fli.HSL
				default:
					err = fmt.Errorf("unknown color space %q", v)
				}
			}
		case "--weight-u":
			err = num(&i, &s.WeightU)
		case "--weight-v":
			err = num(&i, &s.WeightV)
		case "--luma":
			s.RespectLuma = true
		case "--dither":
			if v, err = str(&i); err == nil {
				v = strings.ToLower(v)
				if v == "floyd" || v == "floyd-steinberg" {
					v = "fs"
				}
				if k := fjIndex(fli.DitherCLINames, v); k >= 0 {
					s.Dither = fli.Dither(k)
				} else {
					err = fmt.Errorf("unknown dither %q", v)
				}
			}
		case "--strength":
			err = num(&i, &s.DitherStrength)
		case "--no-bleeding":
			s.Bleeding = false
		case "--serpentine":
			s.Serpentine = true
		case "--no-fli-bug":
			s.RenderBug = false
		case "--passes":
			err = num(&i, &s.Passes)
		case "--bg":
			err = num(&i, &s.FixedBackground)
		case "--brightness":
			err = num(&i, &adj.Brightness)
		case "--contrast":
			err = num(&i, &adj.Contrast)
		case "--gamma":
			err = num(&i, &adj.Gamma)
		case "--saturation":
			err = num(&i, &adj.Saturation)
		case "--scale":
			if v, err = str(&i); err == nil {
				if k := fjIndex([]string{"stretch", "fit", "fill"}, strings.ToLower(v)); k >= 0 {
					fit.Mode = fli.ScaleMode(k)
				} else {
					err = fmt.Errorf("unknown scale mode %q", v)
				}
			}
		case "--raw":
			raw = true
		case "--no-prg":
			prg = false
		case "--no-asm":
			asm = false
		case "--preview":
			preview, err = str(&i)
		default:
			switch {
			case strings.HasPrefix(a, "--"):
				err = fmt.Errorf("unknown option %s", a)
			case in == "":
				in = a
			case outp == "":
				outp = a
			default:
				err = fmt.Errorf("unexpected argument: %s", a)
			}
		}
		if err != nil {
			return err
		}
	}
	if in == "" || outp == "" {
		fmt.Fprint(out, fjUsage)
		return nil
	}
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	var src *fli.Source
	if fli.IsC64File(in) {
		pic, err := fli.ReadC64(in, data)
		if err != nil {
			return err
		}
		src = &fli.Source{W: fli.W, H: fli.H, Px: pic.Render(s.SourcePalette)}
	} else {
		img, err := decodeImage(data, in)
		if err != nil {
			return fmt.Errorf("unsupported image format: %s (%v)", in, err)
		}
		src = fli.SourceFrom(img)
	}
	target := fli.AdjustedRGB(fli.FitPicture(src, fit), adj, true)
	t0 := time.Now()
	r, err := fli.Convert(target, s, fjCLIProgress{out})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Converted in %d ms, mean error %.1f\n", time.Since(t0).Milliseconds(), r.MeanError(s.SourcePalette))
	base := strings.TrimSuffix(outp, filepath.Ext(outp))
	if s.Mode.HasPRG() && (prg || asm) {
		prog, err := fli.BuildProgram(r, filepath.Base(base))
		if err != nil {
			return err
		}
		if prg {
			if err := fjWrite(out, outp, prog.PRG); err != nil {
				return err
			}
		}
		if asm {
			if err := fjWrite(out, base+".asm", []byte(prog.ACME)); err != nil {
				return err
			}
		}
	}
	if raw || s.Mode.Underlay() {
		for _, f := range fli.RawFiles(r) {
			if err := fjWrite(out, base+f.Suffix, f.Data); err != nil {
				return err
			}
		}
	}
	if preview != "" {
		b, err := fjPNG(r.Perceived(s.SourcePalette))
		if err != nil {
			return err
		}
		return fjWrite(out, preview, b)
	}
	return nil
}

type fjCLIProgress struct{ out io.Writer }

func (p fjCLIProgress) Update(msg string, f float64) {
	fmt.Fprintf(p.out, "  %3.0f%% %s\n", f*100, msg)
}
func (p fjCLIProgress) Cancelled() bool { return false }
