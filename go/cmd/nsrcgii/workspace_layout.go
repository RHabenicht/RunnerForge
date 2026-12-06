package main

// Logical pixel layout, independent of Win32 so geometry is regression tested.
type uiRect struct{ x, y, w, h int }

type workspaceGeometry struct {
	left, right uiRect
	bottom      int
}

func workspaceBounds(width, height int) workspaceGeometry {
	leftW := max(490, (width-72)*57/100)
	return workspaceGeometry{
		left:   uiRect{24, 132, leftW, max(1, height-176)},
		right:  uiRect{leftW + 48, 132, max(1, width-leftW-72), max(1, height-176)},
		bottom: height - 44,
	}
}

func splitRow(x, y, width, count, gap, height int) []uiRect {
	out := make([]uiRect, count)
	usable := width - (count-1)*gap
	for i := range out {
		start := usable * i / count
		end := usable * (i + 1) / count
		out[i] = uiRect{x + start + i*gap, y, end - start, height}
	}
	return out
}

func fileToolbarBounds(width int) []uiRect {
	x := max(290, width-559)
	var out []uiRect
	for _, w := range []int{62, 70, 64, 100, 108, 100} {
		out = append(out, uiRect{x, 17, w, 34})
		x += w + 6
	}
	return out
}
