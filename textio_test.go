package stringcraft

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		opts ReadOptions
		want []Record
	}{
		{"lines", "hello\nworld\n", ReadOptions{},
			[]Record{{Text: "hello", Line: 1}, {Text: "world", Line: 2}}},
		{"no trailing newline", "a\nb", ReadOptions{},
			[]Record{{Text: "a", Line: 1}, {Text: "b", Line: 2}}},
		{"crlf", "a\r\nb\r\n", ReadOptions{},
			[]Record{{Text: "a", Line: 1}, {Text: "b", Line: 2}}},
		{"empty lines kept by default", "a\n\nb\n", ReadOptions{},
			[]Record{{Text: "a", Line: 1}, {Text: "", Line: 2}, {Text: "b", Line: 3}}},
		{"trim and skip empty", "a\n \n\nb\n", ReadOptions{TrimSpace: true, SkipEmpty: true},
			[]Record{{Text: "a", Line: 1}, {Text: "b", Line: 4}}},
		{"skip comments", "# header\nx\n", ReadOptions{SkipComments: true},
			[]Record{{Text: "x", Line: 2}}},
		{"split id", "q1\thello\nplain\n", ReadOptions{SplitID: true},
			[]Record{{ID: "q1", Text: "hello", Line: 1}, {Text: "plain", Line: 2}}},
		{"trim", "  a  \n", ReadOptions{TrimSpace: true},
			[]Record{{Text: "a", Line: 1}}},
		{"empty input", "", ReadOptions{}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseText(strings.NewReader(tc.in), tc.opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("at %d: got %+v want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestParseTextLongLine(t *testing.T) {
	long := strings.Repeat("x", 100_000) // well past bufio.Scanner's 64K default
	got, err := ParseText(strings.NewReader(long+"\nshort\n"), ReadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(got[0].Text) != len(long) || got[1].Text != "short" {
		t.Fatalf("long line lost: %d records", len(got))
	}
}

func TestParseTextInvalidUTF8(t *testing.T) {
	_, err := ParseText(strings.NewReader("ok\n\xff\n"), ReadOptions{})
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Line != 2 {
		t.Fatalf("want ParseError at line 2, got %v", err)
	}
}

func TestTextSeqYieldsError(t *testing.T) {
	var recs []Record
	var gotErr error
	for rec, err := range TextSeq(strings.NewReader("a\n\xff\n"), ReadOptions{}) {
		if err != nil {
			gotErr = err
			continue
		}
		recs = append(recs, rec)
	}
	if len(recs) != 1 || gotErr == nil {
		t.Fatalf("recs=%v err=%v", recs, gotErr)
	}
}

func TestTextSeqEarlyStop(t *testing.T) {
	n := 0
	for range TextSeq(strings.NewReader("a\nb\nc\n"), ReadOptions{}) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("early stop consumed %d records", n)
	}
}

func TestReadTextFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(p, []byte("q1\thello\nq2\tworld\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	recs, err := ReadTextFile(p, ReadOptions{SplitID: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := IDs(recs); len(got) != 2 || got[0] != "q1" || got[1] != "q2" {
		t.Fatalf("ids = %v", got)
	}
	if got := Texts(recs); len(got) != 2 || got[1] != "world" {
		t.Fatalf("texts = %v", got)
	}
	if _, err := ReadTextFile(filepath.Join(t.TempDir(), "missing.txt"), ReadOptions{}); err == nil {
		t.Fatal("missing file must fail")
	}
}

func outFixture() Output {
	return Output{
		Data: []OutputItem{
			{AIdx: 0, BIdx: 2, Variant: 0, Score: 0.9},
			{AIdx: 1, BIdx: -1, Variant: 0, Score: 0.4}, // orphan sentinel
		},
		Meta: OutputMeta{Instance: "fuzzy_search", Machine: "select_top_k",
			Engine: "jaro_winkler", NMask: 2, NBase: 3},
	}
}

func TestWriteText(t *testing.T) {
	mask := []Record{{ID: "q1"}, {ID: "q2"}}
	base := []Record{{ID: "r0"}, {ID: "r1"}, {ID: "r2"}}
	var buf bytes.Buffer
	if err := WriteText(&buf, outFixture(), mask, base); err != nil {
		t.Fatal(err)
	}
	want := "a_id\tb_id\ta_idx\tb_idx\tvariant\tscore\tvalue\tposition\n" +
		"q1\tr2\t0\t2\t0\t0.9\t\t\n" +
		"q2\t\t1\t-1\t0\t0.4\t\t\n"
	if buf.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestWriteTextIndexError(t *testing.T) {
	var buf bytes.Buffer
	out := Output{Data: []OutputItem{{AIdx: 5, BIdx: 0}}}
	if err := WriteText(&buf, out, []Record{{ID: "a"}}, nil); err == nil {
		t.Fatal("out-of-range a_idx must fail")
	}
}

func TestWriteJSON(t *testing.T) {
	mask := []Record{{ID: "q1"}, {ID: "q2"}}
	base := []Record{{ID: "r0"}, {ID: "r1"}, {ID: "r2"}}
	out := outFixture()
	out.Data = append(out.Data, OutputItem{AIdx: 0, BIdx: 0, Score: math.NaN()})

	var buf bytes.Buffer
	if err := WriteJSON(&buf, out, mask, base); err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data []map[string]any `json:"data"`
		Meta struct {
			Instance string `json:"instance"`
			NMask    int    `json:"n_mask"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Meta.Instance != "fuzzy_search" || env.Meta.NMask != 2 {
		t.Fatalf("meta = %+v", env.Meta)
	}
	if env.Data[0]["a_id"] != "q1" || env.Data[0]["b_id"] != "r2" {
		t.Fatalf("ids = %+v", env.Data[0])
	}
	if _, ok := env.Data[1]["b_id"]; ok {
		t.Fatalf("orphan must omit b_id: %+v", env.Data[1])
	}
	if v, ok := env.Data[2]["score"]; !ok || v != nil {
		t.Fatalf("NaN must serialize as null: %v", v)
	}
}

// End-to-end: plain-text files -> records -> Execute -> TSV.
func TestTextIOEndToEnd(t *testing.T) {
	dir := t.TempDir()
	qPath, bPath := filepath.Join(dir, "queries.txt"), filepath.Join(dir, "refs.txt")
	if err := os.WriteFile(qPath, []byte("q1\thello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bPath, []byte("r0\thallo\nr1\tbye\nr2\thell\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mask, err := ReadTextFile(qPath, ReadOptions{SplitID: true})
	if err != nil {
		t.Fatal(err)
	}
	base, err := ReadTextFile(bPath, ReadOptions{SplitID: true})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Execute(ctx(), FuzzyInstance(), Texts(mask), Texts(base))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteText(&buf, out, mask, base); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[1], "q1\tr2\t0\t2\t") {
		t.Fatalf("end-to-end tsv:\n%s", buf.String())
	}
}
