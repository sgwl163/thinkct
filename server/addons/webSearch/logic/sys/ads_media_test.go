package sys

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func TestAdImageDimensions(t *testing.T) {
	for _, size := range []int{1, 32} {
		var data bytes.Buffer
		if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, size, size))); err != nil {
			t.Fatal(err)
		}
		_, mime, err := checkedAdImage(data.Bytes())
		if size == 1 && err == nil || size == 32 && (err != nil || mime != "image/png") {
			t.Fatalf("size=%d mime=%q err=%v", size, mime, err)
		}
	}
	if _, _, err := checkedAdImage([]byte("<svg/>")); err == nil {
		t.Fatal("unexpected SVG acceptance")
	}
}
