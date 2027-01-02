# Reference Sources

The upstream sources each Go revision was ported **from**. Branch names move, so
the **commit hash is the real pin** — treat this file like a lockfile for the
port. To port a new revision, diff the new reference commit against the commit
recorded here for the revision you branch from (see the "Porting workflow"
section of `PORTING-LESSONS.md`).

Local working-copy paths are machine-specific and live in `CLAUDE.local.md`
(not committed); only the portable URL / branch / commit belong here.

## rev-225 — Go branch `rev-225`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `225-clean` | `cc3781de9e45265c52711dca850cd154f03c3a2c` |
| Client-TS | secondary translation cross-check + reference for browser/wasm features (dev mode, IndexedDB, Web Audio) | https://github.com/LostCityRS/Client-TS | `225` | `962fb3ec267b9c2552d92f7fb8d4062976c759bf` |
| Engine | engine reference | https://github.com/LostCityRS/Engine | `main` | `5b5584280d910511ac5635e1025b9fd2912a8264` |
| Engine-TS | engine reference (TypeScript) | https://github.com/LostCityRS/Engine-TS | `225` | `b6191b0c30f02311fcb349d46b4885ca2b8d95e4` |
| Content | game content reference | https://github.com/LostCityRS/Content | `225` | `96e0bf579393f77917c42ebc1a64374d8f237ebe` |
| Server | protocol cross-check (reference only — no code reuse) | https://github.com/LostCityRS/Server | `main` | `326bb4a3b24fbf7a1bf503ec598a4c2cab118ee1` |

(Commits captured 2026-05-23. `Engine` / `Server` track moving `main` branches —
the pinned commit is what the rev-225 port corresponds to, regardless of where
those branches have since moved.
`Engine` was rewritten on GitHub and no longer has the commit above.)

**Re-pinned 2027-01-02**: Client-TS `8e0fca6d` → `962fb3ec`. The volume of sounds is
set up before the first one, and a round of clean-up brings its code in line with
the later branches. Nothing to port: the Java has not moved, and the Go follows it. Engine-TS
`e1dea19f` → `b6191b0c` and Content `9901aa27` → `96e0bf57`.

The Client-Java repository no longer has the commit that rev-225 was translated
from, nor its branch `225-clean`: its branch `225` is the first commit,
`5a1ba4b6`, 34 commits earlier. Who has a clone from before can still check the
port against it; from GitHub it cannot be had any more.

## rev-244 — Go branch `rev-244`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `244` | `01f1608842acb12901f7e4f3df25553f641cc86e` |
| Client-TS | secondary translation cross-check + reference for browser/wasm features (dev mode, IndexedDB, Web Audio) | https://github.com/LostCityRS/Client-TS | `244` | `1bf8a2b823a1e47bf286445eb1aa398b0181774c` |
| Engine-TS | engine reference (TypeScript) | https://github.com/LostCityRS/Engine-TS | `244` | `5514f75457b774109b8b627859b86606ce1f8820` |
| Content | game content reference | https://github.com/LostCityRS/Content | `244` | `ac563634fe53d0670f9baee704659f02701345cd` |

(Commits captured 2026-06-02. Go branch `rev-244` is cut from `rev-225`.
Engine (Java) and Server — pinned at `main` for rev-225 — were **not** supplied
for rev-244; record them here if/when a 244-specific need arises, otherwise the
rev-225 pins remain the last-known reference.)

**Re-pinned 2027-01-02**: Client-TS `1cfb57bf` → `1bf8a2b8`. Two corner cases of
OnDemand, the volume of sounds is set up before the first one, and a round of
clean-up brings its code in line with the later branches. Nothing to port: the Java has not moved,
and the Go follows it. Engine-TS `9aadcec4` → `5514f754` and Content `e5d0282e` →
`ac563634`: the game files that a client is sent are byte for byte those the
recorded values of the tests were made over.

