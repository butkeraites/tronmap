# Design Document: TRON Map Navigator

## Overview

The TRON Map Navigator is a terminal-based navigation application built with Go that provides an immersive TRON Legacy themed visualization of routes between geographic locations. The system follows the Elm Architecture pattern (Model-View-Update) through the Bubble Tea framework, separating concerns between data fetching, state management, and rendering.

The application consists of three main phases:
1. **Geocoding Phase**: Convert user-provided addresses to latitude/longitude coordinates via Nominatim API
2. **Routing Phase**: Calculate optimal driving route between coordinates via OSRM API
3. **Rendering Phase**: Project geographic coordinates to terminal screen space and visualize with TRON aesthetic

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Main Entry                          │
│                    (Command Line Args)                      │
└────────────────────────┬────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                    Bubble Tea Runtime                       │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │    Model     │──│    Update    │──│     View     │     │
│  │   (State)    │  │   (Logic)    │  │  (Render)    │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└────────────────────────┬────────────────────────────────────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
         ▼               ▼               ▼
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│  Geocoding  │  │   Routing   │  │  Rendering  │
│   Service   │  │   Service   │  │   Engine    │
└──────┬──────┘  └──────┬──────┘  └─────────────┘
       │                │
       ▼                ▼
┌─────────────┐  ┌─────────────┐
│  Nominatim  │  │    OSRM     │
│     API     │  │     API     │
└─────────────┘  └─────────────┘
```

### Component Interaction Flow

1. User launches application with origin and destination addresses
2. Bubble Tea initializes model and calls Init() command
3. Init() triggers async fetchRouteCmd which:
   - Geocodes origin address → Point
   - Geocodes destination address → Point
   - Requests route from OSRM → []Point
4. Route data returns as routeMsg, Update() stores in model
5. View() projects geographic coordinates to screen space
6. View() renders grid buffer with TRON styling
7. User presses 'q' to quit, triggering tea.Quit command

## Components and Interfaces

### 1. Data Models

#### Point
```go
type Point struct {
    Lat float64
    Lon float64
}
```
Represents a geographic coordinate. Used for both geocoded locations and route waypoints.

#### Model
```go
type model struct {
    width, height int           // Terminal viewport dimensions
    origin        string         // Origin address string
    destination   string         // Destination address string
    routePoints   []Point        // Calculated route coordinates
    minLat, maxLat float64       // Bounding box for normalization
    minLon, maxLon float64
    loading       bool           // Loading state flag
    err           error          // Error state
}
```
Central state container following Bubble Tea's Model interface.

### 2. External API Interfaces

#### Nominatim Geocoding Service
- **Endpoint**: `https://nominatim.openstreetmap.org/search`
- **Method**: GET
- **Parameters**: 
  - `format=json`
  - `limit=1`
  - `q=<address>`
- **Headers**: `User-Agent: TronTUI_Demo/1.0`
- **Response**: Array of NominatimResult
- **Rate Limiting**: Must respect OSM usage policy (max 1 req/sec)

#### OSRM Routing Service
- **Endpoint**: `http://router.project-osrm.org/route/v1/driving/{lon},{lat};{lon},{lat}`
- **Method**: GET
- **Parameters**:
  - `overview=full`
  - `geometries=geojson`
- **Response**: OSRMGeoJSON with coordinates array
- **Timeout**: 10 seconds

### 3. Service Layer

#### Geocoding Service
```go
func geocode(client *http.Client, address string) (Point, error)
```
- Sends request to Nominatim with proper User-Agent
- Parses JSON response to extract lat/lon
- Returns error if address not found or network fails
- Handles timeout via client configuration

#### Routing Service
```go
func getRoute(client *http.Client, start, end Point) ([]Point, error)
```
- Constructs OSRM URL with start/end coordinates
- Requests full geometry in GeoJSON format
- Parses coordinate array from response
- Converts [lon, lat] pairs to Point structs
- Returns error if no route found

### 4. Rendering Engine

#### Coordinate Projection
The system uses a simple linear projection to map geographic coordinates to screen space:

```
normX = (lon - minLon) / (maxLon - minLon)
normY = (lat - minLat) / (maxLat - minLat)

screenX = normX * drawWidth + padding
screenY = (1.0 - normY) * drawHeight + padding  // Y-axis inversion
```

#### Grid Buffer System
- 2D array of strings: `grid[height][width]`
- Each cell represents one character position
- Rendering pipeline:
  1. Initialize all cells to space character
  2. Draw background grid pattern (dots every 2 rows, 4 columns)
  3. Plot route points as cyan blocks
  4. Mark origin with green circle symbol
  5. Mark destination with red X symbol
  6. Convert grid to string output

#### Style System (Lipgloss)
```go
colorBg      = "#000000"  // Black background
colorRoute   = "#00F0FF"  // Cyan route line
colorStart   = "#00FF00"  // Green origin marker
colorEnd     = "#FF0055"  // Red-pink destination marker
colorText    = "#555555"  // Gray UI text
```

