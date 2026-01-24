package main

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// 绘制月度趋势图
func DrawMonthlyTrendChart(data []MonthlyData) fyne.CanvasObject {
	if len(data) == 0 {
		return widget.NewLabel("暂无数据")
	}

	// 找出最大值用于缩放
	maxValue := 0.0
	for _, d := range data {
		if d.Income > maxValue {
			maxValue = d.Income
		}
		if d.Expense > maxValue {
			maxValue = d.Expense
		}
	}

	if maxValue == 0 {
		maxValue = 100 // 避免除以0
	}

	// 图表尺寸
	chartWidth := 700.0
	chartHeight := 300.0
	padding := 50.0

	// 创建画布容器
	chartCanvas := container.NewWithoutLayout()

	// 绘制白色背景
	bg := canvas.NewRectangle(color.White)
	bg.Resize(fyne.NewSize(float32(chartWidth), float32(chartHeight)))
	chartCanvas.Add(bg)

	// 绘制背景网格
	for i := 0; i <= 5; i++ {
		y := float32(padding) + float32(i)*(float32(chartHeight-2*padding)/5)
		line := canvas.NewLine(color.RGBA{220, 220, 220, 255})
		line.Position1 = fyne.NewPos(float32(padding), y)
		line.Position2 = fyne.NewPos(float32(chartWidth-padding), y)
		line.StrokeWidth = 1
		chartCanvas.Add(line)

		// Y轴标签
		value := maxValue * (1 - float64(i)/5)
		label := canvas.NewText(fmt.Sprintf("%.0f", value), color.RGBA{100, 100, 100, 255})
		label.TextSize = 10
		label.Move(fyne.NewPos(5, y-8))
		chartCanvas.Add(label)
	}

	// 计算每个月的X坐标
	monthWidth := (chartWidth - 2*padding) / float64(len(data))

	// 绘制收入折线（绿色）
	for i := 0; i < len(data)-1; i++ {
		x1 := padding + float64(i)*monthWidth + monthWidth/2
		y1 := padding + (chartHeight-2*padding)*(1-data[i].Income/maxValue)
		x2 := padding + float64(i+1)*monthWidth + monthWidth/2
		y2 := padding + (chartHeight-2*padding)*(1-data[i+1].Income/maxValue)

		line := canvas.NewLine(color.RGBA{46, 204, 113, 255})
		line.Position1 = fyne.NewPos(float32(x1), float32(y1))
		line.Position2 = fyne.NewPos(float32(x2), float32(y2))
		line.StrokeWidth = 3
		chartCanvas.Add(line)

		// 数据点
		circle := canvas.NewCircle(color.RGBA{46, 204, 113, 255})
		circle.Resize(fyne.NewSize(8, 8))
		circle.Move(fyne.NewPos(float32(x1)-4, float32(y1)-4))
		chartCanvas.Add(circle)
	}

	// 最后一个点
	if len(data) > 0 {
		lastIdx := len(data) - 1
		x := padding + float64(lastIdx)*monthWidth + monthWidth/2
		y := padding + (chartHeight-2*padding)*(1-data[lastIdx].Income/maxValue)
		circle := canvas.NewCircle(color.RGBA{46, 204, 113, 255})
		circle.Resize(fyne.NewSize(8, 8))
		circle.Move(fyne.NewPos(float32(x)-4, float32(y)-4))
		chartCanvas.Add(circle)
	}

	// 绘制支出折线（红色）
	for i := 0; i < len(data)-1; i++ {
		x1 := padding + float64(i)*monthWidth + monthWidth/2
		y1 := padding + (chartHeight-2*padding)*(1-data[i].Expense/maxValue)
		x2 := padding + float64(i+1)*monthWidth + monthWidth/2
		y2 := padding + (chartHeight-2*padding)*(1-data[i+1].Expense/maxValue)

		line := canvas.NewLine(color.RGBA{231, 76, 60, 255})
		line.Position1 = fyne.NewPos(float32(x1), float32(y1))
		line.Position2 = fyne.NewPos(float32(x2), float32(y2))
		line.StrokeWidth = 3
		chartCanvas.Add(line)

		circle := canvas.NewCircle(color.RGBA{231, 76, 60, 255})
		circle.Resize(fyne.NewSize(8, 8))
		circle.Move(fyne.NewPos(float32(x1)-4, float32(y1)-4))
		chartCanvas.Add(circle)
	}

	if len(data) > 0 {
		lastIdx := len(data) - 1
		x := padding + float64(lastIdx)*monthWidth + monthWidth/2
		y := padding + (chartHeight-2*padding)*(1-data[lastIdx].Expense/maxValue)
		circle := canvas.NewCircle(color.RGBA{231, 76, 60, 255})
		circle.Resize(fyne.NewSize(8, 8))
		circle.Move(fyne.NewPos(float32(x)-4, float32(y)-4))
		chartCanvas.Add(circle)
	}

	// X轴月份标签
	for i, d := range data {
		x := padding + float64(i)*monthWidth + monthWidth/2
		label := canvas.NewText(d.Month[5:], color.RGBA{100, 100, 100, 255})
		label.TextSize = 10
		label.Move(fyne.NewPos(float32(x)-15, float32(chartHeight-padding+10)))
		chartCanvas.Add(label)
	}

	// 图例
	incomeLegend := canvas.NewCircle(color.RGBA{46, 204, 113, 255})
	incomeLegend.Resize(fyne.NewSize(12, 12))
	incomeLegend.Move(fyne.NewPos(float32(chartWidth-150), 10))
	chartCanvas.Add(incomeLegend)

	incomeText := canvas.NewText("收入", color.RGBA{46, 204, 113, 255})
	incomeText.TextSize = 12
	incomeText.TextStyle = fyne.TextStyle{Bold: true}
	incomeText.Move(fyne.NewPos(float32(chartWidth-130), 8))
	chartCanvas.Add(incomeText)

	expenseLegend := canvas.NewCircle(color.RGBA{231, 76, 60, 255})
	expenseLegend.Resize(fyne.NewSize(12, 12))
	expenseLegend.Move(fyne.NewPos(float32(chartWidth-80), 10))
	chartCanvas.Add(expenseLegend)

	expenseText := canvas.NewText("支出", color.RGBA{231, 76, 60, 255})
	expenseText.TextSize = 12
	expenseText.TextStyle = fyne.TextStyle{Bold: true}
	expenseText.Move(fyne.NewPos(float32(chartWidth-60), 8))
	chartCanvas.Add(expenseText)

	chartCanvas.Resize(fyne.NewSize(float32(chartWidth), float32(chartHeight)))
	return chartCanvas
}