> **⚠ Deob-lineage divergence — read before treating the diff as the work list.**
> The `244` branch is a *different deobfuscation lineage* from `225-clean`, not a
> linear continuation. A raw `git diff cc3781de..01f16088` is ~42 000 changed
> lines that are mostly **not** the 225→244 game delta:
> - Every `@ObfuscatedName` key was reassigned by the obfuscator (e.g. `NpcType`
>   `bc`→`gc`) — mechanical, behaviourally irrelevant (~3 800 lines).
> - Classes are renamed and the `dash3d/entity/` + `dash3d/type/` sub-packages
>   are flattened: `PathingEntity`→`ClientEntity`, `SpotAnimEntity`→`MapSpotAnim`,
>   `GroundObject`→`GroundDecor`, `Location`→`QuickGround`, `Wall`→`Sprite`,
>   `graphics/Model`→`dash3d/Model`, `deob/client.java`→`jagex2/client/Client.java`.
> - **The `225-clean` names that the Go rev-225 port mirrors do not exist in the
>   `244` tree**, and Client-TS `244` uses the *same new convention* as Java `244`.
>
> Consequence: the standard "Java diff = change-for-change Go work list" step in
> `PORTING-LESSONS.md` §2 cannot be applied mechanically here. Pair files with
> rename detection (`git diff -M20% -w`) and filter `@ObfuscatedName` churn to
> recover the real delta. Git's low-% rename pairings are unreliable — verify by
> reading both trees + Client-TS — and beware **name reuse** (`type/Wall`→`Sprite`
> while a *new, unrelated* `Wall` is added; same for `Ground`).
>
> **Agreed strategy (2026-06-02): adopt 244's names/structure.** The Go `rev-244`
> branch does a mechanical rename/restructure pass *first* — realigning to the
> Java/TS-244 vocabulary (`ClientEntity`, `Sprite`, `dash3d/Model`, flattened
> `dash3d` packages, monolith split into `jagex2/client/Client.java`) — and only
> *then* applies the 225→244 game-logic delta on top. The Go↔Java mapping stays
> 1:1 for this and later revisions. See `PORTING-LESSONS.md` §2 "When deob
> lineages diverge".

## rev-245.2 — Go branch `rev-245.2`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `245.2` | `176a85f7b423111c878a476e1ead048745e377c0` |
| Client-TS | secondary translation cross-check + reference for browser/wasm features (dev mode, IndexedDB, Web Audio) | https://github.com/LostCityRS/Client-TS | `245.2` | `01e41f2b63a0fefead7a10ce08e0ed568a22b965` |
| Engine-TS | engine reference (TypeScript) + smoke-test server | https://github.com/LostCityRS/Engine-TS | `245.2` | `3838c452bf2ebacd77ca727202a022276589590e` |
| Content | game content reference | https://github.com/LostCityRS/Content | `245.2` | `17f3561e3f0de2eef5f34ff7f053e55d50664f07` |

(Commits captured 2026-06-04. Go branch `rev-245.2` is cut from `rev-244`.
`clientversion = 245`; the branch is named `245.2` upstream and the Go branch
matches it. As with rev-244, the Client-Java working tree sits on a
`245.2-GOSCAPE` branch that may accumulate local edits — **always read
references via `git show 176a85f:…`**, never the working tree.)

**Re-pinned 2027-01-02**: Client-TS `bd29ce01` → `01e41f2b`. Two corner cases of
OnDemand, the volume of sounds is set up before the first one, and a round of
clean-up brings its code in line with the later branches. Nothing to port: the Java has not moved,
and the Go follows it. Engine-TS `3c16994c` → `3838c452` and Content `cbcfe670` →
`17f3561e`: the game files that a client is sent are byte for byte those the
recorded values of the tests were made over.

