package helper

import (
	"fmt"
	"genesys/internal/version"
)

const cardWidth = 80

const (
	reset   = "\033[0m"
	bgBlack = "\033[40m"
	fgWhite = "\033[97m"
	fgGrey  = "\033[34m"
)


func PrintBanner() {
	banner := fmt.Sprintf(`
                                                                     
   ███████╗                             ██████╗            ██████╗   
  ██╔════██╗                           ██╔═══██╗          ██╔═══██╗  
  ██║    ╚═╝ ██████╗ ███████╗  ██████╗ ██║   ╚═╝██╗    ██╗██║   ╚═╝  
  ██║ █████╗██╔═══██╗██╔═══██╗██╔═══██╗╚██████╗ ╚██╗  ██╔╝╚██████╗   
  ██║ ╚══██║████████║██║   ██║████████║ ╚════██╗ ╚██╗██╔╝  ╚════██╗  
  ██║    ██║██╔═════╝██║   ██║██╔═════╝██╗   ██║  ╚╦██╔╝  ██╗   ██║  
  ╚███████╔╝╚███████╗██║   ██║╚███████╗╚██████╔╝  ╔██╔╝   ╚██████╔╝  
   ╚══════╝  ╚══════╝╚═╝   ╚═╝ ╚══════╝ ╚═════╝  ╔██╔╝     ╚═════╝   
                                                 ██╔╝                
  GENERIC SYNC SYSTEM                            ╚═╝                 
  GeneSyS Version %s                                              
                                                                     
`,
version.Version)
fmt.Println(renderCard(banner))
fmt.Println(`
Author: Sairamkumar M
Email : sairamkumar.m@outlook.com
Github: https://github.com/sairamkumarm/GeneSyS`)
}
func renderCard(s string) string {
	var out []rune
	col := 0

	out = append(out, []rune(bgBlack)...)
	
	for _, r := range s {
		if r == '\n' {
			// End of line: reset background, newline, re-enable bg
			out = append(out, []rune(reset)...)
			out = append(out, r)
			out = append(out, []rune(bgBlack)...)
			col = 0
			continue
		}

		if col >= cardWidth {
			continue
		}

		switch {
		case r == '█' :
			out = append(out, []rune(fgWhite)...)
			out = append(out, r)
			out = append(out, []rune(bgBlack)...)

		case isBoxDrawing(r) || isAlphaNumericOrSymbol(r):
			out = append(out, []rune(fgGrey)...)
			out = append(out, r)
			out = append(out, []rune(bgBlack)...)

		default:
			out = append(out, r)
		}

		col++
	}

	out = append(out, []rune(reset)...)
	return string(out)
}


func isBoxDrawing(r rune) bool {
	return r >= 0x2500 && r <= 0x257F
}

func isAlphaNumericOrSymbol(r rune) bool {
	switch {
	case r >= 'A' && r <= 'Z':
		return true
	case r >= 'a' && r <= 'z':
		return true
	case r >= '0' && r <= '9':
		return true
	case r == ':' || r == '/' || r == '@':
		return true
	default:
		return false
	}
}