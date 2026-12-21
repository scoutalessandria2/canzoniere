package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeduplicateChorusMergesConsecutiveRepeats(t *testing.T) {
	src := `{title:T}
Strofa uno

{start_of_chorus}
Rit uno
Rit due
{end_of_chorus}

Strofa due

{start_of_chorus}
Rit uno
Rit due
{end_of_chorus}

{start_of_chorus}
Rit uno
Rit due
{end_of_chorus}

Strofa tre

{start_of_chorus}
Rit uno
Rit due
{end_of_chorus}
`
	path := filepath.Join(t.TempDir(), "t.cho")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	song, err := parseSong(path)
	if err != nil {
		t.Fatal(err)
	}
	deduplicateChorus(song)

	var got []string
	for _, l := range song.Lines {
		got = append(got, l.Text)
	}
	want := []string{"Strofa uno", "", "Rit uno", "Rit due", "", "Strofa due", "", "Rit. x2", "", "Strofa tre", "", "Rit."}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadSetlistReadsTitleAndSongsInOrder(t *testing.T) {
	path := writeFile(t, "s.json", `{"title": " Messa di Natale ", "songs": ["chiesa/b.cho", "chiesa/a.cho"]}`)
	s, err := loadSetlist(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Title != "Messa di Natale" {
		t.Errorf("title = %q", s.Title)
	}
	if len(s.Songs) != 2 || s.Songs[0] != "chiesa/b.cho" || s.Songs[1] != "chiesa/a.cho" {
		t.Errorf("songs = %v", s.Songs)
	}
}

func TestLoadSetlistRejectsInvalidFiles(t *testing.T) {
	cases := map[string]string{
		"not JSON":      `chiesa/a.cho`,
		"no title":      `{"songs": ["chiesa/a.cho"]}`,
		"blank title":   `{"title": "  ", "songs": ["chiesa/a.cho"]}`,
		"no songs":      `{"title": "T", "songs": []}`,
		"not a .cho":    `{"title": "T", "songs": ["Tu sei"]}`,
		"songs not str": `{"title": "T", "songs": [1]}`,
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadSetlist(writeFile(t, "s.json", content)); err == nil {
				t.Error("expected an error")
			}
		})
	}
}
