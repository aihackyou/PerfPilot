//go:build windows

package main

import "unsafe"

// Responsive layout for the main and summary windows.
//
// All positions are in logical units (96 DPI) and converted with px(). The main
// window can be resized and maximized: the right-hand panels and the bottom
// area stretch with the width, the log grows with the height, and when the
// window is shorter than its content a vertical scrollbar appears.

var (
	pMoveWindow         = user32.NewProc("MoveWindow")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pSetScrollInfo      = user32.NewProc("SetScrollInfo")
	pGetScrollInfo      = user32.NewProc("GetScrollInfo")
	pSystemParamsInfo   = user32.NewProc("SystemParametersInfoW")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	hTitleLbl           uintptr
	hGrpDetails         uintptr
	hGrpScope           uintptr
	scrollY             int // current vertical scroll offset in pixels
	inLayout            bool
	hSumTitle, hSumHead uintptr
	hSumOpen, hSumClose uintptr
)

const (
	wsThickFrame   = 0x00040000
	wsMaximizeBox  = 0x00010000
	wmSize         = 0x0005
	wmGetMinMax    = 0x0024
	wmVScroll      = 0x0115
	wmMouseWheel   = 0x020A
	sbVert         = 1
	sifAll         = 0x17
	designW        = 720 // logical client width the layout is designed for
	minLayoutW     = 696 // narrowest layout (leaves room for the scrollbar)
	minLogH        = 90  // smallest log height before the window starts to scroll
	contentNoLog   = 476 // logical height of everything below the header, above the log
	minClientH     = 380 // smallest window client height allowed (content scrolls)
	mainStyle      = wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsThickFrame
	sumStyle       = wsOverlapped | wsCaption | wsSysMenu | wsMaximizeBox | wsThickFrame
	sumDesignW     = 700
	sumDesignH     = 540
	minSumW        = 480
	minSumH        = 320
	swpNoZOrder    = 0x0004
	swpNoActivate  = 0x0010
	spiGetWorkArea = 0x0030
)

type scrollInfo struct {
	cbSize, fMask   uint32
	nMin, nMax      int32
	nPage           uint32
	nPos, nTrackPos int32
}

type minMaxInfo struct {
	reserved, maxSize, maxPos, minTrack, maxTrack point
}

func px(v int) int { return v * dpi / 96 }
func lg(p int) int { return p * 96 / dpi }

func clientSize(h uintptr) (int, int) {
	var r rect
	pGetClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return int(r.right - r.left), int(r.bottom - r.top)
}

func move(h uintptr, x, y, w, hh int) {
	if h == 0 {
		return
	}
	pMoveWindow.Call(h, uintptr(px(x)), uintptr(px(y)-scrollY), uintptr(px(max(w, 0))), uintptr(px(max(hh, 0))), 1)
}

// workArea returns the usable desktop area (screen minus taskbar) in pixels.
func workArea() rect {
	var r rect
	if ok, _, _ := pSystemParamsInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0); ok == 0 {
		sw, _, _ := pGetSystemMetrics.Call(0)
		sh, _, _ := pGetSystemMetrics.Call(1)
		r = rect{0, 0, int32(sw), int32(sh)}
	}
	return r
}

// fitToScreen returns a window rectangle for the wanted client size that fits
// inside the work area and is centred on it.
func fitToScreen(clientW, clientH int, style, exStyle uintptr) (x, y, w, h int) {
	r := rect{0, 0, int32(px(clientW)), int32(px(clientH))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, exStyle)
	w, h = int(r.right-r.left), int(r.bottom-r.top)
	wa := workArea()
	waW, waH := int(wa.right-wa.left), int(wa.bottom-wa.top)
	w, h = min(w, waW), min(h, waH)
	x = int(wa.left) + (waW-w)/2
	y = int(wa.top) + (waH-h)/2
	return
}

// minTrack converts a minimum client size to a minimum window size, never larger than the screen.
func minTrack(clientW, clientH int, style, exStyle uintptr) point {
	r := rect{0, 0, int32(px(clientW)), int32(px(clientH))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, exStyle)
	wa := workArea()
	return point{min(r.right-r.left, wa.right-wa.left), min(r.bottom-r.top, wa.bottom-wa.top)}
}

