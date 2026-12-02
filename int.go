package delta

import (
	"encoding/json"
	"math"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

// Int tracks changes to a value since it has been loaded into memory
type Int struct {
	current  int
	original int
}

// NewInt returns an Int whose original and current values are both the given value
func NewInt(value int) Int {

	return Int{
		current:  value,
		original: value,
	}
}

/******************************************
 * Data Manipulation Methods
 ******************************************/

// Set updates the current value
func (v *Int) Set(value int) {
	v.current = value
}

// Clear sets the current value to zero, leaving the baseline as it was
func (v *Int) Clear() {
	v.current = 0
}

// Value returns the value as an int
func (v Int) Value() int {
	return v.current
}

// Int returns the value as an int
func (v Int) Int() int {
	return v.current
}

// Pointer returns a pointer to the current value
func (v *Int) Pointer() *int {
	return &v.current
}

// Original returns the value as it was when this Int was loaded
func (v Int) Original() int {

	// The baseline moves only at construction, unmarshal, and Reset, so this is the value
	// the database still holds -- which is what an update needs in order to address the row,
	// or to clean up whatever the old value pointed at.
	return v.original
}

// Reset makes the current value the baseline, for a caller that has just saved it
func (v *Int) Reset() {
	v.original = v.current
}

// NotChanged returns TRUE if the value has not changed since it was loaded
func (v Int) NotChanged() bool {
	return v.current == v.original
}

// IsChanged returns TRUE if the value has changed since it was loaded
func (v Int) IsChanged() bool {
	return v.current != v.original
}

// Transition returns the move this value has made since it was loaded, from its original
// value to its current one
func (v Int) Transition() Transition[int] {
	return NewTransition(v.original, v.current)
}

// IsZero returns TRUE if the current value is the zero value for this type
func (v Int) IsZero() bool {
	return v.current == 0
}

/******************************************
 * Schema Interfaces
 ******************************************/

// GetValue implements schema.ValueGetter and returns the current value
func (v Int) GetValue() any {
	return v.current
}

// SetValue implements schema.ValueSetter and updates the current value,
// leaving the original value unchanged.
func (v *Int) SetValue(value any) error {

	// RULE: An unsigned integer is read here, because rosetta reads every one of them as zero
	if unsigned, isUnsigned := unsignedValue(value); isUnsigned {
		v.current = clampUnsigned(unsigned)
		return nil
	}

	v.current = convert.Int(value)
	return nil
}

/******************************************
 * JSON Serialization
 ******************************************/

// MarshalJSON implements the json.Marshaler interface
// and serializes the current value as a JSON number
func (v Int) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.current)
}

// UnmarshalJSON implements the json.Unmarshaler interface
// and sets both the original and current values from a JSON number
func (v *Int) UnmarshalJSON(data []byte) error {

	const location = "delta.Int.UnmarshalJSON"

	// Decode into a zero value, so that a JSON null becomes zero
	decoded := 0

	if err := json.Unmarshal(data, &decoded); err != nil {

		// RULE: A whole number written as a float, such as 7.0 or 1e3, is still a whole number
		number := 0.0

		if json.Unmarshal(data, &number) != nil {
			return derp.Wrap(err, location, "Unable to unmarshal JSON data", data)
		}

		whole, isWhole := wholeNumber(number)

		if !isWhole {
			return derp.Wrap(err, location, "JSON number must be a whole number that an int can hold", data)
		}

		decoded = whole
	}

	v.original = decoded
	v.current = decoded
	return nil
}

/******************************************
 * BSON Serialization
 ******************************************/

// MarshalBSONValue implements the bson.ValueMarshaler interface
func (v Int) MarshalBSONValue() (bsontype.Type, []byte, error) {
	return bson.MarshalValue(v.current)
}

// UnmarshalBSONValue implements the bson.ValueUnmarshaler interface
func (v *Int) UnmarshalBSONValue(t bsontype.Type, data []byte) error {

	const location = "delta.Int.UnmarshalBSONValue"

	// RULE: A double is read here.  The driver checks only its upper bound, so it would turn a
	// double below the smallest int, or exactly one past the largest, into the nearest limit.
	if t == bson.TypeDouble {

		number, _, isDouble := bsoncore.ReadDouble(data)

		if !isDouble {
			return derp.Internal(location, "Unable to read BSON double", data)
		}

		whole, isWhole := wholeNumber(number)

		if !isWhole {
			return derp.Internal(location, "BSON double must be a whole number that an int can hold", number)
		}

		v.original = whole
		v.current = whole
		return nil
	}

	// Decode into a copy of the baseline, so that a failed decode changes neither value
	decoded := v.original

	if err := bson.UnmarshalValue(t, data, &decoded); err != nil {
		return derp.Wrap(err, location, "Unable to unmarshal BSON data", t, data)
	}

	v.original = decoded
	v.current = decoded
	return nil
}

/******************************************
 * Helpers
 ******************************************/

// wholeNumber returns a float as an int, and TRUE when the float is a whole number that an int
// can hold exactly.  NaN, an infinity, a fraction, and a value out of range all return FALSE.
func wholeNumber(number float64) (int, bool) {

	// RULE: This also refuses NaN and both infinities, which no Trunc equals
	if number != math.Trunc(number) || math.IsInf(number, 0) {
		return 0, false
	}

	// The smallest int is a power of two, so it converts exactly, and its negation is the first
	// float past the largest int
	lowest := float64(math.MinInt)

	if (number < lowest) || (number >= -lowest) {
		return 0, false
	}

	return int(number), true
}

// unsignedValue returns the value as a uint64, and TRUE when the value is an unsigned integer
func unsignedValue(value any) (uint64, bool) {

	switch typed := value.(type) {

	case uint:
		return uint64(typed), true

	case uint8:
		return uint64(typed), true

	case uint16:
		return uint64(typed), true

	case uint32:
		return uint64(typed), true

	case uint64:
		return typed, true
	}

	return 0, false
}

// clampUnsigned returns an unsigned integer as an int, or the largest int when it is too large,
// as rosetta does for a signed integer that is out of range
func clampUnsigned(value uint64) int {

	if value > uint64(math.MaxInt) {
		return math.MaxInt
	}

	return int(value) // #nosec G115 -- the value was just checked against the largest int
}
