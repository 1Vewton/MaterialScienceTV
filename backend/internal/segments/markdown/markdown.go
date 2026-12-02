package markdown

import (
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
)

// Segment defines the segment data
type Segment struct {
	Content         string
	BackgroundColor *color.Code
	FontColor       *color.Code
}
