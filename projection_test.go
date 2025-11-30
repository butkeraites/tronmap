package main

import (
	"testing"
)

// Unit tests for coordinate projection and rendering functions

// Note: Projection logic is currently embedded in View() method.
// These tests will be expanded as projection functions are extracted.

func TestPointStruct(t *testing.T) {
	p := Point{Lat: 40.7128, Lon: -74.0060}
	if p.Lat != 40.7128 {
		t.Errorf("Point.Lat = %v, want %v", p.Lat, 40.7128)
	}
	if p.Lon != -74.0060 {
		t.Errorf("Point.Lon = %v, want %v", p.Lon, -74.0060)
	}
}
