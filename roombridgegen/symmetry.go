package roombridgegen

// applyLRSymmetry applies left-right symmetry to the grid
func (g *Generator) applyLRSymmetry() {
	// Save door positions before symmetry
	doorPositions := make(map[Point]bool)
	for _, door := range g.config.OpenDoors {
		points := g.getDoorPoints(door)
		for _, p := range points {
			doorPositions[p] = true
		}
	}

	centerX := g.width / 2

	for y := 0; y < g.height; y++ {
		for x := 0; x < centerX; x++ {
			mirrorX := g.width - 1 - x
			// Don't overwrite door positions
			if !doorPositions[Point{mirrorX, y}] {
				g.grid[y][mirrorX] = g.grid[y][x]
			}
		}
	}

	// Restore door positions
	for p := range doorPositions {
		g.grid[p.Y][p.X] = 1
	}
}

// applyUDSymmetry applies up-down symmetry to the grid
func (g *Generator) applyUDSymmetry() {
	// Save door positions before symmetry
	doorPositions := make(map[Point]bool)
	for _, door := range g.config.OpenDoors {
		points := g.getDoorPoints(door)
		for _, p := range points {
			doorPositions[p] = true
		}
	}

	centerY := g.height / 2

	for y := 0; y < centerY; y++ {
		for x := 0; x < g.width; x++ {
			mirrorY := g.height - 1 - y
			// Don't overwrite door positions
			if !doorPositions[Point{x, mirrorY}] {
				g.grid[mirrorY][x] = g.grid[y][x]
			}
		}
	}

	// Restore door positions
	for p := range doorPositions {
		g.grid[p.Y][p.X] = 1
	}
}

// applyBothSymmetry applies both left-right and up-down symmetry to the grid
func (g *Generator) applyBothSymmetry() {
	// Save door positions before symmetry
	doorPositions := make(map[Point]bool)
	for _, door := range g.config.OpenDoors {
		points := g.getDoorPoints(door)
		for _, p := range points {
			doorPositions[p] = true
		}
	}

	// First apply left-right symmetry to the entire grid
	g.applyLRSymmetry()
	
	// Then apply up-down symmetry to the entire grid
	g.applyUDSymmetry()

	// Restore door positions
	for p := range doorPositions {
		g.grid[p.Y][p.X] = 1
	}
}

// getMirroredRectLR returns the left-right mirrored rectangle
func (g *Generator) getMirroredRectLR(rect Rectangle) Rectangle {
	return Rectangle{
		X1: g.width - 1 - rect.X2,
		Y1: rect.Y1,
		X2: g.width - 1 - rect.X1,
		Y2: rect.Y2,
	}
}

// getMirroredRectUD returns the up-down mirrored rectangle
func (g *Generator) getMirroredRectUD(rect Rectangle) Rectangle {
	return Rectangle{
		X1: rect.X1,
		Y1: g.height - 1 - rect.Y2,
		X2: rect.X2,
		Y2: g.height - 1 - rect.Y1,
	}
}

// addExtraRectangles adds extra rectangles to create more complex terrain
func (g *Generator) addExtraRectangles(symmetryMode SymmetryMode) error {
	successCount := 0
	totalRetries := 0

	for successCount < g.config.ExtraRects && totalRetries < g.config.MaxRetries {
		// Generate random rectangle
		rect := g.generateRandomRectangle()

		// Save current grid
		savedGrid := copyGrid(g.grid)

		// Try to place rectangle
		g.drawRectangle(rect)

		// Apply symmetry if needed
		if symmetryMode == PreferLR {
			mirrorRect := g.getMirroredRectLR(rect)
			g.drawRectangle(mirrorRect)
		} else if symmetryMode == PreferUD {
			mirrorRect := g.getMirroredRectUD(rect)
			g.drawRectangle(mirrorRect)
		} else if symmetryMode == BothLRUD {
			g.applyBothSymmetry()
		}

		// Check constraints
		if !g.checkConnectivity() {
			// Restore grid and retry
			g.grid = savedGrid
			totalRetries++
			continue
		}

		if g.getWalkableRatio() > g.config.WalkableAreaMaxRatio {
			// Restore grid and retry
			g.grid = savedGrid
			totalRetries++
			continue
		}

		// Success! Record step
		g.steps = append(g.steps, GenerationStep{
			StepIndex:   len(g.steps),
			Description: "Extra rectangle iteration",
			Grid:        copyGrid(g.grid),
			Rectangle:   &rect,
		})

		successCount++
		totalRetries = 0 // Reset retries on success
	}

	return nil
}

// generateRandomRectangle generates a random rectangle within the grid bounds
func (g *Generator) generateRandomRectangle() Rectangle {
	minW := g.config.ExtraRectSizeRange.MinW
	minH := g.config.ExtraRectSizeRange.MinH
	maxW := g.config.ExtraRectSizeRange.MaxW
	maxH := g.config.ExtraRectSizeRange.MaxH

	// Ensure limits are within grid bounds
	if maxW > g.width-1 {
		maxW = g.width - 1
	}
	if maxH > g.height-1 {
		maxH = g.height - 1
	}
	if minW > maxW {
		minW = maxW
	}
	if minH > maxH {
		minH = maxH
	}

	// Generate random width and height
	w := minW
	if maxW > minW {
		w = minW + g.rng.Intn(maxW-minW+1)
	}

	h := minH
	if maxH > minH {
		h = minH + g.rng.Intn(maxH-minH+1)
	}

	// Generate random position
	x1 := g.rng.Intn(g.width - w)
	y1 := g.rng.Intn(g.height - h)

	return Rectangle{
		X1: x1,
		Y1: y1,
		X2: x1 + w,
		Y2: y1 + h,
	}
}

// calculateAverageBridgeWidth calculates the average width of walkable areas
func (g *Generator) calculateAverageBridgeWidth() int {
	// This is a simplified calculation
	// Count walkable tiles and divide by approximate bridge length

	walkable := g.getWalkableArea()

	// Estimate bridge length as max dimension
	bridgeLength := max(g.width, g.height)

	if bridgeLength == 0 {
		return 0
	}

	avgWidth := walkable / bridgeLength
	if avgWidth == 0 {
		avgWidth = 1
	}

	return avgWidth
}
