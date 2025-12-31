package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/atotto/clipboard"
	"github.com/warriorguo/roombridgegen"
)

func main() {
	fmt.Println("=== Bridge Room Generator Example ===\n")

	// Example 1: Simple vertical bridge (Top + Bottom)
	fmt.Println("Example 1: Vertical Bridge (Top + Bottom)")
	fmt.Println("------------------------------------------")
	runExample(roombridgegen.Config{
		Width:     20,
		Height:    12,
		OpenDoors: []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Bottom},
	})

	if true {
		return
	}

	// Example 2: Horizontal bridge (Left + Right)
	fmt.Println("\nExample 2: Horizontal Bridge (Left + Right)")
	fmt.Println("------------------------------------------")
	runExample(roombridgegen.Config{
		Width:     20,
		Height:    12,
		OpenDoors: []roombridgegen.DoorPosition{roombridgegen.Left, roombridgegen.Right},
	})

	// Example 3: Corner bridge (Top + Left)
	fmt.Println("\nExample 3: L-Shaped Bridge (Top + Left)")
	fmt.Println("------------------------------------------")
	runExample(roombridgegen.Config{
		Width:     20,
		Height:    12,
		OpenDoors: []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Left},
	})

	// Example 4: All four doors
	fmt.Println("\nExample 4: All Four Doors")
	fmt.Println("------------------------------------------")
	runExample(roombridgegen.Config{
		Width:  20,
		Height: 12,
		OpenDoors: []roombridgegen.DoorPosition{
			roombridgegen.Top,
			roombridgegen.Bottom,
			roombridgegen.Left,
			roombridgegen.Right,
		},
		ExtraRects: 8,
	})

	// Example 5: Iterative generation
	// fmt.Println("\nExample 5: Iterative Generation")
	// fmt.Println("------------------------------------------")
	// runIterativeExample()

	// Example 6: Custom symmetry mode
	fmt.Println("\nExample 6: Custom Symmetry (No Symmetry)")
	fmt.Println("------------------------------------------")
	runExample(roombridgegen.Config{
		Width:        20,
		Height:       12,
		OpenDoors:    []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Right},
		SymmetryMode: roombridgegen.None,
		ExtraRects:   5,
	})
}

func copyToClipBoard(result *roombridgegen.Result) {
	const tpl = `{"name":"exported-template","payload":{"ground":%s,"static":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]],"turret":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]],"mobGround":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]],"mobAir":[[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]],"doors":{"top":0,"right":0,"bottom":0,"left":0},"attributes":{"boss":false,"elite":false,"mob":false,"treasure":false,"teleport":false,"story":false},"roomType":"full","tileProperties":[[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null],[null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null]],"meta":{"name":"exported-template","version":1,"width":20,"height":12}}}`
	bs, err := json.Marshal(result.Grid)
	if err != nil {
		log.Printf("Error marshaling grid: %v\n", err)
		return
	}

	if err := clipboard.WriteAll(fmt.Sprintf(tpl, string(bs))); err != nil {
		log.Printf("Error copying to clipboard: %v\n", err)
	}
}

func runExample(config roombridgegen.Config) {
	gen, err := roombridgegen.NewGenerator(config)
	if err != nil {
		log.Printf("Error creating generator: %v\n", err)
		return
	}

	result, err := gen.Generate()
	if err != nil {
		log.Printf("Error generating: %v\n", err)
		return
	}

	roombridgegen.PrintResult(result)
	copyToClipBoard(result)
	// Validate the result
	if err := roombridgegen.ValidateResult(result, config); err != nil {
		fmt.Printf("⚠️  Validation warning: %v\n", err)
	} else {
		fmt.Println("✓ Result validated successfully")
	}
}

func runIterativeExample() {
	config := roombridgegen.Config{
		Width:      20,
		Height:     12,
		OpenDoors:  []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Bottom},
		ExtraRects: 2,
	}

	// First generation
	fmt.Println("First iteration:")
	gen1, err := roombridgegen.NewGenerator(config)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	result1, err := gen1.Generate()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	fmt.Print(roombridgegen.PrintGrid(result1.Grid))

	// Second generation (using previous grid)
	fmt.Println("\nSecond iteration (building on previous):")
	config.PreviousGrid = result1.Grid
	config.ExtraRects = 3

	gen2, err := roombridgegen.NewGenerator(config)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	result2, err := gen2.Generate()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	fmt.Print(roombridgegen.PrintGrid(result2.Grid))

	// Third generation
	fmt.Println("\nThird iteration:")
	config.PreviousGrid = result2.Grid
	config.ExtraRects = 2

	gen3, err := roombridgegen.NewGenerator(config)
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	result3, err := gen3.Generate()
	if err != nil {
		log.Printf("Error: %v\n", err)
		return
	}

	roombridgegen.PrintResult(result3)

	if err := roombridgegen.ValidateResult(result3, config); err != nil {
		fmt.Printf("⚠️  Validation warning: %v\n", err)
	} else {
		fmt.Println("✓ Final result validated successfully")
	}
}
