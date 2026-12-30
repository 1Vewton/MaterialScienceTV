package table

import (
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
)

// PropertyType defines the type for property
type PropertyType string

const (
	// ContinuousFloatData defines continuous float64 data
	ContinuousFloatData PropertyType = "ContFloat"
	// DiscreteIntegerData defines discrete integer data
	DiscreteIntegerData PropertyType = "Discrete"
)

// Column defines the column for a property
type Column struct {
	Type      PropertyType
	Unit      string
	Name      string
	FontID    string
	FontColor *color.Code
}

// Segment defines the segment
type Segment struct {
	Headers         []*Column
	TableData       map[string][]any
	BackgroundColor *color.Code
	EdgeColor       *color.Code
}
