package markdown

import (
	"testing"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/form"
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
	"github.com/google/uuid"
)

// TestImplementation tests the implementation of markdown to segment interface
func TestImplementation(t *testing.T) {
	t.Parallel()
	fontID := uuid.NewString()
	var testSegment any = NewSegment(
		"114514",
		fontID,
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
	)
	_, ok := testSegment.(form.SegmentInterface)
	if !ok {
		t.Fatal(
			"markdown segment does not implements segment interface",
		)
	}
}

// TestBytesOperation tests the operation for converting bytes
func TestBytesOperation(t *testing.T) {
	t.Parallel()
	fontID := uuid.NewString()
	testSegment := NewSegment(
		"114514",
		fontID,
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
	)
	segmentBytes, err := testSegment.ToBytes()
	if err != nil {
		t.Fatal(err)
	}
	convertedData, err := FromBytes(
		segmentBytes,
	)
	if err != nil {
		t.Fatal(err)
	}
	isConvertedDataSame := convertedData.Equals(
		testSegment,
	)
	if !isConvertedDataSame {
		t.Fatal(
			"the converted data is not the same as the original data",
		)
	}
}
