package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const bgPrintTest = "filament used [mm]=123.45, 6000, 0\nfilament used [g]=0.39, 18.6, 0\ntotal filament used [g]=18.99\n"
const bgSlicerTest = "filament_type=\"PLA\";\"PETG\";\"PLA\"\nfilament_colour=#112233;#abcdef;#ffffff\n"

// Deliberately assemble fixtures from the public format (not the parser).
func bgTestBlock(typ, comp uint16, data []byte, check bool) []byte {
	var encoded bytes.Buffer
	switch comp {
	case 0:
		encoded.Write(data)
	case 1:
		z := zlib.NewWriter(&encoded)
		z.Write(data)
		z.Close()
	case 2, 3:
		// Encode literal tags independently, with zero padding.
		var acc byte
		bits := 0
		put := func(v int, n int) {
			for i := n - 1; i >= 0; i-- {
				acc = acc<<1 | byte(v>>i&1)
				bits++
				if bits == 8 {
					encoded.WriteByte(acc)
					bits = 0
					acc = 0
				}
			}
		}
		for _, b := range data {
			put(1, 1)
			put(int(b), 8)
		}
		if bits > 0 {
			encoded.WriteByte(acc << uint(8-bits))
		}
	}
	var b bytes.Buffer
	write := func(v any) {
		if e := binary.Write(&b, binary.LittleEndian, v); e != nil {
			panic(e)
		}
	}
	write(typ)
	write(comp)
	write(uint32(len(data)))
	if comp != 0 {
		write(uint32(encoded.Len()))
	}
	write(uint16(0))
	if typ == 5 {
		write(uint16(32))
		write(uint16(32))
	}
	b.Write(encoded.Bytes())
	if check {
		write(crc32.ChecksumIEEE(b.Bytes()))
	}
	return b.Bytes()
}
func bgTestFile(comp uint16, check bool, printData, slicerData string) []byte {
	b := bytes.NewBuffer([]byte{'G', 'C', 'D', 'E', 1, 0, 0, 0, 0, 0})
	if check {
		b.Bytes()[8] = 1
	}
	b.Write(bgTestBlock(0, 0, []byte("Producer=PrusaSlicer\n"), check))
	b.Write(bgTestBlock(3, 0, []byte("printer_model=XL\n"), check))
	b.Write(bgTestBlock(5, 0, []byte{0, 1, 2, 3}, check))
	b.Write(bgTestBlock(4, comp, []byte(printData), check))
	b.Write(bgTestBlock(2, comp, []byte(slicerData), check))
	// The first toolpath block can contain any encoding. Only its header is read.
	b.Write(bgTestBlock(1, 0, []byte("G28\n"), check))
	return b.Bytes()
}
func TestPrusaBGCodeFormats(t *testing.T) {
	for _, check := range []bool{false, true} {
		for comp := uint16(0); comp <= 3; comp++ {
			t.Run(fmt.Sprintf("%d_%t", comp, check), func(t *testing.T) {
				b := bgTestFile(comp, check, bgPrintTest, bgSlicerTest)
				r := bytes.NewReader(b)
				p, e := parsePrusaBGCode(r)
				if e != nil || len(p) != 2 || p[0].Meters != .12345 || p[0].Grams != .39 || p[0].Type != "PLA" || p[1].Type != "PETG" || p[1].Color != "#abcdef" || p[1].Meters != 6 || p[1].Grams != 18.6 {
					t.Fatalf("%+v %v", p, e)
				}
				if r.Len() == 0 {
					t.Fatal("read toolpath")
				}
			})
		}
	}
}
// A second slicer block uses encoding 1 (JSON), unlike the preceding INI block.
func bgTestJSONBlock(comp uint16, data string) []byte {
	b := bgTestBlock(2, comp, []byte(data), true)
	offset := 8
	if comp != 0 {
		offset += 4
	}
	binary.LittleEndian.PutUint16(b[offset:], 1)
	binary.LittleEndian.PutUint32(b[len(b)-4:], crc32.ChecksumIEEE(b[:len(b)-4]))
	return b
}

