package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- CONFIGURAÇÃO VISUAL TRON ---
var (
	colorBg      = lipgloss.Color("#000000")
	colorRoute   = lipgloss.Color("#00F0FF") // A "Light Ribbon" (Ciano)
	colorStart   = lipgloss.Color("#00FF00") // Verde
	colorEnd     = lipgloss.Color("#FF0055") // Vermelho Neon
	colorText    = lipgloss.Color("#555555") // Texto escuro

	styleScreen = lipgloss.NewStyle().Background(colorBg)
)

// --- ESTRUTURAS DE DADOS OSM ---

type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type NominatimResult struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
	Name string `json:"display_name"`
}

type OSRMResponse struct {
	Routes []struct {
		Geometry string `json:"geometry"` // Polilinha codificada ou GeoJSON
	} `json:"routes"`
}

// Resposta simplificada do OSRM com geometria GeoJSON
type OSRMGeoJSON struct {
	Routes []struct {
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"` // [lon, lat]
		} `json:"geometry"`
	} `json:"routes"`
}

// --- MODELO DO APP ---

type model struct {
	width, height int
	origin        string
	destination   string

	routePoints   []Point
	minLat, maxLat float64
	minLon, maxLon float64

	loading       bool
	err           error
}

func initialModel(start, end string) model {
	return model{
		origin:      start,
		destination: end,
		loading:     true,
	}
}

func (m model) Init() tea.Cmd {
	// Dispara o carregamento dos dados ao iniciar
	return fetchRouteCmd(m.origin, m.destination)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case routeMsg: // Dados chegaram
		m.routePoints = msg.points
		// Calcular Bounding Box para centralizar o mapa
		m.minLat, m.maxLat, m.minLon, m.maxLon = calculateBounds(msg.points)
		m.loading = false

	case errMsg:
		m.err = msg.err
		m.loading = false
	
	default:
		// Handle unknown message types gracefully without panicking
		// This ensures the application remains stable even with unexpected messages
	}
	return m, nil
}

// --- COORDINATE PROJECTION FUNCTIONS ---

// ProjectionParams holds the parameters needed for coordinate projection
type ProjectionParams struct {
	MinLat, MaxLat float64
	MinLon, MaxLon float64
	Width, Height  int
	Padding        int
}

// normalizeCoordinate converts a geographic coordinate to normalized [0.0, 1.0] range
// Returns -1 if the bounding box has zero dimension (division by zero case)
func normalizeCoordinate(value, min, max float64) float64 {
	// Handle division by zero - if min == max, the bounding box has zero dimension
	if max-min == 0 {
		return -1
	}
	return (value - min) / (max - min)
}

// projectToScreen converts a geographic point to screen coordinates with padding
// Returns screen coordinates and a boolean indicating if the point is valid (within bounds)
func projectToScreen(p Point, params ProjectionParams) (x, y int, valid bool) {
	// Handle edge case: zero-dimension viewport
	if params.Width == 0 || params.Height == 0 {
		return 0, 0, false
	}

	// Handle edge case: empty bounding box (division by zero)
	if params.MaxLat-params.MinLat == 0 || params.MaxLon-params.MinLon == 0 {
		return 0, 0, false
	}

	// Calculate drawable area after padding
	drawW := params.Width - (params.Padding * 2)
	drawH := params.Height - (params.Padding * 2)

	// Handle edge case: padding larger than viewport
	if drawW <= 0 || drawH <= 0 {
		return 0, 0, false
	}

	// Normalize coordinates to [0.0, 1.0] range
	normX := normalizeCoordinate(p.Lon, params.MinLon, params.MaxLon)
	normY := normalizeCoordinate(p.Lat, params.MinLat, params.MaxLat)

	// Check if normalization failed (division by zero)
	if normX < 0 || normY < 0 {
		return 0, 0, false
	}

	// Scale to screen space with padding
	x = int(normX*float64(drawW)) + params.Padding
	// Invert Y-axis (latitude increases upward, terminal coordinates increase downward)
	y = int((1.0-normY)*float64(drawH)) + params.Padding

	// Validate bounds - ensure coordinates are within viewport
	// Points at the padding boundary are valid
	valid = x >= 0 && x < params.Width && y >= 0 && y < params.Height

	return x, y, valid
}

// isInBounds checks if screen coordinates are within the grid bounds
func isInBounds(x, y, width, height int) bool {
	return x >= 0 && x < width && y >= 0 && y < height
}

// --- LÓGICA DE RENDERIZAÇÃO (A "Engine" Gráfica) ---

