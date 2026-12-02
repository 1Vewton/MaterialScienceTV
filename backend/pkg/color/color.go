package color

// Code defines the color code
//go:generate go tool msgp
type Code struct {
	Red   float64
	Green float64
	Blue  float64
	Alpha float64
}

// NewColorCode creates new color code
func NewColorCode(
	red float64,
	green float64,
	blue float64,
	alpha float64,
) *Code {
	return &Code{
		Red:   min(max(red, 0.0), 1.0),
		Green: min(max(green, 0.0), 1.0),
		Blue:  min(max(blue, 0.0), 1.0),
		Alpha: min(max(alpha, 0.0), 1.0),
	}
}

// FromBytes creates color code form bytes
func FromBytes(
	bytesData []byte,
) (*Code, error) {
	result := &Code{}
	_, err := result.UnmarshalMsg(
		bytesData,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Equals tests if two datas are equal
func (code *Code) Equals(
	another *Code,
) bool {
	return code.Alpha == another.Alpha &&
		code.Blue == another.Blue &&
		code.Red == another.Red &&
		code.Green == another.Green
}

// ToBytes converts data to bytes
func (code *Code) ToBytes() ([]byte, error) {
	return code.MarshalMsg(nil)
}
