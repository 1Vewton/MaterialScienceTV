package markdown

import (
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
)

// Segment defines the segment data
//
//go:generate go tool msgp
type Segment struct {
	Content         string
	BackgroundColor *color.Code
	FontColor       *color.Code
	FontID          string
}

// NewSegment creates new markdown segment
func NewSegment(
	content string,
	fontID string,
	fontColor *color.Code,
	backgroundColor *color.Code,
) *Segment {
	return &Segment{
		Content:         content,
		FontID:          fontID,
		FontColor:       fontColor,
		BackgroundColor: backgroundColor,
	}
}

// FromBytes converts bytes data to segment
func FromBytes(
	bytesData []byte,
) (*Segment, error) {
	return nil, nil
}
