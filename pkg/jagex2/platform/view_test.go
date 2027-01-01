package platform

import "testing"

func TestFit(t *testing.T) {
	const w, h = 765, 503
	tests := []struct {
		name         string
		areaW, areaH int
		want         view
	}{
		{"its own size", w, h, view{0, 0, w, h, w, h}},
		{"a Retina display", 2 * w, 2 * h, view{0, 0, 2 * w, 2 * h, w, h}},
		{"one and a half times", 1147, 754, view{0, 0, 1146, 754, w, h}},
		{"wider", 1000, h, view{117, 0, w, h, w, h}},
		{"higher", w, 1000, view{0, 248, w, h, w, h}},
		{"nothing", 0, 0, view{0, 0, 0, 0, w, h}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fit(w, h, tt.areaW, tt.areaH); got != tt.want {
				t.Errorf("fit() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestView_ToGame(t *testing.T) {
	const w, h = 765, 503
	tests := []struct {
		name         string
		v            view
		x, y         float64
		wantX, wantY int
	}{
		{"as large as the game", fit(w, h, w, h), 382, 251, 382, 251},
		{"its last pixel", fit(w, h, w, h), 764.9, 502.9, 764, 502},
		{"twice as large", fit(w, h, 2*w, 2*h), 1529, 1005, 764, 502},
		{"a third larger, the middle", fit(w, h, 1020, 671), 510, 335.5, 382, 251},
		{"half as large", fit(w, h, 382, 251), 190, 125, 381, 250},
		{"beside it, the corner", fit(w, h, 1000, h), 117, 0, 0, 0},
		{"beside it, left of it", fit(w, h, 1000, h), 116.5, 10, -1, 10},
		{"beside it, right of it", fit(w, h, 1000, h), 882, 10, 765, 10},
		{"a window without a size", fit(w, h, 0, 0), 3, 3, -1, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if x, y := tt.v.toGame(tt.x, tt.y); x != tt.wantX || y != tt.wantY {
				t.Errorf("toGame(%v, %v) = %d, %d, want %d, %d", tt.x, tt.y, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}
