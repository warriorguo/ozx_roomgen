package roombridgegen

// checkConnectivity verifies that all open doors are connected
func (g *Generator) checkConnectivity() bool {
	if len(g.config.OpenDoors) == 0 {
		return true
	}

	// Get all door points
	var doorPoints []Point
	for _, door := range g.config.OpenDoors {
		doorPoints = append(doorPoints, g.getDoorPoints(door)...)
	}

	if len(doorPoints) == 0 {
		return false
	}

	// BFS from first door point
	visited := make(map[Point]bool)
	queue := []Point{doorPoints[0]}
	visited[doorPoints[0]] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Check 4-neighborhood
		neighbors := []Point{
			{current.X, current.Y - 1}, // up
			{current.X, current.Y + 1}, // down
			{current.X - 1, current.Y}, // left
			{current.X + 1, current.Y}, // right
		}

		for _, neighbor := range neighbors {
			// Check bounds
			if neighbor.X < 0 || neighbor.X >= g.width || neighbor.Y < 0 || neighbor.Y >= g.height {
				continue
			}

			// Check if walkable and not visited
			if g.grid[neighbor.Y][neighbor.X] == 1 && !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}

	// Check if all door points are visited
	for _, dp := range doorPoints {
		if !visited[dp] {
			return false
		}
	}

	return true
}

// getWalkableArea returns the number of walkable tiles
func (g *Generator) getWalkableArea() int {
	count := 0
	for y := 0; y < g.height; y++ {
		for x := 0; x < g.width; x++ {
			if g.grid[y][x] == 1 {
				count++
			}
		}
	}
	return count
}

// getWalkableRatio returns the ratio of walkable area to total area
func (g *Generator) getWalkableRatio() float64 {
	total := g.width * g.height
	walkable := g.getWalkableArea()
	return float64(walkable) / float64(total)
}

// drawRectangle sets all tiles in a rectangle to walkable
func (g *Generator) drawRectangle(rect Rectangle) {
	for y := rect.Y1; y <= rect.Y2; y++ {
		for x := rect.X1; x <= rect.X2; x++ {
			if x >= 0 && x < g.width && y >= 0 && y < g.height {
				g.grid[y][x] = 1
			}
		}
	}
}

// canPlaceRectangle checks if placing a rectangle would violate constraints
func (g *Generator) canPlaceRectangle(rect Rectangle) bool {
	// Create a temporary grid
	tempGrid := copyGrid(g.grid)
	oldGrid := g.grid
	g.grid = tempGrid

	g.drawRectangle(rect)

	// Check walkable area ratio
	if g.getWalkableRatio() > g.config.WalkableAreaMaxRatio {
		g.grid = oldGrid
		return false
	}

	// Check connectivity if required
	if g.config.EnsureConnectivity && !g.checkConnectivity() {
		g.grid = oldGrid
		return false
	}

	g.grid = oldGrid
	return true
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// abs returns the absolute value of an integer
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
