package languages

// Type defines type of language for a text
type Type string

const (
	// English defines type of language en
	English Type = "en"
	// Chinese defines type of language zh
	Chinese Type = "ch"
)

// GetAllTypes gets all available types
func GetAllTypes() []Type {
	return []Type{
		English,
		Chinese,
	}
}
