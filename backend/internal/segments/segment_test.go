package segments

import (
	"testing"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/markdown"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
	"github.com/google/uuid"
)

// TestSorting tests the segment sorting
func TestSorting(t *testing.T) {
	t.Parallel()
	// Prpeare datas
	fontID := uuid.NewString()
	testSegment := markdown.NewSegment(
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
	segmentID := uuid.NewString()
	articleID := uuid.NewString()
	segmentList := SegmentList{}
	segment1, err := NewSegment(
		types.Markdown.GetID(),
		segmentID,
		articleID,
		1,
		testSegment,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment2, err := NewSegment(
		types.Markdown.GetID(),
		segmentID,
		articleID,
		0,
		testSegment,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment3, err := NewSegment(
		types.Markdown.GetID(),
		segmentID,
		articleID,
		3,
		testSegment,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment4, err := NewSegment(
		types.Markdown.GetID(),
		segmentID,
		articleID,
		2,
		testSegment,
	)
	if err != nil {
		t.Fatal(err)
	}
	segmentList = append(
		segmentList,
		segment1,
		segment2,
		segment3,
		segment4,
	)
	segmentList.Sort()
	for i := 0; i < segmentList.Len()-1; i++ {
		if segmentList[i].Sequence > segmentList[i+1].Sequence {
			t.Fatalf(
				"on segment %d to %d, the sequence before (%d) is larger than the sequence(%d) after, which is not allowed",
				i,
				i+1,
				segmentList[i].Sequence,
				segmentList[i+1].Sequence,
			)
		}
	}
}
