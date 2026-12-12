package muf

import (
	"fmt"
	"strconv"
)

// ParseArgs reads the options of the mufflon3 command line (without file names, -o and the output-only
// options --no-truncate, --shutup and --track). Returned are the options and the remaining arguments.
func ParseArgs(args []string) (Options, []string, error) {
	o := DefaultOptions()
	var rest []string
	num := func(i *int, lo, hi float64, name string) (float64, error) {
		*i++
		if *i >= len(args) {
			return 0, fmt.Errorf("no value given for %s", name)
		}
		v, err := strconv.ParseFloat(args[*i], 64)
		if err != nil {
			v = 0 // atof
		}
		if v < lo || v > hi {
			return 0, fmt.Errorf("illegal quantity for %s", name)
		}
		return v, nil
	}
	pals := func(n string) *Palette {
		for i, c := range PaletteCLINames {
			if c == n {
				return Palettes[i]
			}
		}
		return nil
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		var err error
		switch a {
		case "--contrast":
			o.Contrast, err = num(&i, -1, 1, a)
		case "--gamma":
			o.Gamma, err = num(&i, 0, 5, a)
		case "--brightness":
			o.Brightness, err = num(&i, -1, 1, a)
		case "--saturation":
			o.Saturation, err = num(&i, 0, 2, a)
		case "--weight_y":
			o.Weights[0], err = num(&i, 0, 1, a)
		case "--weight_u":
			o.Weights[1], err = num(&i, 0, 1, a)
		case "--weight_v":
			o.Weights[2], err = num(&i, 0, 1, a)
		case "--otype":
			i++
			if i < len(args) {
				switch args[i] {
				case "muifli":
					o.Out = OutMUIFLI
				case "nufli":
					o.Out = OutNUFLI
				case "bmp":
					o.Out = OutBMP
				default:
					err = fmt.Errorf("unknown output image type %q", args[i])
				}
			}
		case "--prep_mode":
			i++
			if i < len(args) {
				switch args[i] {
				case "rgb":
					o.PrepMode = PrepRGB
				case "yuv":
					o.PrepMode = PrepYUV
				case "hsl":
					o.PrepMode = PrepHSL
				default:
					err = fmt.Errorf("unknown prep_mode %q", args[i])
				}
			}
		case "--imode":
			i++
			if i < len(args) {
				switch args[i] {
				case "rastered":
					o.Rastered = true
				case "blended":
					o.Rastered = false
				default:
					err = fmt.Errorf("unknown input mode %q", args[i])
				}
			}
		case "--itype":
			i++
			if i < len(args) {
				switch args[i] {
				case "ifli":
					o.In = InIFLI
				case "drl":
					o.In = InDRL
				case "bmp":
					o.In = InRGB
				default:
					err = fmt.Errorf("unknown input image type %q", args[i])
				}
			}
		case "--bugcol", "--block-sprite-col":
			i++
			if i >= len(args) {
				return o, nil, fmt.Errorf("no value given for %s", a)
			}
			v, _ := strconv.Atoi(args[i])
			if v < 0 || v > 15 {
				return o, nil, fmt.Errorf("illegal quantity for %s", a)
			}
			if a == "--bugcol" {
				o.BugCol = v
			} else {
				o.BlockSpriteCol = v
			}
		case "--deblock":
			o.Deblock = true
		case "--lumaramp":
			o.LumaRamp = true
		case "--dither":
			o.Dither = true
		case "--solid":
			o.Solid = 1
		case "--flibug":
			o.FliBug = true
		case "--2ink":
			o.SecondInk = true
		case "--2paper":
			o.SecondPaper = true
		case "--2sprite":
			o.SecondSprite = true
		case "--anything-goes":
			o.SecondInk, o.SecondPaper, o.SecondSprite = true, true, true
		case "-d":
			o.Deflicker = true
		case "-b":
			o.Bruteforce = true
		case "-p":
			o.Prepare = true
		case "--multipass":
			o.Multipass = true
		case "--no-truncate", "--shutup", "--track":
		case "--src-palette", "--dest-palette":
			i++
			if i >= len(args) {
				return o, nil, fmt.Errorf("no palette name given")
			}
			p := pals(args[i])
			if p == nil {
				return o, nil, fmt.Errorf("unknown palette %q", args[i])
			}
			if a == "--src-palette" {
				o.Src = p
			} else {
				o.Dest = p
			}
		default:
			rest = append(rest, a)
		}
		if err != nil {
			return o, nil, err
		}
	}
	return o, rest, nil
}
