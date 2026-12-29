package gmm02_test

import (
	"reflect"
	"testing"

	"github.com/britlydev/gmm02"
)

func TestMultiply(t *testing.T) {
	a := [][]float64{
		{1.0, 2.0},
		{3.0, 4.0},
	}

	b := [][]float64{
		{5.0, 6.0},
		{7.0, 8.0},
	}

	actual := gmm02.Multiply(a, b)
	expected := [][]float64{
		{19.0, 22.0},
		{43.0, 50.0},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("actual: %+v, expected: %+v\n", actual, expected)
	}
}

func TestTransponse(t *testing.T) {
	a := [][]float64{
		{1.0, 2.0},
		{3.0, 4.0},
	}

	actual := gmm02.Transponse(a)
	expected := [][]float64{
		{1.0, 3.0},
		{2.0, 4.0},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("actual: %+v, expected: %+v\n", actual, expected)
	}
}
