package platform

import "math"

// view is the part of an area that the game's picture takes: as much as its
// shape allows, in the middle. The area is a window or what it is drawn into,
// which on a display with scaling are two sizes: a window of 765 by 503 on a
// Retina display is drawn with 1530 by 1006 pixels.
type view struct {
	x, y, w, h   int // the part, from the area's top left corner
	gameW, gameH int
}

func fit(gameW, gameH, areaW, areaH int) view {
	v := view{w: areaW, h: areaH, gameW: gameW, gameH: gameH}
	if areaW*gameH > areaH*gameW {
		v.w = areaH * gameW / gameH
	} else {
		v.h = areaW * gameH / gameW
	}
	v.x, v.y = (areaW-v.w)/2, (areaH-v.h)/2
	return v
}

// toGame is the game's pixel that is seen at (x, y) of the area. Beside the
// picture it is one that the game does not have, left of 0 or beyond its size.
func (v view) toGame(x, y float64) (int, int) {
	if v.w == 0 || v.h == 0 { // a window without a size, as when it is minimized
		return -1, -1
	}
	return int(math.Floor((x - float64(v.x)) * float64(v.gameW) / float64(v.w))),
		int(math.Floor((y - float64(v.y)) * float64(v.gameH) / float64(v.h)))
}
