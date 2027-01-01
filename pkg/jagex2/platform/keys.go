package platform

// isCommand says whether a character came of a key that was pressed to do
// something and not to be typed: a letter with Ctrl, for which Java has a control
// character (and the game nothing), or anything with the Command key. Ctrl and
// Alt together are AltGr, with which some keyboards type.
func isCommand(r rune, mods Mod) bool {
	if mods.Has(ModSuper) {
		return true
	}
	letter := r >= 'A' && r <= ']' || r == '_' || r >= 'a' && r <= 'z'
	return letter && mods.Has(ModCtrl) && !mods.Has(ModAlt)
}
