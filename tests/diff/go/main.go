// Differential harness: tigr-msgpack against github.com/vmihailenco/msgpack/v5.
// Usage: diff_go <workdir>
// Reads cases.txt, edge.txt, edge_utf8.txt; writes go_cases.txt, go_edge.txt, go_edge_utf8.txt.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vmihailenco/msgpack/v5"
	"github.com/vmihailenco/msgpack/v5/msgpcode"
)

// ---- notation parser / encoder (ordered: no Go maps involved)

type parser struct {
	toks []string
	pos  int
}

var errSkip = fmt.Errorf("skip")

func (p *parser) next() (string, error) {
	if p.pos >= len(p.toks) {
		return "", fmt.Errorf("eof")
	}
	t := p.toks[p.pos]
	p.pos++
	return t, nil
}

// encodeValue reads one value from the token stream and encodes it with the library.
// It returns errSkip for tokens the library cannot express (X, m, P); the token stream is
// still consumed so the caller stays in step.
func (p *parser) encodeValue(enc *msgpack.Encoder, buf *bytes.Buffer) error {
	t, err := p.next()
	if err != nil {
		return err
	}
	c, rest := t[:1], t[1:]
	switch c {
	case "N":
		return enc.EncodeNil()
	case "T":
		return enc.EncodeBool(true)
	case "F":
		return enc.EncodeBool(false)
	case "i":
		n, e := strconv.ParseInt(rest, 10, 64)
		if e != nil {
			return e
		}
		return enc.EncodeInt(n)
	case "u":
		n, e := strconv.ParseUint(rest, 10, 64)
		if e != nil {
			return e
		}
		return enc.EncodeUint(n)
	case "f":
		n, e := strconv.ParseUint(rest, 16, 32)
		if e != nil {
			return e
		}
		return enc.EncodeFloat32(math.Float32frombits(uint32(n)))
	case "d":
		n, e := strconv.ParseUint(rest, 16, 64)
		if e != nil {
			return e
		}
		return enc.EncodeFloat64(math.Float64frombits(n))
	case "s":
		b, e := hex.DecodeString(rest)
		if e != nil {
			return e
		}
		return enc.EncodeString(string(b))
	case "b":
		b, e := hex.DecodeString(rest)
		if e != nil {
			return e
		}
		if b == nil {
			b = []byte{} // EncodeBytes(nil) would write nil
		}
		return enc.EncodeBytes(b)
	case "A", "M":
		n, e := strconv.Atoi(rest)
		if e != nil {
			return e
		}
		if c == "A" {
			if e = enc.EncodeArrayLen(n); e != nil {
				return e
			}
		} else {
			if e = enc.EncodeMapLen(n); e != nil {
				return e
			}
		}
		per := 1
		if c == "M" {
			per = 2
		}
		var skip error
		for i := 0; i < n*per; i++ {
			if e = p.encodeValue(enc, buf); e != nil {
				if e == errSkip {
					skip = errSkip
					continue
				}
				return e
			}
		}
		return skip
	case "E":
		parts := strings.SplitN(rest, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("bad ext %q", t)
		}
		id, e := strconv.ParseInt(parts[0], 10, 8)
		if e != nil {
			return e
		}
		b, e := hex.DecodeString(parts[1])
		if e != nil {
			return e
		}
		if e = enc.EncodeExtHeader(int8(id), len(b)); e != nil {
			return e
		}
		_, e = buf.Write(b)
		return e
	case "X":
		_ = p.encodeValue(enc, buf)
		return errSkip
	case "m", "P":
		return errSkip
	}
	return fmt.Errorf("bad token %q", t)
}

// ---- decoder walk -> notation

func dump(d *msgpack.Decoder, total int, out *[]string) error {
	c, err := d.PeekCode()
	if err != nil {
		return err
	}
	switch {
	case c == msgpcode.Nil:
		*out = append(*out, "N")
		return d.DecodeNil()
	case c == msgpcode.True || c == msgpcode.False:
		b, err := d.DecodeBool()
		if err != nil {
			return err
		}
		if b {
			*out = append(*out, "T")
		} else {
			*out = append(*out, "F")
		}
	case c == msgpcode.Uint64:
		n, err := d.DecodeUint64()
		if err != nil {
			return err
		}
		if n > math.MaxInt64 {
			*out = append(*out, "u"+strconv.FormatUint(n, 10))
		} else {
			*out = append(*out, "i"+strconv.FormatUint(n, 10))
		}
	case msgpcode.IsFixedNum(c) || (c >= msgpcode.Uint8 && c <= msgpcode.Uint32) || (c >= msgpcode.Int8 && c <= msgpcode.Int64):
		n, err := d.DecodeInt64()
		if err != nil {
			return err
		}
		*out = append(*out, "i"+strconv.FormatInt(n, 10))
	case c == msgpcode.Float:
		f, err := d.DecodeFloat32()
		if err != nil {
			return err
		}
		*out = append(*out, fmt.Sprintf("f%08x", math.Float32bits(f)))
	case c == msgpcode.Double:
		f, err := d.DecodeFloat64()
		if err != nil {
			return err
		}
		*out = append(*out, fmt.Sprintf("d%016x", math.Float64bits(f)))
	case msgpcode.IsString(c):
		s, err := d.DecodeString()
		if err != nil {
			return err
		}
		*out = append(*out, "s"+hex.EncodeToString([]byte(s)))
	case msgpcode.IsBin(c):
		b, err := d.DecodeBytes()
		if err != nil {
			return err
		}
		*out = append(*out, "b"+hex.EncodeToString(b))
	case msgpcode.IsFixedArray(c) || c == msgpcode.Array16 || c == msgpcode.Array32:
		n, err := d.DecodeArrayLen()
		if err != nil {
			return err
		}
		*out = append(*out, "A"+strconv.Itoa(n))
		for i := 0; i < n; i++ {
			if err := dump(d, total, out); err != nil {
				return err
			}
		}
	case msgpcode.IsFixedMap(c) || c == msgpcode.Map16 || c == msgpcode.Map32:
		n, err := d.DecodeMapLen()
		if err != nil {
			return err
		}
		*out = append(*out, "M"+strconv.Itoa(n))
		for i := 0; i < 2*n; i++ {
			if err := dump(d, total, out); err != nil {
				return err
			}
		}
	case msgpcode.IsExt(c):
		id, n, err := d.DecodeExtHeader()
		if err != nil {
			return err
		}
		if n < 0 || n > total {
			return fmt.Errorf("ext length %d exceeds input", n)
		}
		b := make([]byte, n)
		if err := d.ReadFull(b); err != nil {
			return err
		}
		*out = append(*out, fmt.Sprintf("E%d:%s", id, hex.EncodeToString(b)))
	default:
		return fmt.Errorf("unsupported code 0x%02x", c)
	}
	return nil
}