### 5. Message Types

#### routeMsg
```go
type routeMsg struct { points []Point }
```
Delivered when route calculation completes successfully.

#### errMsg
```go
type errMsg struct { err error }
```
Delivered when any error occurs during geocoding or routing.

#### tea.WindowSizeMsg
Built-in Bubble Tea message for terminal resize events.

#### tea.KeyMsg
Built-in Bubble Tea message for keyboard input.

## Data Models

### Point Structure
- **Lat**: Latitude in decimal degrees (-90 to 90)
- **Lon**: Longitude in decimal degrees (-180 to 180)
- **Validation**: None currently implemented
- **Precision**: float64 provides sufficient precision for routing

### Model State Machine

```
┌─────────┐
│ Initial │ (loading=true, err=nil, routePoints=[])
└────┬────┘
     │
     ▼
┌─────────┐
│ Loading │ (Fetching geocoding + routing data)
└────┬────┘
     │
     ├──Success──▶ ┌────────┐
     │             │ Loaded │ (loading=false, routePoints populated)
     │             └────────┘
     │
     └──Failure──▶ ┌───────┐
                   │ Error │ (loading=false, err set)
                   └───────┘
```

### Bounding Box Calculation
The bounding box is computed by finding min/max lat/lon across all route points:
- **Purpose**: Enables normalization of coordinates to [0, 1] range
- **Edge Case**: Single point routes would have zero-width/height box
- **Usage**: Required for coordinate projection to screen space


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Command-line argument parsing preserves addresses
*For any* two non-empty address strings provided as command-line arguments, the initialized model should contain those exact strings as origin and destination.
**Validates: Requirements 1.1**

### Property 2: Loading state displays appropriate message
*For any* model in loading state (loading=true), the View output should contain text indicating route calculation is in progress.
**Validates: Requirements 1.3**

### Property 3: Empty address validation
*For any* address string that is empty or whitespace-only, the validation should reject it as invalid.
**Validates: Requirements 1.4**

### Property 4: Nominatim requests include User-Agent header
*For any* geocoding request constructed by the system, the HTTP request should include a User-Agent header.
**Validates: Requirements 2.1**

### Property 5: First geocoding result is selected
*For any* Nominatim response containing multiple results, the geocode function should extract coordinates from the first result.
**Validates: Requirements 2.5**

### Property 6: Failed geocoding produces descriptive error
*For any* address that fails geocoding, the error message should contain the address string that could not be found.
**Validates: Requirements 2.3, 8.1**

### Property 7: OSRM requests use correct parameters
*For any* routing request constructed by the system, the URL should include "driving" profile, "overview=full", and "geometries=geojson" parameters.
**Validates: Requirements 3.1, 3.2**

### Property 8: GeoJSON coordinate parsing round-trip
*For any* valid OSRM GeoJSON response with coordinate arrays, parsing the coordinates to Points and converting back should preserve the coordinate values.
**Validates: Requirements 3.3**

