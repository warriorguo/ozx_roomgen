package roombridgegen

import (
	"errors"
	"fmt"
	"math/rand"
)

// DoorPosition represents the position of a door on the room edge
type DoorPosition int

const (
	Top DoorPosition = iota
	Bottom
	Left
	Right
)

func (d DoorPosition) String() string {
	switch d {
	case Top:
		return "Top"
	case Bottom:
		return "Bottom"
	case Left:
		return "Left"
	case Right:
		return "Right"
	default:
		return "Unknown"
	}
}

// Point represents a 2D coordinate
type Point struct {
	X, Y int
}

// Rectangle represents a rectangle area
type Rectangle struct {
	X1, Y1, X2, Y2 int // (X1,Y1) is top-left, (X2,Y2) is bottom-right (inclusive)
}

// SymmetryMode defines how the generator should handle symmetry
type SymmetryMode int

const (
	Auto     SymmetryMode = iota // Auto-select based on door combination
	PreferLR                     // Prefer left-right symmetry
	PreferUD                     // Prefer up-down symmetry
	BothLRUD                     // Both left-right and up-down symmetry (4-way symmetry)
	None                         // No symmetry requirement
)

func (s SymmetryMode) String() string {
	switch s {
	case PreferLR:
		return "PreferLR"
	case PreferUD:
		return "PreferUD"
	case BothLRUD:
		return "BothLRUD"
	case Auto:
		return "Auto"
	case None:
		return "None"
	default:
		return "Unknown"
	}
}

// Config holds the configuration for the bridge room generator
type Config struct {
	// Required parameters
	Width     int            // Room width
	Height    int            // Room height
	OpenDoors []DoorPosition // Which doors are open (2-4 doors)

	// Previous generation data (nil if first generation)
	PreviousGrid [][]int

	// Optional parameters
	SymmetryMode         SymmetryMode
	BridgeWidthMaxRatio  float64 // Max bridge width as ratio of room dimension (default 0.35)
	BaseBridgeWidthRange [2]int  // [min, max] for base bridge width (default [1, 3])
	ExtraRects           int     // Number of extra rectangles to add (default 3-8 random)
	ExtraRectSizeRange   struct {
		MinW, MinH, MaxW, MaxH int
	}
	EnsureConnectivity   bool    // Ensure connectivity after each iteration (default true)
	WalkableAreaMaxRatio float64 // Max walkable area ratio (default 0.45)
	MaxRetries           int     // Max retries per iteration (default 1000000)
}

// GenerationStep represents a single step in the generation process
type GenerationStep struct {
	StepIndex   int
	Description string
	Grid        [][]int
	Rectangle   *Rectangle // The rectangle added in this step (if any)
}

// Meta contains metadata about the generation process
type Meta struct {
	SymmetryModeUsed SymmetryMode
	Steps            []GenerationStep
	FailureReasons   []string
	BridgeWidth      int
	TotalIterations  int
}

// Result represents the final output of the generator
type Result struct {
	Grid [][]int
	Meta Meta
}

// Generator is the main bridge room generator
type Generator struct {
	config Config
	width  int
	height int
	grid   [][]int
	steps  []GenerationStep
	rng    *rand.Rand
}

// NewGenerator creates a new bridge room generator
func NewGenerator(config Config) (*Generator, error) {
	// Validate required parameters
	if config.Width < 7 || config.Height < 7 {
		return nil, errors.New("width and height must be at least 7")
	}

	if len(config.OpenDoors) < 2 || len(config.OpenDoors) > 4 {
		return nil, errors.New("must have 2-4 open doors")
	}

	// Check for duplicate doors
	doorMap := make(map[DoorPosition]bool)
	for _, door := range config.OpenDoors {
		if doorMap[door] {
			return nil, fmt.Errorf("duplicate door: %v", door)
		}
		doorMap[door] = true
	}

	// Set defaults
	if config.BridgeWidthMaxRatio == 0 {
		config.BridgeWidthMaxRatio = 0.35
	}
	if config.BaseBridgeWidthRange[0] == 0 {
		config.BaseBridgeWidthRange = [2]int{1, 3}
	}
	if config.ExtraRects == 0 {
		config.ExtraRects = 2 + rand.Intn(8) // 3-8
	}
	if config.ExtraRectSizeRange.MinW == 0 {
		config.ExtraRectSizeRange.MinW = 1
		config.ExtraRectSizeRange.MinH = 1
		config.ExtraRectSizeRange.MaxW = config.Width / 3
		config.ExtraRectSizeRange.MaxH = config.Height / 3
	}
	if config.WalkableAreaMaxRatio == 0 {
		config.WalkableAreaMaxRatio = 0.45
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 1000000
	}

	// Default to ensure connectivity
	config.EnsureConnectivity = true

	gen := &Generator{
		config: config,
		width:  config.Width,
		height: config.Height,
		rng:    rand.New(rand.NewSource(rand.Int63())),
	}

	return gen, nil
}

// Generate runs the generation process
func (g *Generator) Generate() (*Result, error) {
	// Initialize grid
	if g.config.PreviousGrid != nil {
		g.grid = copyGrid(g.config.PreviousGrid)
	} else {
		g.grid = make([][]int, g.height)
		for i := range g.grid {
			g.grid[i] = make([]int, g.width)
		}

		// Place door tiles
		for _, door := range g.config.OpenDoors {
			doorPoints := g.getDoorPoints(door)
			for _, p := range doorPoints {
				g.grid[p.Y][p.X] = 1
			}
		}

		// Record initial step
		g.steps = append(g.steps, GenerationStep{
			StepIndex:   0,
			Description: "Initial grid with door tiles",
			Grid:        copyGrid(g.grid),
		})
	}

	// Determine symmetry mode
	symmetryMode := g.determineSymmetryMode()

	// Generate base bridge (only if previous grid is nil)
	if g.config.PreviousGrid == nil {
		if err := g.generateBaseBridge(symmetryMode); err != nil {
			return nil, err
		}
	}

	// Add extra rectangles
	if err := g.addExtraRectangles(symmetryMode); err != nil {
		return nil, err
	}

	// Final validation
	if !g.checkConnectivity() {
		return nil, errors.New("final grid does not satisfy connectivity")
	}

	return &Result{
		Grid: g.grid,
		Meta: Meta{
			SymmetryModeUsed: symmetryMode,
			Steps:            g.steps,
			TotalIterations:  len(g.steps),
		},
	}, nil
}

// getDoorPoints returns the two points that represent a door
func (g *Generator) getDoorPoints(door DoorPosition) []Point {
	switch door {
	case Top:
		xMid := (g.width - 1) / 2
		return []Point{{xMid, 0}, {xMid + 1, 0}}
	case Bottom:
		xMid := (g.width - 1) / 2
		return []Point{{xMid, g.height - 1}, {xMid + 1, g.height - 1}}
	case Left:
		yMid := (g.height - 1) / 2
		return []Point{{0, yMid}, {0, yMid + 1}}
	case Right:
		yMid := (g.height - 1) / 2
		return []Point{{g.width - 1, yMid}, {g.width - 1, yMid + 1}}
	default:
		return nil
	}
}

// copyGrid creates a deep copy of a grid
func copyGrid(grid [][]int) [][]int {
	newGrid := make([][]int, len(grid))
	for i := range grid {
		newGrid[i] = make([]int, len(grid[i]))
		copy(newGrid[i], grid[i])
	}
	return newGrid
}
