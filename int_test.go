package delta

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/benpate/rosetta/convert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/x/bsonx/bsoncore"
)

/******************************************
 * BSON format guard
 ******************************************/

// Int must satisfy both *Value BSON interfaces. It holds only unexported fields
// and has no plain MarshalBSON to fall back on, so a type that stops satisfying
// them is encoded by the default struct codec instead: a stored `7` becomes an empty document, with no error anywhere.
var (
	_ bson.ValueMarshaler   = Int{}
	_ bson.ValueUnmarshaler = &Int{}
)

/******************************************
 * Interface guards
 ******************************************/

// Int satisfies the JSON and schema interfaces that its callers rely on
var (
	_ json.Marshaler                   = Int{}
	_ json.Unmarshaler                 = &Int{}
	_ interface{ GetValue() any }      = Int{}
	_ interface{ SetValue(any) error } = &Int{}
	_ interface{ IsZero() bool }       = Int{}
)

/******************************************
 * Test helpers
 ******************************************/

// testInts is a spread of values that every Int test runs against
var testInts = []int{0, 1, -1, 42, math.MaxInt32, math.MinInt32, math.MaxInt64, math.MinInt64}

// requireInt asserts every reader on an Int against the expected current and baseline values
func requireInt(t *testing.T, value Int, current int, original int) {
	t.Helper()

	require.Equal(t, current, value.Value(), "Value")
	require.Equal(t, current, value.Int(), "Int")
	require.Equal(t, any(current), value.GetValue(), "GetValue")
	require.Equal(t, current, *value.Pointer(), "Pointer")
	require.Equal(t, original, value.Original(), "Original")
	require.Equal(t, current != original, value.IsChanged(), "IsChanged")
	require.Equal(t, current == original, value.NotChanged(), "NotChanged")
	require.Equal(t, current == 0, value.IsZero(), "IsZero")
	require.Equal(t, NewTransition(original, current), value.Transition(), "Transition")
}

// eachIntPair calls the function once for every combination of two test values
func eachIntPair(t *testing.T, fn func(t *testing.T, first int, second int)) {
	t.Helper()

	for _, first := range testInts {
		for _, second := range testInts {
			t.Run(fmt.Sprintf("%d/%d", first, second), func(t *testing.T) {
				fn(t, first, second)
			})
		}
	}
}

/******************************************
 * Data Manipulation Methods
 ******************************************/

// TestInt verifies that a change is tracked against the value an Int was made with
func TestInt(t *testing.T) {

	value := NewInt(1)

	require.Equal(t, 1, value.Value())
	require.True(t, value.NotChanged())
	require.False(t, value.IsChanged())

	value.Set(2)

	require.Equal(t, 2, value.Value())
	require.False(t, value.NotChanged())
	require.True(t, value.IsChanged())
	require.Equal(t, 1, value.Original(), "the baseline does not move when the value does")
}

// TestInt_ZeroValue verifies that an undeclared Int is zero and unchanged
func TestInt_ZeroValue(t *testing.T) {

	var value Int

	requireInt(t, value, 0, 0)
	require.Equal(t, NewInt(0), value)
}

// TestInt_New verifies that a new Int reports its value as both current and baseline
func TestInt_New(t *testing.T) {
	for _, item := range testInts {
		requireInt(t, NewInt(item), item, item)
	}
}

// TestInt_Set verifies every combination of baseline and new value
func TestInt_Set(t *testing.T) {

	eachIntPair(t, func(t *testing.T, baseline int, next int) {
		value := NewInt(baseline)
		value.Set(next)
		requireInt(t, value, next, baseline)

		// A second write never moves the baseline to the write before it
		value.Set(7)
		requireInt(t, value, 7, baseline)
	})
}

// TestInt_ResetAndClear verifies that Reset moves the baseline, and that Clear is a change like any other
func TestInt_ResetAndClear(t *testing.T) {

	eachIntPair(t, func(t *testing.T, baseline int, next int) {

		value := NewInt(baseline)
		value.Set(next)
		value.Reset()
		requireInt(t, value, next, next)

		value.Clear()
		requireInt(t, value, 0, next)

		// A Reset that follows nothing changes nothing
		value.Reset()
		value.Reset()
		requireInt(t, value, 0, 0)
	})
}