### Property 9: Route visualization uses correct TRON styling
*For any* rendered route, origin points should be styled in green (#00FF00) with circle symbols, destination points in red-pink (#FF0055) with X symbols, and route path in cyan (#00F0FF).
**Validates: Requirements 4.2, 4.3, 4.4**

### Property 10: Background grid pattern consistency
*For any* rendered viewport, the background should contain dot characters at intervals of 2 rows and 4 columns.
**Validates: Requirements 4.5**

### Property 11: Bounding box contains all route points
*For any* set of route points, the calculated bounding box (minLat, maxLat, minLon, maxLon) should contain all points within its bounds.
**Validates: Requirements 5.1**

### Property 12: Coordinate normalization bounds
*For any* route point normalized using the bounding box, the normalized coordinates should fall within the range [0.0, 1.0].
**Validates: Requirements 5.2**

### Property 13: Padding prevents edge collision
*For any* projected screen coordinate, the coordinate should be at least 'padding' pixels away from viewport edges (0, 0, width, height).
**Validates: Requirements 5.3**

### Property 14: Window resize updates dimensions
*For any* WindowSizeMsg received, the Update function should update the model's width and height fields to match the message values.
**Validates: Requirements 5.4**

### Property 15: Y-axis inversion for latitude
*For any* two points where point A has higher latitude than point B, point A's screen Y-coordinate should be lower than point B's screen Y-coordinate.
**Validates: Requirements 5.5**

### Property 16: HUD displays complete navigation context
*For any* model with origin and destination addresses, the View output should contain both addresses styled in cyan and quit instructions styled in gray.
**Validates: Requirements 6.1, 6.2, 6.3**

### Property 17: HUD positioned before map content
*For any* rendered view, the HUD content should appear in the output string before the map grid content.
**Validates: Requirements 6.4**

### Property 18: Quit keys trigger termination
*For any* KeyMsg with string value "q" or "ctrl+c", the Update function should return a tea.Quit command.
**Validates: Requirements 7.1, 7.2**

### Property 19: Error state management
*For any* errMsg received, the Update function should set loading to false and store the error in the model's err field.
**Validates: Requirements 8.4**

### Property 20: Out-of-bounds coordinates are skipped safely
*For any* projected coordinate that falls outside the grid buffer bounds [0, width) × [0, height), the rendering should skip that point without crashing or writing to invalid memory.
**Validates: Requirements 9.2, 9.5**

### Property 21: Init command triggers route fetching
*For any* initialized model, the Init function should return a command that fetches the route data.
**Validates: Requirements 10.2**

### Property 22: Update processes all message types
*For any* valid message type (KeyMsg, WindowSizeMsg, routeMsg, errMsg), the Update function should handle it without panicking and return a valid model.
**Validates: Requirements 10.3**

## Error Handling

### Error Categories

1. **Network Errors**
   - Connection timeouts (10 second limit)
   - DNS resolution failures
   - HTTP request failures
   - Handled by: Returning errMsg with wrapped error

2. **API Errors**
   - Nominatim returns no results (address not found)
   - OSRM returns no routes (routing impossible)
   - Invalid JSON responses
   - Handled by: Returning errMsg with descriptive message

3. **Rendering Errors**
   - Zero-dimension viewport
   - Empty route data
   - Division by zero in normalization
   - Handled by: Defensive checks and early returns

### Error Propagation

```
API Call → error → errMsg → Update() → model.err → View() → Display Error
```

All errors are propagated through the errMsg type and stored in the model. The View function checks for error state and displays formatted error messages instead of the map visualization.

### Error Recovery

The application does not implement automatic retry logic. Users must restart the application to retry failed operations. This is acceptable for a demonstration TUI application.

## Testing Strategy

### Unit Testing

The application will use Go's standard `testing` package for unit tests. Unit tests will focus on:

1. **Coordinate Projection Functions**
   - Test calculateBounds with various point sets
   - Test coordinate normalization edge cases
   - Test screen space projection with different viewport sizes

2. **API Response Parsing**
   - Test geocode parsing with sample Nominatim responses
   - Test route parsing with sample OSRM responses
   - Test error handling for malformed responses

3. **Model State Transitions**
   - Test Update function with each message type
   - Test Init function returns correct command
   - Test error state management

4. **Rendering Edge Cases**
   - Test View with zero-dimension viewport
   - Test View with empty route data
   - Test View with error state

### Property-Based Testing

The application will use **gopter** (https://github.com/leanovate/gopter) for property-based testing. Gopter is a mature Go property testing library inspired by QuickCheck.

**Configuration**:
- Each property test will run a minimum of 100 iterations
- Tests will use gopter's built-in generators for primitives
- Custom generators will be created for Point, []Point, and model types

**Property Test Requirements**:
- Each property-based test MUST be tagged with a comment: `// Feature: tron-map-navigator, Property {number}: {property_text}`
- Each correctness property MUST be implemented by a SINGLE property-based test
- Tests MUST reference the design document property they implement

**Property Test Coverage**:
- Bounding box calculation (Property 11)
- Coordinate normalization (Property 12)
- Y-axis inversion (Property 15)
- Out-of-bounds safety (Property 20)
- Message handling (Property 22)
- GeoJSON parsing round-trip (Property 8)

### Integration Testing

Integration tests will verify end-to-end behavior:
- Full geocoding + routing + rendering pipeline
- Actual API calls to Nominatim and OSRM (with rate limiting)
- Terminal rendering output validation

### Test Organization

```
tronmap/
├── main.go
├── main_test.go              # Unit tests for main functions
├── projection_test.go        # Unit tests for coordinate projection
├── properties_test.go        # Property-based tests
└── integration_test.go       # Integration tests (tagged with build constraint)
```

## Performance Considerations

### Rendering Performance
- Grid buffer allocation: O(width × height) per frame
- Route point projection: O(n) where n = number of route points
- String building: O(width × height) per frame
- Expected performance: 60+ FPS on modern terminals for typical routes

### Memory Usage
- Grid buffer: ~1KB for 80×24 terminal, ~10KB for 200×50 terminal
- Route points: ~16 bytes per point, typically 100-1000 points per route
- Total memory footprint: < 1MB for typical usage

### Network Performance
- Geocoding: 2 requests per application start (origin + destination)
- Routing: 1 request per application start
- Total startup time: 1-3 seconds depending on network latency
- No ongoing network activity after initial load

## Future Enhancements

1. **Interactive Navigation**
   - Pan and zoom controls
   - Route step-by-step navigation
   - Alternative route display

2. **Enhanced Visualization**
   - Turn-by-turn instructions
   - Distance and time estimates
   - Street name labels

3. **Configuration**
   - Custom color schemes
   - Routing profile selection (walking, cycling)
   - Offline map caching

4. **Error Recovery**
   - Automatic retry with exponential backoff
   - Fallback to alternative geocoding services
   - Local address history/favorites
