import java.lang.reflect.Field;
import jagex2.client.*;
import jagex2.config.*;
import jagex2.dash3d.*;
import jagex2.datastruct.*;
import jagex2.graphics.*;
import jagex2.io.*;

// Rev291 — what is new in the client of 291 (LostCityRS/Client-Java @5f3450a):
// a loc or an npc that shows as another one by the value of a varbit or of a
// varp. The unmodified methods run on a Client allocated without its
// constructor. Every line is "<case> => <result>"; the Go test reads this
// output as its fixture.
//
//   loc <hex> <a> <b>      LocType.decode of the bytes, and what getMultiLoc
//                          gives while varp 0 is a and varp 1 is b: the varbit,
//                          the varp, the list, and the loc it shows as. Varbit
//                          0 is bits 2 to 4 of varp 1
//   npc <hex> <a> <b>      the same for NpcType.decode and getMultiNpc
//   unpack <id> <hex>      a model that the npcs below use
//   locmenu <a> <b>        Client.addWorldOptions over loc 1, which shows as
//                          loc 2, 3, nothing or 4 by varp 0: the menu, as
//                          action, its three parameters and the option
//   npcmenu <mode> <n> <a> <b>
//                          Client.addNpcOptions over npc n: npc 1 shows as npc
//                          2, 3, nothing or 4 by varp 0, and npc 5 does by
//                          varbit 0; mode 0 is a plain click, 1 is an item used
//                          on it, 2 a spell
//   examine <n> <a> <b>    Client.doAction for "Examine" on an npc of type n:
//                          the line in the chat box
//   dots <a> <b>           Client.minimapDraw with npcs of the types 1, 5, 2, 3
//                          and 4, of which 3 is not on the minimap: the pixels
//                          that got the colour of an npc's dot
//   model <n> <a> <b>      ClientNpc.getTempModel for an npc of type n: the
//                          number of points and faces, the npc's height after
//                          it; and NpcType.getHeadModel
public class Rev291 {
	static sun.misc.Unsafe u;

	static void put(Object o, Class<?> k, String field, Object v) throws Exception {
		u.putObject(o, u.objectFieldOffset(k.getDeclaredField(field)), v);
	}

	static Client client(int a, int b) throws Exception {
		Client c = (Client) u.allocateInstance(Client.class);
		for (String f : new String[] { "chatUsername", "chatText", "menuOption" }) put(c, Client.class, f, new String[500]);
		for (String f : new String[] { "chatType", "menuAction", "menuParamA", "menuParamB", "menuParamC" }) put(c, Client.class, f, new int[500]);
		put(c, Client.class, "var", new int[] { a, b });
		c.objSelectedName = "Rope";
		c.targetOp = "Cast Wind Strike on";
		c.targetMask = 2;
		LocType.app = c;
		NpcType.app = c;
		Client.localPlayer = new ClientPlayer();
		Client.localPlayer.combatLevel = 3;
		return c;
	}

	static String list(int[] a) {
		StringBuilder b = new StringBuilder("[");
		if (a != null) for (int i = 0; i < a.length; i++) b.append(i == 0 ? "" : ",").append(a[i]);
		return b.append("]").toString();
	}

	static String hex(byte[] b) {
		StringBuilder s = new StringBuilder();
		for (byte x : b) s.append(String.format("%02x", x & 0xFF));
		return s.toString();
	}

	static byte[] unhex(String s) {
		byte[] b = new byte[s.length() / 2];
		for (int i = 0; i < b.length; i++) b[i] = (byte) Integer.parseInt(s.substring(i * 2, i * 2 + 2), 16);
		return b;
	}

	static byte[] multi(int code, int varbit, int varp, int... ids) {
		Packet p = new Packet(new byte[100]);
		p.p1(code);
		p.p2(varbit);
		p.p2(varp);
		p.p1(ids.length - 1);
		for (int id : ids) p.p2(id);
		p.p1(0);
		return java.util.Arrays.copyOf(p.data, p.pos);
	}

	static void loc(byte[] raw, int a, int b) throws Exception {
		client(a, b);
		LocType t = new LocType();
		t.reset();
		t.decode(new Packet(raw));
		LocType s = t.multiloc == null ? null : t.getMultiLoc();
		System.out.println("loc " + hex(raw) + " " + a + " " + b + " => " + t.multivarbit + " " + t.multivarp + " " + list(t.multiloc) + " " + (s == null ? -1 : s.id));
	}