// TestInt_Pointer verifies that a write through the pointer is a change to the current value only
func TestInt_Pointer(t *testing.T) {

	value := NewInt(1)
	*value.Pointer() = 9

	requireInt(t, value, 9, 1)
}

// TestInt_Copy verifies that a copy is independent of the Int it was copied from
func TestInt_Copy(t *testing.T) {

	first := NewInt(1)
	second := first
	second.Set(2)

	requireInt(t, first, 1, 1)
	requireInt(t, second, 2, 1)
	require.NotEqual(t, first, second)
}

// TestInt_OriginalAfterUnmarshal is the case Original() exists for
func TestInt_OriginalAfterUnmarshal(t *testing.T) {

	document, err := bson.Marshal(bson.M{"rank": 3})
	require.NoError(t, err)

	result := struct {
		Rank Int `bson:"rank"`
	}{}

	require.NoError(t, bson.Unmarshal(document, &result))
	require.Equal(t, 3, result.Rank.Original())

	result.Rank.Set(4)

	require.Equal(t, 3, result.Rank.Original(), "the value the database still holds")
	require.Equal(t, NewTransition(3, 4), result.Rank.Transition())
}

/******************************************
 * Schema Interfaces
 ******************************************/

// TestInt_SetValue verifies the conversion of each kind of input, and that the baseline holds
func TestInt_SetValue(t *testing.T) {

	// check runs one input against two baselines, so no result can pass by coincidence
	check := func(name string, input any, want int) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			for _, baseline := range []int{0, 99} {
				value := Int{current: want + 1, original: baseline}
				require.NoError(t, value.SetValue(input))
				requireInt(t, value, want, baseline)
			}
		})
	}

	check("int", 7, 7)
	check("negative int", -7, -7)
	check("int64", int64(7), 7)
	check("int32", int32(7), 7)
	check("whole float", 7.0, 7)
	check("string", "42", 42)
	check("negative string", "-42", -42)

	// An unsigned integer keeps its value, and one too large for an int becomes the largest int
	check("uint", uint(7), 7)
	check("uint8", uint8(7), 7)
	check("uint16", uint16(7), 7)
	check("uint32", uint32(7), 7)
	check("uint64", uint64(7), 7)
	check("uint64 too large", uint64(math.MaxUint64), math.MaxInt)
	check("uint64 one past the largest int", uint64(math.MaxInt)+1, math.MaxInt)

	// A float is cut off at its decimal point, and one out of range becomes the nearest limit
	check("float with a fraction", 7.5, 7)
	check("negative float with a fraction", -7.5, -7)
	check("float too large", 1e300, math.MaxInt)

	// A value with no number in it is stored as zero, without an error
	check("nil", nil, 0)
	check("empty string", "", 0)
	check("word", "seven", 0)
	check("struct", struct{}{}, 0)
	check("slice", []int{7}, 0)
}

/******************************************
 * JSON Serialization
 ******************************************/

// TestInt_MarshalJSON verifies that an Int encodes as a bare JSON number from its current value
func TestInt_MarshalJSON(t *testing.T) {

	eachIntPair(t, func(t *testing.T, current int, original int) {
		value := Int{current: current, original: original}

		data, err := value.MarshalJSON()
		require.NoError(t, err)
		require.Equal(t, fmt.Sprint(current), string(data))
	})
}

