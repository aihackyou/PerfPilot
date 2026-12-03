//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// ---------------- Win32 bindings ----------------

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	pRegisterClassExW    = user32.NewProc("RegisterClassExW")
	pCreateWindowExW     = user32.NewProc("CreateWindowExW")
	pDefWindowProcW      = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessageW         = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessageW    = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW    = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSendMessageW        = user32.NewProc("SendMessageW")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pSetWindowTextW      = user32.NewProc("SetWindowTextW")
	pGetWindowTextLength = user32.NewProc("GetWindowTextLengthW")
	pEnableWindow        = user32.NewProc("EnableWindow")
	pShowWindow          = user32.NewProc("ShowWindow")
	pUpdateWindow        = user32.NewProc("UpdateWindow")
	pMessageBoxW         = user32.NewProc("MessageBoxW")
	pSetTimer            = user32.NewProc("SetTimer")
	pKillTimer           = user32.NewProc("KillTimer")
	pLoadCursorW         = user32.NewProc("LoadCursorW")
	pLoadIconW           = user32.NewProc("LoadIconW")
	pAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	pGetSysColorBrush    = user32.NewProc("GetSysColorBrush")
	pGetSysColor         = user32.NewProc("GetSysColor")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pSetFocus            = user32.NewProc("SetFocus")
	pLoadImageW          = user32.NewProc("LoadImageW")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pDrawTextW           = user32.NewProc("DrawTextW")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pCreateActCtxW    = kernel32.NewProc("CreateActCtxW")
	pActivateActCtx   = kernel32.NewProc("ActivateActCtx")

	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSetBkColor       = gdi32.NewProc("SetBkColor")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pCreateCompatDC   = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC         = gdi32.NewProc("DeleteDC")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pStretchBlt       = gdi32.NewProc("StretchBlt")
	pSetStretchBltMod = gdi32.NewProc("SetStretchBltMode")
	pSetBrushOrgEx    = gdi32.NewProc("SetBrushOrgEx")
	pSetBkMode        = gdi32.NewProc("SetBkMode")

	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
)

const (
	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsGroup        = 0x00020000
	wsVScroll      = 0x00200000
	wsExClientEdge = 0x00000200
	wsExCtrlParent = 0x00010000

	bsPushButton    = 0x0
	bsDefPushButton = 0x1
	bsAutoCheckbox  = 0x3
	bsGroupBox      = 0x7
	bsAutoRadio     = 0x9
	bsNotify        = 0x4000

	esMultiline  = 0x4
	esAutoVScrol = 0x40
	esReadOnly   = 0x800

	wmDestroy        = 0x0002
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmSetFont        = 0x0030
	wmCommand        = 0x0111
	wmTimer          = 0x0113
	wmCtlColorStatic = 0x0138
	wmApp            = 0x8000
	wmAppLog         = wmApp + 1
	wmAppDone        = wmApp + 2
	wmAppAskRestart  = wmApp + 3

	bmGetCheck    = 0x00F0
	bmSetCheck    = 0x00F1
	emSetSel      = 0x00B1
	emReplaceSel  = 0x00C2
	emSetLimit    = 0x00C5
	pbmSetRange32 = 0x0406
	pbmSetPos     = 0x0402
	pbmSetState   = 0x0410

	bnClicked  = 0
	bnSetFocus = 6

	mbOK          = 0x0
	mbYesNo       = 0x4
	mbIconWarning = 0x30
	mbIconInfo    = 0x40
	mbIconQuest   = 0x20
	mbDefButton2  = 0x100
	idYes         = 6

	colorWindow = 5
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ x, y int32 }

type msgT struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type rect struct{ left, top, right, bottom int32 }

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type actCtx struct {
	cbSize                 uint32
	dwFlags                uint32
	lpSource               *uint16
	wProcessorArchitecture uint16
	wLangId                uint16
	lpAssemblyDirectory    *uint16
	lpResourceName         *uint16
	lpApplicationName      *uint16
	hModule                uintptr
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}

