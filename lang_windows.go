package main

// systemLithuanian: is Windows itself in Lithuanian? (LANG_LITHUANIAN = 0x27)
func systemLithuanian() bool {
	r, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call()
	return r&0x3ff == 0x27
}
