package rankings

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/Anton-Regular.ttf
var antonTTF []byte

//go:embed fonts/HindGuntur-Bold.ttf
var hindGunturBoldTTF []byte

var (
	fontOnce   sync.Once
	antonFont  *opentype.Font
	hindFont   *opentype.Font
	fontErr    error
)

func loadEmbeddedFonts() error {
	fontOnce.Do(func() {
		antonFont, fontErr = opentype.Parse(antonTTF)
		if fontErr != nil {
			return
		}
		hindFont, fontErr = opentype.Parse(hindGunturBoldTTF)
	})
	return fontErr
}

func makeFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

type ShareCardData struct {
	AHandle      string
	AHeroMono    string
	AHeroName    string
	AScore       int
	BHandle      string
	BHeroMono    string
	BHeroName    string
	BScore       int
	WinnerText   string
	WinnerHandle string
	WinnerHero   string
	IsDraw       bool
	ModeBadge    string
}

var (
	colCard = color.RGBA{0xFF, 0xF8, 0xEA, 0xFF}
	colInk  = color.RGBA{0x2A, 0x14, 0x10, 0xFF}
	colRed  = color.RGBA{0xB3, 0x26, 0x1E, 0xFF}
	colGold = color.RGBA{0xF2, 0xB1, 0x1F, 0xFF}
)

