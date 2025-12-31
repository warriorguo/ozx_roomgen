package roombridgegen

import (
	"fmt"
	"strings"
)

// PrintGrid prints a visual representation of the grid
func PrintGrid(grid [][]int) string {
	if len(grid) == 0 {
		return ""
	}

	var sb strings.Builder

	// Print top border
	sb.WriteString("+")
	for x := 0; x < len(grid[0]); x++ {
		sb.WriteString("-")
	}
	sb.WriteString("+\n")

	// Print grid
	for y := 0; y < len(grid); y++ {
		sb.WriteString("|")
		for x := 0; x < len(grid[0]); x++ {
			if grid[y][x] == 1 {
				sb.WriteString(".")
			} else {
				sb.WriteString("#")
			}
		}
		sb.WriteString("|\n")
	}

	// Print bottom border
	sb.WriteString("+")
	for x := 0; x < len(grid[0]); x++ {
		sb.WriteString("-")
	}
	sb.WriteString("+\n")

	return sb.String()
}

// PrintGridWithDoors prints a grid with doors marked
func PrintGridWithDoors(grid [][]int, width, height int, doors []DoorPosition) string {
	if len(grid) == 0 {
		return ""
	}

	// Create a copy to mark doors
	display := make([][]rune, height)
	for i := range display {
		display[i] = make([]rune, width)
		for j := range display[i] {
			if grid[i][j] == 1 {
				display[i][j] = '.'
			} else {
				display[i][j] = '#'
			}
		}
	}

	// Mark doors
	for _, door := range doors {
		points := getDoorPointsStatic(door, width, height)
		for _, p := range points {
			display[p.Y][p.X] = 'D'
		}
	}

	var sb strings.Builder

	// Print top border
	sb.WriteString("+")
	for x := 0; x < width; x++ {
		sb.WriteString("-")
	}
	sb.WriteString("+\n")

	// Print grid
	for y := 0; y < height; y++ {
		sb.WriteString("|")
		for x := 0; x < width; x++ {
			sb.WriteRune(display[y][x])
		}
		sb.WriteString("|\n")
	}

	// Print bottom border
	sb.WriteString("+")
	for x := 0; x < width; x++ {
		sb.WriteString("-")
	}
	sb.WriteString("+\n")

	return sb.String()
}

// getDoorPointsStatic is a static version of getDoorPoints
func getDoorPointsStatic(door DoorPosition, width, height int) []Point {
	switch door {
	case Top:
		xMid := (width - 1) / 2
		return []Point{{xMid, 0}, {xMid + 1, 0}}
	case Bottom:
		xMid := (width - 1) / 2
		return []Point{{xMid, height - 1}, {xMid + 1, height - 1}}
	case Left:
		yMid := (height - 1) / 2
		return []Point{{0, yMid}, {0, yMid + 1}}
	case Right:
		yMid := (height - 1) / 2
		return []Point{{width - 1, yMid}, {width - 1, yMid + 1}}
	default:
		return nil
	}
}

// PrintResult prints the final result with metadata
func PrintResult(result *Result) {
	fmt.Println("=== Bridge Room Generator Result ===")
	fmt.Printf("Symmetry Mode Used: %v\n", result.Meta.SymmetryModeUsed)
	fmt.Printf("Total Iterations: %d\n", result.Meta.TotalIterations)
	fmt.Println()

	fmt.Println("Final Grid:")
	fmt.Print(PrintGrid(result.Grid))
	fmt.Println()

	walkable := 0
	total := len(result.Grid) * len(result.Grid[0])
	for y := 0; y < len(result.Grid); y++ {
		for x := 0; x < len(result.Grid[0]); x++ {
			if result.Grid[y][x] == 1 {
				walkable++
			}
		}
	}

	fmt.Printf("Walkable Tiles: %d / %d (%.2f%%)\n", walkable, total, float64(walkable)/float64(total)*100)

	if len(result.Meta.FailureReasons) > 0 {
		fmt.Println("\nFailure Reasons:")
		for _, reason := range result.Meta.FailureReasons {
			fmt.Printf("  - %s\n", reason)
		}
	}
}

// PrintAllSteps prints all generation steps
func PrintAllSteps(result *Result) {
	fmt.Println("=== Generation Steps ===")
	for _, step := range result.Meta.Steps {
		fmt.Printf("\nStep %d: %s\n", step.StepIndex, step.Description)
		if step.Rectangle != nil {
			fmt.Printf("  Rectangle: (%d,%d) to (%d,%d)\n",
				step.Rectangle.X1, step.Rectangle.Y1,
				step.Rectangle.X2, step.Rectangle.Y2)
		}
		fmt.Print(PrintGrid(step.Grid))
	}
}

// ValidateResult validates that the result meets all requirements
func ValidateResult(result *Result, config Config) error {
	grid := result.Grid

	// Set default for walkable area max ratio if not set
	maxRatio := config.WalkableAreaMaxRatio
	if maxRatio == 0 {
		maxRatio = 0.45
	}

	// Check connectivity
	gen := &Generator{
		config: config,
		width:  config.Width,
		height: config.Height,
		grid:   grid,
	}

	if !gen.checkConnectivity() {
		return fmt.Errorf("connectivity check failed: not all doors are connected")
	}

	// Check walkable area ratio
	walkable := 0
	total := len(grid) * len(grid[0])
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[0]); x++ {
			if grid[y][x] == 1 {
				walkable++
			}
		}
	}

	ratio := float64(walkable) / float64(total)
	if ratio > maxRatio {
		return fmt.Errorf("walkable area ratio %.2f exceeds maximum %.2f",
			ratio, maxRatio)
	}

	// Check that door tiles are walkable
	for _, door := range config.OpenDoors {
		points := getDoorPointsStatic(door, config.Width, config.Height)
		for _, p := range points {
			if grid[p.Y][p.X] != 1 {
				return fmt.Errorf("door %v at (%d,%d) is not walkable", door, p.X, p.Y)
			}
		}
	}

	return nil
}
