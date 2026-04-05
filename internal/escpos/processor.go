package escpos

import (
	"fmt"
	"io"

	"github.com/hennedo/escpos"
)

// PrintCommand defines a single action for the printer.
type PrintCommand struct {
	Type    string `json:"type"`              // text, feed, cut, qr, barcode, align, image
	Content string `json:"content,omitempty"` // for text, qr, barcode
	Align   string `json:"align,omitempty"`   // left, center, right
	Bold    bool   `json:"bold,omitempty"`
	Underline bool `json:"underline,omitempty"`
	FontSize  string `json:"fontSize,omitempty"` // small, medium, large
	Lines     int    `json:"lines,omitempty"`    // for feed
}

// PrintJob defines a collection of commands to be printed.
type PrintJob struct {
	Commands []PrintCommand `json:"commands"`
}

// Process converts a PrintJob into ESC/POS bytes and writes them to the provided writer.
func Process(job PrintJob, w io.Writer) error {
	p := escpos.New(w)

	for _, cmd := range job.Commands {
		switch cmd.Type {
		case "text":
			applyStyles(p, cmd)
			p.Write(cmd.Content + "\n")
		case "feed":
			if cmd.Lines > 0 {
				p.LineFeed()
				for i := 1; i < cmd.Lines; i++ {
					p.LineFeed()
				}
			} else {
				p.LineFeed()
			}
		case "cut":
			p.PrintAndCut()
		case "qr":
			// Apply alignment for the QR code
			if cmd.Align != "" {
				switch cmd.Align {
				case "center":
					p.Justify(escpos.JustifyCenter)
				case "right":
					p.Justify(escpos.JustifyRight)
				default:
					p.Justify(escpos.JustifyLeft)
				}
			}
			// QRCode(code string, model bool, size uint8, correctionLevel uint8)
			// model: true for model 2 (common), size: 8 (dots), correctionLevel: H (High)
			p.QRCode(cmd.Content, true, 8, escpos.QRCodeErrorCorrectionLevelH)
			p.LineFeed() // Ensure a line feed after the QR code
		case "align":
			switch cmd.Align {
			case "center":
				p.Justify(escpos.JustifyCenter)
			case "right":
				p.Justify(escpos.JustifyRight)
			default:
				p.Justify(escpos.JustifyLeft)
			}
		default:
			fmt.Printf("Unknown command type: %s\n", cmd.Type)
		}
	}

	return nil
}

func applyStyles(p *escpos.Escpos, cmd PrintCommand) {
	// Reset to default before applying styles
	p.Bold(cmd.Bold)
	if cmd.Underline {
		p.Underline(1)
	} else {
		p.Underline(0)
	}
	
	switch cmd.Align {
	case "center":
		p.Justify(escpos.JustifyCenter)
	case "right":
		p.Justify(escpos.JustifyRight)
	default:
		p.Justify(escpos.JustifyLeft)
	}
}
