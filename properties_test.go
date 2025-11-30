package main

import (
	"reflect"
	"testing"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Property-based tests using gopter
// Each test runs a minimum of 100 iterations

// Test configuration
const minSuccessfulTests = 100

// Generators for custom types

// genPoint generates random Point values
func genPoint() gopter.Gen {
	return gopter.CombineGens(
		gen.Float64Range(-90.0, 90.0),  // Latitude range
		gen.Float64Range(-180.0, 180.0), // Longitude range
	).Map(func(values []interface{}) Point {
		return Point{
			Lat: values[0].(float64),
			Lon: values[1].(float64),
		}
	})
}

// genPointSlice generates random slices of Points
func genPointSlice() gopter.Gen {
	return gen.SliceOf(genPoint())
}

// genNonEmptyPointSlice generates non-empty slices of Points
func genNonEmptyPointSlice() gopter.Gen {
	return gen.SliceOf(genPoint(), reflect.TypeOf(Point{})).
		SuchThat(func(v interface{}) bool {
			slice := v.([]Point)
			return len(slice) > 0 && len(slice) <= 100
		})
}

// Placeholder property tests - will be implemented in subsequent tasks
// These are here to establish the testing infrastructure

func TestPropertyInfrastructure(t *testing.T) {
	properties := gopter.NewProperties(nil)

	properties.Property("Point generator produces valid coordinates", prop.ForAll(
		func(p Point) bool {
			return p.Lat >= -90.0 && p.Lat <= 90.0 &&
				p.Lon >= -180.0 && p.Lon <= 180.0
		},
		genPoint(),
	))

	properties.TestingRun(t, gopter.ConsoleReporter(false))
}
