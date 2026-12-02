package delta

import (
	"encoding/json"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/convert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
)

// Bool tracks changes to a value since it has been loaded into memory
type Bool struct {
	current  bool
	original bool
}

// NewBool returns a Bool whose original and current values are both the given value
func NewBool(value bool) Bool {

	return Bool{
		current:  value,
		original: value,
	}
}

/******************************************
 * Data Manipulation Methods
 ******************************************/

// Set updates the current value
func (v *Bool) Set(value bool) {
	v.current = value
}

// Clear sets the current value to false, leaving the baseline as it was
func (v *Bool) Clear() {
	v.current = false
}

// Value returns the value as a bool
func (v Bool) Value() bool {
	return v.current
}

// Bool returns the value as a bool
func (v Bool) Bool() bool {
	return v.current
}

// Pointer returns a pointer to the current value
func (v *Bool) Pointer() *bool {
	return &v.current
}

// Original returns the value as it was when this Bool was loaded
func (v Bool) Original() bool {

	// The baseline moves only at construction, unmarshal, and Reset, so this is the value
	// the database still holds -- which is what an update needs in order to address the row,
	// or to clean up whatever the old value pointed at.
	return v.original
}

// Reset makes the current value the baseline, for a caller that has just saved it
func (v *Bool) Reset() {
	v.original = v.current
}

// NotChanged returns TRUE if the value has not changed since it was loaded
func (v Bool) NotChanged() bool {
	return v.current == v.original
}

// IsChanged returns TRUE if the value has changed since it was loaded
func (v Bool) IsChanged() bool {
	return v.current != v.original
}

// Transition returns the move this value has made since it was loaded, from its original
// value to its current one
func (v Bool) Transition() Transition[bool] {
	return NewTransition(v.original, v.current)
}

// IsZero returns TRUE if the current value is the zero value for this type
func (v Bool) IsZero() bool {
	return !v.current
}

// IsTrue returns TRUE if the current value is true
func (v Bool) IsTrue() bool {
	return v.current
}

// IsFalse returns TRUE if the current value is false
func (v Bool) IsFalse() bool {
	return !v.current
}

/******************************************
 * Schema Interfaces
 ******************************************/

// GetValue implements schema.ValueGetter and returns the current value
func (v Bool) GetValue() any {
	return v.current
}

// SetValue implements schema.ValueSetter and updates the current value,
// leaving the original value unchanged.
func (v *Bool) SetValue(value any) error {
	v.current = convert.Bool(value)
	return nil
}

/******************************************
 * JSON Serialization
 ******************************************/

// MarshalJSON implements the json.Marshaler interface
// and serializes the current value as a JSON boolean
func (v Bool) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.current)
}

// UnmarshalJSON implements the json.Unmarshaler interface
// and sets both the original and current values from a JSON boolean
func (v *Bool) UnmarshalJSON(data []byte) error {

	// Decode into a zero value, so that a JSON null becomes false
	decoded := false
	if err := json.Unmarshal(data, &decoded); err != nil {
		return derp.Wrap(err, "delta.Bool.UnmarshalJSON", "Unable to unmarshal JSON data", data)
	}

	v.original = decoded
	v.current = decoded
	return nil
}

/******************************************
 * BSON Serialization
 ******************************************/

// MarshalBSONValue implements the bson.ValueMarshaler interface
func (v Bool) MarshalBSONValue() (bsontype.Type, []byte, error) {
	return bson.MarshalValue(v.current)
}

// UnmarshalBSONValue implements the bson.ValueUnmarshaler interface
func (v *Bool) UnmarshalBSONValue(t bsontype.Type, data []byte) error {

	if err := bson.UnmarshalValue(t, data, &v.original); err != nil {
		return derp.Wrap(err, "delta.Bool.UnmarshalBSONValue", "Unable to unmarshal BSON data", t, data)
	}

	v.current = v.original
	return nil
}
