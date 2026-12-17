package fonts

import (
	"os"
	"testing"

	"github.com/1Vewton/MaterialScienceTV/backend/internal/database"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/database/databasetype"
	"github.com/1Vewton/MaterialScienceTV/backend/internal/user"
	"github.com/google/uuid"
)

// TestFontCRUD tests the CRUD for phonts
func TestFontCRUD(t *testing.T) {
	t.Parallel()
	const testDataPath string = "testdata/Romance Delighter.ttf"
	ctx := t.Context()
	// Connect to database
	db, err := database.InitDataBase(
		databasetype.Sqlite,
		":memory:?_pragma=foreign_keys(1)",
		&user.User{},
		&Font{},
	)
	if err != nil {
		t.Fatal(err)
	}
	// Prepare datas
	fontData, err := os.ReadFile(
		testDataPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	fontID := uuid.NewString()
	userID := uuid.NewString()
	newUser, err := user.NewUser(
		"testUser",
		"abc114514",
		"114@acceed.com",
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	newFontData := NewFontData(
		fontID,
		"test",
		userID,
		fontData,
		true,
	)
	// Add datas to database
	err = user.AddUser(
		ctx,
		db,
		newUser,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = CreateFont(
		ctx,
		db,
		newFontData,
	)
	if err != nil {
		t.Fatal(err)
	}
	fontExists, err := FontExists(
		ctx,
		db,
		fontID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !fontExists {
		t.Fatalf(
			"expected font with id %s to exists",
			fontID,
		)
	}
	err = DeleteFont(
		ctx,
		db,
		fontID,
	)
	if err != nil {
		t.Fatal(err)
	}
	fontExistsAfterDeletion, err := FontExists(
		ctx,
		db,
		fontID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if fontExistsAfterDeletion {
		t.Fatalf(
			"expected font with id %s to get removed after deleted",
			fontID,
		)
	}
	newFontData2 := NewFontData(
		fontID,
		"test",
		userID,
		fontData,
		true,
	)
	err = CreateFont(
		ctx,
		db,
		newFontData2,
	)
	if err != nil {
		t.Fatal(err)
	}
	err = user.DeleteUser(
		ctx,
		db,
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	fontExistsAfterUserDeletion, err := FontExists(
		ctx,
		db,
		fontID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if fontExistsAfterUserDeletion {
		t.Fatalf(
			"expected font %s not to exists after deletion",
			fontID,
		)
	}
}
