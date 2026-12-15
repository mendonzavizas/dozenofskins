package skin

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestDecodeTLauncherHD(t *testing.T) {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1024, 512)))
	s, err := Decode(buf.Bytes(), false)
	if err != nil {
		t.Fatal(err)
	}
	if s.K != 16 || !s.Legacy() {
		t.Fatalf("K=%d legacy=%v", s.K, s.Legacy())
	}
}
