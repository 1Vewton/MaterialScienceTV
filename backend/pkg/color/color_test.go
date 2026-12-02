package color

import (
	"testing"
)

// TestColorCode tests functions related to color code
func TestColorCode(t *testing.T) {
	t.Parallel()
	newColorCode := NewColorCode(
		0.5,
		0.5,
		0.5,
		0.5,
	)
	marshalledData, err := newColorCode.ToBytes()
	if err != nil {
		t.Fatal(err)
	}
	reloadedColor, err := FromBytes(
		marshalledData,
	)
	if err != nil {
		t.Fatal(err)
	}
	isReloadedColorEquals := reloadedColor.Equals(
		newColorCode,
	)
	if !isReloadedColorEquals {
		t.Fatal(
			"the data is not consistent after reloaded",
		)
	}
}
