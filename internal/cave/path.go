package cave

import "github.com/vanvonvan/cinder/internal/sim"

// Body is the drone's size in cells: a way through must be this wide.
const Body = 5

// blocked is true for what the drone can neither fly through nor dig.
func blocked(m sim.Mat) bool {
	return m == sim.Rock || m == sim.Stone || m == sim.Lava
}

// Passable reports whether the drone, digging as it goes, can get from the
// start to the shaft without touching rock, obsidian or lava.
func Passable(l *Level) bool {
	return Route(l) > 0
}

// Route is the length in cells of the shortest way from the start to the
// shaft, or 0 if there is none. Digging is free here: it measures whether a
// way exists, not how hard it is.
func Route(l *Level) int {
	w := l.World
	// sum[y][x] counts blocked cells above and left, so a Body x Body square
	// can be checked at once.
	sum := make([]int32, (W+1)*(H+1))
	for y := range H {
		for x := range W {
			b := int32(0)
			if blocked(w.At(x, y)) {
				b = 1
			}
			sum[(y+1)*(W+1)+x+1] = b + sum[y*(W+1)+x+1] + sum[(y+1)*(W+1)+x] - sum[y*(W+1)+x]
		}
	}
	fits := func(x, y int) bool { // the square with its top left at x, y
		if x < 0 || y < 0 || x+Body > W || y+Body > H {
			return false
		}
		a, b := y*(W+1)+x, (y+Body)*(W+1)+x
		return sum[b+Body]-sum[a+Body]-sum[b]+sum[a] == 0
	}
	sx, sy := l.StartX-Body/2, l.StartY-Body/2
	if !fits(sx, sy) {
		return 0
	}
	dist := make([]int32, W*H)
	dist[sy*W+sx] = 1
	queue := []int32{int32(sy*W + sx)}
	for len(queue) > 0 {
		i := int(queue[0])
		queue = queue[1:]
		x, y := i%W, i/W
		if l.InShaft(x+Body/2, y+Body/2) {
			return int(dist[i])
		}
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nx, ny := x+d[0], y+d[1]
			if !fits(nx, ny) || dist[ny*W+nx] != 0 {
				continue
			}
			dist[ny*W+nx] = dist[i] + 1
			queue = append(queue, int32(ny*W+nx))
		}
	}
	return 0
}