// RenderShareCardPNG renders the bold red 9:16 (540x960) Story Card poster matching
// prototype/06 using embedded Anton and Hind Guntur TrueType fonts.
// Contains ONLY public handles, hero names/monograms, scores, and outcome.
func RenderShareCardPNG(d ShareCardData) ([]byte, error) {
	if err := loadEmbeddedFonts(); err != nil {
		return nil, fmt.Errorf("load embedded fonts: %w", err)
	}

	const W, H = 540, 960
	img := image.NewRGBA(image.Rect(0, 0, W, H))

	// Bold full-bleed poster red canvas + thick ink frame.
	fillRect(img, 0, 0, W, H, colRed)
	drawBorder(img, 0, 0, W, H, 14, colInk)

	// Faces
	fAntonSm, _ := makeFace(antonFont, 32)
	fAntonMd, _ := makeFace(antonFont, 46)
	fAntonLg, _ := makeFace(antonFont, 84)
	fAntonScore, _ := makeFace(antonFont, 76)
	fHindSm, _ := makeFace(hindFont, 18)
	fHindMd, _ := makeFace(hindFont, 22)
	for _, fc := range []font.Face{fAntonSm, fAntonMd, fAntonLg, fAntonScore, fHindSm, fHindMd} {
		defer func(face font.Face) { _ = face.Close() }(fc)
	}

	// Top row: TFI YUVATHA + Mode Badge pill
	drawLeftText(img, 36, 76, fAntonSm, "TFI YUVATHA", colGold)
	badgeLabel := strings.ToUpper(strings.TrimSpace(d.ModeBadge))
	if badgeLabel == "" {
		badgeLabel = "1 VS 1 CLIMAX"
	}
	if len(badgeLabel) > 18 {
		badgeLabel = badgeLabel[:18]
	}
	bw := measureText(fHindSm, badgeLabel) + 28
	bx := W - 36 - bw
	fillRect(img, bx+4, 46+4, bw, 40, colInk)
	fillRect(img, bx, 46, bw, 40, colGold)
	drawBorder(img, bx, 46, bw, 40, 3, colInk)
	drawCenteredText(img, bx+bw/2, 72, fHindSm, badgeLabel, colInk)

	// Dashed top divider
	drawDashedHLine(img, 36, W-36, 118, 12, 8, 3, colCard)

	// Center block
	pillText := "WINNER"
	if d.IsDraw {
		pillText = "DRAW MATCH"
	}
	pw := measureText(fHindMd, pillText) + 44
	px := W/2 - pw/2
	fillRect(img, px+4, 210+4, pw, 44, colInk)
	fillRect(img, px, 210, pw, 44, colCard)
	drawBorder(img, px, 210, pw, 44, 3, colInk)
	drawCenteredText(img, W/2, 240, fHindMd, pillText, colInk)

	// Main Winner / Matchup Headline in Anton
	mainTitle := strings.ToUpper(strings.TrimSpace(d.WinnerHandle))
	if d.IsDraw || mainTitle == "" {
		mainTitle = fmt.Sprintf("%s VS %s", strings.ToUpper(d.AHeroMono), strings.ToUpper(d.BHeroMono))
	}
	lines := wrapText(mainTitle, 11)
	if len(lines) > 2 {
		lines = lines[:2]
	}
	y := 348
	for _, line := range lines {
		// Subtle hard ink offset shadow behind white Anton title
		drawCenteredText(img, W/2+4, y+4, fAntonLg, line, colInk)
		drawCenteredText(img, W/2, y, fAntonLg, line, colCard)
		y += 88
	}

	// Gold TEAM <HERO> line
	teamLine := "5 ROUNDS COMPLETED"
	if !d.IsDraw {
		hero := strings.ToUpper(strings.TrimSpace(d.WinnerHero))
		if hero == "" {
			hero = strings.ToUpper(strings.TrimSpace(d.AHeroMono))
		}
		teamLine = "TEAM " + hero
	}
	drawCenteredText(img, W/2+2, y+8, fAntonMd, teamLine, colInk)
	drawCenteredText(img, W/2, y+6, fAntonMd, teamLine, colGold)

	// Score Box
	hi, lo := d.AScore, d.BScore
	if !d.IsDraw && d.BScore > d.AScore {
		hi, lo = d.BScore, d.AScore
	}
	scoreStr := fmt.Sprintf("%d - %d", hi, lo)
	const sw, sh = 372, 118
	sx, sy := W/2-sw/2, 574
	fillRect(img, sx+8, sy+8, sw, sh, colInk)
	fillRect(img, sx, sy, sw, sh, colCard)
	drawBorder(img, sx, sy, sw, sh, 5, colInk)
	drawCenteredText(img, W/2, sy+86, fAntonScore, scoreStr, colInk)

	// Matchup caption below score box
	subLine := fmt.Sprintf("%s (%s) VS %s (%s)",
		strings.ToUpper(trimLen(d.AHandle, 12)), strings.ToUpper(d.AHeroMono),
		strings.ToUpper(trimLen(d.BHandle, 12)), strings.ToUpper(d.BHeroMono))
	drawCenteredText(img, W/2, 742, fHindSm, subLine, colCard)

	// Dashed bottom divider
	drawDashedHLine(img, 36, W-36, 782, 12, 8, 3, colCard)

	// Bottom challenge line (verbatim Tenglish from dialogues.ts for wins!)
	cta1, cta2 := "NENU GELICHA.", "NEE HERO SANGATHI ENTI?"
	if d.IsDraw {
		cta1, cta2 = "EQUAL SCORE & TIME.", "5 ROUNDS. ONE WINNER."
	}
	drawCenteredText(img, W/2+2, 844+2, fAntonSm, cta1, colInk)
	drawCenteredText(img, W/2, 844, fAntonSm, cta1, colGold)
	drawCenteredText(img, W/2+2, 892+2, fAntonSm, cta2, colInk)
	drawCenteredText(img, W/2, 892, fAntonSm, cta2, colGold)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fillRect(dst *image.RGBA, x, y, w, h int, c color.RGBA) {
	draw.Draw(dst, image.Rect(x, y, x+w, y+h), &image.Uniform{C: c}, image.Point{}, draw.Src)
}

func drawBorder(dst *image.RGBA, x, y, w, h, t int, c color.RGBA) {
	fillRect(dst, x, y, w, t, c)
	fillRect(dst, x, y+h-t, w, t, c)
	fillRect(dst, x, y, t, h, c)
	fillRect(dst, x+w-t, y, t, h, c)
}

func drawDashedHLine(dst *image.RGBA, x1, x2, y, dash, gap, thickness int, c color.RGBA) {
	for x := x1; x < x2; x += dash + gap {
		end := x + dash
		if end > x2 {
			end = x2
		}
		fillRect(dst, x, y, end-x, thickness, c)
	}
}

func measureText(face font.Face, s string) int {
	return font.MeasureString(face, s).Ceil()
}

func drawLeftText(dst *image.RGBA, x, baselineY int, face font.Face, s string, c color.RGBA) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: face,
		Dot:  fixed.P(x, baselineY),
	}
	d.DrawString(s)
}

func drawCenteredText(dst *image.RGBA, centerX, baselineY int, face font.Face, s string, c color.RGBA) {
	w := measureText(face, s)
	drawLeftText(dst, centerX-w/2, baselineY, face, s, c)
}

func wrapText(s string, maxChars int) []string {
	if len(s) <= maxChars {
		return []string{s}
	}
	parts := strings.Fields(s)
	if len(parts) == 1 {
		return []string{s[:maxChars], s[maxChars:]}
	}
	var lines []string
	cur := ""
	for _, p := range parts {
		if cur == "" {
			cur = p
		} else if len(cur)+1+len(p) <= maxChars {
			cur += " " + p
		} else {
			lines = append(lines, cur)
			cur = p
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func trimLen(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return s[:n]
}