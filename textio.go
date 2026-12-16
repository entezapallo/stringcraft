package stringcraft

// Plain-text I/O: the only input format is plain text, the outputs are
// TSV and JSON. Reading is verbatim by default: one line = one Record,
// in file order (that order is the a_idx/b_idx that Output indexes by).

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Record is one line of plain text with its optional identity and origin.
type Record struct {
	ID   string // before the first '\t' when ReadOptions.SplitID is set
	Text string
	Line int // 1-based source line
}

// ReadOptions configures ParseText/TextSeq. The zero value is verbatim:
// one line = one record, spaces and empty lines preserved.
type ReadOptions struct {
	TrimSpace    bool // trim surrounding whitespace before anything else
	SkipEmpty    bool // drop lines that are empty after trimming
	SkipComments bool // drop lines starting with '#'
	SplitID      bool // split on the first '\t': ID before it, Text after it
}

// ParseError is a malformed-input error carrying the source line.
type ParseError struct {
	Line int
	Msg  string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse: line %d: %s", e.Line, e.Msg)
}

// TextSeq yields one Record per line, eagerly enough to be usable on files
// of any line length (no Scanner token limit). A '\r' before the '\n' is
// stripped (CRLF), and a final line without newline is still a record. It
// stops at the first error, yielded with a zero Record. Single-shot: the
// underlying reader is consumed, so range it once.
func TextSeq(r io.Reader, opts ReadOptions) iter.Seq2[Record, error] {
	return func(yield func(Record, error) bool) {
		br := bufio.NewReader(r)
		line := 0
		for {
			raw, err := br.ReadString('\n')
			if err != nil && err != io.EOF {
				yield(Record{}, &ParseError{Line: line + 1, Msg: err.Error()})
				return
			}
			if len(raw) > 0 {
				line++
				rec, keep, perr := parseLine(line, raw, opts)
				if perr != nil {
					yield(Record{}, perr)
					return
				}
				if keep && !yield(rec, nil) {
					return
				}
			}
			if err == io.EOF {
				return
			}
		}
	}
}

func parseLine(line int, raw string, opts ReadOptions) (Record, bool, error) {
	s := strings.TrimSuffix(raw, "\n")
	s = strings.TrimSuffix(s, "\r")
	if opts.TrimSpace {
		s = strings.TrimSpace(s)
	}
	if !utf8.ValidString(s) {
		return Record{}, false, &ParseError{Line: line, Msg: "invalid UTF-8"}
	}
	if opts.SkipEmpty && s == "" {
		return Record{}, false, nil
	}
	if opts.SkipComments && strings.HasPrefix(s, "#") {
		return Record{}, false, nil
	}
	rec := Record{Text: s, Line: line}
	if opts.SplitID {
		if i := strings.IndexByte(s, '\t'); i >= 0 {
			rec.ID, rec.Text = s[:i], s[i+1:]
		}
	}
	return rec, true, nil
}

// ParseText reads every record eagerly. On error it returns nil and a
// *ParseError (or the first I/O error), always with the offending line.
func ParseText(r io.Reader, opts ReadOptions) ([]Record, error) {
	var out []Record
	for rec, err := range TextSeq(r, opts) {
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// ReadTextFile opens path and parses it with ParseText.
func ReadTextFile(path string, opts ReadOptions) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	recs, err := ParseText(f, opts)
	if err != nil {
		return nil, fmt.Errorf("textio: %s: %w", path, err)
	}
	return recs, nil
}

// Texts projects the records to the []string that Execute expects.
func Texts(rs []Record) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Text
	}
	return out
}

// IDs projects the records to their identifiers, index-aligned with Texts.
func IDs(rs []Record) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.ID
	}
	return out
}

// textColumns is the fixed TSV schema of WriteText.
var textColumns = []string{"a_id", "b_id", "a_idx", "b_idx", "variant", "score", "value", "position"}

// WriteText writes out as TSV via encoding/csv (Comma = '\t'): a header line
// with textColumns and one row per item. a_id/b_id are resolved from
// mask/base (b_id is empty for the orphan sentinel b_idx = -1). NaN scores
// print as "NaN"; a nil position as an empty column. Fields containing a tab,
// quote or newline are quoted by the csv writer, never corrupted.
func WriteText(w io.Writer, out Output, mask, base []Record) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	if err := cw.Write(textColumns); err != nil {
		return err
	}
	for _, it := range out.Data {
		aID, bID, err := itemIDs(it, mask, base)
		if err != nil {
			return err
		}
		pos := ""
		if it.Position != nil {
			pos = strconv.Itoa(*it.Position)
		}
		if err := cw.Write([]string{
			aID, bID,
			strconv.Itoa(it.AIdx), strconv.Itoa(it.BIdx), strconv.Itoa(it.Variant),
			strconv.FormatFloat(it.Score, 'g', -1, 64),
			it.Value, pos,
		}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteJSON writes out as a {data, meta} JSON document with encoding/json,
// enriching each item with a_id/b_id resolved from mask/base. OutputItem
// already carries the tagged contract, so it is embedded: only the IDs and a
// NaN-safe score are added on top. NaN serializes as null
// (docs/contracts.md). HTML escaping is off: text values stay verbatim.
func WriteJSON(w io.Writer, out Output, mask, base []Record) error {
	type item struct {
		AID string `json:"a_id,omitempty"`
		BID string `json:"b_id,omitempty"`
		OutputItem
		Score *float64 `json:"score"` // shadows OutputItem.Score: NaN -> null
	}
	env := struct {
		Data []item     `json:"data"`
		Meta OutputMeta `json:"meta"`
	}{Data: make([]item, 0, len(out.Data)), Meta: out.Meta}
	for _, it := range out.Data {
		aID, bID, err := itemIDs(it, mask, base)
		if err != nil {
			return err
		}
		it.Norm = nanNilPtr(it.Norm)
		env.Data = append(env.Data, item{
			AID: aID, BID: bID, OutputItem: it, Score: nanNil(it.Score),
		})
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(env)
}

// itemIDs resolves the record IDs an OutputItem points at: a_idx indexes
// mask and b_idx indexes base (the original list, variants excluded);
// b_idx = -1 is the documented orphan sentinel.
func itemIDs(it OutputItem, mask, base []Record) (aID, bID string, err error) {
	if it.AIdx < 0 || it.AIdx >= len(mask) {
		return "", "", fmt.Errorf("textio: a_idx %d out of range (mask has %d records)", it.AIdx, len(mask))
	}
	aID = mask[it.AIdx].ID
	if it.BIdx == -1 {
		return aID, "", nil
	}
	if it.BIdx < 0 || it.BIdx >= len(base) {
		return "", "", fmt.Errorf("textio: b_idx %d out of range (base has %d records)", it.BIdx, len(base))
	}
	return aID, base[it.BIdx].ID, nil
}

func nanNil(v float64) *float64 {
	if math.IsNaN(v) {
		return nil
	}
	return &v
}

func nanNilPtr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	return nanNil(*p)
}
