package interproc

import (
	"regexp"
	"strings"
)

var (
	polyFuncDeclRe           = regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?(?:pub(?:\([^)]*\))?\s+|public\s+|private\s+|protected\s+|static\s+|final\s+|override\s+|suspend\s+|virtual\s+)*(?:function\s+|def\s+|fn\s+|fun\s+)([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	polyMethodRe             = regexp.MustCompile(`^\s*(?:public|private|protected|internal|static|async|override|final)\s+[A-Za-z0-9_<>\[\]\?\.\s]+?\s+([A-Za-z_][A-Za-z0-9_]*)\s*\([^;]*\)\s*\{`)
	cFuncDeclRe              = regexp.MustCompile(`^\s*(?:static\s+|inline\s+|extern\s+|const\s+|unsigned\s+|signed\s+|struct\s+)*[A-Za-z_][A-Za-z0-9_:<>\*&\s]*?\s+\**([A-Za-z_][A-Za-z0-9_]*)\s*\([^;]*\)\s*\{`)
	polyCallExprRe           = regexp.MustCompile(`(?:([A-Za-z_][A-Za-z0-9_]*)\.)?([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	polyLoopLineRe           = regexp.MustCompile(`\b(?:for|while)\b|\.(?:forEach|map|filter|flatMap|reduce)\s*\(`)
	rustIterLoopRe           = regexp.MustCompile(`\b(?:for|while|loop)\b|\.(?:for_each|flat_map|filter_map)\s*\(`)
	rustExplicitLoopOrIterRe = regexp.MustCompile(`\b(?:for|while|loop)\b|(?:\.(?:iter|iter_mut|into_iter|chars|char_indices|bytes|lines|split\w*|rsplit\w*|drain|windows|chunks\w*|keys|values|chain|zip|enumerate|flat_map|filter_map|for_each)\s*\(|\.\.=?)`)
	polyFanOutRe             = regexp.MustCompile(`\b(?:Promise\.all|Promise\.allSettled|tokio::spawn|thread::spawn|asyncio\.gather|CompletableFuture\.runAsync|Task\.Run)\b`)
	polyPollLoopRe           = regexp.MustCompile(`\b(?:retry|retries|attempt|backoff|deadline|ticker|poll|sleep|timeout)\b`)
	sqlSinkRe                = regexp.MustCompile(`(?:\.|->)\s*(?:QueryRow|QueryRowContext|QueryContext|ExecContext|executemany|fetchone|fetchall)\s*\(|(?i)\b[A-Za-z0-9_$]*(?:db|tx|conn|pool|stmt|cur|cursor|sql|repo|prisma|knex|pdo|session)\s*(?:\.|->)\s*(?:Query|Exec|Select|execute|prepare|query)\s*\(`)
	sqlRawLiteralSinkRe      = regexp.MustCompile(`(?:\.|->|\b)(?:Query|Exec|Select|execute|prepare|query)\s*\(\s*["'\x60]\s*(?i:SELECT|INSERT|UPDATE|DELETE|WITH|CREATE|ALTER|DROP|REPLACE|PRAGMA)\b`)
	netSinkRe                = regexp.MustCompile(`\b(?:http\.(?:Get|Post|PostForm|Head)|(?:client|httpClient|hc)\.Do|(?:window|globalThis)\.fetch|axios\.(?:get|post|put|patch|delete)|requests\.(?:get|post|put|patch|delete)|httpx\.(?:get|post|put|delete)|reqwest::(?:get|Client)|SendAsync|HttpClient)\s*\(`)
	bareFetchCallRe          = regexp.MustCompile(`(?:^|[^.\w:>])fetch\s*\(`)
	diskSinkRe               = regexp.MustCompile(`\b(?:os\.(?:ReadFile|WriteFile|Open|OpenFile|Create|Stat)|fs\.(?:readFileSync|writeFileSync|readFile|writeFile|openSync)|File::open|File::create|fopen|file_get_contents|file_put_contents)\s*\(`)
	netReadSinkRe            = regexp.MustCompile(`\b(?:http\.(?:Get|Head)|(?:window|globalThis)\.fetch|axios\.get|requests\.get|httpx\.get|reqwest::get)\s*\(`)
	netWriteHintRe           = regexp.MustCompile(`(?i)\b(?:POST|PUT|PATCH|DELETE)\b|sendBeacon`)
	polyEventPumpRe          = regexp.MustCompile(`\b(?:while\s*\(\s*true\s*\)|while\s+True\s*:)|reader\.read\s*\(`)
)

func indexPolyglotFileFuncs(f *IndexedFile) {
	isIndent := f.Lang == "python" || f.Lang == "ruby"
	for i := 0; i < len(f.Lines); i++ {
		name := matchPolyFuncName(f.Lang, f.Lines[i])
		if name == "" {
			continue
		}
		endIdx := findPolyFuncEnd(f.Lines, i, isIndent)
		fn := &FuncNode{
			ID:        f.Path + ":" + name,
			Name:      name,
			File:      f.Path,
			Lang:      f.Lang,
			StartLine: i + 1,
			EndLine:   endIdx + 1,
		}
		scanPolyFuncBody(f, fn, i, endIdx)
		appendFileFuncNode(fn, f)
	}
}

func matchPolyFuncName(lang, line string) string {
	if strings.IndexByte(line, '(') < 0 {
		return ""
	}
	if m := polyFuncDeclRe.FindStringSubmatch(line); len(m) > 1 {
		return m[1]
	}
	if m := polyMethodRe.FindStringSubmatch(line); len(m) > 1 && !callSkipTokens[m[1]] {
		return m[1]
	}
	if (lang == "c" || lang == "cpp") && !strings.HasPrefix(strings.TrimSpace(line), "return ") {
		if m := cFuncDeclRe.FindStringSubmatch(line); len(m) > 1 && !callSkipTokens[m[1]] {
			return m[1]
		}
	}
	return ""
}

func findPolyFuncEnd(lines []string, start int, isIndent bool) int {
	if isIndent {
		return findIndentBlockEnd(lines, start)
	}
	return findBraceBlockEnd(lines, start)
}

func findIndentBlockEnd(lines []string, start int) int {
	baseIndent := leadingSpaces(lines[start])
	end := start
	for i := start + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if leadingSpaces(lines[i]) <= baseIndent && trimmed != "end" {
			break
		}
		end = i
		if trimmed == "end" && leadingSpaces(lines[i]) <= baseIndent {
			break
		}
	}
	return end
}

func findBraceBlockEnd(lines []string, start int) int {
	depth, seenBrace := 0, false
	for i := start; i < len(lines); i++ {
		depth, seenBrace = updateBraceDepth(lines[i], depth, seenBrace)
		if seenBrace && depth <= 0 {
			return i
		}
	}
	return min(len(lines)-1, start+60)
}

func updateBraceDepth(line string, depth int, seen bool) (int, bool) {
	for _, ch := range line {
		if ch == '{' {
			depth++
			seen = true
		} else if ch == '}' {
			depth--
		}
	}
	return depth, seen
}

func leadingSpaces(line string) int {
	n := 0
	for _, ch := range line {
		if ch == ' ' {
			n++
		} else if ch == '\t' {
			n += 4
		} else {
			break
		}
	}
	return n
}

func scanPolyFuncBody(f *IndexedFile, fn *FuncNode, start, end int) {
	var held []polyHeldLock
	var loopFloors []int
	braceDepth, isEventPump := 0, false
	isIndent := f.Lang == "python" || f.Lang == "ruby"
	for i := start; i <= end && i < len(f.Lines); i++ {
		line := polyBodyLineSegment(f.Lines[i], i == start, f.Lang)
		if line == "" {
			continue
		}
		fn.DirectEffects |= detectPolyLineEffects(f.Lang, line, rawLineAt(f.RawLines, i))
		delta := countLineBraceDelta(line)
		var tempLock string
		var tempStart int
		held, tempLock, tempStart = updatePolyLocks(fn, f.Lang, i+1, line, braceDepth, delta, held)
		isLoopLine := isPolyLoopLine(f.Lang, line)
		if isLoopLine && polyEventPumpRe.MatchString(line) {
			isEventPump = true
		}
		if isLoopLine && (delta > 0 || isIndent) {
			loopFloors = append(loopFloors, braceDepth)
		}
		recordPolyLineCalls(polyCallScanInput{
			fn:          fn,
			lineNum:     i + 1,
			line:        line,
			inLoop:      len(loopFloors) > 0 || isLoopLine,
			isEventPump: isEventPump,
			held:        held,
			tempLock:    tempLock,
			tempStart:   tempStart,
		})
		braceDepth += delta
		loopFloors, isEventPump = popClosedPolyLoops(loopFloors, braceDepth, isIndent, isEventPump)
		if f.Lang == "rust" {
			held = popRustExpiredLocks(held, braceDepth)
		}
	}
}

func isPolyLoopLine(lang, line string) bool {
	if lang != "rust" {
		return polyLoopLineRe.MatchString(line)
	}
	return rustIterLoopRe.MatchString(line) || (polyLoopLineRe.MatchString(line) && rustExplicitLoopOrIterRe.MatchString(line))
}

func rawLineAt(lines []string, idx int) string {
	if idx >= 0 && idx < len(lines) {
		return lines[idx]
	}
	return ""
}

func countLineBraceDelta(line string) int {
	delta := 0
	for _, ch := range line {
		if ch == '{' {
			delta++
		} else if ch == '}' {
			delta--
		}
	}
	return delta
}

func popClosedPolyLoops(floors []int, braceDepth int, isIndent, isEventPump bool) ([]int, bool) {
	if isIndent {
		return floors, isEventPump
	}
	for len(floors) > 0 && braceDepth <= floors[len(floors)-1] {
		floors = floors[:len(floors)-1]
	}
	if len(floors) == 0 {
		isEventPump = false
	}
	return floors, isEventPump
}

func polyBodyLineSegment(line string, isHeader bool, lang string) string {
	if !isHeader {
		return line
	}
	sep := "{"
	if lang == "python" {
		sep = ":"
	}
	if idx := strings.Index(line, sep); idx >= 0 && idx+1 < len(line) {
		return strings.TrimSpace(line[idx+1:])
	}
	return ""
}

func detectPolyLineEffects(lang, line, rawLine string) EffectMask {
	if strings.IndexByte(line, '(') < 0 {
		return EffectNone
	}
	var eff EffectMask
	if sqlSinkRe.MatchString(line) || sqlRawLiteralSinkRe.MatchString(rawLine) {
		eff |= EffectSQL
	}
	isBareFetch := lang != "rust" && bareFetchCallRe.MatchString(line)
	if netSinkRe.MatchString(line) || isBareFetch {
		eff |= EffectNetIO
		if (netReadSinkRe.MatchString(line) || isBareFetch) && !netWriteHintRe.MatchString(rawLine) {
			eff |= effectNetRead
		}
	}
	if diskSinkRe.MatchString(line) {
		eff |= EffectDiskIO
	}
	return eff
}

func matchesNetSink(lang, text string) bool {
	return netSinkRe.MatchString(text) || (lang != "rust" && bareFetchCallRe.MatchString(text))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
