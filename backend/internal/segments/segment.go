package segments

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/form"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/markdown"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
	"gorm.io/gorm"
)

// SegmentData defines one signle segment
type SegmentData struct {
	SegmentID         string `gorm:"primaryKey"`
	ArticleBelongedID string
	SegmentType       types.SegmentType
	Sequence          int
	// data stored in MsgPack format
	Data []byte
}

// NewSegment creates new segment
func NewSegment(
	segmentType types.SegmentType,
	id string,
	articleID string,
	sequence int,
	segmentData form.SegmentInterface,
) (*SegmentData, error) {
	converted, err := segmentData.ToBytes()
	if err != nil {
		return nil, err
	}
	return &SegmentData{
		SegmentType:       segmentType,
		SegmentID:         id,
		ArticleBelongedID: articleID,
		Sequence:          sequence,
		Data:              converted,
	}, nil
}

// GetContent converts segment data to the byte content it has
func (s *SegmentData) GetContent() (form.SegmentInterface, error) {
	if s.Data == nil {
		return nil, errors.New(
			"expected the content fetched not to be nil",
		)
	}
	switch s.SegmentType {
	case types.Markdown:
		return markdown.FromBytes(
			s.Data,
		)
	default:
		return nil, fmt.Errorf(
			"segment type %d does not exists",
			s.SegmentType,
		)
	}
}

// AddSegment adds new segment
func AddSegment(
	ctx context.Context,
	db *gorm.DB,
	newSegment *SegmentData,
) error {
	sequenceOccupied, err := SequenceOccupied(
		ctx,
		db,
		newSegment.ArticleBelongedID,
		newSegment.Sequence,
	)
	if err != nil {
		return err
	}
	if sequenceOccupied {
		return fmt.Errorf(
			"sequence %d is already occupied",
			newSegment.Sequence,
		)
	}
	err = gorm.G[SegmentData](db).Create(
		ctx,
		newSegment,
	)
	return err
}

// GetSegment gets the segment by id
func GetSegment(
	ctx context.Context,
	db *gorm.DB,
	segmentID string,
	articleID string,
) (*SegmentData, error) {
	return gorm.G[*SegmentData](db).Where(
		&SegmentData{
			ArticleBelongedID: articleID,
			SegmentID:         segmentID,
		},
	).First(ctx)
}

// SegmentExists checks if segment exists
func SegmentExists(
	ctx context.Context,
	db *gorm.DB,
	segmentID string,
) (bool, error) {
	segments, err := gorm.G[*SegmentData](db).Where(
		&SegmentData{
			SegmentID: segmentID,
		},
	).Find(ctx)
	if err != nil {
		return false, err
	}
	if len(segments) > 0 {
		return true, nil
	}
	return false, nil
}

// SequenceOccupied checks if certain sequence is occupied
func SequenceOccupied(
	ctx context.Context,
	db *gorm.DB,
	articleID string,
	sequence int,
) (bool, error) {
	segments, err := gorm.G[*SegmentData](db).Where(
		&SegmentData{
			ArticleBelongedID: articleID,
			Sequence:          sequence,
		},
	).Find(ctx)
	if err != nil {
		return false, err
	}
	if len(segments) > 0 {
		return true, nil
	}
	return false, nil
}

// SegmentList defines the list of segment
type SegmentList []*SegmentData

// Len gets the length of segment list
func (l SegmentList) Len() int {
	return len(l)
}

// Less checks if the sequence for idx i is smaller than idx j
func (l SegmentList) Less(i, j int) bool {
	return l[i].Sequence < l[j].Sequence
}

// Swap swaps i and jth element
func (l SegmentList) Swap(i, j int) {
	l[i], l[j] = l[j], l[i]
}

// Sort sorts the sequences
func (l SegmentList) Sort() {
	sort.Sort(l)
}
