package segments

import (
	"context"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
	"gorm.io/gorm"
)

// SegmentData defines one signle segment
type SegmentData struct {
	SegmentID         string `gorm:"primaryKey"`
	ArticleBelongedID string
	SegmentType       types.SegmentType
	// data stored in MsgPack format
	Data []byte
}

// NewSegment creates new segment
func NewSegment(
	segmentType types.SegmentType,
	id string,
	articleID string,
) (*SegmentData, error) {
	return &SegmentData{
		SegmentType:       segmentType,
		SegmentID:         id,
		ArticleBelongedID: articleID,
	}, nil
}

// AddSegment adds new segment
func AddSegment(
	ctx context.Context,
	db *gorm.DB,
	newSegment *SegmentData,
) error {
	err := gorm.G[SegmentData](db).Create(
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
