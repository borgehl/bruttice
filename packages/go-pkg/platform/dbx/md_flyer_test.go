package dbx

import (
	"errors"
	"testing"
)

func TestNewFlyer(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nrest")

	flyer, err := newFlyer(png)
	if err != nil {
		t.Fatal(err)
	}
	if flyer.ImageType != "image/png" || len(flyer.Hash) != 64 {
		t.Errorf("flyer = %q %q", flyer.ImageType, flyer.Hash)
	}

	for name, image := range map[string][]byte{
		"svg":     []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
		"text":    []byte("hello"),
		"too big": append(png, make([]byte, MaxFlyerImage)...),
	} {
		var configErr *ConfigError
		if _, err := newFlyer(image); !errors.As(err, &configErr) || configErr.Kind != ConfigInvalid {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
