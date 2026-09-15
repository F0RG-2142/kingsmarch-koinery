package render

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"sort"
	"time"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"

	"kingsmarch-koinery/model"
)

//go:embed Go-Regular.ttf
var goFont []byte

const (
	imgWidth = 1440
	padding  = 24

	titleSize    = 28
	subtitleSize = 16
	headerSize   = 20
	rowSize      = 22
)

// Must stay a var, not a const: an untyped const makes int(...) a constant
// conversion with a fractional result, which the compiler rejects.
var rowMul = 1.6

var (
	bgColor     = color.RGBA{R: 0x1e, G: 0x1e, B: 0x2e, A: 0xff}
	headerColor = color.RGBA{R: 0x2a, G: 0x2a, B: 0x3a, A: 0xff}
	titleColor  = color.RGBA{R: 0xf1, G: 0xc4, B: 0x0f, A: 0xff}
	subColor    = color.RGBA{R: 0xb0, G: 0xb0, B: 0xc0, A: 0xff}
	nameColor   = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	curColor    = color.RGBA{R: 0x90, G: 0x90, B: 0xa0, A: 0xff}
	buyColor    = color.RGBA{R: 0x4a, G: 0xc8, B: 0x6e, A: 0xff}
	sellColor   = color.RGBA{R: 0xe6, G: 0x6a, B: 0x6a, A: 0xff}
	bulkColor   = color.RGBA{R: 0xf1, G: 0xc4, B: 0x0f, A: 0xff}
	goldColor   = color.RGBA{R: 0x6a, G: 0xd4, B: 0xe6, A: 0xff}
	altRowColor = color.RGBA{R: 0x25, G: 0x25, B: 0x35, A: 0xff}
	textColor   = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ruleColor   = color.RGBA{R: 0x40, G: 0x40, B: 0x55, A: 0xff}
)

