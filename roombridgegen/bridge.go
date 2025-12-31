package roombridgegen

import (
	"fmt"
)

// determineSymmetryMode determines which symmetry mode to use
func (g *Generator) determineSymmetryMode() SymmetryMode {
	if g.config.SymmetryMode != Auto {
		return g.config.SymmetryMode
	}

	// Check if doors support a natural symmetry
	hasTop := false
	hasBottom := false
	hasLeft := false
	hasRight := false

	for _, door := range g.config.OpenDoors {
		switch door {
		case Top:
			hasTop = true
		case Bottom:
			hasBottom = true
		case Left:
			hasLeft = true
		case Right:
			hasRight = true
		}
	}

	// If only left+right, prefer BothLRUD symmetry
	if hasLeft && hasRight && !hasTop && !hasBottom {
		return BothLRUD
	}

	// If only top+bottom, prefer BothLRUD symmetry
	if hasTop && hasBottom && !hasLeft && !hasRight {
		return BothLRUD
	}

	// If all four doors, prefer BothLRUD symmetry
	if hasTop && hasBottom && hasLeft && hasRight {
		return BothLRUD
	}

	// If only corner doors (no opposing pairs), use None
	if (hasTop || hasBottom) && (hasLeft || hasRight) {
		opposingPairs := 0
		if hasTop && hasBottom {
			opposingPairs++
		}
		if hasLeft && hasRight {
			opposingPairs++
		}
		if opposingPairs == 0 {
			return None // Only corner combinations
		}
	}

	// Default: prefer up-down for vertical combinations, left-right for horizontal
	if hasTop || hasBottom {
		return PreferUD
	}
	return PreferLR
}

// generateBaseBridge generates the main bridge connecting open doors
func (g *Generator) generateBaseBridge(symmetryMode SymmetryMode) error {
	hasTop := false
	hasBottom := false
	hasLeft := false
	hasRight := false

	for _, door := range g.config.OpenDoors {
		switch door {
		case Top:
			hasTop = true
		case Bottom:
			hasBottom = true
		case Left:
			hasLeft = true
		case Right:
			hasRight = true
		}
	}

	// For four doors, create cross-shaped bridge
	if hasTop && hasBottom && hasLeft && hasRight {
		if err := g.generateVerticalBridge(symmetryMode); err != nil {
			return err
		}
		if err := g.generateHorizontalBridge(symmetryMode); err != nil {
			return err
		}
		return nil
	}

	// For three doors with opposing pair
	if hasTop && hasBottom && (hasLeft || hasRight) {
		// Main vertical bridge
		if err := g.generateVerticalBridge(symmetryMode); err != nil {
			return err
		}
		// Connect the third door
		if hasLeft {
			return g.connectDoorToBridge(Left, g.config.BaseBridgeWidthRange[0])
		}
		return g.connectDoorToBridge(Right, g.config.BaseBridgeWidthRange[0])
	}

	if hasLeft && hasRight && (hasTop || hasBottom) {
		// Main horizontal bridge
		if err := g.generateHorizontalBridge(symmetryMode); err != nil {
			return err
		}
		// Connect the third door
		if hasTop {
			return g.connectDoorToBridge(Top, g.config.BaseBridgeWidthRange[0])
		}
		return g.connectDoorToBridge(Bottom, g.config.BaseBridgeWidthRange[0])
	}

	// Determine bridge type and generate
	if hasTop && hasBottom {
		// Vertical bridge
		return g.generateVerticalBridge(symmetryMode)
	} else if hasLeft && hasRight {
		// Horizontal bridge
		return g.generateHorizontalBridge(symmetryMode)
	} else {
		// Corner/L-shaped bridge
		return g.generateCornerBridge(symmetryMode)
	}
}

