package main

import "testing"

func TestWorkspaceGeometry(t *testing.T) {
	for _, size := range [][2]int{{924, 560}, {1180, 780}, {1600, 950}, {2560, 1400}} {
		w, h := size[0], size[1]
		g := workspaceBounds(w, h)
		if g.left.x+g.left.w+24 != g.right.x || g.right.x+g.right.w != w-24 || g.right.w < 300 || g.bottom != h-g.row(44, 30) {
			t.Fatalf("bad geometry for %v: %+v", size, g)
		}
		for _, n := range []int{2, 3, 5, 6} {
			row := splitRow(g.left.x, 0, g.left.w, n, 10, 28)
			if row[0].x != g.left.x || row[n-1].x+row[n-1].w != g.left.x+g.left.w {
				t.Fatal(row)
			}
			for i, r := range row {
				if r.w < 60 || (i > 0 && row[i-1].x+row[i-1].w+10 != r.x) {
					t.Fatal(row)
				}
			}
		}
	}
}

func TestModernHeaderAndCards(t *testing.T) {
	for _, w := range []int{924, 1180, 1600, 2560} {
		row := fileToolbarBounds(w)
		if row[0].x < 284 || row[len(row)-1].x+row[len(row)-1].w > w-12 {
			t.Fatalf("toolbar overlaps: %d %+v", w, row)
		}
		for i, r := range row {
			if r.y+r.h > 66 || (i > 0 && r.x < row[i-1].x+row[i-1].w+6) {
				t.Fatal(row)
			}
		}
		g := workspaceBounds(w, 560)
		if g.left.y != 107 || g.right.y != 107 || g.bottom < 506 {
			t.Fatal(g)
		}
		if g.left.x+g.left.w+9 >= g.right.x-9 {
			t.Fatal("cards overlap")
		}
	}
}
