package main

// Metadata-only reader for Prusa GCDE version 1, including the newer optional JSON slicer block.
// https://github.com/prusa3d/libbgcode/blob/main/doc/specifications.md
// Never executes or expands the actual toolpath. The caller limits the network prefix.
import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
	"unicode/utf8"
)

const bgMetadataLimit = 8 << 20

func bgRead(r io.Reader, n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}

// Heatshrink uses an MSB-first tag bit: literal or backward reference.
// The uncompressed size in the block header is an independent hard output limit.
func bgHeatshrink(b []byte, size, window int) ([]byte, error) {
	out := make([]byte, 0, size)
	bit := 0
	read := func(n int) (int, bool) {
		if bit+n > len(b)*8 {
			return 0, false
		}
		v := 0
		for i := 0; i < n; i++ {
			v = v<<1 | int((b[bit/8]>>uint(7-bit%8))&1)
			bit++
		}
		return v, true
	}
	for len(out) < size {
		tag, ok := read(1)
		if !ok {
			return nil, io.ErrUnexpectedEOF
		}
		if tag == 1 {
			v, ok := read(8)
			if !ok {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, byte(v))
			continue
		}
		d, ok := read(window)
		if !ok {
			return nil, io.ErrUnexpectedEOF
		}
		n, ok := read(4)
		if !ok {
			return nil, io.ErrUnexpectedEOF
		}
		d++
		n++
		if d > len(out) || n > size-len(out) {
			return nil, fmt.Errorf("Ungültige Heatshrink-Referenz")
		}
		for i := 0; i < n; i++ {
			out = append(out, out[len(out)-d])
		}
	}
	// The encoder pads the last byte with zero bits.
	if len(b)*8-bit >= 8 {
		return nil, fmt.Errorf("Überzählige Heatshrink-Daten")
	}
	if v, ok := read(len(b)*8 - bit); !ok || v != 0 {
		return nil, fmt.Errorf("Ungültige Heatshrink-Auffüllung")
	}
	return out, nil
}

func bgDecode(b []byte, compression uint16, size int) ([]byte, error) {
	if size < 0 || size > bgMetadataLimit {
		return nil, fmt.Errorf("BGCODE-Metadaten zu groß")
	}
	switch compression {
	case 0:
		if len(b) != size {
			return nil, fmt.Errorf("Ungültige BGCODE-Datenlänge")
		}
		return b, nil
	case 1:
		r := bytes.NewReader(b)
		z, e := zlib.NewReader(r)
		if e != nil {
			return nil, e
		}
		out, e := io.ReadAll(io.LimitReader(z, int64(size)+1))
		closeErr := z.Close()
		if e != nil {
			return nil, e
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if len(out) != size || r.Len() != 0 {
			return nil, fmt.Errorf("Ungültige BGCODE-Deflate-Länge")
		}
		return out, nil
	case 2, 3:
		return bgHeatshrink(b, size, 11+int(compression-2))
	default:
		return nil, fmt.Errorf("Unbekannte BGCODE-Kompression")
	}
}

// Only whitelisted keys are extracted. In BGCODE, metadata is INI text
// rather than semicolon-prefixed comments in the toolpath.
func bgFields(b []byte) (map[string]string, error) {
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return nil, fmt.Errorf("Ungültige BGCODE-Metadaten")
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		switch k {
		case "filament used [mm]", "filament used [g]", "filament_type", "filament_colour", "filament_color", "filament_settings_id", "filament_vendor", "nozzle_diameter", "estimated printing time (normal mode)", "estimated printing time":
			if old, exists := values[k]; exists && old != v {
				return nil, fmt.Errorf("Widersprüchliche BGCODE-Metadaten")
			}
			values[k] = v
		}
	}
	return values, nil
}

