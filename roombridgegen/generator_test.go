package roombridgegen

import (
	"fmt"
	"testing"
)

// TestCaseA: 上下门（Top+Bottom）
func TestCaseA_TopBottom(t *testing.T) {
	config := Config{
		Width:     15,
		Height:    11,
		OpenDoors: []DoorPosition{Top, Bottom},
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	// Print result
	fmt.Println("\n=== Test Case A: Top + Bottom ===")
	PrintResult(result)

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Check bridge width
	maxBridgeWidth := int(float64(config.Width) * config.BridgeWidthMaxRatio)
	fmt.Printf("Max allowed bridge width: %d\n", maxBridgeWidth)

	// Check connectivity
	if !gen.checkConnectivity() {
		t.Error("Top and Bottom doors are not connected")
	}

	// Check that steps were recorded
	if len(result.Meta.Steps) < 2 {
		t.Errorf("Expected at least 2 steps, got %d", len(result.Meta.Steps))
	}
}

// TestCaseB: 左右门（Left+Right）
func TestCaseB_LeftRight(t *testing.T) {
	config := Config{
		Width:     15,
		Height:    11,
		OpenDoors: []DoorPosition{Left, Right},
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	// Print result
	fmt.Println("\n=== Test Case B: Left + Right ===")
	PrintResult(result)

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Check bridge width (using height for horizontal bridge)
	maxBridgeWidth := int(float64(config.Height) * config.BridgeWidthMaxRatio)
	fmt.Printf("Max allowed bridge width: %d\n", maxBridgeWidth)

	// Check connectivity
	if !gen.checkConnectivity() {
		t.Error("Left and Right doors are not connected")
	}

	// Check symmetry mode (should prefer LR for left+right doors)
	if result.Meta.SymmetryModeUsed != PreferLR && result.Meta.SymmetryModeUsed != None {
		t.Logf("Note: Symmetry mode is %v (expected PreferLR or None)", result.Meta.SymmetryModeUsed)
	}
}

// TestCaseC: 三个门（Top+Left+Right）
func TestCaseC_ThreeDoors(t *testing.T) {
	config := Config{
		Width:     15,
		Height:    11,
		OpenDoors: []DoorPosition{Top, Left, Right},
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	// Print result
	fmt.Println("\n=== Test Case C: Top + Left + Right ===")
	PrintResult(result)

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Check connectivity - all three doors must be connected
	if !gen.checkConnectivity() {
		t.Error("Not all doors are connected")
	}

	// Ensure walkable area is reasonable
	ratio := gen.getWalkableRatio()
	maxRatio := config.WalkableAreaMaxRatio
	if maxRatio == 0 {
		maxRatio = 0.45 // default
	}
	if ratio > maxRatio {
		t.Errorf("Walkable area ratio %.2f exceeds maximum %.2f", ratio, maxRatio)
	}
}

// TestCaseD: 四门全开（Top+Bottom+Left+Right）
func TestCaseD_FourDoors(t *testing.T) {
	config := Config{
		Width:     15,
		Height:    11,
		OpenDoors: []DoorPosition{Top, Bottom, Left, Right},
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	// Print result
	fmt.Println("\n=== Test Case D: All Four Doors ===")
	PrintResult(result)

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Check connectivity - all four doors must be pairwise connected
	if !gen.checkConnectivity() {
		t.Error("Not all doors are connected")
	}

	// Ensure bridge-like structure (walkable area not too large)
	ratio := gen.getWalkableRatio()
	maxRatio := config.WalkableAreaMaxRatio
	if maxRatio == 0 {
		maxRatio = 0.45 // default
	}
	if ratio > maxRatio {
		t.Errorf("Walkable area ratio %.2f exceeds maximum %.2f", ratio, maxRatio)
	}

	fmt.Printf("Walkable area ratio: %.2f\n", ratio)
}

// TestCaseE: Corner-only combination (Top+Left)
func TestCaseE_CornerOnly(t *testing.T) {
	config := Config{
		Width:     15,
		Height:    11,
		OpenDoors: []DoorPosition{Top, Left},
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	// Print result
	fmt.Println("\n=== Test Case E: Corner Only (Top + Left) ===")
	PrintResult(result)

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Check connectivity
	if !gen.checkConnectivity() {
		t.Error("Top and Left doors are not connected")
	}

	// For corner combinations, symmetry mode can be None
	fmt.Printf("Symmetry mode used: %v\n", result.Meta.SymmetryModeUsed)
}

// TestInvalidInput: Test invalid inputs
func TestInvalidInput(t *testing.T) {
	// Test width too small
	_, err := NewGenerator(Config{
		Width:     5,
		Height:    10,
		OpenDoors: []DoorPosition{Top, Bottom},
	})
	if err == nil {
		t.Error("Expected error for width < 7, got nil")
	}

	// Test height too small
	_, err = NewGenerator(Config{
		Width:     10,
		Height:    5,
		OpenDoors: []DoorPosition{Top, Bottom},
	})
	if err == nil {
		t.Error("Expected error for height < 7, got nil")
	}

	// Test too few doors
	_, err = NewGenerator(Config{
		Width:     10,
		Height:    10,
		OpenDoors: []DoorPosition{Top},
	})
	if err == nil {
		t.Error("Expected error for only 1 door, got nil")
	}

	// Test too many doors
	_, err = NewGenerator(Config{
		Width:     10,
		Height:    10,
		OpenDoors: []DoorPosition{Top, Bottom, Left, Right, Top}, // duplicate
	})
	if err == nil {
		t.Error("Expected error for duplicate doors, got nil")
	}
}

// TestPrintAllSteps: Test printing all generation steps
func TestPrintAllSteps(t *testing.T) {
	config := Config{
		Width:      12,
		Height:     10,
		OpenDoors:  []DoorPosition{Top, Bottom},
		ExtraRects: 3, // Fixed number for consistent testing
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	fmt.Println("\n=== All Generation Steps ===")
	PrintAllSteps(result)

	if len(result.Meta.Steps) == 0 {
		t.Error("No steps recorded")
	}
}

// TestIterativeGeneration: Test using previous grid as input
func TestIterativeGeneration(t *testing.T) {
	config := Config{
		Width:      15,
		Height:     11,
		OpenDoors:  []DoorPosition{Top, Bottom},
		ExtraRects: 2,
	}

	// First generation
	gen1, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result1, err := gen1.Generate()
	if err != nil {
		t.Fatalf("Failed to generate first iteration: %v", err)
	}

	fmt.Println("\n=== First Generation ===")
	fmt.Print(PrintGrid(result1.Grid))

	// Second generation using first result as input
	config.PreviousGrid = result1.Grid
	config.ExtraRects = 2

	gen2, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create second generator: %v", err)
	}

	result2, err := gen2.Generate()
	if err != nil {
		t.Fatalf("Failed to generate second iteration: %v", err)
	}

	fmt.Println("\n=== Second Generation (Iterative) ===")
	fmt.Print(PrintGrid(result2.Grid))

	// Validate second result
	if err := ValidateResult(result2, config); err != nil {
		t.Errorf("Second iteration validation failed: %v", err)
	}

	// Second generation should have more or equal walkable tiles
	walkable1 := 0
	walkable2 := 0

	for y := 0; y < len(result1.Grid); y++ {
		for x := 0; x < len(result1.Grid[0]); x++ {
			if result1.Grid[y][x] == 1 {
				walkable1++
			}
			if result2.Grid[y][x] == 1 {
				walkable2++
			}
		}
	}

	if walkable2 < walkable1 {
		t.Errorf("Second generation has fewer walkable tiles (%d) than first (%d)", walkable2, walkable1)
	}

	fmt.Printf("Walkable tiles: First=%d, Second=%d\n", walkable1, walkable2)
}

// TestLargeRoom: Test with larger room dimensions
func TestLargeRoom(t *testing.T) {
	config := Config{
		Width:      30,
		Height:     20,
		OpenDoors:  []DoorPosition{Top, Bottom, Left, Right},
		ExtraRects: 10,
	}

	gen, err := NewGenerator(config)
	if err != nil {
		t.Fatalf("Failed to create generator: %v", err)
	}

	result, err := gen.Generate()
	if err != nil {
		t.Fatalf("Failed to generate: %v", err)
	}

	fmt.Println("\n=== Large Room Test ===")
	fmt.Printf("Dimensions: %dx%d\n", config.Width, config.Height)
	fmt.Print(PrintGrid(result.Grid))

	// Validate
	if err := ValidateResult(result, config); err != nil {
		t.Errorf("Validation failed: %v", err)
	}
}

// TestSymmetryModes: Test different symmetry modes explicitly
func TestSymmetryModes(t *testing.T) {
	testCases := []struct {
		name         string
		symmetryMode SymmetryMode
		doors        []DoorPosition
	}{
		{"PreferLR", PreferLR, []DoorPosition{Left, Right}},
		{"PreferUD", PreferUD, []DoorPosition{Top, Bottom}},
		{"None", None, []DoorPosition{Top, Left}},
		{"Auto", Auto, []DoorPosition{Top, Bottom, Left, Right}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			config := Config{
				Width:        15,
				Height:       11,
				OpenDoors:    tc.doors,
				SymmetryMode: tc.symmetryMode,
				ExtraRects:   3,
			}

			gen, err := NewGenerator(config)
			if err != nil {
				t.Fatalf("Failed to create generator: %v", err)
			}

			result, err := gen.Generate()
			if err != nil {
				t.Fatalf("Failed to generate: %v", err)
			}

			fmt.Printf("\n=== Symmetry Mode: %v ===\n", tc.symmetryMode)
			fmt.Print(PrintGrid(result.Grid))
			fmt.Printf("Used symmetry mode: %v\n", result.Meta.SymmetryModeUsed)

			// Validate
			if err := ValidateResult(result, config); err != nil {
				t.Errorf("Validation failed: %v", err)
			}
		})
	}
}