// layoutMain positions every control for the current client size.
func layoutMain() {
	if mainWnd == 0 || inLayout {
		return
	}
	inLayout = true
	defer func() { inLayout = false }()

	cwPx, chPx := clientSize(mainWnd)
	if cwPx == 0 || chPx == 0 { // minimized
		return
	}
	W := max(lg(cwPx), minLayoutW) // narrower than this (tiny screens): content is clipped
	H := lg(chPx)

	// Log takes the leftover height; below minLogH the whole content scrolls.
	logH := H - headerH - contentNoLog - 14
	if logH < minLogH {
		logH = minLogH
	}
	totalPx := px(headerH + contentNoLog + logH + 14)

	// Scrollbar
	si := scrollInfo{fMask: sifAll, nMin: 0, nMax: int32(totalPx - 1), nPage: uint32(chPx)}
	si.cbSize = uint32(unsafe.Sizeof(si))
	maxScroll := max(totalPx-chPx, 0)
	scrollY = min(max(scrollY, 0), maxScroll)
	si.nPos = int32(scrollY)
	pSetScrollInfo.Call(mainWnd, sbVert, uintptr(unsafe.Pointer(&si)), 1)

	// Re-read the client width: showing/hiding the scrollbar changes it.
	cwPx, _ = clientSize(mainWnd)
	W = max(lg(cwPx), minLayoutW)

	o := headerH // everything below the header is offset by its height
	rightX := 362
	rightW := W - 16 - rightX
	inner := rightW - 28

	move(hTitleLbl, 16, o+12, 330, 22)
	for i, h := range tweakBoxes {
		move(h, 20, o+40+i*22, 330, 20)
	}
	move(hGrpDetails, rightX, o+34, rightW, 178)
	move(hDetailTitle, 376, o+56, inner, 20)
	move(hDetail, 376, o+78, inner, 98)
	move(hDetailWarn, 376, o+177, inner, 32)
	move(hGrpScope, rightX, o+220, rightW, 74)
	move(hScopeMe, 376, o+242, inner, 22)
	move(hScopeAll, 376, o+266, inner, 22)
	move(hRestPt, 364, o+304, rightW-2, 22)

	move(hBtnRec, 16, o+364, 150, 30)
	move(hBtnNone, 174, o+364, 110, 30)
	move(hBtnRepair, 292, o+364, 120, 30)
	move(hBtnUndo, W-16-132-8-120, o+364, 120, 30)
	move(hBtnApply, W-16-132, o+364, 132, 30)

	move(hStatus, 16, o+406, W-32, 20)
	move(hProgress, 16, o+428, W-32, 18)
	move(hTime, 16, o+450, W-32, 20)
	move(hLog, 16, o+476, W-32, logH)

	pInvalidateRect.Call(mainWnd, 0, 1)
}

// scrollMain handles scrollbar and mouse-wheel scrolling of the main window.
func scrollMain(msg uint32, wParam uintptr) {
	si := scrollInfo{fMask: sifAll}
	si.cbSize = uint32(unsafe.Sizeof(si))
	pGetScrollInfo.Call(mainWnd, sbVert, uintptr(unsafe.Pointer(&si)))
	pos := int(si.nPos)
	line := px(40)
	if msg == wmMouseWheel {
		delta := int(int16((wParam >> 16) & 0xFFFF))
		pos -= delta * line / 120
	} else {
		switch wParam & 0xFFFF {
		case 0: // SB_LINEUP
			pos -= line
		case 1: // SB_LINEDOWN
			pos += line
		case 2: // SB_PAGEUP
			pos -= int(si.nPage)
		case 3: // SB_PAGEDOWN
			pos += int(si.nPage)
		case 4, 5: // SB_THUMBPOSITION, SB_THUMBTRACK
			pos = int(si.nTrackPos)
		case 6:
			pos = 0
		case 7:
			pos = int(si.nMax)
		}
	}
	maxPos := int(si.nMax) - int(si.nPage) + 1
	pos = min(max(pos, 0), max(maxPos, 0))
	if pos != scrollY {
		scrollY = pos
		layoutMain()
	}
}

// layoutSummary sizes the summary window controls to its client area.
func layoutSummary() {
	if hSumWnd == 0 {
		return
	}
	cw, ch := clientSize(hSumWnd)
	W, H := lg(cw), lg(ch)
	mv := func(h uintptr, x, y, w, hh int) {
		pMoveWindow.Call(h, uintptr(px(x)), uintptr(px(y)), uintptr(px(max(w, 0))), uintptr(px(max(hh, 0))), 1)
	}
	mv(hSumTitle, 16, 12, W-32, 20)
	mv(hSumHead, 16, 34, W-32, 20)
	mv(hSumEdit, 16, 60, W-32, H-60-60)
	mv(hSumOpen, 16, H-46, 160, 30)
	mv(hSumClose, W-16-120, H-46, 120, 30)
	pInvalidateRect.Call(hSumWnd, 0, 1)
}

var pRtlMoveMemory = kernel32.NewProc("RtlMoveMemory")

// setMinTrack writes ptMinTrackSize into the MINMAXINFO passed with WM_GETMINMAXINFO.
func setMinTrack(lParam uintptr, p point) {
	pRtlMoveMemory.Call(lParam+unsafe.Offsetof(minMaxInfo{}.minTrack), uintptr(unsafe.Pointer(&p)), unsafe.Sizeof(p))
}