func parsePrusaBGCode(r io.Reader) ([]Material, error) {
	h, e := bgRead(r, 10)
	if e != nil {
		return nil, e
	}
	if string(h[:4]) != "GCDE" || binary.LittleEndian.Uint32(h[4:8]) != 1 {
		return nil, fmt.Errorf("Unbekanntes BGCODE-Format")
	}
	check := binary.LittleEndian.Uint16(h[8:10])
	if check > 1 {
		return nil, fmt.Errorf("Unbekannte BGCODE-Prüfsumme")
	}
	blocks := map[uint16]map[string]string{}
	seen := map[uint16]bool{}
	seenJSON := false
	order := map[uint16]int{0: 0, 3: 1, 5: 2, 4: 3, 2: 4, 1: 5}
	last := -1
	// Read only the metadata prefix, never allocate by the size of the full print.
	for count := 0; count < 128; count++ {
		header, e := bgRead(r, 8)
		if e != nil {
			return nil, e
		}
		typ, comp := binary.LittleEndian.Uint16(header), binary.LittleEndian.Uint16(header[2:])
		rank, ok := order[typ]
		duplicate := seen[typ]
		if !ok || rank < last || comp > 3 || (duplicate && typ != 5 && typ != 2) {
			return nil, fmt.Errorf("Ungültiger BGCODE-Block")
		}
		last = rank
		seen[typ] = true
		rawSize := binary.LittleEndian.Uint32(header[4:])
		storedSize := rawSize
		if comp != 0 {
			extra, e := bgRead(r, 4)
			if e != nil {
				return nil, e
			}
			header = append(header, extra...)
			storedSize = binary.LittleEndian.Uint32(extra)
		}
		// Once the first G-code block is reached, both metadata sections must already exist.
		if typ == 1 {
			params, e := bgRead(r, 2)
			if e != nil {
				return nil, e
			}
			if !seen[3] || !seen[4] || !seen[2] || rawSize == 0 || storedSize == 0 || binary.LittleEndian.Uint16(params) > 2 {
				return nil, fmt.Errorf("BGCODE-Metadaten unvollständig")
			}
			print, slicer, printer := blocks[4], blocks[2], blocks[3]
			// Per-tool amounts are authoritative in print metadata. Never infer them from totals.
			mm, g := prusaNums(print["filament used [mm]"]), prusaNums(print["filament used [g]"])
			// Allow the same per-tool keys in slicer metadata when the print block supplies neither.
			if print["filament used [mm]"] == "" && print["filament used [g]"] == "" {
				mm = prusaNums(slicer["filament used [mm]"])
				g = prusaNums(slicer["filament used [g]"])
			}
			get := func(key string) string {
				for _, m := range []map[string]string{slicer, print, printer} {
					if m[key] != "" {
						return m[key]
					}
				}
				return ""
			}
			parts,e:=prusaMaterials(mm, g, profileList(get("filament_type")), profileList(get("filament_colour")));return prusaTagPlan(tagFilament(tagNozzle(parts,get("nozzle_diameter")),metadataFromValues(get)),get("estimated printing time (normal mode)"),get("estimated printing time")),e
		}
		paramSize := 2
		if typ == 5 {
			paramSize = 6
		}
		params, e := bgRead(r, paramSize)
		if e != nil {
			return nil, e
		}
		encoding := binary.LittleEndian.Uint16(params)
		// Newer PrusaSlicer versions append one JSON slicer block after the INI block.
		// Only the INI metadata supplies material amounts; never substitute JSON totals.
		isJSON := typ == 2 && encoding == 1 && duplicate && !seenJSON
		if typ != 5 && !isJSON && (encoding != 0 || (typ == 2 && duplicate)) {
			return nil, fmt.Errorf("Unbekannte BGCODE-Metadatenkodierung")
		}
		if rawSize > bgMetadataLimit || storedSize > bgMetadataLimit {
			return nil, fmt.Errorf("BGCODE-Block zu groß")
		}
		data, e := bgRead(r, int(storedSize))
		if e != nil {
			return nil, e
		}
		if check == 1 {
			crc, e := bgRead(r, 4)
			if e != nil {
				return nil, e
			}
			h := crc32.NewIEEE()
			h.Write(header)
			h.Write(params)
			h.Write(data)
			if h.Sum32() != binary.LittleEndian.Uint32(crc) {
				return nil, fmt.Errorf("BGCODE-Prüfsumme ungültig")
			}
		}
		if typ == 5 || typ == 0 {
			continue
		}
		decoded, e := bgDecode(data, comp, int(rawSize))
		if e != nil {
			return nil, e
		}
		if isJSON {
			trimmed := bytes.TrimSpace(decoded)
			if len(trimmed) == 0 || trimmed[0] != '{' || !utf8.Valid(trimmed) || !json.Valid(trimmed) {
				return nil, fmt.Errorf("Ungültige BGCODE-JSON-Metadaten")
			}
			seenJSON = true
			continue
		}
		values, e := bgFields(decoded)
		if e != nil {
			return nil, e
		}
		blocks[typ] = values
	}
	return nil, fmt.Errorf("Zu viele BGCODE-Blöcke")
}
