package display

// Method defines method for displaying
type Method string

const (
	// Document shows it from top to down as traditional document
	Document Method = "document"
	// Powerpoint shows the segments from left to right
	Powerpoint Method = "powerpoint"
)
