# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Commands

### Testing
```bash
# Run all tests
go test -v

# Run specific test cases
go test -v -run TestCaseA    # Top+Bottom doors (vertical bridge)
go test -v -run TestCaseB    # Left+Right doors (horizontal bridge) 
go test -v -run TestCaseC    # Three doors
go test -v -run TestCaseD    # All four doors
go test -v -run TestCaseE    # Corner door combinations

# Run debug test (generates sample output)
go test -v -run TestDebug
```

### Running Examples
```bash
cd example
go run main.go
```

### Module Management
```bash
go mod tidy     # Clean up dependencies
go mod init     # Initialize new module (if needed)
```

## Code Architecture

### Core Components

**Generator (`generator.go`)**: Main entry point containing the `Config` struct and `Generator` type. Handles configuration validation and orchestrates the generation process.

**Bridge Generation (`bridge.go`)**: Contains bridge-type determination logic and symmetry handling. Automatically selects appropriate bridge patterns based on door combinations (vertical, horizontal, L-shaped, or cross patterns).

**Connectivity (`connectivity.go`)**: Implements BFS-based connectivity validation to ensure all doors are reachable via 4-neighborhood movement.

**Symmetry (`symmetry.go`)**: Handles left-right and up-down symmetry application during generation steps.

**Utilities (`utils.go`)**: Contains visualization functions, validation logic, and grid manipulation helpers.

### Key Types

- `Config`: Holds all generation parameters including dimensions, doors, symmetry modes, and constraints
- `Generator`: Stateful generator instance with internal grid and metadata
- `Result`: Contains the final grid plus generation metadata and step history
- `DoorPosition`: Enum for Top/Bottom/Left/Right door positions
- `SymmetryMode`: Controls symmetry behavior (PreferLR/PreferUD/BothLRUD/Auto/None)

### Generation Algorithm

1. **Initialization**: Creates empty grid with door tiles marked as walkable
2. **Base Bridge**: Generates primary bridge connecting doors based on door combination pattern
3. **Iterative Enhancement**: Adds extra rectangles while maintaining connectivity and bridge constraints
4. **Symmetry Application**: Applies chosen symmetry mode after each generation step
5. **Validation**: Verifies connectivity, bridge width constraints, and walkable area ratios

### Bridge Types

The generator automatically selects bridge patterns:
- **Vertical Bridge**: Connects Top↔Bottom doors with narrow vertical corridor
- **Horizontal Bridge**: Connects Left↔Right doors with narrow horizontal corridor  
- **L-Shaped Bridge**: Connects corner doors (e.g., Top+Left) with L-shaped path
- **Multi-Door Layouts**: Handles 3-4 door combinations with support bridges

### Validation Requirements

All generated rooms must satisfy:
- **Connectivity**: All doors reachable via 4-neighborhood BFS
- **Bridge Width**: Width ≤ floor(dimension × BridgeWidthMaxRatio)
- **Walkable Area**: Total walkable tiles ≤ WalkableAreaMaxRatio × total area
- **Door Accessibility**: All door tiles must be walkable (value = 1)

### Symmetry Modes

- **PreferLR**: Left-right symmetry only
- **PreferUD**: Up-down symmetry only  
- **BothLRUD**: Both left-right AND up-down symmetry (4-way symmetry)
- **Auto**: Automatically selects BothLRUD for opposing door pairs (Top+Bottom, Left+Right, or all four doors)
- **None**: No symmetry requirements

### Configuration Constraints

- Minimum room dimensions: 7×7
- Door count: 2-4 doors required
- No duplicate door positions
- Bridge width ratio: default 0.35 (35% of room dimension)
- Walkable area ratio: default 0.45 (45% of total area)