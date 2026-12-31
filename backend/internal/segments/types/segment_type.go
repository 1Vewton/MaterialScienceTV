package types

// SegmentType defines type of the segment
type SegmentType struct {
	ID          int
	Name        string
	Description string
}

// DefineSegmentType defines a segment type
func DefineSegmentType(
	id int,
	name string,
	description string,
) *SegmentType {
	return &SegmentType{
		ID:          id,
		Name:        name,
		Description: description,
	}
}

// GetID gets the id for segment
func (t *SegmentType) GetID() int {
	return t.ID
}

// Markdown defines the markdown type
var Markdown = DefineSegmentType(
	0,
	"Markdown",
	"pure text segment that implements markdown type",
)

// Table defines the type table
var Table = DefineSegmentType(
	1,
	"Table",
	"a segment that can present datas",
)

// GetAllSegmentTypes gets all the available segment types
func GetAllSegmentTypes() []*SegmentType {
	return []*SegmentType{
		Markdown,
		Table,
	}
}
