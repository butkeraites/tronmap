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
    width, height   int           // Terminal viewport dimensions
    origin          string         // Origin address string
    destination     string         // Destination address string
    routePoints     []Point        // Calculated route coordinates
    minLat, maxLat  float64       // Bounding box for normalization
    minLon, maxLon  float64
    loading         bool           // Loading state flag
    err             error          // Error state
    viewMode        ViewMode       // Current view mode (TopDown or FirstPerson)
    viewerPosition  int            // Current position along route (index into routePoints)
}
```
Central state container following Bubble Tea's Model interface.

#### ViewMode
```go
type ViewMode int

const (
    TopDown ViewMode = iota
    FirstPerson
)
```
Enumeration for view modes. TopDown provides overhead map view, FirstPerson provides driver perspective.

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

#### Top-Down Coordinate Projection
The system uses a simple linear projection to map geographic coordinates to screen space:

```
normX = (lon - minLon) / (maxLon - minLon)
normY = (lat - minLat) / (maxLat - minLat)

screenX = normX * drawWidth + padding
screenY = (1.0 - normY) * drawHeight + padding  // Y-axis inversion
```

#### First-Person Perspective Projection
The first-person view uses a 3D perspective transformation to create depth illusion:

**Coordinate System**:
- Viewer is positioned at routePoints[viewerPosition]
- Viewer looks forward along the route direction
- X-axis: perpendicular to route (left/right)
- Y-axis: vertical (up/down)
- Z-axis: along route direction (forward/backward)

**Perspective Transformation**:
```
// Convert route point to viewer-relative coordinates
relativePoint = routePoints[i] - routePoints[viewerPosition]

// Calculate distance along route (Z-depth)
zDepth = distance(viewerPosition, i)

// Apply perspective division
perspectiveFactor = 1.0 / (1.0 + zDepth * depthScale)

// Project to screen space
screenX = centerX + (relativeX * perspectiveFactor * fov)
screenY = horizonY - (relativeY * perspectiveFactor * fov)
```

**Horizon Line**:
- Positioned at 40% from top of viewport
- Divides screen into sky (upper 40%) and ground (lower 60%)
- Acts as vanishing point for parallel lines

**Depth Fading**:
```
// Calculate brightness based on distance
brightness = max(0.3, 1.0 - (zDepth / maxVisibleDistance))

// Apply to cyan color
fadedCyan = interpolate("#00F0FF", "#003344", brightness)
```

#### Grid Buffer System
- 2D array of strings: `grid[height][width]`
- Each cell represents one character position
- **Top-Down Rendering Pipeline**:
  1. Initialize all cells to space character
  2. Draw background grid pattern (dots every 2 rows, 4 columns)
  3. Plot route points as cyan blocks
  4. Mark origin with green circle symbol
  5. Mark destination with red X symbol
  6. Convert grid to string output

- **First-Person Rendering Pipeline**:
  1. Initialize all cells to space character
  2. Fill upper 40% with black (sky)
  3. Draw horizon line at 40% height
  4. Draw 3D ground grid with perspective (receding toward horizon)
  5. Render route corridor with depth fading
  6. Draw route path lines converging to vanishing point
  7. Convert grid to string output

#### Style System (Lipgloss)
```go
colorBg         = "#000000"  // Black background
colorRoute      = "#00F0FF"  // Cyan route line
colorRouteFar   = "#003344"  // Dimmed cyan for distant route
colorStart      = "#00FF00"  // Green origin marker
colorEnd        = "#FF0055"  // Red-pink destination marker
colorText       = "#555555"  // Gray UI text
colorHorizon    = "#00F0FF"  // Cyan horizon line
colorGridNear   = "#00F0FF"  // Bright cyan for near grid
colorGridFar    = "#002233"  // Dim cyan for far grid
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

### 6. First-Person View Components

#### Perspective Calculator
```go
type PerspectiveCalculator struct {
    fov              float64  // Field of view angle
    horizonRatio     float64  // Horizon position (0.0-1.0 from top)
    maxVisibleDist   float64  // Maximum visible distance along route
    depthScale       float64  // Scaling factor for depth perception
}

func (pc *PerspectiveCalculator) ProjectPoint(
    viewerPos Point, 
    viewerDir Vector, 
    worldPoint Point,
    viewportWidth, viewportHeight int,
) (screenX, screenY int, visible bool)
```
Transforms 3D world coordinates to 2D screen coordinates with perspective.

#### Route Direction Calculator
```go
func calculateRouteDirection(routePoints []Point, index int) Vector
```
Computes the forward direction vector at a given position along the route by averaging tangent vectors.

#### Grid Renderer
```go
func renderPerspectiveGrid(
    grid [][]string,
    horizonY int,
    viewerPos Point,
    viewerDir Vector,
    pc *PerspectiveCalculator,
)
```
Draws a 3D grid on the ground plane that recedes toward the horizon with proper perspective.

#### Route Corridor Renderer
```go
func renderRouteCorridor(
    grid [][]string,
    routePoints []Point,
    viewerPosition int,
    pc *PerspectiveCalculator,
)
```
Renders the navigation route as a 3D corridor extending forward from the viewer with depth-based fading.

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