func Table(recs []model.Recommendation, league string, title string) image.Image {
	sorted := make([]model.Recommendation, len(recs))
	copy(sorted, recs)
	sort.SliceStable(sorted, func(i, j int) bool {
		return spreadOf(sorted[i]) > spreadOf(sorted[j])
	})

	face, err := loadFace(rowSize)
	if err != nil {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	headerFace, _ := loadFace(headerSize)
	titleFace, _ := loadFace(titleSize)
	subFace, _ := loadFace(subtitleSize)

	rowH := int(float64(rowSize) * rowMul)
	// Two-line header: label at headerSize, hint below it at subtitleSize.
	headerH := int(float64(headerSize)*rowMul) + int(float64(subtitleSize)*rowMul) + 6
	titleH := int(float64(titleSize) * rowMul)
	footH := int(float64(rowSize) * rowMul)

	height := padding*2 + titleH + rowH + headerH + rowH*len(sorted) + footH
	dc := gg.NewContext(imgWidth, height)
	dc.SetColor(bgColor)
	dc.DrawRectangle(0, 0, float64(imgWidth), float64(height))
	dc.Fill()

	dc.SetFontFace(titleFace)
	dc.SetColor(titleColor)
	drawText(dc, title, padding, padding+titleSize)

	dc.SetFontFace(subFace)
	dc.SetColor(subColor)
	drawText(dc, "League: "+league+"  |  All prices in Exalted Orbs  |  Bulk = order \u2265 500", padding, padding+titleH+8)
	y := padding + titleH + rowH
	dc.SetColor(headerColor)
	dc.DrawRectangle(0, float64(y), float64(imgWidth), float64(headerH))
	dc.Fill()
	dc.SetColor(textColor)
	dc.SetFontFace(headerFace)
	cols := columnPositions()
	// Hints must stay short: each numeric column is only ~130px wide, so a
	// longer hint bleeds into the next column's values.
	headers := []struct{ label, hint string }{
		{"Currency", "what you're trading"},
		{"Current", "live now"},
		{"Buy", "post here"},
		{"Sell", "post here"},
		{"Bulk", "stack of 500+"},
		{"Reversion", "expected hold time"},
		{"Spread", "buy\u2192sell %"},
		{"Gold/K", "profit per 1k gold"},
	}
	hintFace, _ := loadFace(13)
	for i, h := range headers {
		if i == 0 {
			drawText(dc, h.label, cols[i].LeftX, y+headerSize)
		} else {
			drawTextRight(dc, h.label, cols[i].RightX, y+headerSize)
		}
		if h.hint != "" {
			dc.SetColor(subColor)
			dc.SetFontFace(hintFace)
			if i == 0 {
				drawText(dc, h.hint, cols[i].LeftX, y+headerSize+subtitleSize)
			} else {
				// Inset so the hint cannot touch the next column's values.
				drawTextRight(dc, h.hint, cols[i].RightX-4, y+headerSize+subtitleSize)
			}
			dc.SetColor(textColor)
			dc.SetFontFace(headerFace)
		}
	}

	y += headerH
	dc.SetColor(ruleColor)
	dc.DrawRectangle(0, float64(y), float64(imgWidth), 1)
	dc.Fill()

	dc.SetFontFace(face)
	for i, r := range sorted {
		if i%2 == 1 {
			dc.SetColor(altRowColor)
			dc.DrawRectangle(0, float64(y), float64(imgWidth), float64(rowH))
			dc.Fill()
		}
		dc.SetColor(nameColor)
		drawText(dc, displayOf(r), cols[0].LeftX, y+rowSize+6)
		dc.SetColor(curColor)
		drawTextRight(dc, fmtFloat(r.Current), cols[1].RightX, y+rowSize+6)
		dc.SetColor(buyColor)
		drawTextRight(dc, fmtFloat(r.BuyTarget), cols[2].RightX, y+rowSize+6)
		dc.SetColor(sellColor)
		drawTextRight(dc, fmtFloat(r.SellTarget), cols[3].RightX, y+rowSize+6)
		dc.SetColor(bulkColor)
		if r.BulkSell > r.SellTarget {
			drawTextRight(dc, fmtFloat(r.BulkSell), cols[4].RightX, y+rowSize+6)
		} else {
			drawTextRight(dc, "-", cols[4].RightX, y+rowSize+6)
		}
		dc.SetColor(subColor)
		drawTextRight(dc, fmtHalfLife(r.HalfLife), cols[5].RightX, y+rowSize+6)
		dc.SetColor(textColor)
		drawTextRight(dc, fmtSpread(spreadOf(r)), cols[6].RightX, y+rowSize+6)
		dc.SetColor(goldColor)
		drawTextRight(dc, fmtGoldK(r), cols[7].RightX, y+rowSize+6)

		y += rowH
	}

	dc.SetColor(subColor)
	drawText(dc, "Generated by kingsmarch-koinery", padding, y+rowSize+4)

	return dc.Image()
}

type column struct {
	LeftX  int
	RightX int
}

func columnPositions() [8]column {
	// The right margin gives the last column air once Discord scales the image
	// down for an inline preview.
	w := imgWidth - padding
	rightMargin := 100
	gap := 24
	goldkW := 140
	spreadW := 130
	revW := 160
	bulkW := 130
	sellW := 130
	buyW := 130
	curW := 130

	goldkL := w - rightMargin - goldkW
	spreadL := goldkL - spreadW
	revL := spreadL - revW
	bulkL := revL - bulkW
	sellL := bulkL - sellW
	buyL := sellL - buyW
	curL := buyL - curW
	nameL := padding + 12

	return [8]column{
		{nameL, curL - gap},
		{curL, curL + curW},
		{buyL, buyL + buyW},
		{sellL, sellL + sellW},
		{bulkL, bulkL + bulkW},
		{revL, revL + revW},
		{spreadL, spreadL + spreadW},
		{goldkL, goldkL + goldkW},
	}
}

func drawText(dc *gg.Context, s string, x, y int) {
	dc.DrawString(s, float64(x), float64(y))
}

func drawTextRight(dc *gg.Context, s string, rightX, y int) {
	w, _ := dc.MeasureString(s)
	dc.DrawString(s, float64(rightX)-w, float64(y))
}

func fmtFloat(v float64) string {
	return fmt.Sprintf("%.2f", v)
}

func fmtSpread(v float64) string {
	return fmt.Sprintf("%.1f%%", v)
}

func fmtGoldK(r model.Recommendation) string {
	if !r.GoldKnown {
		return "-"
	}
	return fmt.Sprintf("%.2f", r.ProfitPer1k)
}

func fmtHalfLife(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	h := int(d.Hours())
	if h < 24 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dd %dh", h/24, h%24)
}

func displayOf(r model.Recommendation) string {
	if r.Display != "" {
		return r.Display
	}
	return r.Name
}

func spreadOf(r model.Recommendation) float64 {
	if r.BuyTarget <= 0 {
		return 0
	}
	return (r.SellTarget - r.BuyTarget) / r.BuyTarget * 100
}

func loadFace(size float64) (font.Face, error) {
	f, err := opentype.Parse(goFont)
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: 0,
	})
}