// generateVerticalBridge creates a vertical bridge connecting top and bottom doors
func (g *Generator) generateVerticalBridge(symmetryMode SymmetryMode) error {
	// Calculate bridge width
	maxBridgeWidth := int(float64(g.width) * g.config.BridgeWidthMaxRatio)
	if maxBridgeWidth < 1 {
		maxBridgeWidth = 1
	}

	bridgeWidth := g.config.BaseBridgeWidthRange[0] + g.rng.Intn(g.config.BaseBridgeWidthRange[1]-g.config.BaseBridgeWidthRange[0]+1)
	if bridgeWidth > maxBridgeWidth {
		bridgeWidth = maxBridgeWidth
	}

	// Calculate center position
	centerX := g.width / 2

	// Create bridge rectangle
	x1 := centerX - bridgeWidth/2
	x2 := x1 + bridgeWidth - 1

	// Ensure bridge covers door positions
	doorPoints := g.getDoorPoints(Top)
	for _, p := range doorPoints {
		if p.X < x1 {
			x1 = p.X
		}
		if p.X > x2 {
			x2 = p.X
		}
	}

	rect := Rectangle{
		X1: x1,
		Y1: 0,
		X2: x2,
		Y2: g.height - 1,
	}

	g.drawRectangle(rect)

	// Apply symmetry if needed
	if symmetryMode == PreferLR {
		g.applyLRSymmetry()
	} else if symmetryMode == BothLRUD {
		g.applyBothSymmetry()
	}

	g.steps = append(g.steps, GenerationStep{
		StepIndex:   len(g.steps),
		Description: "Vertical base bridge",
		Grid:        copyGrid(g.grid),
		Rectangle:   &rect,
	})

	return nil
}

// generateHorizontalBridge creates a horizontal bridge connecting left and right doors
func (g *Generator) generateHorizontalBridge(symmetryMode SymmetryMode) error {
	// Calculate bridge width (height in this case)
	maxBridgeWidth := int(float64(g.height) * g.config.BridgeWidthMaxRatio)
	if maxBridgeWidth < 1 {
		maxBridgeWidth = 1
	}

	bridgeWidth := g.config.BaseBridgeWidthRange[0] + g.rng.Intn(g.config.BaseBridgeWidthRange[1]-g.config.BaseBridgeWidthRange[0]+1)
	if bridgeWidth > maxBridgeWidth {
		bridgeWidth = maxBridgeWidth
	}

	// Calculate center position
	centerY := g.height / 2

	// Create bridge rectangle
	y1 := centerY - bridgeWidth/2
	y2 := y1 + bridgeWidth - 1

	// Ensure bridge covers door positions
	doorPoints := g.getDoorPoints(Left)
	for _, p := range doorPoints {
		if p.Y < y1 {
			y1 = p.Y
		}
		if p.Y > y2 {
			y2 = p.Y
		}
	}

	rect := Rectangle{
		X1: 0,
		Y1: y1,
		X2: g.width - 1,
		Y2: y2,
	}

	g.drawRectangle(rect)

	// Apply symmetry if needed
	if symmetryMode == PreferUD {
		g.applyUDSymmetry()
	} else if symmetryMode == BothLRUD {
		g.applyBothSymmetry()
	}

	g.steps = append(g.steps, GenerationStep{
		StepIndex:   len(g.steps),
		Description: "Horizontal base bridge",
		Grid:        copyGrid(g.grid),
		Rectangle:   &rect,
	})

	return nil
}

// generateCornerBridge creates an L-shaped bridge for corner door combinations
func (g *Generator) generateCornerBridge(_ SymmetryMode) error {
	// Find which doors are open
	var openDoors []DoorPosition
	for _, door := range g.config.OpenDoors {
		openDoors = append(openDoors, door)
	}

	if len(openDoors) < 2 {
		return fmt.Errorf("need at least 2 doors for corner bridge")
	}

	// Get first two doors
	door1 := openDoors[0]
	door2 := openDoors[1]

	// Determine bridge dimensions
	maxBridgeWidth := min(
		int(float64(g.width)*g.config.BridgeWidthMaxRatio),
		int(float64(g.height)*g.config.BridgeWidthMaxRatio),
	)
	if maxBridgeWidth < 1 {
		maxBridgeWidth = 1
	}

	bridgeWidth := g.config.BaseBridgeWidthRange[0] + g.rng.Intn(g.config.BaseBridgeWidthRange[1]-g.config.BaseBridgeWidthRange[0]+1)
	if bridgeWidth > maxBridgeWidth {
		bridgeWidth = maxBridgeWidth
	}

	// Create two rectangles forming an L
	rects := g.createLShapedBridge(door1, door2, bridgeWidth)

	for _, rect := range rects {
		g.drawRectangle(rect)
		g.steps = append(g.steps, GenerationStep{
			StepIndex:   len(g.steps),
			Description: fmt.Sprintf("L-shaped bridge part (%v to %v)", door1, door2),
			Grid:        copyGrid(g.grid),
			Rectangle:   &rect,
		})
	}

	// Handle additional doors if any
	if len(openDoors) > 2 {
		for i := 2; i < len(openDoors); i++ {
			if err := g.connectDoorToBridge(openDoors[i], bridgeWidth); err != nil {
				return err
			}
		}
	}

	return nil
}

