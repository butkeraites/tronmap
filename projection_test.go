package main

import (
	"math"
	"testing"
)

// Unit tests for coordinate projection and rendering functions

func TestPointStruct(t *testing.T) {
	p := Point{Lat: 40.7128, Lon: -74.0060}
	if p.Lat != 40.7128 {
		t.Errorf("Point.Lat = %v, want %v", p.Lat, 40.7128)
	}
	if p.Lon != -74.0060 {
		t.Errorf("Point.Lon = %v, want %v", p.Lon, -74.0060)
	}
}

func TestNormalizeCoordinate(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		min      float64
		max      float64
		expected float64
	}{
		{
			name:     "middle value",
			value:    5.0,
			min:      0.0,
			max:      10.0,
			expected: 0.5,
		},
		{
			name:     "min value",
			value:    0.0,
			min:      0.0,
			max:      10.0,
			expected: 0.0,
		},
		{
			name:     "max value",
			value:    10.0,
			min:      0.0,
			max:      10.0,
			expected: 1.0,
		},
		{
			name:     "division by zero - same min and max",
			value:    5.0,
			min:      5.0,
			max:      5.0,
			expected: -1.0,
		},
		{
			name:     "negative coordinates",
			value:    -5.0,
			min:      -10.0,
			max:      0.0,
			expected: 0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeCoordinate(tt.value, tt.min, tt.max)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("normalizeCoordinate(%v, %v, %v) = %v, want %v",
					tt.value, tt.min, tt.max, result, tt.expected)
			}
		})
	}
}

func TestProjectToScreen(t *testing.T) {
	tests := []struct {
		name      string
		point     Point
		params    ProjectionParams
		expectX   int
		expectY   int
		expectValid bool
	}{
		{
			name:  "center point with padding",
			point: Point{Lat: 5.0, Lon: 5.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 100, Height: 100,
				Padding: 4,
			},
			expectX:     50,
			expectY:     50,
			expectValid: true,
		},
		{
			name:  "zero-dimension viewport",
			point: Point{Lat: 5.0, Lon: 5.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 0, Height: 0,
				Padding: 4,
			},
			expectX:     0,
			expectY:     0,
			expectValid: false,
		},
		{
			name:  "zero-dimension bounding box",
			point: Point{Lat: 5.0, Lon: 5.0},
			params: ProjectionParams{
				MinLat: 5.0, MaxLat: 5.0,
				MinLon: 5.0, MaxLon: 5.0,
				Width: 100, Height: 100,
				Padding: 4,
			},
			expectX:     0,
			expectY:     0,
			expectValid: false,
		},
		{
			name:  "padding larger than viewport",
			point: Point{Lat: 5.0, Lon: 5.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 10, Height: 10,
				Padding: 10,
			},
			expectX:     0,
			expectY:     0,
			expectValid: false,
		},
		{
			name:  "point at min bounds",
			point: Point{Lat: 0.0, Lon: 0.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 100, Height: 100,
				Padding: 4,
			},
			expectX:     4,
			expectY:     96,
			expectValid: true,
		},
		{
			name:  "point at max bounds",
			point: Point{Lat: 10.0, Lon: 10.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 100, Height: 100,
				Padding: 4,
			},
			expectX:     96,
			expectY:     4,
			expectValid: true,
		},
		{
			name:  "Y-axis inversion - higher latitude has lower Y",
			point: Point{Lat: 8.0, Lon: 5.0},
			params: ProjectionParams{
				MinLat: 0.0, MaxLat: 10.0,
				MinLon: 0.0, MaxLon: 10.0,
				Width: 100, Height: 100,
				Padding: 4,
			},
			expectX:     50,
			expectY:     22, // (1.0 - 0.8) * 92 + 4 = 22.4 -> 22
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y, valid := projectToScreen(tt.point, tt.params)
			if valid != tt.expectValid {
				t.Errorf("projectToScreen() valid = %v, want %v", valid, tt.expectValid)
			}
			if tt.expectValid {
				if x != tt.expectX {
					t.Errorf("projectToScreen() x = %v, want %v", x, tt.expectX)
				}
				if y != tt.expectY {
					t.Errorf("projectToScreen() y = %v, want %v", y, tt.expectY)
				}
			}
		})
	}
}

func TestIsInBounds(t *testing.T) {
	tests := []struct {
		name     string
		x, y     int
		width    int
		height   int
		expected bool
	}{
		{
			name:     "inside bounds",
			x:        50, y: 50,
			width:    100, height: 100,
			expected: true,
		},
		{
			name:     "at origin",
			x:        0, y: 0,
			width:    100, height: 100,
			expected: true,
		},
		{
			name:     "at max bounds - 1",
			x:        99, y: 99,
			width:    100, height: 100,
			expected: true,
		},
		{
			name:     "x out of bounds - negative",
			x:        -1, y: 50,
			width:    100, height: 100,
			expected: false,
		},
		{
			name:     "y out of bounds - negative",
			x:        50, y: -1,
			width:    100, height: 100,
			expected: false,
		},
		{
			name:     "x out of bounds - too large",
			x:        100, y: 50,
			width:    100, height: 100,
			expected: false,
		},
		{
			name:     "y out of bounds - too large",
			x:        50, y: 100,
			width:    100, height: 100,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isInBounds(tt.x, tt.y, tt.width, tt.height)
			if result != tt.expected {
				t.Errorf("isInBounds(%v, %v, %v, %v) = %v, want %v",
					tt.x, tt.y, tt.width, tt.height, result, tt.expected)
			}
		})
	}
}

func TestViewEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		model    model
		contains string
	}{
		{
			name: "empty route",
			model: model{
				width:       100,
				height:      100,
				routePoints: []Point{},
				loading:     false,
			},
			contains: "Nenhuma rota disponível",
		},
		{
			name: "zero-dimension viewport",
			model: model{
				width:       0,
				height:      0,
				routePoints: []Point{{Lat: 1.0, Lon: 1.0}},
				loading:     false,
			},
			contains: "Inicializando viewport...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.model.View()
			if result != tt.contains {
				t.Errorf("View() = %q, want %q", result, tt.contains)
			}
		})
	}
}
