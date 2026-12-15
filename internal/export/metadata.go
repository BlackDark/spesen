package export

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

const (
	orientationTag = 0x0112
	upright        = 1
)

var (
	exifHeader   = []byte("Exif\x00\x00")
	iccHeader    = []byte("ICC_PROFILE\x00")
	pngSignature = []byte("\x89PNG\r\n\x1a\n")
)

// StripMetadata removes EXIF, GPS, XMP, comments and appended data from a
// JPEG or PNG without re-encoding the pixels. The EXIF orientation stays,
// because renderers rotate photos by it. Other or malformed files are
// returned unchanged.
func StripMetadata(b []byte) []byte {
	var out []byte
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8}):
		out = stripJPEG(b)
	case bytes.HasPrefix(b, pngSignature):
		out = stripPNG(b)
	}
	if out == nil {
		return b
	}
	return out
}

// stripJPEG returns nil when the segment structure is malformed.
func stripJPEG(b []byte) []byte {
	out := []byte{0xFF, 0xD8}
	orientation := upright
	var body []byte
	for i := 2; ; {
		for i+1 < len(b) && b[i] == 0xFF && b[i+1] == 0xFF {
			i++
		}
		if i+1 >= len(b) || b[i] != 0xFF {
			return nil
		}
		marker := b[i+1]
		if marker == 0xD9 {
			body = append(body, 0xFF, 0xD9)
			break
		}
		if i+4 > len(b) {
			return nil
		}
		end := i + 2 + int(binary.BigEndian.Uint16(b[i+2:]))
		if end < i+4 || end > len(b) {
			return nil
		}
		payload := b[i+4 : end]
		if marker == 0xE1 && bytes.HasPrefix(payload, exifHeader) {
			orientation = tiffOrientation(payload[len(exifHeader):])
		}
		if marker == 0xDA {
			end = scanEnd(b, end)
		}
		if keepSegment(marker, payload) {
			body = append(body, b[i:end]...)
		}
		i = end
	}
	if orientation != upright {
		tiff := orientationTIFF(orientation)
		out = append(out, 0xFF, 0xE1)
		out = binary.BigEndian.AppendUint16(out, uint16(2+len(exifHeader)+len(tiff)))
		out = append(append(out, exifHeader...), tiff...)
	}
	return append(out, body...)
}

// keepSegment keeps image data, the JFIF and Adobe headers and the color
// profile; every other application segment and comment is metadata.
func keepSegment(marker byte, payload []byte) bool {
	switch {
	case marker == 0xE0 || marker == 0xEE:
		return true
	case marker == 0xE2:
		return bytes.HasPrefix(payload, iccHeader)
	}
	return marker != 0xFE && (marker < 0xE0 || marker > 0xEF)
}

// scanEnd returns the index of the marker that ends the entropy-coded data
// starting at i. Stuffed bytes and restart markers belong to the data.
func scanEnd(b []byte, i int) int {
	for ; i+1 < len(b); i++ {
		if next := b[i+1]; b[i] == 0xFF && next != 0x00 && next != 0xFF && (next < 0xD0 || next > 0xD7) {
			return i
		}
	}
	return len(b)
}

// stripPNG returns nil when the chunk structure is malformed.
func stripPNG(b []byte) []byte {
	out := bytes.Clone(pngSignature)
	for i := len(pngSignature); i+12 <= len(b); {
		size := int(binary.BigEndian.Uint32(b[i:]))
		end := i + 12 + size
		if end > len(b) {
			return nil
		}
		chunk := b[i:end]
		switch name := string(chunk[4:8]); name {
		case "tEXt", "zTXt", "iTXt", "tIME":
		case "eXIf":
			if o := tiffOrientation(chunk[8 : 8+size]); o != upright {
				out = appendChunk(out, name, orientationTIFF(o))
			}
		case "IEND":
			return append(out, chunk...)
		default:
			out = append(out, chunk...)
		}
		i = end
	}
	return nil
}

func appendChunk(out []byte, name string, data []byte) []byte {
	out = binary.BigEndian.AppendUint32(out, uint32(len(data)))
	body := append([]byte(name), data...)
	out = append(out, body...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(body))
}

// tiffOrientation reads the orientation (1–8) from the first EXIF directory.
func tiffOrientation(t []byte) int {
	var order binary.ByteOrder = binary.BigEndian
	switch {
	case bytes.HasPrefix(t, []byte("II*\x00")):
		order = binary.LittleEndian
	case !bytes.HasPrefix(t, []byte("MM\x00*")):
		return upright
	}
	if len(t) < 8 {
		return upright
	}
	dir := int(order.Uint32(t[4:]))
	if dir < 8 || dir+2 > len(t) {
		return upright
	}
	const entrySize = 12
	for k := range int(order.Uint16(t[dir:])) {
		entry := dir + 2 + k*entrySize
		if entry+entrySize > len(t) {
			return upright
		}
		if order.Uint16(t[entry:]) == orientationTag {
			if o := int(order.Uint16(t[entry+8:])); o >= 1 && o <= 8 {
				return o
			}
			return upright
		}
	}
	return upright
}

// orientationTIFF builds an EXIF block that holds nothing but the orientation.
func orientationTIFF(o int) []byte {
	return []byte{'M', 'M', 0, '*', 0, 0, 0, 8, 0, 1, orientationTag >> 8, orientationTag & 0xFF, 0, 3, 0, 0, 0, 1, 0, byte(o), 0, 0, 0, 0, 0, 0}
}
