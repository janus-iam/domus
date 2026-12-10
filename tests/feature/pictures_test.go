package feature_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"testing"

	"app/services"
)

func TestResizeJPEGProduces256SquareJPEG(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 500, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 500; x++ {
			source.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, nil); err != nil {
		t.Fatal(err)
	}

	resized, err := services.ResizeJPEG(encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(resized))
	if err != nil {
		t.Fatal(err)
	}
	if config.Width != 256 || config.Height != 256 || format != "jpeg" {
		t.Fatalf("got %dx%d %s, want 256x256 jpeg", config.Width, config.Height, format)
	}
	if contentType := http.DetectContentType(resized); contentType != "image/jpeg" {
		t.Fatalf("got content type %q, want image/jpeg", contentType)
	}
}

func TestPicturePublicURLUsesBucketAndVersion(t *testing.T) {
	pictures := services.NewPictures("https://objects.example.test", "avatars", "", "", "")
	if got, want := pictures.PublicURL("42.jpg?v=123"), "https://objects.example.test/avatars/42.jpg?v=123"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