// decodeExact decodes one value and requires the input to be consumed completely.
func decodeExact(data []byte) (string, bool) {
	r := bytes.NewReader(data)
	d := msgpack.NewDecoder(r)
	var out []string
	if err := dump(d, len(data), &out); err != nil {
		return "", false
	}
	if r.Len() != 0 {
		return "", false
	}
	return strings.Join(out, " "), true
}

func trunc(s string) string {
	if len(s) > 160 {
		return fmt.Sprintf("%s...(%d chars)", s[:160], len(s))
	}
	return s
}

func main() {
	dir := os.Args[1]
	p := func(n string) string { return filepath.Join(dir, n) }

	raw, err := os.ReadFile(p("cases.txt"))
	if err != nil {
		panic(err)
	}
	var out []string
	checks, skipped, encBad, decBad, intNotes := 0, 0, 0, 0, 0
	for n, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
		cols := strings.Split(line, "\t")
		if len(cols) < 2 {
			continue
		}
		note, mp := cols[0], cols[1]
		if len(cols) > 2 && cols[2] == "rsonly" {
			skipped++
			out = append(out, "-")
			continue
		}
		var buf bytes.Buffer
		enc := msgpack.NewEncoder(&buf)
		ps := &parser{toks: strings.Split(note, " ")}
		if err := ps.encodeValue(enc, &buf); err != nil {
			if err != errSkip {
				fmt.Printf("go-parse line %d: %v\n", n+1, err)
			}
			skipped++
			out = append(out, "-")
			continue
		}
		checks++
		h := hex.EncodeToString(buf.Bytes())
		out = append(out, h)
		if mp != "-" && h != mp {
			encBad++
			if encBad <= 20 {
				fmt.Printf("MISMATCH go-enc line %d: %s tigr=%s go=%s\n", n+1, trunc(note), trunc(mp), trunc(h))
			}
		}
		if mp != "-" {
			b, _ := hex.DecodeString(mp)
			got, ok := decodeExact(b)
			if !ok || got != note {
				decBad++
				if decBad <= 20 {
					fmt.Printf("MISMATCH go-dec line %d: want=%s got=%s ok=%v\n", n+1, trunc(note), trunc(got), ok)
				}
			}
		}
		// Documentation aid: top-level integers through the type-preserving encoders.
		if strings.HasPrefix(note, "i") && !strings.Contains(note, " ") {
			v, _ := strconv.ParseInt(note[1:], 10, 64)
			var b2 bytes.Buffer
			e2 := msgpack.NewEncoder(&b2)
			_ = e2.EncodeInt64(v)
			if hex.EncodeToString(b2.Bytes()) != h {
				intNotes++
			}
		}
	}
	os.WriteFile(p("go_cases.txt"), []byte(strings.Join(out, "\n")+"\n"), 0o644)
	fmt.Printf("SUMMARY go-enc checks=%d mismatches=%d (skipped=%d)\n", checks, encBad, skipped)
	fmt.Printf("SUMMARY go-dec checks=%d mismatches=%d\n", checks, decBad)
	fmt.Printf("note: EncodeInt64 (type-preserving) differs from compact EncodeInt for %d of the top-level integer cases\n", intNotes)

	for _, pair := range [][2]string{{"edge.txt", "go_edge.txt"}, {"edge_utf8.txt", "go_edge_utf8.txt"}} {
		raw, err := os.ReadFile(p(pair[0]))
		if err != nil {
			continue
		}
		var o []string
		for _, line := range strings.Split(strings.TrimRight(string(raw), "\n"), "\n") {
			line = strings.TrimSpace(line)
			b, e := hex.DecodeString(line)
			if e != nil {
				o = append(o, "ERR")
				continue
			}
			if s, ok := decodeExact(b); ok {
				o = append(o, "OK\t"+s)
			} else {
				o = append(o, "ERR")
			}
		}
		os.WriteFile(p(pair[1]), []byte(strings.Join(o, "\n")+"\n"), 0o644)
		fmt.Printf("go: %d lines from %s\n", len(o), pair[0])
	}
}
