package client

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zsrv/goscape-client/pkg/jagex2/config/loctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/npctype"
	"github.com/zsrv/goscape-client/pkg/jagex2/config/varbittype"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/entity"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/model"
	"github.com/zsrv/goscape-client/pkg/jagex2/dash3d/world"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pix32"
	"github.com/zsrv/goscape-client/pkg/jagex2/graphics/pixmap"
	jio "github.com/zsrv/goscape-client/pkg/jagex2/io"
)

// TestRev291JavaRef replays testdata/javaref_rev291.txt: what 291 changed in
// the client, recorded by RUNNING the reference classes
// (tools/javaref/followup/Rev291.java @5f3450a, which describes the lines). A
// loc or an npc that shows as another one by a varbit or a varp: which one it
// is, the options in the menu, "Examine", the dot on the minimap, the model
// in the scene and the head in a dialogue.
func TestRev291JavaRef(t *testing.T) {
	f, err := os.Open("testdata/javaref_rev291.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	prevLocs, prevNpcs, prevVarbits := loctype.Cache, npctype.Cache, varbittype.List
	prevLocApp, prevNpcApp := loctype.App, npctype.App
	t.Cleanup(func() {
		loctype.Cache, npctype.Cache, varbittype.List = prevLocs, prevNpcs, prevVarbits
		loctype.App, npctype.App = prevLocApp, prevNpcApp
		npctype.ModelCache.Clear()
		model.PickedCount = 0
	})

	loctype.Cache = make([]*loctype.LocType, 20)
	npctype.Cache = make([]*npctype.NpcType, 20)
	for i := range 20 {
		loctype.Cache[i] = &loctype.LocType{Index: i, Name: fmt.Sprint("Loc ", i)}
		npctype.Cache[i] = npctype.NewNpcType()
		npctype.Cache[i].Index = int64(i)
		npctype.Cache[i].Name = fmt.Sprint("Npc ", i)
	}
	varbittype.List = []*varbittype.VarbitType{{BaseVar: 1, StartBit: 2, EndBit: 4}}
	shows := []int{2, 3, -1, 4}
	locs, npcs := loctype.Cache, npctype.Cache
	locs[1].MultiVarbit, locs[1].MultiVarp, locs[1].MultiLoc = -1, 0, shows
	locs[2].Op = []string{"Open", "", "", "", ""}
	locs[4].Op = []string{"", "Close", "", "", "Pick-lock"}
	npcs[1].MultiVarp, npcs[1].MultiNpc = 0, shows
	npcs[1].Op, npcs[1].VisLevel = []string{"Never", "", "", "", ""}, 99
	npcs[5].MultiVarbit, npcs[5].MultiNpc = 0, shows
	npcs[2].Op, npcs[2].VisLevel = []string{"Talk-to", "", "", "Attack", ""}, 20
	npcs[2].Desc, npcs[2].Models, npcs[2].Heads = []byte("A second one."), []int{0}, []int{1}
	npcs[3].Minimap, npcs[3].VisLevel, npcs[3].Models = false, 0, []int{1}
	npcs[4].Op, npcs[4].VisLevel = []string{"", "", "Trade", "", ""}, 0
	npcs[4].Models, npcs[4].Heads, npcs[4].Size = []int{0, 1}, []int{0, 1}, 2
	npctype.ModelCache.Clear()
	model.Init(2, nil)

	unhex := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	npc := func(typ, x int) *entity.ClientNpc {
		e := entity.NewClientNpc()
		e.Type = npctype.List(typ)
		e.X, e.Z = x, 0
		return e
	}
	menu := func(c *Client) string {
		var options []string
		for i := range c.MenuSize {
			options = append(options, fmt.Sprintf("[%d %d %d %d %s]", c.MenuAction[i], c.MenuParamA[i], c.MenuParamB[i], c.MenuParamC[i], c.MenuOption[i]))
		}
		return strings.Join(options, " ")
	}
	size := func(m *model.Model) string {
		if m == nil {
			return "none"
		}
		return fmt.Sprint(m.VertexCount, " ", m.FaceCount)
	}
	list := func(ids []int) string { return strings.ReplaceAll(fmt.Sprint(ids), " ", ",") }

	counts := map[string]int{}
	for sc := bufio.NewScanner(f); sc.Scan(); {
		in, want, ok := strings.Cut(sc.Text(), " =>")
		if !ok {
			t.Fatalf("bad fixture line %q", sc.Text())
		}
		want = strings.TrimPrefix(want, " ")
		args := strings.Fields(in)
		kind := args[0]
		counts[kind]++
		n := make([]int, len(args))
		for i, s := range args {
			n[i], _ = strconv.Atoi(s) // hex is read below
		}
		c := nullStringsClient("Bob")
		c.ObjSelectedName, c.SpellCaption, c.ActiveSpellFlags = "Rope", "Cast Wind Strike on", 2
		c.Varps = n[len(n)-2:]
		loctype.App, npctype.App = c, c
		var got string
		switch kind {
		case "loc":
			loc := loctype.NewLocType()
			loc.Reset()
			loc.Decode(jio.NewPacket(unhex(args[1])))
			shown := -1
			if loc.MultiLoc != nil {
				if l := loc.GetMultiLoc(); l != nil {
					shown = l.Index
				}
			}
			got = fmt.Sprint(loc.MultiVarbit, " ", loc.MultiVarp, " ", list(loc.MultiLoc), " ", shown)
		case "npc":
			typ := npctype.NewNpcType()
			typ.Decode(jio.NewPacket(unhex(args[1])))
			shown := int64(-1)
			if typ.MultiNpc != nil {
				if l := typ.GetMultiNpc(); l != nil {
					shown = l.Index
				}
			}
			got = fmt.Sprint(typ.MultiVarbit, " ", typ.MultiVarp, " ", list(typ.MultiNpc), " ", shown)
		case "unpack":
			model.Unpack(n[1], unhex(args[2]))
			got = "ok"
		case "locmenu":
			const typecode = 0x40000000 + 1<<14 + 21<<7 + 20
			heights := make([][][]int, 4)
			for l := range heights {
				heights[l] = slices.Repeat([][]int{make([]int, 105)}, 105)
			}
			c.Scene = world.NewWorld(heights, 104, 4, 104)
			c.Scene.AddGroundDecoration(&model.Model{}, 20, typecode, 21, 0, 10, 0)
			model.PickedCount, model.PickedBitsets[0] = 1, typecode
			c.AddWorldOptions()
			model.PickedCount = 0
			got = menu(c)
		case "npcmenu":
			c.MenuSize = 0
			switch n[1] {
			case 1:
				c.UseMode = 1
			case 2:
				c.SpellSelected = 1
			}
			c.AddNPCOptions(npctype.List(n[2]), 21, 20, 7)
			got = menu(c)
		case "examine":
			c.NPCs[1] = npc(n[1], 0)
			c.MenuAction[0], c.MenuParamA[0] = 1714, 1
			c.MessageText[0] = "null"
			c.UseMenuOption(0)
			got = fmt.Sprintf("%d [%s]", c.MessageType[0], c.MessageText[0])
		case "dots":
			const wide, high, colour = 172, 156, 0xABCDEF
			dot := func(colour int) *pix32.Pix32 {
				return &pix32.Pix32{Pixels: []int{colour}, Wi: 1, Hi: 1, OWi: 1, OHi: 1}
			}
			c.AreaMapback = &pixmap.PixMap{Data: make([]int, wide*high), Width: wide, Height: high}
			c.AreaViewport = c.AreaMapback
			c.ImageMinimap, c.ImageCompass, c.ImageMapdot1 = dot(0), dot(0), dot(colour)
			c.MinimapMaskLineOffsets, c.MinimapMaskLineLengths = make([]int, 151), make([]int, 151)
			c.CompassMaskLineOffsets, c.CompassMaskLineLengths = make([]int, 33), make([]int, 33)
			for i, typ := range []int{1, 5, 2, 3, 4} {
				c.NPCs[i], c.NPCIDs[i] = npc(typ, (i+1)*320), i
				c.NPCCount++
			}
			c.MinimapDraw()
			var dots []string
			for i, p := range c.AreaMapback.Data {
				if p == colour {
					dots = append(dots, fmt.Sprintf("%d,%d", i%wide, i/wide))
				}
			}
			got = strings.Join(dots, " ")
		case "model":
			e := npc(n[1], 0)
			m := e.GetTempModel()
			got = fmt.Sprint(size(m), " ", e.Height, " ", size(npctype.List(n[1]).GetHead()))
		default:
			t.Fatalf("unknown line %q", sc.Text())
		}
		if got != want {
			t.Errorf("%s\n  Go:   %s\n  Java: %s", in, got, want)
		}
	}
	if fmt.Sprint(counts) != "map[dots:6 examine:12 loc:25 locmenu:6 model:12 npc:25 npcmenu:36 unpack:2]" {
		t.Errorf("replayed %v", counts)
	}
}
