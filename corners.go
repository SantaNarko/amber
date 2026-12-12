package main

// cornerAt tells which corner of the screen (left, top, right, bottom) the point is in:
// "tl", "tr", "bl", "br" or "". A corner is the last 3 pixels on both edges.
func cornerAt(x, y, left, top, right, bottom int32) string {
	const n = 3
	l, r := x <= left+n-1, x >= right-n
	t, b := y <= top+n-1, y >= bottom-n
	switch {
	case t && l:
		return "tl"
	case t && r:
		return "tr"
	case b && l:
		return "bl"
	case b && r:
		return "br"
	}
	return ""
}

// wallForHour picks the Amber wallpaper for the time of day:
// morning fog, the Baltic sea by day, amber at sunset, night after dark.
func wallForHour(h int) string {
	switch {
	case h >= 5 && h < 9:
		return "rukas"
	case h >= 9 && h < 17:
		return "baltija"
	case h >= 17 && h < 21:
		return "gintaras"
	}
	return "naktis"
}