func send(h uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(msg), w, l)
	return r
}

func setText(h uintptr, s string) { pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func enable(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pEnableWindow.Call(h, v)
}

func msgBox(owner uintptr, text, caption string, flags uintptr) uintptr {
	r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(caption))), flags)
	return r
}

func isChecked(h uintptr) bool { return send(h, bmGetCheck, 0, 0) == 1 }

func setChecked(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	send(h, bmSetCheck, v, 0)
}

// enableVisualStyles activates Common Controls v6 (modern themed controls)
// using a temporary manifest, since the exe carries no embedded manifest.
func enableVisualStyles() {
	const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <dependency><dependentAssembly>
    <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0"
      processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
  </dependentAssembly></dependency>
</assembly>`
	path := filepath.Join(os.TempDir(), "PerfPilot.manifest")
	if os.WriteFile(path, []byte(manifest), 0o644) != nil {
		return
	}
	ctx := actCtx{lpSource: u16(path)}
	ctx.cbSize = uint32(unsafe.Sizeof(ctx))
	h, _, _ := pCreateActCtxW.Call(uintptr(unsafe.Pointer(&ctx)))
	if h != 0 && h != ^uintptr(0) {
		var cookie uintptr
		pActivateActCtx.Call(h, uintptr(unsafe.Pointer(&cookie)))
	}
}

// ---------------- GUI state ----------------

const (
	idTweakBase  = 1000
	idScopeMe    = 2001
	idScopeAll   = 2002
	idRestorePt  = 2003
	idBtnRec     = 3001
	idBtnNone    = 3002
	idBtnUndo    = 3003
	idBtnApply   = 3004
	idBtnRepair  = 3005
	headerH      = 64 // logical height of the branded header
	bannerW      = 1440
	bannerH      = 128
	timerID      = 1
	progressSpan = 1000
)

var (
	hInst, mainWnd               uintptr
	fontUI, fontBold, fontMono   uintptr
	dpi                          = 96
	tweakBoxes                   []uintptr
	hScopeMe, hScopeAll, hRestPt uintptr
	hBtnRec, hBtnNone            uintptr
	hBtnUndo, hBtnApply          uintptr
	hBtnRepair, hBanner          uintptr
	appIcon, appIconSm           uintptr
	hDetailTitle, hDetail        uintptr
	hDetailWarn                  uintptr
	hStatus, hProgress, hTime    uintptr
	hLog                         uintptr
	busy                         bool
	lastJobKind                  int // 0 apply, 1 undo, 2 repair

	logMu      sync.Mutex
	logPending []string
)

func sc(v int) uintptr { return uintptr(v * dpi / 96) }

func mkFont(pt int, weight int, face string) uintptr {
	h, _, _ := pCreateFontW.Call(uintptr(-pt*dpi/72)&0xFFFFFFFF, 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(u16(face))))
	return h
}

func ctl(class, text string, style uintptr, exStyle uintptr, x, y, w, h int, id int, font uintptr) uintptr {
	return ctlIn(mainWnd, headerH, class, text, style, exStyle, x, y, w, h, id, font)
}

func ctlIn(parent uintptr, yOff int, class, text string, style uintptr, exStyle uintptr, x, y, w, h int, id int, font uintptr) uintptr {
	hw, _, _ := pCreateWindowExW.Call(exStyle,
		uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|style, sc(x), sc(y+yOff), sc(w), sc(h), parent, uintptr(id), hInst, 0)
	if font == 0 {
		font = fontUI
	}
	send(hw, wmSetFont, font, 1)
	return hw
}

func createControls() {
	hTitleLbl = ctl("STATIC", "Choose what to tune", 0, 0, 16, 12, 330, 22, 0, fontBold)
	for i, t := range tweaks {
		label := t.Name
		if t.Warning != "" {
			label += "  (!)"
		}
		style := uintptr(bsAutoCheckbox | bsNotify | wsTabStop)
		if i == 0 {
			style |= wsGroup
		}
		h := ctl("BUTTON", label, style, 0, 20, 40+i*22, 330, 20, idTweakBase+i, 0)
		setChecked(h, t.Recommended)
		tweakBoxes = append(tweakBoxes, h)
	}

	// Details panel
	hGrpDetails = ctl("BUTTON", "Details", bsGroupBox, 0, 362, 34, 342, 178, 0, 0)
	hDetailTitle = ctl("STATIC", "Click a tweak to see what it does.", 0, 0, 376, 56, 316, 20, 0, fontBold)
	hDetail = ctl("STATIC", "Tweaks marked (!) have side effects - read the warning before ticking them. Recommended tweaks are pre-selected.", 0, 0, 376, 78, 316, 98, 0, 0)
	hDetailWarn = ctl("STATIC", "", 0, 0, 376, 177, 316, 32, 0, 0)

	// Scope
	hGrpScope = ctl("BUTTON", "Apply per-user settings to", bsGroupBox, 0, 362, 220, 342, 74, 0, 0)
	user := os.Getenv("USERNAME")
	hScopeMe = ctl("BUTTON", "Current user only ("+user+")", bsAutoRadio|wsTabStop|wsGroup, 0, 376, 242, 316, 22, idScopeMe, 0)
	hScopeAll = ctl("BUTTON", "All users on this PC + new users", bsAutoRadio, 0, 376, 266, 316, 22, idScopeAll, 0)
	if allUsersScope {
		setChecked(hScopeAll, true)
	} else {
		setChecked(hScopeMe, true)
	}

	hRestPt = ctl("BUTTON", "Create a System Restore point first (recommended)", bsAutoCheckbox|wsTabStop|wsGroup, 0, 364, 304, 340, 22, idRestorePt, 0)
	setChecked(hRestPt, true)

	// Buttons
	hBtnRec = ctl("BUTTON", "Select recommended", bsPushButton|wsTabStop|wsGroup, 0, 16, 364, 150, 30, idBtnRec, 0)
	hBtnNone = ctl("BUTTON", "Select none", bsPushButton|wsTabStop, 0, 174, 364, 110, 30, idBtnNone, 0)
	hBtnRepair = ctl("BUTTON", "Repair network", bsPushButton|wsTabStop, 0, 292, 364, 120, 30, idBtnRepair, 0)
	hBtnUndo = ctl("BUTTON", "Undo selected", bsPushButton|wsTabStop, 0, 444, 364, 120, 30, idBtnUndo, 0)
	hBtnApply = ctl("BUTTON", "Apply selected", bsDefPushButton|wsTabStop, 0, 572, 364, 132, 30, idBtnApply, fontBold)

	// Progress
	hStatus = ctl("STATIC", "Ready.", 0, 0, 16, 406, 688, 20, 0, fontBold)
	hProgress = ctl("msctls_progress32", "", 0, 0, 16, 428, 688, 18, 0, 0)
	send(hProgress, pbmSetRange32, 0, progressSpan)
	hTime = ctl("STATIC", "", 0, 0, 16, 450, 688, 20, 0, 0)

	// Log
	hLog = ctl("EDIT", "", esMultiline|esAutoVScrol|esReadOnly|wsVScroll|wsTabStop, wsExClientEdge, 16, 476, 688, 132, 0, fontMono)
	send(hLog, emSetLimit, 0, 0)
	if logPath != "" {
		appendLog([]string{"Log file: " + logPath, ""})
	}
}

func showDetails(i int) {
	t := tweaks[i]
	tag := "Optional"
	if t.Recommended {
		tag = "Recommended"
	}
	setText(hDetailTitle, t.Name)
	setText(hDetail, tag+". "+t.Desc)
	if t.Warning != "" {
		setText(hDetailWarn, "Warning: "+t.Warning)
	} else {
		setText(hDetailWarn, "")
	}
}

func appendLog(lines []string) {
	text := strings.Join(lines, "\r\n") + "\r\n"
	n, _, _ := pGetWindowTextLength.Call(hLog)
	send(hLog, emSetSel, n, n)
	send(hLog, emReplaceSel, 0, uintptr(unsafe.Pointer(u16(text))))
}

func setBusy(b bool) {
	busy = b
	for _, h := range tweakBoxes {
		enable(h, !b)
	}
	for _, h := range []uintptr{hScopeMe, hScopeAll, hRestPt, hBtnRec, hBtnNone, hBtnRepair, hBtnUndo, hBtnApply} {
		enable(h, !b)
	}
}

func selected() []int {
	var s []int
	for i, h := range tweakBoxes {
		if isChecked(h) {
			s = append(s, i)
		}
	}
	return s
}

func startJob(undo bool) {
	idx := selected()
	if len(idx) == 0 {
		msgBox(mainWnd, "Tick at least one tweak first.", appName, mbOK|mbIconInfo)
		return
	}
	allUsersScope = isChecked(hScopeAll)
	restore := isChecked(hRestPt)

	var b strings.Builder
	verb := "Apply"
	if undo {
		verb = "Undo"
	}
	b.WriteString(verb + " these tweaks for " + scopeLabel() + "?\n\n")
	var warns []string
	for _, i := range idx {
		b.WriteString("  • " + tweaks[i].Name + "\n")
		if !undo && tweaks[i].Warning != "" {
			warns = append(warns, "  • "+tweaks[i].Name+": "+tweaks[i].Warning)
		}
	}
	if len(warns) > 0 {
		b.WriteString("\nPlease note:\n" + strings.Join(warns, "\n") + "\n")
	}
	steps := buildSteps(idx, undo, restore)
	chosen := map[int]bool{}
	for _, i := range idx {
		chosen[i] = true
	}
	jobNotChosen = nil
	for i, t := range tweaks {
		if !chosen[i] {
			jobNotChosen = append(jobNotChosen, t.Name)
		}
	}
	b.WriteString("\nEstimated time: " + fmtRemaining(secs(totalEst(steps))))
	if !undo && !restore {
		b.WriteString("\n\nNo restore point will be created.")
	}
	icon := uintptr(mbIconQuest)
	if len(warns) > 0 || (!undo && !restore) {
		icon = mbIconWarning
	}
	if msgBox(mainWnd, b.String(), appName+" - confirm", mbYesNo|icon|mbDefButton2) != idYes {
		return
	}

	kind := 0
	if undo {
		kind = 1
	}
	title := "Applying tweaks"
	if undo {
		title = "Undoing tweaks"
	}
	launch(kind, title, steps)
}

func launch(kind int, title string, steps []step) {
	setBusy(true)
	lastJobKind = kind
	send(hProgress, pbmSetState, 1 /*normal*/, 0)
	send(hProgress, pbmSetPos, 0, 0)
	setText(hStatus, "Starting...")
	setText(hTime, "")
	pSetTimer.Call(mainWnd, timerID, 400, 0)
	go func() {
		runSteps(title, steps)
		pPostMessageW.Call(mainWnd, wmAppDone, 0, 0)
	}()
}

func refreshProgress() {
	v := prog.snapshot()
	send(hProgress, pbmSetPos, uintptr(v.Fraction*progressSpan), 0)
	if !v.Running {
		return
	}
	setText(hStatus, v.StepText)
	pct := int(v.Fraction * 100)
	t := "  " + itoa(pct) + "% complete   •   elapsed " + fmtClock(v.Elapsed) + "   •   " + fmtRemaining(v.Remaining) + " remaining"
	if v.Overrun {
		t += "   (this step is taking longer than usual, please wait)"
	}
	setText(hTime, t)
}

func jobDone() {
	pKillTimer.Call(mainWnd, timerID)
	refreshProgress()
	v := prog.snapshot()
	setText(hStatus, "Finished.")
	setText(hTime, "  100% complete   •   took "+fmtDur(v.Elapsed))
	setBusy(false)
	what := "All selected tweaks were applied"
	switch lastJobKind {
	case 1:
		what = "The selected tweaks were undone"
	case 2:
		what = "Network repair finished"
	}
	lastWhat = what + " in " + fmtDur(v.Elapsed) + "."
	showSummary()
}

var (
	hSumWnd, hSumEdit uintptr
	sumClassReady     bool
	lastWhat          string
)

const (
	idSumOpen  = 4001
	idSumClose = 4002
)

func askRestart() {
	if msgBox(mainWnd, lastWhat+"\n\nSome changes only take effect after a restart.\nRestart the PC now?",
		appName+" - done", mbYesNo|mbIconInfo) == idYes {
		_ = run(false, "shutdown.exe", "/r", "/t", "10", "/c", appName+": restarting to apply changes")
		pDestroyWindow.Call(mainWnd)
	}
}

func sumProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idSumOpen:
			if lastSummaryAt != "" {
				_ = exec.Command("explorer.exe", "/select,"+lastSummaryAt).Start()
			}
		case idSumClose, 1 /*IDOK*/, 2 /*IDCANCEL*/ :
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmCtlColorStatic:
		col, _, _ := pGetSysColor.Call(colorWindow)
		pSetBkColor.Call(wParam, col)
		br, _, _ := pGetSysColorBrush.Call(colorWindow)
		return br
	case wmSize:
		layoutSummary()
		return 0
	case wmGetMinMax:
		setMinTrack(lParam, minTrack(minSumW, minSumH, sumStyle, wsExCtrlParent))
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		hSumWnd = 0
		enable(mainWnd, true)
		pSetForegroundWindow.Call(mainWnd)
		pPostMessageW.Call(mainWnd, wmAppAskRestart, 0, 0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

// showSummary opens the final report window (main window is disabled while open).
func showSummary() {
	cls := u16("PerfPilotSummary")
	if !sumClassReady {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		wc := wndClassEx{lpfnWndProc: syscall.NewCallback(sumProc), hInstance: hInst, hIcon: appIcon, hIconSm: appIconSm,
			hCursor: cursor, hbrBackground: colorWindow + 1, lpszClassName: cls}
		wc.cbSize = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		sumClassReady = true
	}
	style := uintptr(sumStyle)
	x, y, w, h := fitToScreen(sumDesignW, sumDesignH, style, wsExCtrlParent)
	hSumWnd, _, _ = pCreateWindowExW.Call(wsExCtrlParent, uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16(appName+" - summary of changes"))), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), mainWnd, 0, hInst, 0)
	hSumTitle = ctlIn(hSumWnd, 0, "STATIC", lastWhat, 0, 0, 16, 12, 668, 20, 0, fontBold)
	hSumHead = ctlIn(hSumWnd, 0, "STATIC", headline(), 0, 0, 16, 34, 668, 20, 0, fontUI)
	hSumEdit = ctlIn(hSumWnd, 0, "EDIT", "", esMultiline|esAutoVScrol|esReadOnly|wsVScroll|wsTabStop, wsExClientEdge, 16, 60, 668, 420, 0, fontMono)
	send(hSumEdit, emSetLimit, 0, 0)
	setText(hSumEdit, lastSummary)
	hSumOpen = ctlIn(hSumWnd, 0, "BUTTON", "Show summary file", bsPushButton|wsTabStop|wsGroup, 0, 16, 494, 160, 30, idSumOpen, 0)
	if lastSummaryAt == "" {
		enable(hSumOpen, false)
	}
	hSumClose = ctlIn(hSumWnd, 0, "BUTTON", "Close", bsDefPushButton|wsTabStop, 0, 564, 494, 120, 30, idSumClose, fontBold)
	cl := hSumClose
	layoutSummary()
	enable(mainWnd, false)
	pShowWindow.Call(hSumWnd, 1)
	pSetFocus.Call(cl)
}

func startRepair() {
	msg := "Repair network?\n\n" +
		"  \u2022 turns back on any network/Windows service that was disabled\n" +
		"  \u2022 enables disabled network adapters\n" +
		"  \u2022 clears the DNS cache and renews the IP address\n" +
		"  \u2022 resets the Winsock catalog\n\n" +
		"Static IP settings, Wi-Fi passwords and VPN profiles are kept.\nA restart is needed afterwards."
	if msgBox(mainWnd, msg, appName+" - repair network", mbYesNo|mbIconQuest|mbDefButton2) != idYes {
		return
	}
	jobNotChosen = nil
	launch(2, "Repairing network", []step{{"Repairing network services and settings", 20, repairNetwork, false}})
}

// paintHeader draws the branded header: logo banner plus developer / version text.
func paintHeader(hwnd uintptr) {
	var pst paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&pst)))
	cw, _ := clientSize(hwnd)
	W := max(lg(cw), minLayoutW)
	y0 := -scrollY
	if hBanner != 0 {
		mem, _, _ := pCreateCompatDC.Call(hdc)
		old, _, _ := pSelectObject.Call(mem, hBanner)
		pSetStretchBltMod.Call(hdc, 4 /*HALFTONE*/)
		pSetBrushOrgEx.Call(hdc, 0, 0, 0)
		// logo + wordmark (left part of the banner, without its bottom line)
		pStretchBlt.Call(hdc, 0, uintptr(y0), uintptr(px(260)), uintptr(px(62)), mem, 0, 0, 520, bannerH-4, 0x00CC0020 /*SRCCOPY*/)
		// accent line stretched across the full window width
		pStretchBlt.Call(hdc, 0, uintptr(y0+px(62)), uintptr(max(cw, px(W))), uintptr(px(headerH)-px(62)), mem, 0, bannerH-4, bannerW, 4, 0x00CC0020)
		pSelectObject.Call(mem, old)
		pDeleteDC.Call(mem)
	}
	pSetBkMode.Call(hdc, 1 /*TRANSPARENT*/)
	oldF, _, _ := pSelectObject.Call(hdc, fontUI)
	draw := func(text string, color uintptr, l, t, r, b int, flags uintptr) {
		pSetTextColor.Call(hdc, color)
		rc := rect{int32(px(l)), int32(px(t) + y0), int32(px(r)), int32(px(b) + y0)}
		pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(text))), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), flags)
	}
	const single = 0x20 /*DT_SINGLELINE*/ | 0x4 /*DT_VCENTER*/ | 0x800 /*DT_NOPREFIX*/
	draw("by "+developer, 0x00707070, 97, 37, 400, 55, single)
	draw("Windows 11 performance tuner", 0x00401A0E, W-340, 12, W-16, 30, single|0x2 /*DT_RIGHT*/)
	draw("Version "+version, 0x00808080, W-340, 32, W-16, 50, single|0x2)
	pSelectObject.Call(hdc, oldF)
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&pst)))
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		id := int(wParam & 0xFFFF)
		code := int((wParam >> 16) & 0xFFFF)
		switch {
		case id >= idTweakBase && id < idTweakBase+len(tweaks):
			if code == bnClicked || code == bnSetFocus {
				showDetails(id - idTweakBase)
			}
		case id == idBtnRec && code == bnClicked:
			for i, h := range tweakBoxes {
				setChecked(h, tweaks[i].Recommended)
			}
		case id == idBtnNone && code == bnClicked:
			for _, h := range tweakBoxes {
				setChecked(h, false)
			}
		case id == idBtnApply && code == bnClicked:
			startJob(false)
		case id == idBtnUndo && code == bnClicked:
			startJob(true)
		case id == idBtnRepair && code == bnClicked:
			startRepair()
		}
		return 0
	case wmPaint:
		paintHeader(hwnd)
		return 0
	case wmSize:
		layoutMain()
		return 0
	case wmGetMinMax:
		setMinTrack(lParam, minTrack(designW, minClientH, mainStyle, wsExCtrlParent))
		return 0
	case wmVScroll, wmMouseWheel:
		scrollMain(msg, wParam)
		return 0
	case wmTimer:
		refreshProgress()
		return 0
	case wmAppLog:
		logMu.Lock()
		lines := logPending
		logPending = nil
		logMu.Unlock()
		if len(lines) > 0 {
			appendLog(lines)
		}
		return 0
	case wmAppDone:
		jobDone()
		return 0
	case wmAppAskRestart:
		askRestart()
		return 0
	case wmCtlColorStatic:
		hdc := wParam
		col, _, _ := pGetSysColor.Call(colorWindow)
		pSetBkColor.Call(hdc, col)
		if lParam == hDetailWarn {
			pSetTextColor.Call(hdc, 0x000000B0) // dark red (BGR)
		}
		br, _, _ := pGetSysColorBrush.Call(colorWindow)
		return br
	case wmClose:
		if busy && msgBox(hwnd, "Tweaks are still being applied. Closing now can leave some changes half-done.\n\nClose anyway?",
			appName, mbYesNo|mbIconWarning|mbDefButton2) != idYes {
			return 0
		}
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func runGUI() {
	runtime.LockOSThread()
	pSetProcessDPIAware.Call()
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			dpi = int(d)
		}
	}
	enableVisualStyles()
	icc := [2]uint32{8, 0x20 | 0x4000} // ICC_PROGRESS_CLASS | ICC_STANDARD_CLASSES
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	hInst, _, _ = pGetModuleHandleW.Call(0)
	fontUI = mkFont(9, 400, "Segoe UI")
	fontBold = mkFont(9, 600, "Segoe UI")
	fontMono = mkFont(9, 400, "Consolas")

	className := u16("PerfPilotWnd")
	cursor, _, _ := pLoadCursorW.Call(0, 32512 /*IDC_ARROW*/)
	cxIcon, _, _ := pGetSystemMetrics.Call(11)  // SM_CXICON
	cxSmall, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	icon, _, _ := pLoadImageW.Call(hInst, 1, 1 /*IMAGE_ICON*/, cxIcon, cxIcon, 0)
	iconSm, _, _ := pLoadImageW.Call(hInst, 1, 1, cxSmall, cxSmall, 0)
	if icon == 0 {
		icon, _, _ = pLoadIconW.Call(0, 32512 /*IDI_APPLICATION*/)
		iconSm = icon
	}
	appIcon, appIconSm = icon, iconSm
	hBanner, _, _ = pLoadImageW.Call(hInst, 101, 0 /*IMAGE_BITMAP*/, 0, 0, 0x2000 /*LR_CREATEDIBSECTION*/)
	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hIcon:         icon,
		hIconSm:       iconSm,
		hCursor:       cursor,
		hbrBackground: colorWindow + 1,
		lpszClassName: className,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uintptr(mainStyle)
	x, y, w, h := fitToScreen(designW, headerH+622, style, wsExCtrlParent)

	mainWnd, _, _ = pCreateWindowExW.Call(wsExCtrlParent, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16(appName+" "+version+"  -  by "+developer))), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, hInst, 0)

	logSink = func(s string) {
		logMu.Lock()
		logPending = append(logPending, s)
		logMu.Unlock()
		pPostMessageW.Call(mainWnd, wmAppLog, 0, 0)
	}
	createControls()
	layoutMain()
	pShowWindow.Call(mainWnd, 1)
	pUpdateWindow.Call(mainWnd)
	pSetFocus.Call(hBtnApply)

	if b := windowsBuild(); b > 0 && b < 22000 {
		if msgBox(mainWnd, "This looks like Windows 10 (build "+itoa(b)+").\nThis tool is designed for Windows 11.\n\nContinue anyway?",
			appName, mbYesNo|mbIconWarning|mbDefButton2) != idYes {
			pDestroyWindow.Call(mainWnd)
		}
	}

	var m msgT
	for {
		ret, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		if hSumWnd != 0 {
			if r, _, _ := pIsDialogMessageW.Call(hSumWnd, uintptr(unsafe.Pointer(&m))); r != 0 {
				continue
			}
		}
		if r, _, _ := pIsDialogMessageW.Call(mainWnd, uintptr(unsafe.Pointer(&m))); r != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