// TestInt_UnmarshalJSON verifies decoding onto an Int from every starting state
func TestInt_UnmarshalJSON(t *testing.T) {

	check := func(data string, want int) {
		t.Helper()
		t.Run(data, func(t *testing.T) {
			value := Int{current: 5, original: 6}
			require.NoError(t, value.UnmarshalJSON([]byte(data)))
			requireInt(t, value, want, want)
		})
	}

	checkErr := func(data string) {
		t.Helper()
		t.Run(data, func(t *testing.T) {
			value := Int{current: 5, original: 6}
			err := value.UnmarshalJSON([]byte(data))
			require.Error(t, err)
			require.ErrorContains(t, err, "delta.Int.UnmarshalJSON")
			requireInt(t, value, 5, 6)
		})
	}

	check(`0`, 0)
	check(`42`, 42)
	check(`-42`, -42)
	check(` 7 `, 7)
	check(`9223372036854775807`, math.MaxInt64)

	// A JSON null becomes zero, and discards a pending edit
	check(`null`, 0)

	// A whole number is accepted however it is written
	check(`7.0`, 7)
	check(`-7.0`, -7)
	check(`1e3`, 1000)
	check(`1E0`, 1)
	check(`-0.0`, 0)
	check(`-9223372036854775808`, math.MinInt64)

	// RULE: A number that an int cannot hold exactly is refused, never rounded or clamped
	checkErr(`9223372036854775808`)
	checkErr(`9.223372036854775808e18`)
	checkErr(`-1e300`)
	checkErr(`1e300`)
	checkErr(`0.5`)

	checkErr(`"42"`)
	checkErr(`1.5`)
	checkErr(`true`)
	checkErr(`{}`)
	checkErr(`[1]`)
	checkErr(``)
	checkErr(`4 2`)
	checkErr(`9223372036854775808`)
}

// TestInt_JSONStruct verifies how an Int behaves as a field of a record
func TestInt_JSONStruct(t *testing.T) {

	type record struct {
		Rank Int `json:"rank"`
	}

	data, err := json.Marshal(record{Rank: Int{current: 3, original: 1}})
	require.NoError(t, err)
	require.JSONEq(t, `{"rank":3}`, string(data))

	result := record{Rank: Int{current: 8, original: 9}}
	require.NoError(t, json.Unmarshal([]byte(`{"rank":4}`), &result))
	requireInt(t, result.Rank, 4, 4)

	// A field the document leaves out is not touched
	untouched := record{Rank: Int{current: 8, original: 9}}
	require.NoError(t, json.Unmarshal([]byte(`{}`), &untouched))
	requireInt(t, untouched.Rank, 8, 9)
}

/******************************************
 * BSON Serialization
 ******************************************/

// TestInt_MarshalBSONValue verifies that an Int encodes exactly as a plain int does
func TestInt_MarshalBSONValue(t *testing.T) {

	eachIntPair(t, func(t *testing.T, current int, original int) {
		value := Int{current: current, original: original}

		wantType, wantData, err := bson.MarshalValue(current)
		require.NoError(t, err)

		bsonType, data, err := value.MarshalBSONValue()
		require.NoError(t, err)
		require.Equal(t, wantType, bsonType)
		require.Equal(t, wantData, data)
	})
}

// TestInt_UnmarshalBSONValue verifies decoding onto an Int, and that a failure changes neither value
func TestInt_UnmarshalBSONValue(t *testing.T) {

	check := func(name string, source any, want int) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			bsonType, data, err := bson.MarshalValue(source)
			require.NoError(t, err)

			value := Int{current: 5, original: 6}
			require.NoError(t, value.UnmarshalBSONValue(bsonType, data))
			requireInt(t, value, want, want)
		})
	}

	checkErr := func(name string, bsonType bsontype.Type, data []byte) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			value := Int{current: 5, original: 6}
			err := value.UnmarshalBSONValue(bsonType, data)
			require.Error(t, err)
			require.ErrorContains(t, err, "delta.Int.UnmarshalBSONValue")
			requireInt(t, value, 5, 6)
		})
	}

	checkErrFrom := func(name string, source any) {
		t.Helper()
		bsonType, data, err := bson.MarshalValue(source)
		require.NoError(t, err)
		checkErr(name, bsonType, data)
	}

	// The driver stores an int as an int32 when it fits, and reads either width back
	check("int32", int32(7), 7)
	check("int32 negative", int32(-7), -7)
	check("int64", int64(7), 7)
	check("int64 wide", int64(math.MaxInt64), math.MaxInt64)
	check("int", 42, 42)
	check("whole double", 7.0, 7)
	check("negative whole double", -7.0, -7)
	check("smallest int as a double", -9223372036854775808.0, math.MinInt64)

	// RULE: A double that an int cannot hold exactly is refused, never clamped to a limit
	checkErrFrom("fractional double", 7.5)
	checkErrFrom("double one past the largest int", 9223372036854775808.0)
	checkErrFrom("double far too large", 1e300)
	checkErrFrom("double far too small", -1e300)
	checkErrFrom("positive infinity", math.Inf(1))
	checkErrFrom("negative infinity", math.Inf(-1))
	checkErrFrom("not a number", math.NaN())
	checkErr("truncated double", bson.TypeDouble, []byte{1, 0, 0})
	checkErrFrom("string", "7")
	checkErrFrom("document", bson.M{"a": 1})
	checkErrFrom("array", bson.A{1})
	checkErrFrom("object id", primitive.NewObjectID())
	checkErrFrom("datetime", primitive.DateTime(1))

	checkErr("truncated int32", bson.TypeInt32, []byte{1, 0})
	checkErr("truncated int64", bson.TypeInt64, []byte{1, 0, 0, 0})
	checkErr("unknown type", bsontype.Type(0x42), []byte{1})
}