// createLShapedBridge creates two rectangles forming an L to connect two doors
func (g *Generator) createLShapedBridge(door1, door2 DoorPosition, width int) []Rectangle {
	var rects []Rectangle

	// Get door points
	points1 := g.getDoorPoints(door1)
	points2 := g.getDoorPoints(door2)

	if len(points1) == 0 || len(points2) == 0 {
		return rects
	}

	// Use center of door points
	center1 := Point{(points1[0].X + points1[1].X) / 2, (points1[0].Y + points1[1].Y) / 2}
	center2 := Point{(points2[0].X + points2[1].X) / 2, (points2[0].Y + points2[1].Y) / 2}

	// Determine corner point (use center of room as corner)
	cornerX := g.width / 2
	cornerY := g.height / 2

	// Create first rectangle (from door1 to corner)
	if door1 == Top || door1 == Bottom {
		// Vertical segment
		x1 := cornerX - width/2
		x2 := x1 + width - 1
		y1 := min(center1.Y, cornerY)
		y2 := max(center1.Y, cornerY)
		rects = append(rects, Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2})
	} else {
		// Horizontal segment
		y1 := cornerY - width/2
		y2 := y1 + width - 1
		x1 := min(center1.X, cornerX)
		x2 := max(center1.X, cornerX)
		rects = append(rects, Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2})
	}

	// Create second rectangle (from corner to door2)
	if door2 == Top || door2 == Bottom {
		// Vertical segment
		x1 := cornerX - width/2
		x2 := x1 + width - 1
		y1 := min(center2.Y, cornerY)
		y2 := max(center2.Y, cornerY)
		rects = append(rects, Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2})
	} else {
		// Horizontal segment
		y1 := cornerY - width/2
		y2 := y1 + width - 1
		x1 := min(center2.X, cornerX)
		x2 := max(center2.X, cornerX)
		rects = append(rects, Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2})
	}

	return rects
}

// connectDoorToBridge connects an additional door to the existing bridge
func (g *Generator) connectDoorToBridge(door DoorPosition, width int) error {
	doorPoints := g.getDoorPoints(door)
	if len(doorPoints) == 0 {
		return fmt.Errorf("invalid door: %v", door)
	}

	center := Point{(doorPoints[0].X + doorPoints[1].X) / 2, (doorPoints[0].Y + doorPoints[1].Y) / 2}

	// Find nearest walkable tile
	var targetX, targetY int
	if door == Top || door == Bottom {
		targetX = center.X
		if door == Top {
			targetY = g.findNearestWalkableY(center.X, 1)
		} else {
			targetY = g.findNearestWalkableY(center.X, g.height-2)
		}
	} else {
		targetY = center.Y
		if door == Left {
			targetX = g.findNearestWalkableX(1, center.Y)
		} else {
			targetX = g.findNearestWalkableX(g.width-2, center.Y)
		}
	}

	// Create connecting rectangle
	var rect Rectangle
	if door == Top || door == Bottom {
		x1 := targetX - width/2
		x2 := x1 + width - 1
		y1 := min(center.Y, targetY)
		y2 := max(center.Y, targetY)
		rect = Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2}
	} else {
		y1 := targetY - width/2
		y2 := y1 + width - 1
		x1 := min(center.X, targetX)
		x2 := max(center.X, targetX)
		rect = Rectangle{X1: x1, Y1: y1, X2: x2, Y2: y2}
	}

	g.drawRectangle(rect)
	g.steps = append(g.steps, GenerationStep{
		StepIndex:   len(g.steps),
		Description: fmt.Sprintf("Support bridge for %v", door),
		Grid:        copyGrid(g.grid),
		Rectangle:   &rect,
	})

	return nil
}

// findNearestWalkableY finds the nearest walkable Y coordinate in a column
func (g *Generator) findNearestWalkableY(x, startY int) int {
	if x < 0 || x >= g.width {
		return startY
	}

	// Search downward
	for y := startY; y < g.height; y++ {
		if g.grid[y][x] == 1 {
			return y
		}
	}

	// Search upward
	for y := startY; y >= 0; y-- {
		if g.grid[y][x] == 1 {
			return y
		}
	}

	return startY
}

// findNearestWalkableX finds the nearest walkable X coordinate in a row
func (g *Generator) findNearestWalkableX(startX, y int) int {
	if y < 0 || y >= g.height {
		return startX
	}

	// Search rightward
	for x := startX; x < g.width; x++ {
		if g.grid[y][x] == 1 {
			return x
		}
	}

	// Search leftward
	for x := startX; x >= 0; x-- {
		if g.grid[y][x] == 1 {
			return x
		}
	}

	return startX
}
