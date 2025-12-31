package roombridgegen

import (
	"fmt"
	"testing"
)

func TestDebugConnectivity(t *testing.T) {
	config := Config{
		Width:      15,
		Height:     11,
		OpenDoors:  []DoorPosition{Top, Bottom},
		ExtraRects: 0, // No extra rectangles to isolate the problem
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	// Initialize grid manually to debug
	gen.grid = make([][]int, gen.height)
	for i := range gen.grid {
		gen.grid[i] = make([]int, gen.width)
	}

	// Place door tiles
	for _, door := range gen.config.OpenDoors {
		doorPoints := gen.getDoorPoints(door)
		fmt.Printf("Door %v points: %v\n", door, doorPoints)
		for _, p := range doorPoints {
			gen.grid[p.Y][p.X] = 1
		}
	}

	fmt.Println("\nAfter placing doors:")
	fmt.Print(PrintGrid(gen.grid))
	fmt.Printf("Connectivity: %v\n\n", gen.checkConnectivity())

	// Generate base bridge
	symmetryMode := gen.determineSymmetryMode()
	fmt.Printf("Symmetry mode: %v\n", symmetryMode)

	if err := gen.generateBaseBridge(symmetryMode); err != nil {
		t.Fatalf("Failed to generate base bridge: %v", err)
	}

	fmt.Println("\nAfter base bridge:")
	fmt.Print(PrintGrid(gen.grid))
	fmt.Printf("Connectivity: %v\n", gen.checkConnectivity())
}

func TestDebugFullGenerate(t *testing.T) {
	config := Config{
		Width:      15,
		Height:     11,
		OpenDoors:  []DoorPosition{Top, Bottom},
		ExtraRects: 3,
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	fmt.Println("\nFinal result:")
	fmt.Print(PrintGrid(result.Grid))
	fmt.Printf("Connectivity: %v\n", gen.checkConnectivity())
	fmt.Printf("Number of steps: %d\n", len(result.Meta.Steps))

	for i, step := range result.Meta.Steps {
		fmt.Printf("\nStep %d: %s\n", i, step.Description)
	}
}
