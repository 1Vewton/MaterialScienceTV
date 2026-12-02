package form

// SegmentInterface defines the interface for a segment
type SegmentInterface interface {
	ToBytes() ([]byte, error)
}
