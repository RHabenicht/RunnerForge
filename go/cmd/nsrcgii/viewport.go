package main

// Windows scales the app's logical pixels. Keep the controls readable, use a
// compact workspace at moderate heights, and scroll a minimum-size canvas
// when the actual client area is smaller. No monitor resolution is assumed.
const (
	mainMinWidth         = 960
	mainMinHeight        = 540
	mainCompactThreshold = 650
	contentsMinWidth     = 820
	contentsMinHeight    = 540
	raceMinWidth         = 550
	raceMinHeight        = 480
	quoteMinWidth        = 710
	quoteMinHeight       = 510
)

type viewportGeometry struct {
	width, height         int // content canvas
	viewWidth, viewHeight int // visible client area
	x, y                  int // offsets into the canvas
	horizontal, vertical  bool
}

// availableWidth/Height exclude the window frame but include space which
// might be consumed by a standard scrollbar. Adding one bar can require the
// other, so determine both together.
func fitViewport(availableWidth, availableHeight, minWidth, minHeight, barWidth, barHeight, oldX, oldY int) viewportGeometry {
	w, h := max(1, availableWidth), max(1, availableHeight)
	horizontal, vertical := w < minWidth, h < minHeight
	for range 2 {
		if vertical && w-barWidth < minWidth {
			horizontal = true
		}
		if horizontal && h-barHeight < minHeight {
			vertical = true
		}
	}
	vw, vh := w, h
	if vertical {
		vw = max(1, w-barWidth)
	}
	if horizontal {
		vh = max(1, h-barHeight)
	}
	return viewportWithClient(vw, vh, minWidth, minHeight, oldX, oldY)
}

func viewportWithClient(vw, vh, minWidth, minHeight, oldX, oldY int) viewportGeometry {
	vw, vh = max(1, vw), max(1, vh)
	w, h := max(vw, minWidth), max(vh, minHeight)
	return viewportGeometry{
		width: w, height: h, viewWidth: vw, viewHeight: vh,
		x: clampOffset(oldX, w, vw), y: clampOffset(oldY, h, vh),
		horizontal: w > vw, vertical: h > vh,
	}
}

func clampOffset(offset, extent, view int) int {
	return max(0, min(offset, max(0, extent-view)))
}

// A focused native control may be off-screen after keyboard navigation.
// Reveal it without changing its content or focus. Oversized controls expose
// their near edge so their own internal scrolling remains usable.
func revealOffset(offset, start, end, extent, view int) int {
	if end-start >= view {
		if start > offset || end < offset+view {
			offset = start
		}
	} else if start < offset {
		offset = start
	} else if end > offset+view {
		offset = end - view
	}
	return clampOffset(offset, extent, view)
}
