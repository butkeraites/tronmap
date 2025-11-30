package main

import (
	"testing"
)

// Unit tests for main.go functions

func TestValidateAddress(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected bool
	}{
		{"valid address", "123 Main St", true},
		{"empty string", "", false},
		{"only spaces", "   ", false},
		{"only tabs", "\t\t", false},
		{"mixed whitespace", " \t \n ", false},
		{"address with spaces", " Valid Address ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateAddress(tt.address)
			if result != tt.expected {
				t.Errorf("validateAddress(%q) = %v, want %v", tt.address, result, tt.expected)
			}
		})
	}
}

func TestCalculateBounds(t *testing.T) {
	tests := []struct {
		name                                   string
		points                                 []Point
		expectedMinLat, expectedMaxLat         float64
		expectedMinLon, expectedMaxLon         float64
	}{
		{
			name:           "empty points",
			points:         []Point{},
			expectedMinLat: 0, expectedMaxLat: 0,
			expectedMinLon: 0, expectedMaxLon: 0,
		},
		{
			name:           "single point",
			points:         []Point{{Lat: 10.0, Lon: 20.0}},
			expectedMinLat: 10.0, expectedMaxLat: 10.0,
			expectedMinLon: 20.0, expectedMaxLon: 20.0,
		},
		{
			name: "multiple points",
			points: []Point{
				{Lat: 10.0, Lon: 20.0},
				{Lat: 15.0, Lon: 25.0},
				{Lat: 5.0, Lon: 15.0},
			},
			expectedMinLat: 5.0, expectedMaxLat: 15.0,
			expectedMinLon: 15.0, expectedMaxLon: 25.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			minLat, maxLat, minLon, maxLon := calculateBounds(tt.points)
			if minLat != tt.expectedMinLat || maxLat != tt.expectedMaxLat ||
				minLon != tt.expectedMinLon || maxLon != tt.expectedMaxLon {
				t.Errorf("calculateBounds() = (%v, %v, %v, %v), want (%v, %v, %v, %v)",
					minLat, maxLat, minLon, maxLon,
					tt.expectedMinLat, tt.expectedMaxLat, tt.expectedMinLon, tt.expectedMaxLon)
			}
		})
	}
}