> **Lineage note — same convention, fresh deob with a cleanup pass.** The
> `245.2` branch is a *new* 13-commit deob (`feat: Initial deob`…) with **no
> shared git history** with `244`, but it **adopts the same naming convention**
> (`ClientEntity`, `primarySeqId`, same `jagex2/` layout; 72 vs 73 files) — so
> no rename/restructure pass is needed this time. The raw
> `git diff -M20% -w 01f16088..176a85f` is still ~27 000 +/- lines, dominated
> by: reassigned `@ObfuscatedName` keys (~2 600 lines), **`Client.java` method
> reordering** (`chore: Reordered Client class methods` — defeats raw line
> diffing; pair methods by name), local/param renames and *reorders*
> (`var5`→`dx`; `move(boolean teleport, int, int)`→`move(int x, int z, boolean
> jump)`), and blank-line reflow. Real deltas confirmed inside the churn:
> `postanim_mode`→`postanim_move`, "New frame logic", packet identification,
> `clientversion = 245`.
>
> **signlink reshape:** `jagex2/client/sign/SignLink.java` (477 ln) +
> `MidiPlayer.java` → single top-level `sign/signlink.java` (308 ln, the
> authentic original package name). The 244 deob's wrapper-side audio-consumer
> reconstruction (audioLoop/MidiPlayer) is **absent** in 245.2, and
> `midivol/wavevol` lost their `= 96` initializers — the Go consumer
> (`audio/audioloop.go`, WS5) becomes a documented Go-side seam to reconcile
> against the new publisher shape, not a line-port target.
>
> **Naming policy (user decision 2026-06-04): adopt-in-touched-methods.**
> Methods rewritten for the 245.2 delta adopt the new local/param names (with
> `// Java:` refs); untouched methods keep their current names. The Go↔Java
> mapping converges as the delta lands, without a churn-only rename sweep.

## rev-254 — Go branch `rev-254`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `254` | `2e629784c3dcb671ee3aab134f9cb91d614d8094` |
| Client-TS | secondary translation cross-check + reference for browser/wasm features (dev mode, IndexedDB, Web Audio) | https://github.com/LostCityRS/Client-TS | `254` | `df9d47f3e31448113dd621d42ac5a3ce56643749` |
| Engine-TS | engine reference (TypeScript) + smoke-test server | https://github.com/LostCityRS/Engine-TS | `254` | `078a6c8b622206e146fca1f1dcfac899e8b147b6` |
| Content | game content reference | https://github.com/LostCityRS/Content | `254` | `abeed6f953c486d489067dc3ba3e31f1ab27cb45` |

(Commits captured 2026-06-04; Engine-TS pin advanced 2026-06-10 — a
fast-forward of branch `254` from `43e02957f355` to `2e3bcf439220`, with
`254 ≡ 254-GOSCAPE` re-verified at the new pin; the 2026-06-05 host smoke
test ran against the prior pin. Go branch `rev-254` is cut from `rev-245.2`
@ `05a7659`. All four local repos sit on `254-GOSCAPE` working branches —
verified `254 ≡ 254-GOSCAPE` at capture time, but **always read references
via `git show 2e62978:…`**, never the working tree.)

**Re-pinned 2027-01-02**: Client-TS `d340fc25` → `df9d47f3`. Two corner cases of
OnDemand, the volume of sounds is set up before the first one, and a round of
clean-up brings its code in line with the later branches. Nothing to port: the Java has not moved,
and the Go follows it. Engine-TS `2e3bcf43` → `078a6c8b` and Content `caee3f2e` →
`abeed6f9`: the game files that a client is sent are byte for byte those the
recorded values of the tests were made over.

> **Lineage note — fresh deob, webclient-research names, argN regression.**
> `254` shares no git history with `245.2`. Same `jagex2/` layout, but with
> **class-level renames** incl. a chained name-reuse trap (obf-key verified):
> `World`→`ClientBuild` (obf `c`) and `World3D`→`World` (obf `s`) — "254
> `World`" ≠ "245.2 `World`"; plus `Component`→`IfType`, `Jagfile`→`JagFile`,
> `io/Protocol`→`client/Protocol`. Many locals/params REGRESSED to `argN`.
> `@ObfuscatedName` keys are reassigned at member level AND can rotate at
> class level (three 254 keys re-bind to different classes: `oc`/`pc`/`qc`) —
> pair classes by key+name agreement with structural adjudication, never by
> key alone or name alone. New surface: `config/VarBitType`, `client/Stats`.
> Full opcode renumbering expected across the 9-revision gap. See
> `RENAME-MAP.md` and `PORT-DESIGN-254.md` on `rev-254`.
>
> **Naming policy (user decision 2026-06-04): hybrid.** Go adopts 254
> class/file-level names via an up-front mechanical rename pass; where 254
> regressed locals/params to `argN`, Go keeps existing descriptive names
> (annotated `// Java: argN`); adopt 254 local names where equal-or-better.

