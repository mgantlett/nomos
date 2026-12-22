package interproc

import (
	"regexp"
	"strings"
)

var (
	polyLockEnterRe = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_\.]*)\.(?:lock|Lock|RLock|acquire)\s*\(|\b(?:synchronized|lock)\s*\(\s*([A-Za-z_][A-Za-z0-9_\.]+)\s*\)|\bwith\s+([A-Za-z_][A-Za-z0-9_\.]*lock[A-Za-z0-9_\.]*)\s*:`)
	polyLockExitRe  = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_\.]*)\.(?:unlock|Unlock|RUnlock|release)\s*\(`)
	rustLetGuardRe  = regexp.MustCompile(`(?:^\s*|[{;]\s*|\b(?:if|while)\s+)let\s+(?:Ok\s*\(\s*)?(?:mut\s+)?([A-Za-z_][A-Za-z0-9_]*)\b`)
	rustDropGuardRe = regexp.MustCompile(`\bdrop\s*\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)`)
)

type polyHeldLock struct {
	name   string
	guard  string
	floor  int
	scoped bool
}

func updatePolyLocks(
	fn *FuncNode,
	lang string,
	lineNum int,
	line string,
	braceDepth, delta int,
	held []polyHeldLock,
) ([]polyHeldLock, string, int) {
	if lang == "rust" && strings.Contains(line, "drop(") {
		if m := rustDropGuardRe.FindStringSubmatch(line); len(m) > 1 {
			held = removePolyLockByGuard(held, m[1])
		}
	}
	held, tempLock, tempStart := recordPolyLockAcquire(
		fn,
		lang,
		lineNum,
		line,
		braceDepth,
		delta,
		held,
	)
	if lang != "rust" && strings.IndexByte(line, '(') >= 0 && hasPolyUnlockHint(line) {
		if m := polyLockExitRe.FindStringSubmatch(line); len(m) > 1 {
			held = removePolyLockName(held, m[1])
		}
	}
	return held, tempLock, tempStart
}

func hasPolyLockHint(line string) bool {
	if strings.Contains(line, "lock") || strings.Contains(line, "Lock") {
		return true
	}
	return strings.Contains(line, "acquire") || strings.Contains(line, "synchronized")
}

func hasPolyUnlockHint(line string) bool {
	return strings.Contains(line, "unlock") || strings.Contains(line, "Unlock") || strings.Contains(line, "release")
}

func recordPolyLockAcquire(
	fn *FuncNode,
	lang string,
	lineNum int,
	line string,
	braceDepth, delta int,
	held []polyHeldLock,
) ([]polyHeldLock, string, int) {
	if !hasPolyLockHint(line) {
		return held, "", -1
	}
	loc := polyLockEnterRe.FindStringSubmatchIndex(line)
	if len(loc) <= 7 {
		return held, "", -1
	}
	lk := firstNonEmptySubmatch(line, loc)
	for _, h := range held {
		if h.name != lk {
			fn.LockEdges = append(fn.LockEdges, LockEdge{
				Line:   lineNum,
				Held:   h.name,
				Target: lk,
			})
		}
	}
	fn.DirectLocks = appendUniqueLock(fn.DirectLocks, lk)
	if lang != "rust" {
		return appendUniquePolyLock(held, polyHeldLock{name: lk}), "", -1
	}
	if guard, floor, ok := rustGuardScope(line, braceDepth, delta); ok {
		entry := polyHeldLock{
			name:   lk,
			guard:  guard,
			floor:  floor,
			scoped: true,
		}
		return appendUniquePolyLock(held, entry), "", -1
	}
	return held, lk, loc[0]
}

func rustGuardScope(line string, braceDepth, delta int) (string, int, bool) {
	m := rustLetGuardRe.FindStringSubmatchIndex(line)
	if len(m) < 4 {
		return "", 0, false
	}
	letIdx := m[0]
	depthAtLet := braceDepth + countLineBraceDelta(line[:letIdx])
	depthAtEnd := braceDepth + delta
	prefix := strings.TrimSpace(line[letIdx:m[1]])
	isCondLet := strings.HasPrefix(prefix, "if ") || strings.HasPrefix(prefix, "while ")
	if (isCondLet && depthAtEnd > depthAtLet) || (!isCondLet && depthAtEnd >= depthAtLet) {
		return line[m[2]:m[3]], depthAtEnd, true
	}
	return "", 0, false
}

func firstNonEmptySubmatch(line string, loc []int) string {
	for i := 2; i+1 < len(loc); i += 2 {
		if loc[i] >= 0 && loc[i+1] >= loc[i] {
			return line[loc[i]:loc[i+1]]
		}
	}
	return ""
}

func heldLockNames(held []polyHeldLock) []string {
	names := make([]string, len(held))
	for i, h := range held {
		names[i] = h.name
	}
	return names
}

func appendUniquePolyLock(held []polyHeldLock, entry polyHeldLock) []polyHeldLock {
	for _, h := range held {
		if h.name == entry.name {
			return held
		}
	}
	return append(held, entry)
}

func removePolyLockName(held []polyHeldLock, name string) []polyHeldLock {
	for i, h := range held {
		if h.name == name {
			return append(held[:i], held[i+1:]...)
		}
	}
	return held
}

func removePolyLockByGuard(held []polyHeldLock, guard string) []polyHeldLock {
	out := held[:0]
	for _, h := range held {
		if h.guard == "" || h.guard != guard {
			out = append(out, h)
		}
	}
	return out
}

func popRustExpiredLocks(held []polyHeldLock, braceDepth int) []polyHeldLock {
	out := held[:0]
	for _, h := range held {
		if !h.scoped || braceDepth >= h.floor {
			out = append(out, h)
		}
	}
	return out
}

type polyCallScanInput struct {
	fn          *FuncNode
	lineNum     int
	line        string
	inLoop      bool
	isEventPump bool
	held        []polyHeldLock
	tempLock    string
	tempStart   int
}

func recordPolyLineCalls(in polyCallScanInput) {
	if strings.IndexByte(in.line, '(') < 0 {
		return
	}
	inFanOut := polyFanOutRe.MatchString(in.line)
	inPoll := in.isEventPump || polyPollLoopRe.MatchString(in.line)
	baseHeld := heldLockNames(in.held)
	for _, cm := range polyCallExprRe.FindAllStringSubmatchIndex(in.line, -1) {
		callee := in.line[cm[4]:cm[5]]
		if callSkipTokens[callee] || callee == in.fn.Name {
			continue
		}
		qual := ""
		if cm[2] >= 0 {
			qual = in.line[cm[2]:cm[3]]
		}
		callHeld := baseHeld
		if in.tempLock != "" && in.tempStart >= 0 && cm[0] >= in.tempStart {
			callHeld = appendUniqueLock(append([]string(nil), baseHeld...), in.tempLock)
		} else if len(baseHeld) > 0 {
			callHeld = append([]string(nil), baseHeld...)
		}
		in.fn.Calls = append(in.fn.Calls, CallSite{
			Line:       in.lineNum,
			Callee:     callee,
			Qualifier:  qual,
			IsSelector: qual != "",
			InLoop:     in.inLoop,
			InFanOut:   inFanOut,
			InPollLoop: inPoll,
			HeldLocks:  callHeld,
		})
	}
}
