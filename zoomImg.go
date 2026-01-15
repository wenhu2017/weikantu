package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// 图片缩放控件
type ZoomImg struct {
	widget.BaseWidget
	img      *canvas.Image
	onScroll func(dy float32)

	lastPos fyne.Position // 记录上一次鼠标位置

	viewSize func() fyne.Size // 获取视图大小

	// 添加切换图片的回调函数
	nextImage func() // 下一张图片
	prevImage func() // 上一张图片
}

// 创建渲染器
func (z *ZoomImg) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(z.img)
}

// 重写最小尺寸方法
func (z *ZoomImg) MinSize() fyne.Size {
	// return z.img.MinSize()
	return z.img.Size()
}

// 监听滚动事件
func (z *ZoomImg) Scrolled(ev *fyne.ScrollEvent) {
	if z.onScroll != nil {
		z.onScroll(ev.Scrolled.DY)
	}
}

// 监听拖拽事件
func (z *ZoomImg) Dragged(ev *fyne.DragEvent) {
	if z.viewSize == nil {
		return
	}
	pos := z.Position()

	const damping = 0.8
	z.Move(fyne.NewPos(
		pos.X+ev.Dragged.DX*damping,
		pos.Y+ev.Dragged.DY*damping,
	))
}

// 监听拖拽结束事件
func (z *ZoomImg) DragEnd() {
	// 可选：松开鼠标时做编辑修正
}