func (m model) View() string {
	if m.loading {
		return fmt.Sprintf("\n  Conectando ao Satélite OSM...\n  Buscando rota de '%s' para '%s'...", m.origin, m.destination)
	}
	if m.err != nil {
		return fmt.Sprintf("Erro no Sistema: %v", m.err)
	}
	if m.width == 0 || m.height == 0 {
		return "Inicializando viewport..."
	}

	// Handle edge case: empty route
	if len(m.routePoints) == 0 {
		return "Nenhuma rota disponível"
	}

	// Criar um buffer de tela (grid de caracteres)
	// Usamos arrays de strings para representar a tela
	grid := make([][]string, m.height)
	for y := 0; y < m.height; y++ {
		grid[y] = make([]string, m.width)
		for x := 0; x < m.width; x++ {
			grid[y][x] = " " // Espaço vazio (preto)
		}
	}

	// 1. Desenhar a Grade de Fundo (Efeito Tron)
	for y := 0; y < m.height; y += 2 {
		for x := 0; x < m.width; x += 4 {
			grid[y][x] = lipgloss.NewStyle().Foreground(lipgloss.Color("#111")).Render("·")
		}
	}

	// 2. Projetar e Desenhar a Rota
	// Set up projection parameters
	padding := 4
	params := ProjectionParams{
		MinLat:  m.minLat,
		MaxLat:  m.maxLat,
		MinLon:  m.minLon,
		MaxLon:  m.maxLon,
		Width:   m.width,
		Height:  m.height,
		Padding: padding,
	}

	// Project and draw route points
	for _, p := range m.routePoints {
		screenX, screenY, valid := projectToScreen(p, params)
		
		// Skip points that are invalid or out of bounds
		if !valid || !isInBounds(screenX, screenY, m.width, m.height) {
			continue
		}

		grid[screenY][screenX] = lipgloss.NewStyle().Foreground(colorRoute).Render("█")
	}

	// Marcar Início e Fim
	if len(m.routePoints) > 0 {
		start := m.routePoints[0]
		end := m.routePoints[len(m.routePoints)-1]

		sx, sy, validStart := projectToScreen(start, params)
		ex, ey, validEnd := projectToScreen(end, params)

		if validStart && isInBounds(sx, sy, m.width, m.height) {
			grid[sy][sx] = lipgloss.NewStyle().Foreground(colorStart).Bold(true).Render("◉")
		}
		if validEnd && isInBounds(ex, ey, m.width, m.height) {
			grid[ey][ex] = lipgloss.NewStyle().Foreground(colorEnd).Bold(true).Render("X")
		}
	}

	// Renderizar o grid final para string
	var s strings.Builder
	for _, row := range grid {
		s.WriteString(strings.Join(row, ""))
		s.WriteString("\n")
	}

	// HUD (Interface flutuante)
	hud := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(colorRoute).Render(fmt.Sprintf(" ORIGIN: %s", m.origin)),
		lipgloss.NewStyle().Foreground(colorRoute).Render(fmt.Sprintf(" TARGET: %s", m.destination)),
		lipgloss.NewStyle().Foreground(colorText).Render(" [Q] QUIT"),
	)

	// Sobrepor HUD no topo (simples concatenação aqui, mas idealmente seria overlay)
	return styleScreen.Render(hud + "\n" + s.String())
}

// --- COMANDOS E FUNÇÕES DE API ---

type routeMsg struct { points []Point }
type errMsg struct { err error }

func fetchRouteCmd(startStr, endStr string) tea.Cmd {
	return func() tea.Msg {
		client := &http.Client{Timeout: 10 * time.Second}

		// 1. Geocode Start
		startP, err := geocode(client, startStr)
		if err != nil { return errMsg{err} }

		// 2. Geocode End
		endP, err := geocode(client, endStr)
		if err != nil { return errMsg{err} }

		// 3. Get Route from OSRM
		points, err := getRoute(client, startP, endP)
		if err != nil { return errMsg{err} }

		return routeMsg{points}
	}
}

func geocode(client *http.Client, address string) (Point, error) {
	// Construct the Nominatim API URL with proper query parameters
	apiURL := "https://nominatim.openstreetmap.org/search?format=json&limit=1&q=" + url.QueryEscape(address)
	
	// Create HTTP request
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return Point{}, fmt.Errorf("failed to create geocoding request for address '%s': %w", address, err)
	}
	
	// Add required User-Agent header (Nominatim requirement)
	req.Header.Set("User-Agent", "TronTUI_Demo/1.0")

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		return Point{}, fmt.Errorf("failed to geocode address '%s': %w", address, err)
	}
	defer resp.Body.Close()

	// Parse the JSON response
	var results []NominatimResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return Point{}, fmt.Errorf("failed to parse geocoding response for address '%s': %w", address, err)
	}
	
	// Check if any results were returned
	if len(results) == 0 {
		return Point{}, fmt.Errorf("address not found: '%s'", address)
	}

	// Explicitly select the first result from Nominatim
	firstResult := results[0]
	
	// Parse latitude and longitude from string to float64
	var p Point
	if _, err := fmt.Sscanf(firstResult.Lat, "%f", &p.Lat); err != nil {
		return Point{}, fmt.Errorf("failed to parse latitude for address '%s': %w", address, err)
	}
	if _, err := fmt.Sscanf(firstResult.Lon, "%f", &p.Lon); err != nil {
		return Point{}, fmt.Errorf("failed to parse longitude for address '%s': %w", address, err)
	}
	
	return p, nil
}

