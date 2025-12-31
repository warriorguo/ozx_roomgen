package corner_test

import (
	"fmt"
	"testing"

	"github.com/warriorguo/ozx_roomgen/corner"
)

func TestBasicDetection(t *testing.T) {
	// 基础测试：简单的 2x2 方块
	grid := [][]int{
		{0, 0, 0, 0, 0, 0, 0},
		{0, 1, 1, 0, 0, 0, 0},
		{0, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
	}

	detector := corner.NewDetector(grid)

	// 查找所有犄角
	corners := detector.FindCorners()
	fmt.Printf("找到 %d 个犄角:\n", len(corners))
	for _, c := range corners {
		fmt.Printf("  (%d,%d) -> %s\n", c.Point.X, c.Point.Y, c.Dir)
	}

	// 查找二犄角
	pairs := detector.FindDoubleCorners()
	fmt.Printf("找到 %d 对二犄角:\n", len(pairs))
	for _, p := range pairs {
		fmt.Printf("  (%d,%d) <-> (%d,%d)\n", p.A.X, p.A.Y, p.B.X, p.B.Y)
	}
}

func TestStaircase(t *testing.T) {
	// 阶梯形状测试
	grid := [][]int{
		{0, 0, 0, 0, 0, 0, 0},
		{0, 1, 1, 0, 0, 0, 0},
		{0, 1, 1, 1, 0, 0, 0},
		{0, 0, 1, 1, 1, 0, 0},
		{0, 0, 0, 1, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
	}

	detector := corner.NewDetector(grid)
	corners := detector.FindCorners()
	pairs := detector.FindDoubleCorners()

	fmt.Printf("阶梯形状 - 犄角: %d, 二犄角: %d\n", len(corners), len(pairs))
}

func TestEdgeCases(t *testing.T) {
	tests := []struct {
		name string
		grid [][]int
	}{
		{
			name: "边界上的形状",
			grid: [][]int{
				{1, 1, 0, 0, 0, 0, 0},
				{1, 1, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "空网格",
			grid: [][]int{
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0},
			},
		},
		{
			name: "全填充网格",
			grid: [][]int{
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
				{1, 1, 1, 1, 1, 1, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detector := corner.NewDetector(tt.grid)
			corners := detector.FindCorners()
			pairs := detector.FindDoubleCorners()
			fmt.Printf("%s - 犄角: %d, 二犄角: %d\n", tt.name, len(corners), len(pairs))
		})
	}
}

// ExampleDetectDoubleCorners 演示如何使用便捷函数
func ExampleDetectDoubleCorners() {
	grid := [][]int{
		{0, 0, 0, 0, 0, 0, 0},
		{0, 1, 1, 0, 0, 0, 0},
		{0, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0},
	}

	pairs := corner.DetectDoubleCorners(grid)
	for _, p := range pairs {
		fmt.Printf("(%d,%d) <-> (%d,%d)\n", p.A.X, p.A.Y, p.B.X, p.B.Y)
	}
}