// TestInt_BSONDocument verifies how an Int behaves as a field of a stored record
func TestInt_BSONDocument(t *testing.T) {

	type record struct {
		Rank Int `bson:"rank"`
	}

	type plainRecord struct {
		Rank int `bson:"rank"`
	}

	for _, item := range testInts {

		// An Int is stored exactly as a plain int is
		data, err := bson.Marshal(record{Rank: Int{current: item, original: 1}})
		require.NoError(t, err)

		plain, err := bson.Marshal(plainRecord{Rank: item})
		require.NoError(t, err)
		require.Equal(t, plain, data)

		// And loads with its baseline already set
		result := record{Rank: Int{current: 8, original: 9}}
		require.NoError(t, bson.Unmarshal(data, &result))
		requireInt(t, result.Rank, item, item)
	}

	// A field the document leaves out is not touched
	empty, err := bson.Marshal(bson.M{})
	require.NoError(t, err)

	untouched := record{Rank: Int{current: 8, original: 9}}
	require.NoError(t, bson.Unmarshal(empty, &untouched))
	requireInt(t, untouched.Rank, 8, 9)
}

/******************************************
 * Fuzz Tests
 ******************************************/

// FuzzInt_Operations verifies that no sequence of writes moves the baseline, and that Reset does
func FuzzInt_Operations(f *testing.F) {

	f.Add(0, 1, 2)
	f.Add(1, 1, 1)
	f.Add(math.MaxInt64, math.MinInt64, 0)

	f.Fuzz(func(t *testing.T, baseline int, first int, second int) {

		value := NewInt(baseline)
		requireInt(t, value, baseline, baseline)

		value.Set(first)
		requireInt(t, value, first, baseline)

		*value.Pointer() = second
		requireInt(t, value, second, baseline)

		value.Clear()
		requireInt(t, value, 0, baseline)

		value.Set(second)
		value.Reset()
		requireInt(t, value, second, second)
	})
}

// FuzzInt_SetValue verifies that SetValue stores what rosetta converts, and never moves the baseline
func FuzzInt_SetValue(f *testing.F) {

	f.Add("42", 1)
	f.Add("", 0)
	f.Add("seven", -1)
	f.Add("1.5", 3)

	f.Fuzz(func(t *testing.T, input string, baseline int) {

		value := NewInt(baseline)

		require.NoError(t, value.SetValue(input))
		requireInt(t, value, convert.Int(input), baseline)
	})
}

