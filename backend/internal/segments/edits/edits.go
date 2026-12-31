package edits

import (
	"github.com/1Vewton/MaterialScienceTV/backend/internal/segments/types"
)

// Operation defines edit operations allowed on segments
type Operation struct {
	ID                    int
	Name                  string
	Explanation           string
	AvailableSegmentTypes []int
}

// DefineOperation defines operation
func DefineOperation(
	id int,
	name string,
	explanation string,
	availableSegmentTypes []int,
) *Operation {
	return &Operation{
		ID:                    id,
		Name:                  name,
		Explanation:           explanation,
		AvailableSegmentTypes: availableSegmentTypes,
	}
}

// OperationsList defines list of operation
type OperationsList []*Operation

// NewOperationList creates new operation list
func NewOperationList() OperationsList {
	return []*Operation{}
}

// DefineOperation defines one operation in operation list
func (ol OperationsList) DefineOperation(
	name string,
	explanation string,
	availableSegmentTypes []int,
) *Operation {
	id := len(ol)
	newOperation := DefineOperation(
		id,
		name,
		explanation,
		availableSegmentTypes,
	)
	ol = append(ol, newOperation)
	return newOperation
}

// GetOperationWithID gets operation with id
func (ol OperationsList) GetOperationWithID(
	id int,
) *Operation {
	return ol[id]
}

// IsOperationSupportedOnSegmentType checks if certain operation is supported on this segment type
func (ol OperationsList) IsOperationSupportedOnSegmentType(
	id int,
	typeID int,
) bool {
	operationFetched := ol.GetOperationWithID(
		id,
	)
	for _, typeIDForOperation := range operationFetched.AvailableSegmentTypes {
		if typeIDForOperation == typeID {
			return true
		}
	}
	return false
}

// PublicOperationsList defines the public available operation
var PublicOperationsList = NewOperationList()

// EditText defines the operation that will edit the text
var EditText = PublicOperationsList.DefineOperation(
	"EditText",
	"Edit the text in segment text",
	[]int{
		types.Markdown.GetID(),
	},
)
