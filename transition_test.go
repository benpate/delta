package delta

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// TestTransition verifies that a Transition names the baseline and the current value, in that order
func TestTransition(t *testing.T) {

	transition := NewTransition("PENDING", "ACCEPTED")

	require.Equal(t, "PENDING", transition.From)
	require.Equal(t, "ACCEPTED", transition.To)
	require.True(t, transition.IsChanged())
	require.Equal(t, Transition[string]{From: "PENDING", To: "ACCEPTED"}, transition)
	require.NotEqual(t, NewTransition("ACCEPTED", "PENDING"), transition, "the direction is part of the value")

	require.False(t, NewTransition("OFF", "OFF").IsChanged())
	require.False(t, Transition[int]{}.IsChanged())
}

// TestTransition_EveryWrapper verifies that each wrapper reports its move from the baseline
func TestTransition_EveryWrapper(t *testing.T) {

	first := primitive.NewObjectID()
	second := primitive.NewObjectID()

	isActive := NewBool(false)
	state := NewString("OFF")
	count := NewInt(1)
	owner := NewObjectID(first)

	// A value that was only loaded has not moved
	require.Equal(t, NewTransition(false, false), isActive.Transition())
	require.Equal(t, NewTransition("OFF", "OFF"), state.Transition())
	require.Equal(t, NewTransition(1, 1), count.Transition())
	require.Equal(t, NewTransition(first, first), owner.Transition())

	isActive.Set(true)
	state.Set("PENDING")
	count.Set(2)
	owner.Set(second)

	require.Equal(t, NewTransition(false, true), isActive.Transition())
	require.Equal(t, NewTransition("OFF", "PENDING"), state.Transition())
	require.Equal(t, NewTransition(1, 2), count.Transition())
	require.Equal(t, NewTransition(first, second), owner.Transition())

	// A second write still reports the move from the baseline, never from the write before it
	state.Set("ACCEPTED")
	require.Equal(t, NewTransition("OFF", "ACCEPTED"), state.Transition())

	// Reset makes the current value the baseline, so the move is over
	state.Reset()
	require.Equal(t, NewTransition("ACCEPTED", "ACCEPTED"), state.Transition())
}

// TestTransition_AfterUnmarshal verifies that the move is measured from the value that was stored
func TestTransition_AfterUnmarshal(t *testing.T) {

	document, err := bson.Marshal(bson.M{"stateId": "PENDING"})
	require.NoError(t, err)

	result := struct {
		StateID String `bson:"stateId"`
	}{}

	require.NoError(t, bson.Unmarshal(document, &result))
	result.StateID.Set("ACCEPTED")

	require.Equal(t, NewTransition("PENDING", "ACCEPTED"), result.StateID.Transition())
}

// ExampleString_Transition shows a switch over the moves that a state may make
func ExampleString_Transition() {

	state := NewString("PENDING")
	state.Set("ACCEPTED")

	switch state.Transition() {

	case NewTransition("PENDING", "ACCEPTED"):
		fmt.Println("the request was accepted")

	case NewTransition("REJECTED", "ACCEPTED"):
		fmt.Println("refused: a rejected request cannot be accepted")
	}

	// Output:
	// the request was accepted
}
