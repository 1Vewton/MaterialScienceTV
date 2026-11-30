package segments

import (
	"context"
	"fmt"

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
) (*SegmentData, error) {
	return &SegmentData{
		SegmentType:       segmentType,
		SegmentID:         id,
		ArticleBelongedID: articleID,
		Sequence:          sequence,
	}, nil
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