	static void npc(byte[] raw, int a, int b) throws Exception {
		client(a, b);
		NpcType t = new NpcType();
		t.decode(new Packet(raw));
		NpcType s = t.multinpc == null ? null : t.getMultiNpc();
		System.out.println("npc " + hex(raw) + " " + a + " " + b + " => " + t.multivarbit + " " + t.multivarp + " " + list(t.multinpc) + " " + (s == null ? -1 : s.id));
	}

	static String menu(Client c) {
		StringBuilder b = new StringBuilder();
		for (int i = 0; i < c.menuNumEntries; i++) b.append(" [" + c.menuAction[i] + " " + c.menuParamA[i] + " " + c.menuParamB[i] + " " + c.menuParamC[i] + " " + c.menuOption[i] + "]");
		return b.toString();
	}

	static void locmenu(int a, int b) throws Exception {
		Client c = client(a, b);
		World w = new World(104, 4, new int[4][105][105], 104);
		put(c, Client.class, "world", w);
		int typecode = 0x40000000 + (1 << 14) + (21 << 7) + 20;
		w.setGroundDecor((byte) 10, typecode, 0, 21, 0, new Model(), 20);
		Model.pickedCount = 1;
		Model.pickedEntityTypecode[0] = typecode;
		c.addWorldOptions();
		Model.pickedCount = 0;
		System.out.println("locmenu " + a + " " + b + " =>" + menu(c));
	}

	static void npcmenu(int mode, int n, int a, int b) throws Exception {
		Client c = client(a, b);
		c.useMode = mode == 1 ? 1 : 0;
		c.targetMode = mode == 2 ? 1 : 0;
		c.addNpcOptions(7, NpcType.list(n), 20, 21);
		System.out.println("npcmenu " + mode + " " + n + " " + a + " " + b + " =>" + menu(c));
	}

	static ClientNpc entity(int type, int x, int z) {
		ClientNpc e = new ClientNpc();
		e.type = NpcType.list(type);
		e.x = x;
		e.z = z;
		return e;
	}

	static void examine(int n, int a, int b) throws Exception {
		Client c = client(a, b);
		put(c, Client.class, "npc", new ClientNpc[] { null, entity(n, 0, 0) });
		c.menuAction[0] = 1714;
		c.menuParamA[0] = 1;
		c.doAction(0);
		System.out.println("examine " + n + " " + a + " " + b + " => " + c.chatType[0] + " [" + c.chatText[0] + "]");
	}

	static Pix32 dot(int colour) throws Exception {
		Pix32 p = new Pix32(1, 1);
		p.data[0] = colour;
		return p;
	}

	static void dots(int a, int b) throws Exception {
		Client c = client(a, b);
		int wide = 172, high = 156;
		PixMap area = (PixMap) u.allocateInstance(PixMap.class);
		area.data = new int[wide * high];
		area.width = wide;
		area.height = high;
		c.areaMap = area;
		c.areaGame = area;
		c.minimap = dot(0);
		c.compass = dot(0);
		c.mapdots2 = dot(0xABCDEF);
		put(c, Client.class, "minimapMaskLineOffsets", new int[151]);
		put(c, Client.class, "minimapMaskLineLengths", new int[151]);
		put(c, Client.class, "compassMaskLineOffsets", new int[33]);
		put(c, Client.class, "compassMaskLineLengths", new int[33]);
		put(c, Client.class, "groundObj", new LinkList[4][104][104]);
		int[] types = { 1, 5, 2, 3, 4 };
		put(c, Client.class, "npc", new ClientNpc[types.length]);
		put(c, Client.class, "npcIds", new int[types.length]);
		for (int i = 0; i < types.length; i++) {
			c.npc[i] = entity(types[i], (i + 1) * 320, 0);
			c.npcIds[i] = i;
		}
		c.npcCount = types.length;
		c.minimapDraw();
		StringBuilder s = new StringBuilder();
		for (int i = 0; i < area.data.length; i++) if (area.data[i] == 0xABCDEF) s.append(" " + i % wide + "," + i / wide);
		System.out.println("dots " + a + " " + b + " =>" + s);
	}

