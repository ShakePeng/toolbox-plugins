package main

import (
	"bytes"
	"image"
	"image/png"
	"log"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

// 原生窗口测试需要桌面会话。只使用合成图片，不抓屏、不访问剪贴板。
func TestMain(m *testing.M) {
	if os.Getenv("TOOLBOX_TEST_OVERLAY") == "" {
		os.Exit(m.Run())
	}
	mygo.App.SetName("Toolbox Overlay Test")
	mygo.App.OnWindowAllClosed(func() {})
	passed := false
	mygo.App.WhenReady(func() {
		a := &app{}
		img := image.NewRGBA(image.Rect(0, 0, 360, 220))
		var data bytes.Buffer
		if err := png.Encode(&data, img); err != nil {
			log.Fatal(err)
		}
		disp := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
		area := mygo.Rectangle{X: disp.WorkArea.X + 50, Y: disp.WorkArea.Y + 50, Width: 360, Height: 220}
		start := time.Now()
		a.openCaptureOverlay(disp, area, data.Bytes(), img, nil)
		if a.capture == nil {
			log.Fatal("未创建蒙层")
		}
		log.Print("蒙层创建耗时 ", time.Since(start))
		go func() {
			time.Sleep(500 * time.Millisecond)
			mygo.RunOnMain(func() {
				if a.capture == nil || !a.capture.win.IsVisible() {
					log.Fatal("蒙层不可见")
				}
				a.capture.cancel()
				if a.capture != nil {
					log.Fatal("蒙层未释放")
				}
				for i := 0; i < 2; i++ {
					a.pinImage(data.Bytes(), area.X+i*180, area.Y, 160, 100)
				}
			})
			time.Sleep(500 * time.Millisecond)
			mygo.RunOnMain(func() {
				if len(a.pins) != 2 || !a.pins[0].win.IsVisible() || !a.pins[1].win.IsVisible() {
					log.Fatal("贴图未同时显示")
				}
				a.pins[0].close()
			})
			time.Sleep(300 * time.Millisecond)
			mygo.RunOnMain(func() {
				if len(a.pins) != 1 || !a.pins[0].win.IsVisible() {
					log.Fatal("关闭第一张影响了第二张")
				}
				a.pins[0].close()
			})
			time.Sleep(300 * time.Millisecond)
			mygo.RunOnMain(func() { passed = len(a.pins) == 0; mygo.App.Quit() })
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if !passed {
		log.Fatal("未清理所有贴图")
	}
}
