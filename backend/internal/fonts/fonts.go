package fonts

import (
	"context"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"
	"gorm.io/gorm"
)

// Font defines the data for font
type Font struct {
	FontID   string `gorm:"primaryKey"`
	FontName string
	MasterID string
	FontData []byte
	IsPublic bool
	User     *user.User `gorm:"foreignkey:MasterID;references:UserID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;"`
}

// NewFontData creates new font data
func NewFontData(
	fontID string,
	fontName string,
	masterID string,
	fontData []byte,
	isPublic bool,
) *Font {
	return &Font{
		FontID:   fontID,
		FontName: fontName,
		MasterID: masterID,
		FontData: fontData,
		IsPublic: isPublic,
	}
}

// CreateFont creates a font data in database
func CreateFont(
	ctx context.Context,
	db *gorm.DB,
	fontData *Font,
) error {
	err := gorm.G[Font](db).Create(
		ctx,
		fontData,
	)
	return err
}

// FontExists checks if font of certain userID exists
func FontExists(
	ctx context.Context,
	db *gorm.DB,
	fontID string,
) (bool, error) {
	datas, err := gorm.G[*Font](db).Where(
		&Font{
			FontID: fontID,
		},
	).Find(ctx)
	if err != nil {
		return false, err
	}
	if len(datas) > 0 {
		return true, nil
	}
	return false, nil
}

// DeleteFont deletes font
func DeleteFont(
	ctx context.Context,
	db *gorm.DB,
	fontID string,
) error {
	_, err := gorm.G[*Font](db).Where(
		&Font{
			FontID: fontID,
		},
	).Delete(ctx)
	return err
}
