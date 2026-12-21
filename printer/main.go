package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

const (
	pageW      = 210.0
	pageH      = 297.0
	marginL    = 12.0
	marginR    = 12.0
	marginT    = 15.0
	marginB    = 15.0
	colGap     = 8.0
	colW       = (pageW - marginL - marginR - colGap) / 2
	headSize   = 16.0
	headLineH  = 8.0
	headGap    = 4.0
	titleSize  = 11.0
	bodySize   = 9.0
	titleLineH = 6.0
	bodyLineH  = 4.5
	songGap    = 3.0
)

var chordRe = regexp.MustCompile(`\[[^\]]+\]`)

type LineKind int

const (
	KindTitle LineKind = iota
	KindBody
	KindChorus
	KindChorusRef // "Rit." placeholder for repeated identical chorus
	KindEmpty
)

type Line struct {
	Text string
	Kind LineKind
	// ChorusStart marks the first line of a {start_of_chorus} block, so that
	// adjacent choruses separated only by blank lines stay distinct blocks.
	ChorusStart bool
}

type Song struct {
	Title string
	Lines []Line
}

func parseSong(path string) (*Song, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	song := &Song{}
	inChorus := false
	chorusStart := false
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		switch {
		case strings.HasPrefix(line, "{title:"):
			song.Title = strings.TrimSuffix(strings.TrimPrefix(line, "{title:"), "}")

		case line == "{start_of_chorus}" || line == "{soc}":
			inChorus = true
			chorusStart = true

		case line == "{end_of_chorus}" || line == "{eoc}":
			inChorus = false

		case strings.HasPrefix(line, "{comment"):
			// skip comments

		case strings.HasPrefix(line, "{"):
			// skip other directives

		default:
			text := chordRe.ReplaceAllString(line, "")
			text = strings.TrimSpace(text)
			if text == "" {
				last := len(song.Lines) - 1
				if last >= 0 && song.Lines[last].Kind != KindEmpty {
					song.Lines = append(song.Lines, Line{Kind: KindEmpty})
				}
			} else {
				l := Line{Text: text, Kind: KindBody}
				if inChorus {
					l.Kind = KindChorus
					l.ChorusStart = chorusStart
					chorusStart = false
				}
				song.Lines = append(song.Lines, l)
			}
		}
	}

	// Trim trailing empty lines
	for len(song.Lines) > 0 && song.Lines[len(song.Lines)-1].Kind == KindEmpty {
		song.Lines = song.Lines[:len(song.Lines)-1]
	}

	return song, scanner.Err()
}

// Setlist is one file of scalette/: a title and the songs as paths relative
// to the songs directory, in the order they are sung.
type Setlist struct {
	Title string   `json:"title"`
	Songs []string `json:"songs"`
}

func loadSetlist(path string) (*Setlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Setlist
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("%s: invalid JSON: %w", path, err)
	}
	s.Title = strings.TrimSpace(s.Title)
	if s.Title == "" {
		return nil, fmt.Errorf("%s: missing \"title\"", path)
	}
	if len(s.Songs) == 0 {
		return nil, fmt.Errorf("%s: \"songs\" is empty", path)
	}
	for i, song := range s.Songs {
		s.Songs[i] = strings.TrimSpace(song)
		if !strings.HasSuffix(s.Songs[i], ".cho") {
			return nil, fmt.Errorf("%s: song %d is not a .cho path: %q", path, i+1, song)
		}
	}
	return &s, nil
}

type Layout struct {
	pdf  *gofpdf.Fpdf
	tr   func(string) string
	col  int
	curY float64
	// top is where the columns start on the current page: below the setlist
	// title on the first page, at the top margin on the others.
	top float64
}

func newLayout(pdf *gofpdf.Fpdf) *Layout {
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	return &Layout{pdf: pdf, tr: tr, col: 0, curY: marginT, top: marginT}
}

// writeHeading prints the setlist title across both columns of the first page.
func (l *Layout) writeHeading(title string) {
	l.pdf.SetFont("Helvetica", "B", headSize)
	l.pdf.SetXY(marginL, marginT)
	l.pdf.MultiCell(pageW-marginL-marginR, headLineH, l.tr(title), "", "C", false)
	l.top = l.pdf.GetY() + headGap
	l.curY = l.top
}

func (l *Layout) x() float64 {
	return marginL + float64(l.col)*(colW+colGap)
}

func (l *Layout) nextCol() {
	if l.col == 0 {
		l.col = 1
	} else {
		l.pdf.AddPage()
		l.col = 0
		l.top = marginT
	}
	l.curY = l.top
}

func (l *Layout) ensureSpace(h float64) {
	if l.curY+h > pageH-marginB {
		l.nextCol()
	}
}

func (l *Layout) setFont(kind LineKind) {
	switch kind {
	case KindTitle:
		l.pdf.SetFont("Helvetica", "B", titleSize)
	case KindChorus, KindChorusRef:
		l.pdf.SetFont("Helvetica", "I", bodySize)
	default:
		l.pdf.SetFont("Helvetica", "", bodySize)
	}
}

func lh(kind LineKind) float64 {
	if kind == KindTitle {
		return titleLineH
	}
	return bodyLineH
}