// FuzzInt_UnmarshalJSON verifies that arbitrary JSON decodes as it does for a plain int, and that a
// whole number written as a float decodes too
func FuzzInt_UnmarshalJSON(f *testing.F) {

	seeds := []string{`0`, `42`, `-42`, `null`, `"42"`, `1.5`, `true`, `{}`, `[]`, ``, ` 7 `, `4 2`, `9223372036854775808`, `1e3`, `7.0`, `-1e300`, `9.223372036854775808e18`}
	for _, seed := range seeds {
		f.Add([]byte(seed), 0)
		f.Add([]byte(seed), 99)
	}

	f.Fuzz(func(t *testing.T, data []byte, baseline int) {

		// A plain int that starts at zero is the oracle, which reads a JSON null as zero
		plain := 0
		value := Int{current: baseline + 1, original: baseline}

		if err := json.Unmarshal(data, &plain); err != nil {

			// A float is the second oracle, for a whole number that the int decoder refuses
			number := 0.0
			whole, isWhole := 0, false

			if json.Unmarshal(data, &number) == nil {
				whole, isWhole = wholeNumber(number)
			}

			if !isWhole {
				require.Error(t, value.UnmarshalJSON(data))
				requireInt(t, value, baseline+1, baseline)
				return
			}

			require.NoError(t, value.UnmarshalJSON(data))
			requireInt(t, value, whole, whole)
			return
		}

		require.NoError(t, value.UnmarshalJSON(data))
		requireInt(t, value, plain, plain)

		// The same input reaches the same result through encoding/json
		viaPackage := Int{current: baseline + 1, original: baseline}
		require.NoError(t, json.Unmarshal(data, &viaPackage))
		require.Equal(t, value, viaPackage)
	})
}

// FuzzInt_UnmarshalBSONValue verifies that arbitrary BSON decodes as it does for a plain int,
// except that a double must be a whole number an int can hold
func FuzzInt_UnmarshalBSONValue(f *testing.F) {

	sources := []any{
		int32(0), int32(7), int64(0), int64(-1), int64(math.MaxInt64), 0.0, 7.0, 0.5, -1e300, 9223372036854775808.0, math.Inf(-1), primitive.Null{},
		primitive.Undefined{}, "7", "", bson.M{"a": 1}, bson.A{1}, primitive.NewObjectID(),
		primitive.DateTime(1), primitive.Binary{Data: []byte{1}}, primitive.NewDecimal128(0, 1), true,
	}
	for _, source := range sources {
		bsonType, data, err := bson.MarshalValue(source)
		require.NoError(f, err)
		f.Add(byte(bsonType), data, 0)
		f.Add(byte(bsonType), data, 99)
	}

	f.Add(byte(bson.TypeInt32), []byte{1, 0}, 0)
	f.Add(byte(bson.TypeInt64), []byte{1, 0, 0, 0}, 99)
	f.Add(byte(0), []byte{}, 0)

	f.Fuzz(func(t *testing.T, bsonType byte, data []byte, baseline int) {

		// A plain int that starts at the baseline is the oracle
		plain := baseline
		value := Int{current: baseline + 1, original: baseline}

		// RULE: A double is never clamped, which is where this differs from the driver's own int
		if bsontype.Type(bsonType) == bson.TypeDouble {

			whole, isWhole := 0, false

			if number, _, isDouble := bsoncore.ReadDouble(data); isDouble {
				whole, isWhole = wholeNumber(number)
			}

			if !isWhole {
				require.Error(t, value.UnmarshalBSONValue(bsontype.Type(bsonType), data))
				requireInt(t, value, baseline+1, baseline)
				return
			}

			require.NoError(t, value.UnmarshalBSONValue(bsontype.Type(bsonType), data))
			requireInt(t, value, whole, whole)
			return
		}

		if err := bson.UnmarshalValue(bsontype.Type(bsonType), data, &plain); err != nil {
			require.Error(t, value.UnmarshalBSONValue(bsontype.Type(bsonType), data))
			requireInt(t, value, baseline+1, baseline)
			return
		}

		require.NoError(t, value.UnmarshalBSONValue(bsontype.Type(bsonType), data))
		requireInt(t, value, plain, plain)
	})
}

/******************************************
 * Examples
 ******************************************/

// ExampleInt shows a change being tracked against the value that was loaded
func ExampleInt() {

	rank := NewInt(1)
	fmt.Println(rank.IsChanged())

	rank.Set(2)
	fmt.Println(rank.IsChanged())
	fmt.Println(rank.Value())
	fmt.Println(rank.Original())

	// Output:
	// false
	// true
	// 2
	// 1
}

// ExampleInt_Transition shows the move an Int has made since it was loaded
func ExampleInt_Transition() {

	rank := NewInt(1)
	rank.Set(2)

	fmt.Println(rank.Transition() == NewTransition(1, 2))

	// Output:
	// true
}