### Property 23: View mode toggle on 'v' key
*For any* model in any view mode, when a KeyMsg with value "v" is received, the Update function should toggle the viewMode to the opposite state (TopDown ↔ FirstPerson).
**Validates: Requirements 11.1**

### Property 24: Perspective projection creates vanishing point
*For any* set of route points rendered in first-person view, points that are farther from the viewer should have screen coordinates closer to the horizon line (vanishing point).
**Validates: Requirements 11.2**

### Property 25: Horizon line divides viewport
*For any* first-person view rendering, the output should contain a horizontal line at approximately 40% from the top of the viewport, dividing sky and ground sections.
**Validates: Requirements 11.3**

### Property 26: Ground grid recedes with perspective
*For any* first-person view rendering, grid characters below the horizon should increase in density as they approach the horizon line.
**Validates: Requirements 11.4**

### Property 27: Route corridor extends forward
*For any* first-person view with viewerPosition at index i, route points with index > i should appear in the rendered output.
**Validates: Requirements 11.5**

### Property 28: Perspective transformation scales with distance
*For any* two route points at different distances from the viewer in first-person view, the closer point should have larger screen coordinates and appear lower in the viewport (higher Y value).
**Validates: Requirements 12.1, 12.2, 12.3**

### Property 29: Curved routes show 3D bending
*For any* route that curves in world space (changes direction), the first-person view should render the route points in a non-linear pattern on screen, showing the curve in 3D perspective.
**Validates: Requirements 12.4**

### Property 30: Corridor grid lines converge
*For any* route corridor rendered in first-person view, grid lines parallel to the route direction should converge toward the horizon line.
**Validates: Requirements 12.5**

### Property 31: Sky section uses black background
*For any* first-person view rendering, all cells above the horizon line should be black (space characters or black background).
**Validates: Requirements 13.1**

### Property 32: Distance-based color fading
*For any* two rendered elements (grid lines or route segments) at different distances from the viewer, the farther element should use a dimmer cyan color than the closer element.
**Validates: Requirements 13.2, 13.3**

### Property 33: Horizon line rendered in cyan
*For any* first-person view rendering, a horizontal line of cyan characters should exist at the horizon Y-coordinate spanning the viewport width.
**Validates: Requirements 13.4**

### Property 34: HUD shows view mode indicator
*For any* model in first-person view mode, the View output should contain text indicating the current view mode (e.g., "First Person" or "FPV").
**Validates: Requirements 13.5**

### Property 35: Up arrow advances viewer position
*For any* model in first-person view with viewerPosition < len(routePoints)-1, when an up arrow KeyMsg is received, the Update function should increment viewerPosition by 1.
**Validates: Requirements 14.1**

### Property 36: Down arrow retreats viewer position
*For any* model in first-person view with viewerPosition > 0, when a down arrow KeyMsg is received, the Update function should decrement viewerPosition by 1.
**Validates: Requirements 14.2**

### Property 37: Viewer position changes update rendering
*For any* two models that differ only in viewerPosition, the View output should be different, reflecting the changed perspective.
**Validates: Requirements 14.5**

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

5. **First-Person View Edge Cases**
   - Test viewer at start of route (viewerPosition = 0)
   - Test viewer at end of route (viewerPosition = len(routePoints)-1)
   - Test navigation boundary conditions (Requirements 14.3, 14.4)
   - Test perspective with single-point routes
   - Test perspective with very short routes (< 3 points)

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
- View mode toggling (Property 23)
- Perspective vanishing point (Property 24)
- Horizon line positioning (Property 25)
- Ground grid perspective (Property 26)
- Route corridor forward rendering (Property 27)
- Distance-based scaling (Property 28)
- 3D curve rendering (Property 29)
- Grid line convergence (Property 30)
- Sky background (Property 31)
- Color fading with distance (Property 32)
- Horizon line styling (Property 33)
- HUD view mode indicator (Property 34)
- Viewer position navigation (Properties 35, 36)
- Rendering updates on position change (Property 37)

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
- **Top-Down View**: Expected performance: 60+ FPS on modern terminals for typical routes
- **First-Person View**: 
  - Perspective calculations: O(n) where n = visible route points ahead of viewer
  - Grid rendering with perspective: O(width × height)
  - Expected performance: 30-60 FPS depending on route complexity
  - Optimization: Only render points within maxVisibleDistance from viewer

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
   - Pan and zoom controls in top-down view
   - Alternative route display
   - Waypoint addition/removal

2. **Enhanced Visualization**
   - Turn-by-turn instructions overlay
   - Distance and time estimates in HUD
   - Street name labels
   - Speed indicator in first-person view
   - Animated movement in first-person view

3. **Configuration**
   - Custom color schemes
   - Routing profile selection (walking, cycling)
   - Offline map caching
   - Adjustable FOV and perspective parameters

4. **Error Recovery**
   - Automatic retry with exponential backoff
   - Fallback to alternative geocoding services
   - Local address history/favorites

5. **First-Person Enhancements**
   - Smooth camera transitions
   - Banking/tilting on curves
   - Obstacles and landmarks rendering
   - Mini-map overlay in corner
