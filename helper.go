package main

import (
	"fmt"
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"
)

func isImage(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".tiff", ".svg":
		return true
	}
	return false
}

func NewZoomImg(img *canvas.Image) *ZoomImg {
	z := &ZoomImg{
		img: img,
	}
	z.ExtendBaseWidget(z)
	return z
}

func createZoomImage(uri fyne.URI, window fyne.Window) (*container.Scroll, error) {
	r, err := storage.Reader(uri)
	if err != nil {
		fmt.Println("打开失败", err)
		return nil, err
	}

	cfg, _, err := image.DecodeConfig(r)
	r.Close()
	if err != nil {
		fmt.Println("打开失败", err)
		return nil, err
	}

	imgW := float32(cfg.Width)
	imgH := float32(cfg.Height)
	img := canvas.NewImageFromURI(uri)

	img.FillMode = canvas.ImageFillContain

	// 设置填充模式为原始尺寸

	img.Resize(fyne.NewSize(imgW, imgH))

	scale := float32(1.0)
	zoomImg := NewZoomImg(img)

	center := container.NewCenter(zoomImg)
	scroll := container.NewScroll(center)

	zoomImg.onScroll = func(dy float32) {
		if dy == 0 {
			return
		}
		if dy > 0 {
			scale *= 1.1
		} else {
			scale /= 1.1
		}

		if scale < 0.1 {
			scale = 0.1
		}
		if scale > 10 {
			scale = 10
		}

		img.Resize(fyne.NewSize(imgW*scale, imgH*scale))
		zoomImg.Refresh()
		center.Refresh()
		scroll.Refresh()
	}

	zoomImg.viewSize = func() fyne.Size {
		return scroll.Size()
	}

	// 设置图片切换回调函数
	zoomImg.nextImage = func() {
		if len(imgList) > 0 && currentIndex < len(imgList)-1 {
			currentIndex++
			showImageByIndex(window, currentIndex, imgList)
		}
	}

	zoomImg.prevImage = func() {
		if len(imgList) > 0 && currentIndex > 0 {
			currentIndex--
			showImageByIndex(window, currentIndex, imgList)
		}
	}

	return scroll, nil
}

func showImageByIndex(win fyne.Window, index int, fileList []fyne.URI) {
	if index < 0 || index >= len(fileList) {
		return
	}

	scroll, err := createZoomImage(fileList[index], win)
	if err != nil {
		return
	}
	win.SetContent(scroll)
}

func showImage(uri fyne.URI, window fyne.Window) {
	scroll, err := createZoomImage(uri, window)
	if err != nil {
		return
	}
	window.SetContent(scroll)
}
