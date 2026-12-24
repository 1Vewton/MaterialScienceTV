package articles

import (
	"context"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/repr/display"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"

	"gorm.io/gorm"
)

// Article defines a collection of sets
type Article struct {
	ArticleID     string `gorm:"primaryKey"`
	ArticleName   string
	DisplayMethod display.Method
	Segments      []*segments.SegmentData `gorm:"foreignKey:ArticleBelongedID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;"`
	MasterID      string
	User          *user.User `gorm:"foreignkey:MasterID;references:UserID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE;"`
}

// NewArticle creates new article
func NewArticle(
	articleID string,
	masterID string,
	articleName string,
) *Article {
	return &Article{
		MasterID:    masterID,
		ArticleID:   articleID,
		ArticleName: articleName,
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
	if len(articles) > 0 {
		return true, nil
	}
	return false, nil
}

// DeleteArticle deletes article
func DeleteArticle(
	ctx context.Context,
	db *gorm.DB,
	articleID string,
	userID string,
) error {
	_, err := gorm.G[*Article](db).Where(
		&Article{
			ArticleID: articleID,
			MasterID:  userID,
		},
	).Delete(ctx)
	return err
}

// SetArticleName sets name for the article
func SetArticleName(
	ctx context.Context,
	db *gorm.DB,
	id string,
	name string,
) error {
	_, err := gorm.G[*Article](db).Where(
		&Article{
			ArticleID: id,
		},
	).Update(
		ctx,
		"ArticleName",
		name,
	)
	return err
}

// GetArticle gets the article
func GetArticle(
	ctx context.Context,
	db *gorm.DB,
	id string,
	userID string,
) (*Article, error) {
	return gorm.G[*Article](db).Where(
		&Article{
			ArticleID: id,
			MasterID:  userID,
		},
	).First(ctx)
}

// GetSegmentsWithArticleID gets the segments with article id
func GetSegmentsWithArticleID(
	ctx context.Context,
	db *gorm.DB,
	articleID string,
) (segments.SegmentList, error) {
	return gorm.G[*segments.SegmentData](db).Where(
		&segments.SegmentData{
			ArticleBelongedID: articleID,
		},
	).Find(ctx)
}
