//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

//go:embed assets/runnerforge-splash.png
var splashPNG []byte

const splashDurationMilliseconds = 6000

var (
	splashImage uintptr
	gdiplusDLL  = syscall.NewLazyDLL("gdiplus.dll")
)

type gdiplusStartupInput struct {
	Version                  uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type paintStruct struct {
	HDC       uintptr
	Erase     int32
	Paint     rectangle
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

func splashWndProc(hwnd uintptr, event uint32, wp, lp uintptr) uintptr {
	switch event {
	case 0x000f: // WM_PAINT
		var ps paintStruct
		dc, _, _ := user32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 && splashImage != 0 {
			var graphics uintptr
			if status, _, _ := gdiplusDLL.NewProc("GdipCreateFromHDC").Call(dc, uintptr(unsafe.Pointer(&graphics))); status == 0 {
				gdiplusDLL.NewProc("GdipSetInterpolationMode").Call(graphics, 7) // High-quality bicubic.
				var bounds rectangle
				user32.NewProc("GetClientRect").Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
				gdiplusDLL.NewProc("GdipDrawImageRectI").Call(graphics, splashImage, 0, 0, uintptr(bounds.Right), uintptr(bounds.Bottom))
				gdiplusDLL.NewProc("GdipDeleteGraphics").Call(graphics)
			}
		}
		user32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0113: // WM_TIMER
		user32.NewProc("KillTimer").Call(hwnd, wp)
		procDestroy.Call(hwnd)
		return 0
	case 0x0010: // WM_CLOSE
		procDestroy.Call(hwnd)
		return 0
	case 0x0002: // WM_DESTROY
		procQuit.Call(0)
		return 0
	}
	r, _, _ := procDef.Call(hwnd, uintptr(event), wp, lp)
	return r
}

// showStartupSplash runs its own message loop before the main window is created.
// The image is embedded in the executable, so portable and installed builds agree.
func showStartupSplash() error {
	var token uintptr
	input := gdiplusStartupInput{Version: 1}
	if status, _, _ := gdiplusDLL.NewProc("GdiplusStartup").Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&input)), 0); status != 0 {
		return fmt.Errorf("GDI+ startup failed (status %d)", status)
	}
	defer gdiplusDLL.NewProc("GdiplusShutdown").Call(token)

	file, err := os.CreateTemp("", "runnerforge-splash-*.png")
	if err != nil {
		return fmt.Errorf("create splash image: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err := file.Write(splashPNG); err != nil {
		file.Close()
		return fmt.Errorf("write splash image: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close splash image: %w", err)
	}
	path, err := syscall.UTF16PtrFromString(file.Name())
	if err != nil {
		return fmt.Errorf("splash image path: %w", err)
	}
	if status, _, _ := gdiplusDLL.NewProc("GdipLoadImageFromFile").Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&splashImage))); status != 0 {
		return fmt.Errorf("could not decode splash image (status %d)", status)
	}
	defer func() {
		gdiplusDLL.NewProc("GdipDisposeImage").Call(splashImage)
		splashImage = 0
	}()

	var imageWidth, imageHeight uint32
	gdiplusDLL.NewProc("GdipGetImageWidth").Call(splashImage, uintptr(unsafe.Pointer(&imageWidth)))
	gdiplusDLL.NewProc("GdipGetImageHeight").Call(splashImage, uintptr(unsafe.Pointer(&imageHeight)))
	if imageWidth == 0 || imageHeight == 0 {
		return fmt.Errorf("embedded splash image has no dimensions")
	}

	instance, _, _ := procModule.Call(0)
	class := ptr("RunnerForgeSplash")
	wc := wndclassex{Style: CS_HREDRAW | CS_VREDRAW, WndProc: syscall.NewCallback(splashWndProc), Instance: instance, ClassName: class}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if registered, _, err := procReg.Call(uintptr(unsafe.Pointer(&wc))); registered == 0 {
		return fmt.Errorf("register splash window: %w", err)
	}

	area := workArea()
	width := min(1100, int(area.Right-area.Left)-40)
	height := int(int64(width) * int64(imageHeight) / int64(imageWidth))
	if height > int(area.Bottom-area.Top)-40 {
		height = int(area.Bottom-area.Top) - 40
		width = int(int64(height) * int64(imageWidth) / int64(imageHeight))
	}
	if width <= 0 || height <= 0 {
		return fmt.Errorf("work area too small for splash")
	}
	x := int(area.Left) + (int(area.Right-area.Left)-width)/2
	y := int(area.Top) + (int(area.Bottom-area.Top)-height)/2
	hwnd, _, err := procCreate.Call(0x80|0x08, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(ptr("Starting"))), 0x80000000,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("create splash window: %w", err)
	}
	procShow.Call(hwnd, SW_SHOW)
	procUpdate.Call(hwnd)
	if timer, _, err := user32.NewProc("SetTimer").Call(hwnd, 1, splashDurationMilliseconds, 0); timer == 0 {
		procDestroy.Call(hwnd)
		var pending msg
		procGetMsg.Call(uintptr(unsafe.Pointer(&pending)), 0, 0, 0) // Consume WM_QUIT from WM_DESTROY.
		return fmt.Errorf("start splash timer: %w", err)
	}

	var message msg
	for {
		result, _, err := procGetMsg.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(result) <= 0 {
			if int32(result) < 0 {
				return fmt.Errorf("splash message loop: %w", err)
			}
			break
		}
		procTranslate.Call(uintptr(unsafe.Pointer(&message)))
		procDispatch.Call(uintptr(unsafe.Pointer(&message)))
	}
	return nil
}