	static void model(int n, int a, int b) throws Exception {
		client(a, b);
		ClientNpc e = entity(n, 0, 0);
		Model m = e.getTempModel();
		Model h = NpcType.list(n).getHeadModel();
		System.out.println("model " + n + " " + a + " " + b + " => " + (m == null ? "none" : m.numPoints + " " + m.numFaces) + " " + e.height + " " + (h == null ? "none" : h.numPoints + " " + h.numFaces));
	}

	static final String[] MODELS = { "020200010641414039a81d52000300010000ff0000000000000200000003", "0006020103404041407e2dc59f071127000300020000070000000000000200010004" };

	public static void main(String[] args) throws Exception {
		Field uf = sun.misc.Unsafe.class.getDeclaredField("theUnsafe");
		uf.setAccessible(true);
		u = (sun.misc.Unsafe) uf.get(null);

		LocType.recent = new LocType[20];
		NpcType.recent = new NpcType[20];
		for (int i = 0; i < 20; i++) {
			LocType t = LocType.recent[i] = new LocType();
			t.reset();
			t.id = i;
			t.name = "Loc " + i;
			NpcType n = NpcType.recent[i] = new NpcType();
			n.id = i;
			n.name = "Npc " + i;
		}
		VarbitType v = new VarbitType();
		v.basevar = 1;
		v.startbit = 2;
		v.endbit = 4;
		VarbitType.list = new VarbitType[] { v };

		// by the varp, by the varbit, by both (the varbit counts), by neither; code 0 alone
		int[][] values = { { 0, 8 }, { 1, 4 }, { 2, 0 }, { 3, 12 }, { 4, 16 }, { -1, -1 } };
		for (int[] s : new int[][] { { 65535, 0 }, { 0, 65535 }, { 0, 0 }, { 65535, 65535 } })
			for (int[] x : values) {
				loc(multi(77, s[0], s[1], 2, 3, 65535, 4), x[0], x[1]);
				npc(multi(106, s[0], s[1], 2, 3, 65535, 4), x[0], x[1]);
			}
		loc(new byte[] { 0 }, 1, 1);
		npc(new byte[] { 0 }, 1, 1);

		Model.init(2, null);
		for (int i = 0; i < 2; i++) {
			Model.unpack(unhex(MODELS[i]), i);
			System.out.println("unpack " + i + " " + MODELS[i] + " => ok");
		}

		LocType.recent[1].multivarp = 0;
		LocType.recent[1].multiloc = new int[] { 2, 3, -1, 4 };
		LocType.recent[2].op = new String[] { "Open", null, null, null, null };
		LocType.recent[4].op = new String[] { null, "Close", null, null, "Pick-lock" };
		for (int[] x : values) locmenu(x[0], x[1]);

		NpcType.recent[1].multivarp = 0;
		NpcType.recent[1].multinpc = new int[] { 2, 3, -1, 4 };
		NpcType.recent[1].op = new String[] { "Never", null, null, null, null };
		NpcType.recent[1].vislevel = 99;
		NpcType.recent[5].multivarbit = 0;
		NpcType.recent[5].multinpc = new int[] { 2, 3, -1, 4 };
		NpcType.recent[2].op = new String[] { "Talk-to", null, null, "Attack", null };
		NpcType.recent[2].vislevel = 20;
		NpcType.recent[2].desc = "A second one.".getBytes();
		NpcType.recent[2].model = new int[] { 0 };
		NpcType.recent[2].head = new int[] { 1 };
		NpcType.recent[3].minimap = false;
		NpcType.recent[3].vislevel = 0;
		NpcType.recent[3].model = new int[] { 1 };
		NpcType.recent[4].op = new String[] { null, null, "Trade", null, null };
		NpcType.recent[4].vislevel = 0;
		NpcType.recent[4].model = new int[] { 0, 1 };
		NpcType.recent[4].head = new int[] { 0, 1 };
		NpcType.recent[4].size = 2;
		for (int n : new int[] { 1, 5 }) for (int[] x : values) {
			for (int mode = 0; mode < 3; mode++) npcmenu(mode, n, x[0], x[1]);
			examine(n, x[0], x[1]);
			model(n, x[0], x[1]);
		}
		for (int[] x : values) dots(x[0], x[1]);
	}
}
