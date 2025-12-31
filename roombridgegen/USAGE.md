# Bridge Room Generator - 使用说明

## 快速开始

### 基本使用

```go
package main

import (
    "fmt"
    "github.com/warriorguo/roombridgegen"
)

func main() {
    // 创建配置
    config := roombridgegen.Config{
        Width:     15,              // 房间宽度
        Height:    11,              // 房间高度
        OpenDoors: []roombridgegen.DoorPosition{
            roombridgegen.Top,      // 顶部门
            roombridgegen.Bottom,   // 底部门
        },
    }

    // 创建生成器
    gen, err := roombridgegen.NewGenerator(config)
    if err != nil {
        panic(err)
    }

    // 生成房间
    result, err := gen.Generate()
    if err != nil {
        panic(err)
    }

    // 打印结果
    roombridgegen.PrintResult(result)
}
```

### 运行测试

```bash
# 运行所有测试
go test -v

# 运行特定测试用例
go test -v -run TestCaseA  # 上下门测试
go test -v -run TestCaseB  # 左右门测试
go test -v -run TestCaseC  # 三门测试
go test -v -run TestCaseD  # 四门测试
go test -v -run TestCaseE  # 角门测试
```

### 运行示例

```bash
cd example
go run main.go
```

## 核心功能

### 1. 门的位置

每个门占据边缘中点附近的两个tile：
- **Top**: 顶部边缘中间两个点
- **Bottom**: 底部边缘中间两个点
- **Left**: 左侧边缘中间两个点
- **Right**: 右侧边缘中间两个点

### 2. 桥的类型

生成器会根据门的组合自动选择合适的桥类型：

#### 垂直桥（Vertical Bridge）
连接Top和Bottom门，生成纵向的窄长通道。

```
+---------------+
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
+---------------+
```

#### 水平桥（Horizontal Bridge）
连接Left和Right门，生成横向的窄长通道。

```
+---------------+
|###############|
|###############|
|###############|
|###############|
|###############|
|...............|
|...............|
|###############|
|###############|
|###############|
|###############|
+---------------+
```

#### L形桥（L-Shaped Bridge）
连接相邻边的门（如Top+Left），生成L形通道。

```
+---------------+
|#######..######|
|#######..######|
|#######..######|
|........#######|
|........#######|
|........#######|
|###############|
|###############|
|###############|
|###############|
|###############|
+---------------+
```

#### 十字桥（Cross Bridge）
连接所有四个门，生成十字形结构。

```
+---------------+
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
|...............|
|...............|
|#######..######|
|#######..######|
|#######..######|
|#######..######|
+---------------+
```

### 3. 对称性控制

生成器支持四种对称模式：

- **PreferLR**: 优先左右对称
- **PreferUD**: 优先上下对称
- **Auto**: 根据门的组合自动选择（默认）
- **None**: 不要求对称

```go
config := roombridgegen.Config{
    Width:        15,
    Height:       11,
    OpenDoors:    []roombridgegen.DoorPosition{Top, Bottom},
    SymmetryMode: roombridgegen.PreferLR, // 强制左右对称
}
```

### 4. 迭代生成

可以基于上一次生成的结果继续添加更多内容：

```go
// 第一次生成
config := roombridgegen.Config{
    Width:      15,
    Height:     11,
    OpenDoors:  []roombridgegen.DoorPosition{Top, Bottom},
    ExtraRects: 2,
}

gen1, _ := roombridgegen.NewGenerator(config)
result1, _ := gen1.Generate()

// 第二次生成（基于第一次的结果）
config.PreviousGrid = result1.Grid
config.ExtraRects = 3

gen2, _ := roombridgegen.NewGenerator(config)
result2, _ := gen2.Generate()
```

### 5. 参数配置

#### 桥宽控制

```go
config := roombridgegen.Config{
    Width:               15,
    Height:              11,
    OpenDoors:           []roombridgegen.DoorPosition{Top, Bottom},
    BridgeWidthMaxRatio: 0.35,         // 桥宽最大比例（默认0.35）
    BaseBridgeWidthRange: [2]int{1, 3}, // 基础桥宽范围（默认[1,3]）
}
```

