# Bridge Room Generator

A Go library for generating bridge-shaped tile-based room layouts with configurable doors and symmetry.

## Features

- Generate w×h 2D tile grids with walkable (1) and non-walkable (0) tiles
- Support for 2-4 doors at room edges (Top, Bottom, Left, Right)
- Multiple bridge types:
  - **Vertical bridges** (connecting Top ↔ Bottom)
  - **Horizontal bridges** (connecting Left ↔ Right)
  - **L-shaped bridges** (for corner door combinations)
  - **Multi-door layouts** (3-4 doors with support bridges)
- Configurable symmetry modes (Left-Right, Up-Down, Auto, None)
- Iterative generation (build upon previous grids)
- Step-by-step generation history for debugging/visualization

## Installation

```bash
go get github.com/warriorguo/roombridgegen
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/warriorguo/roombridgegen"
)

func main() {
    // Create configuration
    config := roombridgegen.Config{
        Width:     15,
        Height:    11,
        OpenDoors: []roombridgegen.DoorPosition{
            roombridgegen.Top,
            roombridgegen.Bottom,
        },
    }

    // Create generator
    gen, err := roombridgegen.NewGenerator(config)
    if err != nil {
        panic(err)
    }

    // Generate room
    result, err := gen.Generate()
    if err != nil {
        panic(err)
    }

    // Print result
    roombridgegen.PrintResult(result)
}
```

## Configuration Options

### Required Parameters

- `Width` (int): Room width (must be ≥ 7)
- `Height` (int): Room height (must be ≥ 7)
- `OpenDoors` ([]DoorPosition): Which doors are open (2-4 doors)

### Optional Parameters

- `PreviousGrid` ([][]int): Previous generation data (nil for first generation)
- `SymmetryMode` (SymmetryMode): Symmetry preference
  - `PreferLR`: Prefer left-right symmetry
  - `PreferUD`: Prefer up-down symmetry
  - `Auto`: Auto-select based on door combination (default)
  - `None`: No symmetry requirement
- `BridgeWidthMaxRatio` (float64): Max bridge width as ratio of room dimension (default: 0.35)
- `BaseBridgeWidthRange` ([2]int): [min, max] for base bridge width (default: [1, 3])
- `ExtraRects` (int): Number of extra rectangles to add (default: 3-8 random)
- `ExtraRectSizeRange`: Size range for extra rectangles
  - `MinW`, `MinH`: Minimum width/height (default: 1)
  - `MaxW`, `MaxH`: Maximum width/height (default: width/3, height/3)
- `WalkableAreaMaxRatio` (float64): Max walkable area ratio (default: 0.45)
- `MaxRetries` (int): Max retries per iteration (default: 1,000,000)

## Door Positions

Doors are located at the midpoint of each edge:

- **Top**: At (floor((w-1)/2), 0) and (floor((w-1)/2)+1, 0)
- **Bottom**: At (floor((w-1)/2), h-1) and (floor((w-1)/2)+1, h-1)
- **Left**: At (0, floor((h-1)/2)) and (0, floor((h-1)/2)+1)
- **Right**: At (w-1, floor((h-1)/2)) and (w-1, floor((h-1)/2)+1)

Each door occupies two adjacent tiles, which are always set to walkable (1).

## Examples

### Example 1: Vertical Bridge

```go
config := roombridgegen.Config{
    Width:     15,
    Height:    11,
    OpenDoors: []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Bottom},
}
```

Output:
```
+---------------+
|#######D#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######.#######|
|#######D#######|
+---------------+
```

### Example 2: L-Shaped Bridge

```go
config := roombridgegen.Config{
    Width:     15,
    Height:    11,
    OpenDoors: []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Left},
}
```

### Example 3: All Four Doors

```go
config := roombridgegen.Config{
    Width:     20,
    Height:    15,
    OpenDoors: []roombridgegen.DoorPosition{
        roombridgegen.Top, roombridgegen.Bottom,
        roombridgegen.Left, roombridgegen.Right,
    },
}
```

### Example 4: Iterative Generation

```go
// First generation
config := roombridgegen.Config{
    Width:      15,
    Height:     11,
    OpenDoors:  []roombridgegen.DoorPosition{roombridgegen.Top, roombridgegen.Bottom},
    ExtraRects: 2,
}

gen1, _ := roombridgegen.NewGenerator(config)
result1, _ := gen1.Generate()

// Second generation (build upon first)
config.PreviousGrid = result1.Grid
config.ExtraRects = 3

gen2, _ := roombridgegen.NewGenerator(config)
result2, _ := gen2.Generate()
```

## Validation

The library includes validation to ensure:

1. **Connectivity**: All open doors are mutually reachable via 4-neighborhood (up/down/left/right) movement
2. **Bridge-like structure**: Walkable area stays within configured limits
3. **Bridge width constraints**: Bridge width respects the maximum ratio
4. **Door accessibility**: All door tiles are walkable

```go
if err := roombridgegen.ValidateResult(result, config); err != nil {
    fmt.Printf("Validation failed: %v\n", err)
}
```

## Testing

Run the test suite:

```bash
go test -v
```

Test cases included:
- **Case A**: Top + Bottom doors (vertical bridge)
- **Case B**: Left + Right doors (horizontal bridge)
- **Case C**: Three doors (Top + Left + Right)
- **Case D**: All four doors
- **Case E**: Corner-only combinations
- Invalid input handling
- Iterative generation
- Large rooms
- Different symmetry modes

## Visualization

The library provides utility functions for visualization:

```go
// Print the grid
fmt.Print(roombridgegen.PrintGrid(result.Grid))

// Print with door markers
fmt.Print(roombridgegen.PrintGridWithDoors(result.Grid, width, height, doors))

// Print full result with metadata
roombridgegen.PrintResult(result)

// Print all generation steps
roombridgegen.PrintAllSteps(result)
```

Legend:
- `.` = Walkable tile (1)
- `#` = Non-walkable tile (0)
- `D` = Door position

## Generation Process

1. **Initialization**: Create empty grid with door tiles marked as walkable
2. **Base Bridge Generation**:
   - Determine bridge type based on door combination
   - Generate main bridge connecting primary doors
   - Apply symmetry if configured
3. **Iterative Enhancement**:
   - Add extra rectangles to create variety
   - Maintain connectivity and bridge-like constraints
   - Apply symmetry to each addition
4. **Validation**: Verify all requirements are met

Each step is recorded in `result.Meta.Steps` for debugging and visualization.

## Algorithm Details

### Connectivity Check
Uses BFS (Breadth-First Search) from the first door point to verify all door points are reachable.

### Bridge Types

1. **Vertical Bridge**: Narrow vertical rectangle connecting top/bottom doors
2. **Horizontal Bridge**: Narrow horizontal rectangle connecting left/right doors
3. **L-Shaped Bridge**: Two rectangles forming an L to connect corner doors
4. **Support Bridges**: Additional narrow bridges for 3-4 door combinations

### Symmetry Application

- **Left-Right Symmetry**: Mirror tiles across vertical center axis
- **Up-Down Symmetry**: Mirror tiles across horizontal center axis
- Applied after each generation step when enabled

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.