## rev-274 — Go branch `rev-274`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `274` | `32f30626156783de9f142306eb73a2243909dacf` |
| Client-TS | secondary translation cross-check + reference for browser/wasm features (dev mode, IndexedDB, Web Audio) | https://github.com/LostCityRS/Client-TS | `274` | `f48e48d492f298f04e62b3234b62f5af48f35a2d` |
| Engine-TS | engine reference (TypeScript) + smoke-test server | https://github.com/LostCityRS/Engine-TS | `274` | `23a77b952bcb174c50ece08bdbbb834f1555e467` |
| Content | game content reference | https://github.com/LostCityRS/Content | `274` | `3df1439d3b7e5097b6c6ae793a76b9411af5c155` |

(Commits captured 2026-06-05. Go branch `rev-274` is cut from `rev-254` @
`a94d3fc`. All four local repos sit on `274-GOSCAPE` working branches —
verified `274 ≡ 274-GOSCAPE` (0/0 ahead-behind) at capture time, but
**always read references via `git show 32f3062:…`**, never the working
tree. Client-Java `274` has been quiet since 2026-03-20.)

**Re-pinned 2027-01-02**: Client-TS `b6789426` → `f48e48d4`: fixes of the map
viewer, of its stream and of OnDemand in the browser, a round of clean-up, and the
head of the creature in the chat box for a player who was turned into one. The Java
has that from 289 on and not in 274, so neither has the Go. Nothing to port: the
Java has not moved, and the Go follows it. Engine-TS `4c0d036f` → `23a77b95` and
Content `85d62c8b` → `3df1439d`: the game files that a client is sent are byte for
byte those the recorded values of the tests were made over.

> **Lineage note — fresh deob, disjoint history (third occurrence).** `274`
> shares no git history with `254` ("Regenerated deob" in its log); the raw
> tree diff is ~20.2k(+)/20.4k(−) lines across 83 files, dominated by churn.
> Same `jagex2/` layout; path-level candidates (obf-key verification in
> `RENAME-MAP-274.md` on `rev-274`): renames `Wave→JagFX`,
> `VertexNormal→PointNormal`, `Stats→Skill`, `SpotAnimType→SpotType`,
> `VarBitType→VarbitType`, `DoublyLinkable→Linkable2`,
> `DoublyLinkList→LinkList2`, package `wordenc→wordfilter`; moves
> `ClientBuild` `dash3d→client` and `Protocol` `client→io` (**a revert of
> 254's move** — deltas are not monotonic). New: `sound/Filter.java` (synth
> IIR filter). Removed: `client/InputTracking.java` (0 refs in 274
> `Client.java`). `Client.java` shrank 350,364→323,443 bytes across the
> 20-revision gap; full wire-opcode renumbering expected. See
> `PORT-DESIGN-274.md` on `rev-274`.
>
> **Naming policy (user decision 2026-06-05): hybrid, same as 254.** Go
> adopts 274 class/file-level names via an up-front mechanical rename pass;
> where 274 keeps `argN` locals (~886 in `Client.java`, unchanged from
> 254), Go keeps existing descriptive names (annotated `// Java: argN`);
> adopt 274 local names where equal-or-better.

## rev-289 — Go branch `rev-289`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `289` | `6834c7255f559db5f1702b8b0e5e7286a7d61244` |
| Client-TS | secondary translation cross-check, and the source of the icon references (`tools/iconref`) | https://github.com/LostCityRS/Client-TS | `289` | `bd14371aa9cf14050499382cf636a3a7f38a5ad7` |
| Engine-TS | engine reference (TypeScript); the cache the tests run over is the one it packs | https://github.com/LostCityRS/Engine-TS | `289` | `5ff1ee8e5cdee80c5ddd21a0a28a8b75e214bec4` |
| Content | game content reference | https://github.com/LostCityRS/Content | `289` | `8b055829b5e3c4356e35a8f50fed11d921595c8a` |

(Commits captured 2026-12-25. Go branch `rev-289` is cut from `rev-274` @
`5d7750a`.)