#### 额外矩形控制

```go
config := roombridgegen.Config{
    Width:      15,
    Height:     11,
    OpenDoors:  []roombridgegen.DoorPosition{Top, Bottom},
    ExtraRects: 5, // 添加5个额外矩形（默认3-8随机）
    ExtraRectSizeRange: struct {
        MinW, MinH, MaxW, MaxH int
    }{
        MinW: 1,
        MinH: 1,
        MaxW: 5,
        MaxH: 5,
    },
}
```

#### 可行走区域控制

```go
config := roombridgegen.Config{
    Width:                15,
    Height:               11,
    OpenDoors:            []roombridgegen.DoorPosition{Top, Bottom},
    WalkableAreaMaxRatio: 0.45, // 可行走区域最大比例（默认0.45）
}
```

## 验证和调试

### 验证结果

```go
result, _ := gen.Generate()

// 验证结果是否满足所有要求
if err := roombridgegen.ValidateResult(result, config); err != nil {
    fmt.Printf("验证失败: %v\n", err)
}
```

验证会检查：
1. **连通性**: 所有门之间是否可达
2. **桥宽约束**: 桥宽是否在限制范围内
3. **可行走区域**: 是否保持桥状结构
4. **门的可达性**: 所有门tile是否为可行走状态

### 查看生成步骤

```go
result, _ := gen.Generate()

// 打印所有生成步骤
roombridgegen.PrintAllSteps(result)
```

这会显示每一步的描述和生成的网格，方便调试和可视化。

### 网格可视化

```go
// 打印简单网格
fmt.Print(roombridgegen.PrintGrid(result.Grid))

// 打印带门标记的网格
fmt.Print(roombridgegen.PrintGridWithDoors(
    result.Grid,
    config.Width,
    config.Height,
    config.OpenDoors,
))
```

图例：
- `.` = 可行走tile (值为1)
- `#` = 不可行走tile (值为0)
- `D` = 门位置

## 常见用例

### 用例1: 简单竖直通道

```go
config := roombridgegen.Config{
    Width:     15,
    Height:    11,
    OpenDoors: []roombridgegen.DoorPosition{Top, Bottom},
}
```

### 用例2: 复杂多门房间

```go
config := roombridgegen.Config{
    Width:      20,
    Height:     15,
    OpenDoors:  []roombridgegen.DoorPosition{Top, Bottom, Left, Right},
    ExtraRects: 8,
}
```

### 用例3: 自定义对称的L形房间

```go
config := roombridgegen.Config{
    Width:        15,
    Height:       11,
    OpenDoors:    []roombridgegen.DoorPosition{Top, Left},
    SymmetryMode: roombridgegen.None, // 不要求对称
    ExtraRects:   5,
}
```

## 性能注意事项

1. **房间大小**: 更大的房间需要更多计算时间
2. **额外矩形数量**: 更多的额外矩形增加生成时间
3. **MaxRetries**: 默认100万次重试，可根据需要调整

```go
config := roombridgegen.Config{
    Width:      30,
    Height:     20,
    OpenDoors:  []roombridgegen.DoorPosition{Top, Bottom, Left, Right},
    MaxRetries: 500000, // 减少重试次数以加快生成
}
```

## 错误处理

```go
gen, err := roombridgegen.NewGenerator(config)
if err != nil {
    // 配置错误（如宽高太小、门数量不对等）
    fmt.Printf("配置错误: %v\n", err)
    return
}

result, err := gen.Generate()
if err != nil {
    // 生成失败（通常是连通性问题）
    fmt.Printf("生成失败: %v\n", err)
    return
}

if err := roombridgegen.ValidateResult(result, config); err != nil {
    // 验证失败
    fmt.Printf("验证失败: %v\n", err)
}
```

## 限制和约束

1. **最小房间尺寸**: 宽度和高度都必须 >= 7
2. **门的数量**: 2-4个门
3. **门不能重复**: 每个位置最多一个门
4. **桥宽限制**: 桥宽 <= floor(房间尺寸 * BridgeWidthMaxRatio)
5. **可行走区域**: 默认不超过总面积的45%