func TestPrusaBGCodeAdditionalJSON(t *testing.T) {
	base := bgTestFile(1, true, "filament used [mm]=3845.16\nfilament used [g]=11.47\nestimated printing time (normal mode)=42m 23s\n", "filament_type=PLA\nnozzle_diameter=0.4\n")
	tail := bgTestBlock(1, 0, []byte("G28\n"), true)
	prefix := base[:len(base)-len(tail)]
	with := func(blocks ...[]byte) []byte {
		pieces := append([][]byte{prefix}, blocks...)
		pieces = append(pieces, tail)
		return bytes.Join(pieces, nil)
	}
	for comp := uint16(0); comp <= 3; comp++ {
		extra := bgTestJSONBlock(comp, `{"general":{},"stats":{"filament_used_g":999}}`)
		r := bytes.NewReader(with(extra))
		parts, err := parsePrusaBGCode(r)
		if err != nil || len(parts) != 1 || parts[0].Type != "PLA" || parts[0].Grams != 11.47 || parts[0].Meters < 3.845159 || parts[0].Meters > 3.845161 {
			t.Fatalf("compression %d: %+v %v", comp, parts, err)
		}
		if r.Len() == 0 {
			t.Fatal("read toolpath")
		}
	}
	extra := bgTestJSONBlock(0, `{"stats":{}}`)
	badCRC := append([]byte(nil), extra...)
	badCRC[len(badCRC)-1] ^= 1
	for _, b := range [][]byte{
		with(badCRC),
		with(bgTestJSONBlock(0, `{"broken":`)),
		with(bgTestJSONBlock(0, `[]`)),
		with(extra, extra),
		with(extra, bgTestBlock(2, 0, []byte(bgSlicerTest), true)),
		with(bgTestBlock(2, 0, []byte(bgSlicerTest), true)),
	} {
		if parts, err := parsePrusaBGCode(bytes.NewReader(b)); err == nil || len(parts) > 0 {
			t.Fatalf("invalid JSON layout accepted: %+v %v", parts, err)
		}
	}
	// The JSON extension cannot replace the original INI block.
	ini := bgTestBlock(2, 1, []byte("filament_type=PLA\nnozzle_diameter=0.4\n"), true)
	withoutINI := bytes.Join([][]byte{prefix[:len(prefix)-len(ini)], extra, tail}, nil)
	if parts, err := parsePrusaBGCode(bytes.NewReader(withoutINI)); err == nil || len(parts) > 0 {
		t.Fatalf("JSON without INI accepted: %+v %v", parts, err)
	}
}

func TestPrusaBGCodeInvalid(t *testing.T) {
	valid := bgTestFile(0, true, bgPrintTest, bgSlicerTest)
	badCRC := append([]byte(nil), valid...)
	badCRC[bytes.Index(badCRC, []byte("123.45"))] = '9'
	badSize := append([]byte(nil), valid...)
	binary.LittleEndian.PutUint32(badSize[14:], 0xFFFFFFFF)
	for _, b := range [][]byte{
		[]byte("not BGCODE"), badCRC, badSize, valid[:len(valid)/2],
		bgTestFile(1, true, "filament used [mm]=3,4\nfilament used [g]=2\n", bgSlicerTest),
		bgTestFile(0, true, "total filament used [g]=25\n", bgSlicerTest),
		bgTestFile(0, true, bgPrintTest+"filament used [g]=100\n", bgSlicerTest),
	} {
		if p, e := parsePrusaBGCode(bytes.NewReader(b)); e == nil || len(p) > 0 {
			t.Fatalf("invalid accepted: %+v %v", p, e)
		}
	}
	if _, e := bgDecode([]byte{0}, 1, 1); e == nil {
		t.Fatal("invalid compressed data")
	}
	// Independent heatshrink fixture: literal A followed by backreference distance 1, length 3.
	// 1 01000001 0 00000000000 0010 (plus zero padding).
	b := []byte{0xa0, 0x80, 0x01, 0x00}
	if p, e := bgHeatshrink(b, 4, 11); e != nil || string(p) != "AAAA" {
		t.Fatalf("backref %q %v", p, e)
	}
}
func TestPrusaBGCodeFetch(t *testing.T) {
	b := bgTestFile(1, true, bgPrintTest, bgSlicerTest)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("X-Api-Key") != "test-key" {
			t.Error("wrong request")
		}
		if r.URL.Path == "/usb/model.bgcode" || r.URL.Path == "/usb/model.bgcode/raw" || r.URL.Path == "/api/v1/files/usb/MODEL~1.BGC/raw" || r.URL.Path == "/usb/MODEL~1.GCO" {
			// A real file can be huge: the reader must return without the toolpath.
			w.Header().Set("Content-Length", "100000000")
			_, _ = w.Write(b)
			return
		}
		io.WriteString(w, "not a BGCODE file")
	}))
	defer s.Close()
	c := newPrusaClient(strings.TrimPrefix(s.URL, "http://"), "test-key")
	var j prusaJob
	for _, p := range []string{"/usb/model.bgcode", "/usb/model.bgcode/raw", "/api/v1/files/usb/MODEL~1.BGC/raw", "/usb/MODEL~1.GCO"} {
		j.File.Refs.Download = p
		parts, note := prusaReadMaterial(c, j)
		if len(parts) != 2 || !strings.Contains(note, "BGCODE Plandaten") {
			t.Fatal(parts, note)
		}
	}
	j.File.Refs.Download = "/usb/broken.bgcode"
	if p, _ := prusaReadMaterial(c, j); len(p) != 0 {
		t.Fatal("corrupt accepted")
	}
}
