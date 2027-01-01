package entity

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/spotanimtype"
)

// TestClientProjJavaRef replays testdata/javaref_proj.txt: 60 projectile
// flights run through the reference ClientProj (constructor, updateVelocity,
// update — ClientProj.java @176a85f) by tools/javaref/followup/ProjRun.java under
// JDK 25. After every call the state (the eight doubles as raw bits, then yaw
// and pitch) is compared through its Java String.hashCode, so a multiply-add
// that the compiler fuses (arm64, GOAMD64=v3) shows up at once.
//
// The file starts with Java's Math.tan for the 256 launch angles, which
// launchTan has to give.
func TestClientProjJavaRef(t *testing.T) {
	prev := spotanimtype.Instances
	t.Cleanup(func() { spotanimtype.Instances = prev })
	spotanimtype.Instances = []*spotanimtype.SpotAnimType{{}} // Java: graphic.seq == null

	f, err := os.Open("testdata/javaref_proj.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	ints := func(fields []string) []int {
		out := make([]int, len(fields))
		for i, s := range fields {
			v, err := strconv.Atoi(s)
			if err != nil {
				t.Fatalf("bad integer %q", s)
			}
			out[i] = v
		}
		return out
	}
	// hash is Java's String.hashCode of the state line, in hex.
	hash := func(p *ClientProj, tail string) string {
		var sb strings.Builder
		for i, d := range []float64{p.X, p.Z, p.Y, p.VelocityX, p.VelocityZ, p.Velocity, p.VelocityY, p.AccelerationY} {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(strconv.FormatUint(math.Float64bits(d), 16))
		}
		sb.WriteString(tail)
		var h int32
		for _, c := range []byte(sb.String()) {
			h = h*31 + int32(c)
		}
		return strconv.FormatUint(uint64(uint32(h)), 16)
	}

	var p *ClientProj
	line, bad, calls, flights, angles := 0, 0, 0, 0, 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		in, want, _ := strings.Cut(sc.Text(), " => ")
		fields := strings.Fields(in)
		var got string
		switch fields[0] {
		case "tan":
			angle := ints(fields[1:2])[0]
			if got := strconv.FormatUint(math.Float64bits(launchTan(angle)), 16); got != fields[2] {
				t.Errorf("launchTan(%d) = %s, Java %s", angle, got, fields[2])
			}
			angles++
			continue
		case "new":
			// script: srcX, arc, dstHeight, endCycle, peak, startCycle, level, graphic, srcY, target, srcZ
			a := ints(fields[1:])
			p = NewClientProj(a[2], a[4], a[9], a[3], a[6], a[8], a[5], a[1], a[7], 0, a[0])
			flights++
			continue
		case "target":
			// script: cycle, dstY, dstX, dstZ (Java updateVelocity(dstX, dstZ, cycle, dstY))
			a := ints(fields[1:])
			p.UpdateVelocity(a[1], a[3], a[2], a[0])
			got = hash(p, "")
		case "move":
			p.Update(ints(fields[1:2])[0])
			got = hash(p, fmt.Sprintf(" %d %d", p.Yaw, p.Pitch))
		default:
			t.Fatalf("line %d: unknown operation %q", line, fields[0])
		}
		calls++
		if got != want {
			bad++
			if bad <= 5 {
				t.Errorf("line %d: %s: state hash %s, Java %s", line, in, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if angles != 256 || flights != 60 {
		t.Errorf("the file has %d angles and %d flights, want 256 and 60", angles, flights)
	}
	if bad > 0 {
		t.Errorf("%d of %d calls differ from Java", bad, calls)
	}
}
