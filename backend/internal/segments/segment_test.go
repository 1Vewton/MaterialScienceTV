package segments

import (
	"testing"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/database"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/database/databasetype"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"
	"github.com/google/uuid"
)

// TestSegmentAndArticlesCRUD tests the CRUD for segments and articles
func TestSegmentAndArticlesCRUD(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	// Initialize datas
	articleID := uuid.NewString()
	db, err := database.InitDataBase(
		databasetype.Sqlite,
		":memory:?_pragma=foreign_keys(1)",
		&user.User{},
		&Article{},
		&SegmentData{},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Initialize user
	userID := uuid.NewString()
	newUser, err := user.NewUser(
		"test",
		"test",
		"114514@gmail.com",
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = user.AddUser(
		ctx,
		db,
		newUser,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Initialize articles
	newArticle := NewArticle(
		articleID,
		userID,
	)
	err = AddArticleToDatabase(
		ctx,
		db,
		newArticle,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Initialize segments
	segment1ID := uuid.NewString()
	segment1, err := NewSegment(
		types.Markdown,
		segment1ID,
		articleID,
	)
	err = AddSegment(
		ctx,
		db,
		segment1,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment2ID := uuid.NewString()
	segment2, err := NewSegment(
		types.Markdown,
		segment2ID,
		articleID,
	)
	err = AddSegment(
		ctx,
		db,
		segment2,
	)
	if err != nil {
		t.Fatal(err)
	}
}
