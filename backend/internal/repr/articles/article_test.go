package articles

import (
	"os"
	"testing"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/database"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/database/databasetype"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/fonts"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/markdown"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"
	"github.com/1Vewton/MaterialScienceTV/backend/pkg/color"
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
		&Article{},
		&user.User{},
		&segments.SegmentData{},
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
		"a1",
	)
	err = AddArticleToDatabase(
		ctx,
		db,
		newArticle,
	)
	if err != nil {
		t.Fatal(err)
	}
	isArticleExists, err := ArticleExists(
		ctx,
		db,
		articleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !isArticleExists {
		t.Fatalf(
			"article with id %s does not exist",
			articleID,
		)
	}
	// Initialize segments
	fontID := uuid.NewString()
	testSegment := markdown.NewSegment(
		"114514",
		fontID,
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
	)
	segment1ID := uuid.NewString()
	segment1, err := segments.NewSegment(
		types.Markdown.GetID(),
		segment1ID,
		articleID,
		0,
		testSegment,
	)
	err = segments.AddSegment(
		ctx,
		db,
		segment1,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment2ID := uuid.NewString()
	segment2, err := segments.NewSegment(
		types.Markdown.GetID(),
		segment2ID,
		articleID,
		1,
		testSegment,
	)
	err = segments.AddSegment(
		ctx,
		db,
		segment2,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment1Exists, err := segments.SegmentExists(
		ctx,
		db,
		segment1ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !segment1Exists {
		t.Fatalf(
			"expected segment 1 with id %s exists",
			segment1ID,
		)
	}
	segment2Exists, err := segments.SegmentExists(
		ctx,
		db,
		segment2ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !segment2Exists {
		t.Fatalf(
			"expected segment 1 with id %s exists",
			segment2ID,
		)
	}
	// Get the two segments with article id
	segments, err := GetSegmentsWithArticleID(
		ctx,
		db,
		articleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(segments) != 2 {
		t.Fatalf(
			"expected length of segments for article %s to be %d, got %d",
			articleID,
			2,
			len(segments),
		)
	}
	const newArticleName string = "New Article"
	err = SetArticleName(
		ctx,
		db,
		articleID,
		newArticleName,
	)
	if err != nil {
		t.Fatal(err)
	}
	articleData, err := GetArticle(
		ctx,
		db,
		articleID,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if articleData.ArticleName != newArticleName {
		t.Fatalf(
			"expected %s, got %s",
			newArticleName,
			articleData.ArticleName,
		)
	}
}

// TestDeletion tests the deletion for data
func TestDeletetion(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	// Initialize datas
	articleID := uuid.NewString()
	db, err := database.InitDataBase(
		databasetype.Sqlite,
		":memory:?_pragma=foreign_keys(1)",
		&segments.SegmentData{},
		&Article{},
		&user.User{},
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
		"a2",
	)
	err = AddArticleToDatabase(
		ctx,
		db,
		newArticle,
	)
	if err != nil {
		t.Fatal(err)
	}
	isArticleExists, err := ArticleExists(
		ctx,
		db,
		articleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !isArticleExists {
		t.Fatalf(
			"article with id %s does not exist",
			articleID,
		)
	}
	// Initialize segments
	fontID := uuid.NewString()
	testSegment := markdown.NewSegment(
		"114514",
		fontID,
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
		color.NewColorCode(
			1.0,
			1.0,
			1, 0,
		),
	)
	segment1ID := uuid.NewString()
	segment1, err := segments.NewSegment(
		types.Markdown.GetID(),
		segment1ID,
		articleID,
		0,
		testSegment,
	)
	err = segments.AddSegment(
		ctx,
		db,
		segment1,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment2ID := uuid.NewString()
	segment2, err := segments.NewSegment(
		types.Markdown.GetID(),
		segment2ID,
		articleID,
		1,
		testSegment,
	)
	err = segments.AddSegment(
		ctx,
		db,
		segment2,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment1Exists, err := segments.SegmentExists(
		ctx,
		db,
		segment1ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !segment1Exists {
		t.Fatalf(
			"expected segment 1 with id %s exists",
			segment1ID,
		)
	}
	segment2Exists, err := segments.SegmentExists(
		ctx,
		db,
		segment2ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !segment2Exists {
		t.Fatalf(
			"expected segment 1 with id %s exists",
			segment2ID,
		)
	}
	// DeleteArticle to see whether the article is deleted
	err = DeleteArticle(
		ctx,
		db,
		articleID,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	segment1ExistsAfterArticleDeleted, err := segments.SegmentExists(
		ctx,
		db,
		segment1ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if segment1ExistsAfterArticleDeleted {
		t.Fatalf(
			"expected segment %s get deleted with article %s",
			articleID,
			segment1ID,
		)
	}
	segment2ExistsAfterArticleDeleted, err := segments.SegmentExists(
		ctx,
		db,
		segment2ID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if segment2ExistsAfterArticleDeleted {
		t.Fatalf(
			"expected segment %s get deleted with article %s",
			articleID,
			segment2ID,
		)
	}
	err = AddArticleToDatabase(
		ctx,
		db,
		newArticle,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Delee user to see whether article is deleted
	err = user.DeleteUser(
		ctx,
		db,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	hasUser, err := user.HasUser(
		ctx,
		db,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if hasUser {
		t.Fatalf(
			"expected user with id %s to get deleted",
			userID,
		)
	}
	hasArticle, err := ArticleExists(
		ctx,
		db,
		articleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if hasArticle {
		t.Fatalf(
			"expected article with id %s to get deleted",
			articleID,
		)
	}
}

// TestSegmentMarshalAndUnmarshal of datas
func TestSegmentMarshalAndUnmarshal(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	// Connect to database
	db, err := database.InitDataBase(
		databasetype.Sqlite,
		":memory:?_pragma=foreign_keys(1)",
		&user.User{},
		&segments.SegmentData{},
		&Article{},
		&fonts.Font{},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Prepare datas
	const testFontPath string = "./testdata/Romance Delighter.ttf"
	expectedContent := `
原神牛逼
	`
	fontID := uuid.NewString()
	userID := uuid.NewString()
	segmentID := uuid.NewString()
	articleID := uuid.NewString()
	newUser, err := user.NewUser(
		"test",
		"User@114514",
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
	blackColor := color.NewColorCode(
		1.0,
		1.0,
		1.0,
		1.0,
	)
	whiteColor := color.NewColorCode(
		0.0,
		0.0,
		0.0,
		1.0,
	)
	fontData, err := os.ReadFile(
		testFontPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	fontDataCreated := fonts.NewFontData(
		fontID,
		"test",
		userID,
		fontData,
		false,
	)
	fonts.CreateFont(
		ctx,
		db,
		fontDataCreated,
	)
	newArticle := NewArticle(
		articleID,
		userID,
		"test article",
	)
	err = AddArticleToDatabase(
		ctx,
		db,
		newArticle,
	)
	if err != nil {
		t.Fatal(err)
	}
	// Creating segment
	newSegment := markdown.NewSegment(
		expectedContent,
		fontID,
		blackColor,
		whiteColor,
	)
	newSegmentAdded, err := segments.NewSegment(
		types.Markdown.GetID(),
		segmentID,
		articleID,
		0,
		newSegment,
	)
	if err != nil {
		t.Fatal(err)
	}
	contentFetched, err := newSegmentAdded.GetContent()
	if err != nil {
		t.Fatal(err)
	}
	contentFetchedToMarkdown, ok := contentFetched.(*markdown.Segment)
	if !ok {
		t.Fatal(
			"the data should be markdown segment",
		)
	}
	if contentFetchedToMarkdown.Content != expectedContent {
		t.Fatalf(
			"expected %s, got %s",
			expectedContent,
			contentFetchedToMarkdown.Content,
		)
	}
	err = segments.AddSegment(
		ctx,
		db,
		newSegmentAdded,
	)
	if err != nil {
		t.Fatal(err)
	}
	segmentID2 := uuid.NewString()
	newSegment2 := markdown.NewSegment(
		expectedContent,
		fontID,
		blackColor,
		whiteColor,
	)
	newSegmentAdded2, err := segments.NewSegment(
		types.Markdown.GetID(),
		segmentID2,
		articleID,
		1,
		newSegment2,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = segments.AddSegment(
		ctx,
		db,
		newSegmentAdded2,
	)
	if err != nil {
		t.Fatal(err)
	}
	expectedSegmentCount := 2
	// GetSegments
	fetchedSegments, err := GetSegmentsWithArticleID(
		ctx,
		db,
		articleID,
	)
	if err != nil {
		t.Fatal(err)
	}
	lengthOfFetchedSegments := fetchedSegments.Len()
	if lengthOfFetchedSegments != expectedSegmentCount {
		t.Fatalf(
			"expected the length of segments fetched to be %d, got %d",
			lengthOfFetchedSegments,
			expectedSegmentCount,
		)
	}
}
