package code128

import "testing"

func TestEncodeNoModeSwitchToSubsetC(t *testing.T) {
	// >: starts subset B, >5 switches to subset C for the remaining digit pairs.
	img, text, err := EncodeNoMode(">:01301>5212002", 10, 1)
	if err != nil {
		t.Fatal(err)
	}

	if text != "01301212002" {
		t.Errorf("human readable: got %q, want %q", text, "01301212002")
	}

	// start + 5 subset B chars + CODE C + 3 digit pairs + check digit = 11 symbols * 11 modules, plus 13-module stop
	if got, want := img.Bounds().Dx(), 11*11+13; got != want {
		t.Errorf("width: got %d modules, want %d", got, want)
	}
}
