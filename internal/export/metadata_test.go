package export

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"reflect"
	"testing"
)

const secret = "GPS 52.5200 N"

func photo() image.Image {
	im := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for x := range 64 {
		for y := range 32 {
			im.Set(x, y, color.RGBA{uint8(x * 4), uint8(y * 8), 90, 255})
		}
	}
	return im
}

// exifTIFF holds an ASCII tag with the secret and the orientation.
func exifTIFF(order binary.AppendByteOrder, magic string, orientation uint16) []byte {
	t := order.AppendUint32([]byte(magic), 8)
	t = order.AppendUint16(t, 2)
	entry := func(tag, typ uint16, n uint32) {
		t = order.AppendUint32(order.AppendUint16(order.AppendUint16(t, tag), typ), n)
	}
	entry(0x010E, 2, uint32(len(secret)))
	t = order.AppendUint32(t, 38)
	entry(orientationTag, 3, 1)
	t = order.AppendUint16(order.AppendUint16(t, orientation), 0)
	return append(order.AppendUint32(t, 0), secret...)
}

func jpegSegment(marker byte, payload string) []byte {
	return append(binary.BigEndian.AppendUint16([]byte{0xFF, marker}, uint16(len(payload)+2)), payload...)
}

func jpegPhoto(t *testing.T, tiff []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, photo(), nil); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	return bytes.Join([][]byte{
		raw[:2], jpegSegment(0xE1, "Exif\x00\x00"+string(tiff)), jpegSegment(0xE1, "http://ns.adobe.com/xap/1.0/\x00"+secret),
		jpegSegment(0xE2, "ICC_PROFILE\x00\x01\x01profile"), jpegSegment(0xE2, "MPF\x00"+secret), jpegSegment(0xED, secret), jpegSegment(0xFE, secret),
		raw[2:], []byte(secret),
	}, nil)
}

func pngPhoto(t *testing.T, tiff []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, photo()); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	const afterIHDR = 8 + 25
	out := bytes.Clone(raw[:afterIHDR])
	out = appendChunk(out, "eXIf", tiff)
	out = appendChunk(out, "tEXt", []byte("Comment\x00"+secret))
	out = appendChunk(out, "iTXt", []byte("XML:com.adobe.xmp\x00\x00\x00\x00\x00"+secret))
	return append(append(out, raw[afterIHDR:]...), secret...)
}

func pixels(t *testing.T, b []byte) image.Image {
	t.Helper()
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return im
}

func TestStripMetadataKeepsPixelsAndOrientation(t *testing.T) {
	big, little := exifTIFF(binary.BigEndian, "MM\x00*", 6), exifTIFF(binary.LittleEndian, "II*\x00", 6)
	for name, in := range map[string][]byte{"jpeg big endian": jpegPhoto(t, big), "jpeg little endian": jpegPhoto(t, little), "png": pngPhoto(t, big)} {
		t.Run(name, func(t *testing.T) {
			out := StripMetadata(in)
			if bytes.Contains(out, []byte(secret)) {
				t.Error("metadata survived")
			}
			if !bytes.Contains(out, orientationTIFF(6)) {
				t.Error("orientation lost")
			}
			if !reflect.DeepEqual(pixels(t, out), pixels(t, in)) {
				t.Error("pixels changed")
			}
		})
	}
	if out := StripMetadata(jpegPhoto(t, big)); !bytes.Contains(out, []byte("ICC_PROFILE")) {
		t.Error("color profile lost")
	}
}

func TestStripMetadataToleratesMalformedInput(t *testing.T) {
	for _, in := range [][]byte{jpegPhoto(t, exifTIFF(binary.BigEndian, "MM\x00*", 6)), pngPhoto(t, exifTIFF(binary.BigEndian, "MM\x00*", 6))} {
		for n := range len(in) {
			StripMetadata(in[:n])
		}
		for n := range min(len(in), 400) {
			broken := bytes.Clone(in)
			broken[n] ^= 0xFF
			StripMetadata(broken)
		}
	}
	if pdf := []byte("%PDF-1.7"); !bytes.Equal(StripMetadata(pdf), pdf) {
		t.Error("other formats must stay unchanged")
	}
}
