package parsers

import (
	"testing"

	"github.com/ingridhq/zebrash/internal/elements"
	"github.com/ingridhq/zebrash/internal/printers"
)

func TestBarcodeQrParserMagnificationWithTrailingSpace(t *testing.T) {
	printer := printers.NewVirtualPrinter()

	// Real carrier labels separate commands with spaces: "^BQN,2,4 ^FD..."
	if _, err := NewBarcodeQrParser().Parse("^BQN,2,4 ", printer); err != nil {
		t.Fatal(err)
	}

	barcode, ok := printer.NextElementFieldElement.(*elements.BarcodeQr)
	if !ok {
		t.Fatalf("unexpected element %T", printer.NextElementFieldElement)
	}

	if barcode.Magnification != 4 {
		t.Errorf("magnification: got %d, want 4", barcode.Magnification)
	}
}
