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
	newSegment := &Segment{}
	_, err := newSegment.UnmarshalMsg(
		bytesData,
	)
	return newSegment, err
}

// ToBytes converts segment to bytes data
func (segment *Segment) ToBytes() ([]byte, error) {
	return segment.MarshalMsg(nil)
}

// Equals checks if two markdown segments are equal
func (segment *Segment) Equals(
	another *Segment,
) bool {
	if segment == nil || another == nil {
		if segment == nil && another == nil {
			return true
		}
		return false
	}
	return another.BackgroundColor.Equals(segment.BackgroundColor) &&
		another.FontColor.Equals(segment.BackgroundColor) &&
		segment.Content == another.Content &&
		segment.FontID == another.FontID
}
