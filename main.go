package main

import (
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"    // 添加container包用于界面布局
	"fyne.io/fyne/v2/dialog" // 添加dialog包
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// 设置常亮
var (
	appName   = "微看图 - GO 图片查看器"
	version   = "1.0.0"
	author    = "Twen"
	aboutText = "微看图 是一个使用 Go 语言和 Fyne 库开发的简单图片查看器。\n\n作者: T wen\n版本: 1.0.0\n版权: Twen © 2026"

	mApp    fyne.App
	mWindow fyne.Window

	WIN_WIDTH      = float32(800)
	WIN_HEIGHT     = float32(600)
	imgList        []fyne.URI
	currentIndex   int
	fileExtensions = []string{".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp"}

	folderMode bool
)

func main() {

	mApp = app.NewWithID("weikantu")
	mWindow = mApp.NewWindow(appName)
	icon, _ := os.ReadFile("favicon.ico")
	mWindow.SetIcon(fyne.NewStaticResource("favicon.ico", icon))
	// 设置一个菜单
	fileMenuItem := fyne.NewMenu("文件",
		fyne.NewMenuItem("打开图片", func() {
			openDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
				if err != nil || reader == nil {
					return
				}

				folderMode = false

				scroll, err := createZoomImage(reader.URI(), mWindow)
				if err == nil {
					mWindow.SetContent(scroll)
				} else {
					mWindow.SetContent(widget.NewLabel("打开图片失败"))
				}

			}, mWindow)
			// 只允许选择图片文件
			openDialog.SetFilter(storage.NewExtensionFileFilter(fileExtensions))
			// 显示打开文件对话框
			openDialog.Show()

		}),
		fyne.NewMenuItem("打开文件夹", func() {
			openDirDialog := dialog.NewFolderOpen(func(listableURI fyne.ListableURI, err error) {
				if err != nil || listableURI == nil {
					return
				}
				// 遍历文件夹中的图片文件
				uris, err := listableURI.List()
				if err != nil {
					return
				}
				imgList = nil // 清空之前的列表
				for _, uri := range uris {
					if isImage(uri.Extension()) {
						imgList = append(imgList, uri)
					}
				}

				if len(imgList) == 0 {
					dialog.ShowInformation("提示", "文件夹中没有图片文件", mWindow)
					return
				}
				currentIndex = 0

				folderMode = true // ✅ 只有这里打开

				showImageByIndex(mWindow, currentIndex, imgList)
			}, mWindow)
			openDirDialog.Show()
		}),
		fyne.NewMenuItem("退出", func() { mWindow.Close() }),
	)
	// 设置一个菜单
	helpMenuItem := fyne.NewMenu("帮助",
		fyne.NewMenuItem("关于", func() {
			dialog.ShowInformation("关于 微看图", aboutText, mWindow)

		}),
	)

	mWindow.SetMainMenu(fyne.NewMainMenu(fileMenuItem, helpMenuItem))

	// 监听键盘事件
	mWindow.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		// 不是文件夹模式，直接忽略
		if !folderMode || len(imgList) == 0 {
			return
		}

		switch ev.Name {
		case fyne.KeyLeft:
			if currentIndex > 0 {
				currentIndex--
				showImageByIndex(mWindow, currentIndex, imgList)
			}
		case fyne.KeyRight:
			if currentIndex < len(imgList)-1 {
				currentIndex++
				showImageByIndex(mWindow, currentIndex, imgList)
			}
		}
	})

	// 监听拖拽事件
	mWindow.SetOnDropped(func(p fyne.Position, u []fyne.URI) {
		fmt.Println(p, u)
		if len(u) == 0 {
			return
		}

		uri := u[0]

		if uri.Scheme() != "file" { // 仅处理文件
			return
		}

		if !isImage(uri.Extension()) {
			dialog.ShowInformation("提示", "请拖拽图片文件", mWindow)
			return
		}

		if len(u) > 1 {
			folderMode = true

			imgList = nil
			for _, uri := range u {
				if isImage(uri.Extension()) {
					imgList = append(imgList, uri)
				}
			}
			currentIndex = 0
			showImageByIndex(mWindow, currentIndex, imgList)

		} else {
			folderMode = false

			scroll, err := createZoomImage(uri, mWindow)
			if err != nil {
				return
			}
			mWindow.SetContent(scroll)
		}
	})

	// 判断是否带参数
	if len(os.Args) > 1 {
		uri := storage.NewFileURI(os.Args[1])
		if !isImage(uri.Extension()) {
			dialog.ShowInformation("提示", "请选择图片文件", mWindow)
			return
		}
		showImage(uri, mWindow)
	}

	// 设置窗口大小
	mWindow.Resize(fyne.NewSize(WIN_WIDTH, WIN_HEIGHT))

	mWindow.ShowAndRun()

}
