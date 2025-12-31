// Package corner 提供二维数组中"犄角"和"二犄角"模式的检测功能
package corner

import "fmt"

// Direction 表示犄角的朝向
type Direction int

const (
	UL Direction = iota // 外侧在上/左
	LD                  // 外侧在左/下
	DR                  // 外侧在下/右
	RU                  // 外侧在右/上
)

// String 返回朝向的字符串表示
func (d Direction) String() string {
	switch d {
	case UL:
		return "UL"
	case LD:
		return "LD"
	case DR:
		return "DR"
	case RU:
		return "RU"
	default:
		return "Unknown"
	}
}

// Point 表示二维坐标点
type Point struct {
	X, Y int
}

// Corner 表示一个犄角，包含位置和朝向
type Corner struct {
	Point Point
	Dir   Direction
}

// Pair 表示一对二犄角
type Pair struct {
	A, B Point
}

// Detector 是二犄角检测器
type Detector struct {
	grid [][]int
	n, m int
}

// NewDetector 创建一个新的检测器
func NewDetector(grid [][]int) *Detector {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return &Detector{grid: grid, n: 0, m: 0}
	}
	return &Detector{
		grid: grid,
		n:    len(grid),
		m:    len(grid[0]),
	}
}

// getValue 获取指定位置的值，越界返回 0
func (d *Detector) getValue(x, y int) int {
	if x < 0 || x >= d.n || y < 0 || y >= d.m {
		return 0
	}
	return d.grid[x][y]
}

// isCorner 检查指定位置是否为特定朝向的犄角
func (d *Detector) isCorner(x, y int, dir Direction) bool {
	if d.getValue(x, y) != 1 {
		return false
	}

	up := d.getValue(x-1, y)
	down := d.getValue(x+1, y)
	left := d.getValue(x, y-1)
	right := d.getValue(x, y+1)

	switch dir {
	case UL:
		// 上=0/edge 且 左=0/edge，且 下=1 且 右=1
		return up == 0 && left == 0 && down == 1 && right == 1
	case LD:
		// 左=0/edge 且 下=0/edge，且 上=1 且 右=1
		return left == 0 && down == 0 && up == 1 && right == 1
	case DR:
		// 下=0/edge 且 右=0/edge，且 上=1 且 左=1
		return down == 0 && right == 0 && up == 1 && left == 1
	case RU:
		// 右=0/edge 且 上=0/edge，且 左=1 且 下=1
		return right == 0 && up == 0 && left == 1 && down == 1
	}
	return false
}

// FindCorners 找出网格中的所有犄角
func (d *Detector) FindCorners() []Corner {
	var corners []Corner

	for x := 0; x < d.n; x++ {
		for y := 0; y < d.m; y++ {
			for _, dir := range []Direction{UL, LD, DR, RU} {
				if d.isCorner(x, y, dir) {
					corners = append(corners, Corner{Point{x, y}, dir})
					break // 一个位置只会是一种朝向的犄角
				}
			}
		}
	}

	return corners
}

// checkDiagonalNeighbor 检查两个犄角是否在对应的对角线上相邻
func checkDiagonalNeighbor(c1, c2 Corner) bool {
	dx := c2.Point.X - c1.Point.X
	dy := c2.Point.Y - c1.Point.Y

	switch c1.Dir {
	case LD, RU:
		// 差分必须是 (+1,+1) 或 (-1,-1)（NW-SE 对角线）
		return (dx == 1 && dy == 1) || (dx == -1 && dy == -1)
	case UL, DR:
		// 差分必须是 (+1,-1) 或 (-1,+1)（NE-SW 对角线）
		return (dx == 1 && dy == -1) || (dx == -1 && dy == 1)
	}
	return false
}

// FindDoubleCorners 找出所有的二犄角对
func (d *Detector) FindDoubleCorners() []Pair {
	if d.n <= 5 || d.m <= 5 {
		return []Pair{}
	}

	corners := d.FindCorners()
	var pairs []Pair
	seen := make(map[string]bool)

	for i := 0; i < len(corners)-1; i++ {
		for j := i + 1; j < len(corners); j++ {
			c1, c2 := corners[i], corners[j]

			// 朝向必须相同
			if c1.Dir != c2.Dir {
				continue
			}

			// 检查是否在对应的对角线上相邻一格
			if !checkDiagonalNeighbor(c1, c2) {
				continue
			}

			// 去重
			key1 := fmt.Sprintf("%d,%d-%d,%d", c1.Point.X, c1.Point.Y, c2.Point.X, c2.Point.Y)
			key2 := fmt.Sprintf("%d,%d-%d,%d", c2.Point.X, c2.Point.Y, c1.Point.X, c1.Point.Y)

			if !seen[key1] && !seen[key2] {
				pairs = append(pairs, Pair{c1.Point, c2.Point})
				seen[key1] = true
				seen[key2] = true
			}
		}
	}

	return pairs
}

// DetectDoubleCorners 是一个便捷函数，直接检测给定网格中的所有二犄角
func DetectDoubleCorners(grid [][]int) []Pair {
	detector := NewDetector(grid)
	return detector.FindDoubleCorners()
}