func getRoute(client *http.Client, start, end Point) ([]Point, error) {
	// Construct OSRM API URL with required parameters
	// Profile: driving, Overview: full geometry, Geometries: GeoJSON format
	routeURL := fmt.Sprintf("http://router.project-osrm.org/route/v1/driving/%f,%f;%f,%f?overview=full&geometries=geojson",
		start.Lon, start.Lat, end.Lon, end.Lat)

	// Validate that URL contains required parameters
	if !strings.Contains(routeURL, "driving") {
		return nil, fmt.Errorf("routing URL missing required 'driving' profile")
	}
	if !strings.Contains(routeURL, "overview=full") {
		return nil, fmt.Errorf("routing URL missing required 'overview=full' parameter")
	}
	if !strings.Contains(routeURL, "geometries=geojson") {
		return nil, fmt.Errorf("routing URL missing required 'geometries=geojson' parameter")
	}

	// Create HTTP request
	req, err := http.NewRequest("GET", routeURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create routing request from (%f,%f) to (%f,%f): %w", 
			start.Lat, start.Lon, end.Lat, end.Lon, err)
	}

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch route from (%f,%f) to (%f,%f): %w", 
			start.Lat, start.Lon, end.Lat, end.Lon, err)
	}
	defer resp.Body.Close()

	// Parse the JSON response
	var result OSRMGeoJSON
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse routing response from (%f,%f) to (%f,%f): %w", 
			start.Lat, start.Lon, end.Lat, end.Lon, err)
	}

	// Check if any routes were returned
	if len(result.Routes) == 0 {
		return nil, fmt.Errorf("no route found from (%f,%f) to (%f,%f)", 
			start.Lat, start.Lon, end.Lat, end.Lon)
	}

	// Convert GeoJSON coordinates ([lon, lat]) to Point structs
	var points []Point
	for _, coord := range result.Routes[0].Geometry.Coordinates {
		points = append(points, Point{Lon: coord[0], Lat: coord[1]})
	}
	
	return points, nil
}

func calculateBounds(points []Point) (minLat, maxLat, minLon, maxLon float64) {
	if len(points) == 0 { return 0,0,0,0 }
	minLat, maxLat = points[0].Lat, points[0].Lat
	minLon, maxLon = points[0].Lon, points[0].Lon

	for _, p := range points {
		if p.Lat < minLat { minLat = p.Lat }
		if p.Lat > maxLat { maxLat = p.Lat }
		if p.Lon < minLon { minLon = p.Lon }
		if p.Lon > maxLon { maxLon = p.Lon }
	}
	return
}

// validateAddress checks if an address is non-empty and not just whitespace
func validateAddress(address string) bool {
	return strings.TrimSpace(address) != ""
}

func main() {
	// Default addresses for demonstration purposes (Requirement 1.2)
	origin := "Av. Paulista, Sao Paulo"
	dest := "Parque Ibirapuera, Sao Paulo"

	// Parse command-line arguments (Requirement 1.1)
	// Expected format: program <origin> <destination>
	if len(os.Args) > 1 {
		// Validate argument count
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "Error: Both origin and destination addresses are required\n")
			fmt.Fprintf(os.Stderr, "Usage: %s <origin> <destination>\n", os.Args[0])
			fmt.Fprintf(os.Stderr, "Example: %s \"123 Main St\" \"456 Oak Ave\"\n", os.Args[0])
			os.Exit(1)
		}

		// Extract addresses from arguments
		origin = os.Args[1]
		dest = os.Args[2]

		// Validate that addresses are non-empty (Requirement 1.4)
		if !validateAddress(origin) {
			fmt.Fprintf(os.Stderr, "Error: Origin address cannot be empty or whitespace only\n")
			os.Exit(1)
		}
		if !validateAddress(dest) {
			fmt.Fprintf(os.Stderr, "Error: Destination address cannot be empty or whitespace only\n")
			os.Exit(1)
		}
	}

	// Initialize and run the Bubble Tea program
	p := tea.NewProgram(initialModel(origin, dest), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Erro: %v\n", err)
		os.Exit(1)
	}
}