// 绘制饼图 - 使用简化的圆形表示
func DrawPieChart(data []CategoryData) fyne.CanvasObject {
	if len(data) == 0 {
		return widget.NewLabel("暂无数据")
	}

	// 限制显示前8个分类
	displayData := data
	if len(displayData) > 8 {
		displayData = displayData[:8]
	}

	centerX := 200.0
	centerY := 200.0
	radius := 100.0

	chartCanvas := container.NewWithoutLayout()

	// 绘制白色背景
	bg := canvas.NewRectangle(color.White)
	bg.Resize(fyne.NewSize(600, 400))
	chartCanvas.Add(bg)

	// 绘制饼图扇形
	startAngle := -90.0 // 从顶部开始
	for _, cat := range displayData {
		sweepAngle := cat.Percent * 3.6 // 转换为角度

		if sweepAngle < 1 {
			continue // 跳过太小的扇形
		}

		// 获取颜色
		fillColor := parseColor(cat.Color)

		// 绘制扇形（使用密集的线条填充）
		steps := int(math.Max(sweepAngle, 20))
		for i := 0; i < steps; i++ {
			angle := (startAngle + float64(i)*sweepAngle/float64(steps)) * math.Pi / 180
			x := centerX + radius*math.Cos(angle)
			y := centerY + radius*math.Sin(angle)

			line := canvas.NewLine(fillColor)
			line.Position1 = fyne.NewPos(float32(centerX), float32(centerY))
			line.Position2 = fyne.NewPos(float32(x), float32(y))
			line.StrokeWidth = 2
			chartCanvas.Add(line)
		}

		startAngle += sweepAngle
	}

	// 绘制中心白色圆，形成环形图效果
	innerCircle := canvas.NewCircle(color.White)
	innerCircle.Resize(fyne.NewSize(float32(radius*0.6), float32(radius*0.6)))
	innerCircle.Move(fyne.NewPos(float32(centerX-radius*0.3), float32(centerY-radius*0.3)))
	chartCanvas.Add(innerCircle)

	// 绘制图例
	legendY := 50.0
	for i, cat := range displayData {
		fillColor := parseColor(cat.Color)

		// 颜色方块
		rect := canvas.NewRectangle(fillColor)
		rect.Resize(fyne.NewSize(20, 20))
		rect.Move(fyne.NewPos(420, float32(legendY+float64(i)*35)))
		chartCanvas.Add(rect)

		// 分类名称
		text := canvas.NewText(cat.Category, color.Black)
		text.TextSize = 11
		text.TextStyle = fyne.TextStyle{Bold: true}
		text.Move(fyne.NewPos(450, float32(legendY+float64(i)*35)))
		chartCanvas.Add(text)

		// 百分比和金额
		detail := canvas.NewText(fmt.Sprintf("%.1f%% (¥%.0f)", cat.Percent, cat.Amount), color.RGBA{100, 100, 100, 255})
		detail.TextSize = 10
		detail.Move(fyne.NewPos(450, float32(legendY+float64(i)*35+15)))
		chartCanvas.Add(detail)
	}

	chartCanvas.Resize(fyne.NewSize(600, 400))
	return chartCanvas
}

// 解析颜色字符串
func parseColor(colorStr string) color.Color {
	switch colorStr {
	case "#FF6B6B":
		return color.RGBA{255, 107, 107, 255}
	case "#4ECDC4":
		return color.RGBA{78, 205, 196, 255}
	case "#45B7D1":
		return color.RGBA{69, 183, 209, 255}
	case "#FFA07A":
		return color.RGBA{255, 160, 122, 255}
	case "#98D8C8":
		return color.RGBA{152, 216, 200, 255}
	case "#F7DC6F":
		return color.RGBA{247, 220, 111, 255}
	case "#BB8FCE":
		return color.RGBA{187, 143, 206, 255}
	case "#85C1E2":
		return color.RGBA{133, 193, 226, 255}
	case "#F8B739":
		return color.RGBA{248, 183, 57, 255}
	default:
		return color.RGBA{82, 183, 136, 255}
	}
}