**Re-pinned 2027-01-02**: Client-TS `5368ee96` → `bd14371a`, which only changes its
workflows. Nothing to port: the Java has not moved, and the Go follows it. Engine-TS
`d27dc320` → `5ff1ee8e` and Content `a922d422` → `8b055829`: the game files that a
client is sent are byte for byte those the recorded values of the tests were made
over.

> **Lineage note — a first deob, disjoint history (fourth occurrence), but the
> TypeScript diff is a work list.** Client-Java `289` is one commit, "Initial
> (dirty) deob": it has 274's class names and layout, but parameters are in
> another order, many fields and methods are only numbered (`field415`,
> `method97`), and constants a caller used to pass are folded into the callee.
> Its diff against `274` (~19.6k(+)/18.6k(−) lines) is noise. Client-TS `289`
> continues Client-TS `274`, so `git -C Client-TS diff b6789426..5368ee96 -- src`
> (54 files) says where to look; each place was then read in the Java.
>
> **What not to take from the 289 Java** — two things are the deobfuscation's:
> `LruCache` takes one folded capacity (50000) instead of the constructor's, and
> `ClientLocAnim.getTempModel` reads a frame of the animation it has just set to
> null. The Go keeps 274's behaviour in both, as Client-TS `289` does.
>
> **How it was checked:** the `tools/javaref` harnesses run against the 289
> classes, and `tools/iconref` against Client-TS `289`. See `PORTING.md` §8.

## rev-291 — Go branch `rev-291`

| Repo | Role | URL | Branch | Pinned commit |
|---|---|---|---|---|
| Client-Java | **primary** — authoritative translation source; every Go change maps to a Java function | https://github.com/LostCityRS/Client-Java | `291` | `5f3450abc438eecf1f6ad4ffb1afbf20ce07365f` |
| Client-TS | secondary translation cross-check, and the source of the icon references (`tools/iconref`) | https://github.com/LostCityRS/Client-TS | `291` | `a5bee475d4be4abd4b87397e03436321ebb9ea6b` |
| Engine-TS | engine reference (TypeScript); the cache the tests run over is the one it packs | https://github.com/LostCityRS/Engine-TS | `291` | `e7dcb1f921b414898e3c5bc790c9df349e26c643` |
| Content | game content reference | https://github.com/LostCityRS/Content | `291` | `0547baf42f3472d56c13c777847a35158ed2e019` |

(Commits captured 2026-12-29. Go branch `rev-291` is cut from `rev-289` @
`0c3283d`.)

**Re-pinned 2027-01-02**: Client-TS `635441bd` → `a5bee475`, which only changes its
workflows. Nothing to port: the Java has not moved, and the Go follows it. Engine-TS
`4da090de` → `e7dcb1f9` and Content `53addb86` → `0547baf4`: the game files that a
client is sent are byte for byte those the recorded values of the tests were made
over.

> **Lineage note — a cleaned-up deob, disjoint history (fifth occurrence).**
> Client-Java `291` is one commit. Its fields and methods have names again,
> parameters that did nothing are gone, and constants that 289 had folded into the
> callee are arguments again, so its diff against `289` (~22.5k(+)/20.2k(−) lines)
> is noise. The `@ObfuscatedName` of a class, field or method is the same in both
> and says what became of it. Client-TS `291` continues Client-TS `289` in two
> commits, so `git -C Client-TS diff 5368ee96..635441bd -- src` (6 files) says
> where to look; each place was then read in the Java.
>
> **What not to take from the 291 Java:** `ClientLocAnim.getTempModel` still reads
> a frame of the animation it has just set to null (see 289). The names of
> `Ground`'s minimap underlay and overlay are the wrong way round.
>
> **No packet changed**: numbers and sizes are those of 289 on both sides.
>
> **How it was checked:** see `PORTING.md` §8.

## Future revisions

When porting revision *N*:

1. Add a `## rev-N` section below recording the reference commits used.
2. Branch the Go code `rev-N` from `rev-225` (or the nearest prior revision).
3. Diff the primary reference across the gap —
   `git -C Client-Java diff cc3781de..<rev-N commit>` — and apply the
   corresponding Go deltas on the `rev-N` branch, so the Go branch diff mirrors
   the Java revision diff.
