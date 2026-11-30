package segments

import (
	"context"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"

	"gorm.io/gorm"
)

// Article defines a collection of sets
type Article struct {
	ArticleID string         `gorm:"primaryKey"`
	Segments  []*SegmentData `gorm:"foreignKey:ArticleBelongedID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;"`
	MasterID  string
	User      *user.User `gorm:"foreignkey:MasterID;references:UserID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;"`
}

// NewArticle creates new article
func NewArticle(
	articleID string,
	masterID string,
) *Article {
	return &Article{
		MasterID:  masterID,
		ArticleID: articleID,
	}
}

// AddArticleToDatabase adds new article to database
func AddArticleToDatabase(
	ctx context.Context,
	db *gorm.DB,
	newArticle *Article,
) error {
	err := gorm.G[Article](db).Create(
		ctx,
		newArticle,
	)
	return err
}

// ArticleExists checks if certain article exists
func ArticleExists(
	ctx context.Context,
	db *gorm.DB,
	articleID string,
) (bool, error) {
	articles, err := gorm.G[Article](db).Where(
		&Article{
			ArticleID: articleID,
		},
	).Find(ctx)
	if err != nil {
		return false, err
	}
	if len(articles) >= 0 {
		return true, nil
	}
	return false, nil
}