func (l *Layout) writeLine(text string, kind LineKind) {
	if kind == KindEmpty {
		l.curY += bodyLineH * 0.4
		return
	}

	l.setFont(kind)
	h := lh(kind)
	lines := l.pdf.SplitLines([]byte(l.tr(text)), colW)
	total := float64(len(lines)) * h

	l.ensureSpace(total)
	x := l.x()
	for _, lb := range lines {
		l.pdf.SetXY(x, l.curY)
		l.pdf.CellFormat(colW, h, string(lb), "", 0, "L", false, 0, "")
		l.curY += h
	}
}

func (l *Layout) writeSong(song *Song) {
	// Keep title + at least one body line together
	l.ensureSpace(titleLineH + bodyLineH)

	l.writeLine(song.Title, KindTitle)
	l.curY += 1.0

	for _, line := range song.Lines {
		text := line.Text
		if line.Kind == KindChorus || line.Kind == KindChorusRef {
			text = "  " + text
		}
		l.writeLine(text, line.Kind)
	}

	l.curY += songGap
}

func chorusText(lines []Line, start, end int) string {
	var sb strings.Builder
	for i := start; i < end; i++ {
		if lines[i].Kind == KindChorus {
			sb.WriteString(lines[i].Text)
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}

// deduplicateChorus replaces repeated chorus blocks identical to the first with
// a single "Rit." line; consecutive replacements collapse into "Rit. xN".
func deduplicateChorus(song *Song) {
	type block struct{ start, end int }
	var blocks []block

	i := 0
	for i < len(song.Lines) {
		if song.Lines[i].Kind == KindChorus {
			start := i
			i++
			for i < len(song.Lines) && (song.Lines[i].Kind == KindChorus || song.Lines[i].Kind == KindEmpty) && !song.Lines[i].ChorusStart {
				i++
			}
			end := i
			for end > start && song.Lines[end-1].Kind == KindEmpty {
				end--
			}
			blocks = append(blocks, block{start, end})
		} else {
			i++
		}
	}

	if len(blocks) < 2 {
		return
	}

	firstText := chorusText(song.Lines, blocks[0].start, blocks[0].end)

	// Replace in reverse so earlier indices stay valid
	for idx := len(blocks) - 1; idx >= 1; idx-- {
		b := blocks[idx]
		if chorusText(song.Lines, b.start, b.end) == firstText {
			newLines := make([]Line, 0, len(song.Lines)-(b.end-b.start)+1)
			newLines = append(newLines, song.Lines[:b.start]...)
			newLines = append(newLines, Line{Text: "Rit.", Kind: KindChorusRef})
			newLines = append(newLines, song.Lines[b.end:]...)
			song.Lines = newLines
		}
	}

	mergeChorusRefs(song)
}

// mergeChorusRefs collapses "Rit." lines separated only by blank lines into one "Rit. xN" line.
func mergeChorusRefs(song *Song) {
	lines := song.Lines
	merged := make([]Line, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		if lines[i].Kind != KindChorusRef {
			merged = append(merged, lines[i])
			continue
		}
		n := 1
		next := i + 1
		for {
			k := next
			for k < len(lines) && lines[k].Kind == KindEmpty {
				k++
			}
			if k == len(lines) || lines[k].Kind != KindChorusRef {
				break
			}
			n++
			next = k + 1
		}
		text := "Rit."
		if n > 1 {
			text = fmt.Sprintf("Rit. x%d", n)
		}
		merged = append(merged, Line{Text: text, Kind: KindChorusRef})
		i = next - 1
	}
	song.Lines = merged
}

func main() {
	input := flag.String("input", "", "setlist JSON file (see scalette/)")
	output := flag.String("output", "setlist.pdf", "output PDF path")
	songDir := flag.String("songs", "canzoni", "directory containing .cho files")
	dedupChorus := flag.Bool("dedup-chorus", false, "replace repeated identical choruses with Rit.")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "usage: printer -input <setlist.json> [-output <out.pdf>] [-songs <dir>]")
		os.Exit(1)
	}

	setlist, err := loadSetlist(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var ordered []*Song
	var missing []error
	for _, entry := range setlist.Songs {
		song, err := parseSong(filepath.Join(*songDir, entry))
		if err != nil {
			missing = append(missing, fmt.Errorf("%s: cannot read %q: %w", *input, entry, err))
			continue
		}
		ordered = append(ordered, song)
	}
	if len(missing) > 0 {
		fmt.Fprintln(os.Stderr, errors.Join(missing...))
		os.Exit(1)
	}

	if *dedupChorus {
		for _, song := range ordered {
			deduplicateChorus(song)
		}
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(marginL, marginT, marginR)
	pdf.SetAutoPageBreak(false, marginB)
	pdf.AddPage()

	layout := newLayout(pdf)
	layout.writeHeading(setlist.Title)
	for _, song := range ordered {
		layout.writeSong(song)
	}

	if err := pdf.OutputFileAndClose(*output); err != nil {
		fmt.Fprintf(os.Stderr, "write PDF: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("wrote %d songs to %s\n", len(ordered), *output)
}
