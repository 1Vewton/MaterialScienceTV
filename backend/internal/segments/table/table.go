package table

import (
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
)

// PropertyType defines the type for property
type PropertyType string

const (
	// ContinuousFloatData defines continuous float64 data
	ContinuousFloatData PropertyType = "Float"
	// DiscreteIntegerData defines discrete integer data
	DiscreteIntegerData PropertyType = "Int"
	// CategoricalStringData defines categorical string data
	CategoricalStringData PropertyType = "String"
)

// Column defines the column for a property
type Column struct {
	Type      PropertyType
	Unit      string
	Name      string
	FontID    string
	FontColor *color.Code
	Optional  bool
}

// NewColumn creates new column
func NewColumn(
	name string,
) *Column {
	return &Column{
		Name: name,
	}
}

// Segment defines the segment
type Segment struct {
	Headers         []*Column
	TableData       map[string][]any
	BackgroundColor *color.Code
	EdgeColor       *color.Code
}
