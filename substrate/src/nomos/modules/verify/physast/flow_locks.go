package physast

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/mgantlett/nomos/substrate/src/nomos/modules/verify/polyast"
)

type flowHeldLock struct {
	name   string
	guard  string
	floor  int
	scoped bool
}

type spawnHazardRule struct {
	langs  []string
	spawn  []string
	hazard string
	guard  []string
	detail string
}

var polyglotSpawnRules = []spawnHazardRule{
	{langs: []string{"go"}, spawn: []string{"go func"}, hazard: "panic(", guard: []string{"recover()"}, detail: "spawned goroutine can panic without defer recover() containment"},
	{langs: []string{"rust"}, spawn: []string{"thread::spawn", "tokio::spawn"}, hazard: "panic!(", guard: []string{"catch_unwind"}, detail: "spawned task invokes panic! without catch_unwind boundary"},
	{langs: []string{"java", "kotlin"}, spawn: []string{"runAsync(", "GlobalScope.launch"}, hazard: "throw ", guard: []string{"try", "exceptionally"}, detail: "spawned async task throws uncaught exception without recovery"},
	{langs: []string{"c", "cpp"}, spawn: []string{"std::thread"}, hazard: "throw ", guard: []string{"try"}, detail: "std::thread task throws uncaught exception without try/catch"},
	{langs: []string{"ruby"}, spawn: []string{"Thread.new"}, hazard: "raise ", guard: []string{"rescue"}, detail: "Thread.new raises uncaught exception without rescue"},
	{langs: []string{"php"}, spawn: []string{"Fiber", "pcntl_fork"}, hazard: "throw ", guard: []string{"try"}, detail: "spawned background fiber/fork throws without try/catch"},
}

func checkUnguardedSpawnBlock(info *flowFuncInfo, lang, bodyText string) {
	if (lang == "typescript" || lang == "javascript" || lang == "svelte") &&
		jsAsyncTimerRe.MatchString(bodyText) && !containsAnySubstr(bodyText, []string{"try", ".catch("}) {
		info.directFindings = append(info.directFindings, FlowCausalityFinding{
			File: info.file, Line: info.startLine, Function: info.name, Kind: kindUnguardedAsync,
			Detail: "async timer callback lacks try/catch or .catch() rejection boundary",
		})
		return
	}
	for _, rule := range polyglotSpawnRules {
		if matchesSpawnRule(rule, lang, bodyText) {
			info.directFindings = append(info.directFindings, FlowCausalityFinding{
				File: info.file, Line: info.startLine, Function: info.name, Kind: kindUnguardedAsync, Detail: rule.detail,
			})
			return
		}
	}
}

func matchesSpawnRule(rule spawnHazardRule, lang, bodyText string) bool {
	if !containsExactStr(rule.langs, lang) {
		return false
	}
	for _, token := range rule.spawn {
		for offset := 0; offset < len(bodyText); {
			relIdx := strings.Index(bodyText[offset:], token)
			if relIdx < 0 {
				break
			}
			absIdx := offset + relIdx
			block, foundBrace := extractSpawnClosureBlock(bodyText, absIdx+len(token))
			if !foundBrace {
				block = bodyText
			}
			if strings.Contains(block, rule.hazard) && !containsAnySubstr(block, rule.guard) {
				return true
			}
			if !foundBrace {
				return false
			}
			offset = absIdx + len(token)
		}
	}
	return false
}

func extractSpawnClosureBlock(src string, start int) (string, bool) {
	openIdx := -1
	for i := start; i < len(src); i++ {
		ch := src[i]
		if ch == '{' {
			openIdx = i
			break
		}
		if ch == '\n' {
			return "", false
		}
	}
	if openIdx < 0 {
		return "", false
	}
	depth := 0
	for i := openIdx; i < len(src); i++ {
		if src[i] == '{' {
			depth++
		} else if src[i] == '}' {
			depth--
			if depth == 0 {
				return src[openIdx : i+1], true
			}
		}
	}
	return src[openIdx:], true
}

func containsExactStr(items []string, target string) bool {
	for _, s := range items {
		if s == target {
			return true
		}
	}
	return false
}

func containsAnySubstr(text string, subs []string) bool {
	for _, s := range subs {
		if strings.Contains(text, s) {
			return true
		}
	}
	return false
}

func stepFuncLocks(
	info *flowFuncInfo,
	lang string,
	lineNo int,
	trimmed string,
	braceDepth, delta int,
	held []flowHeldLock,
) ([]flowHeldLock, string, int) {
	if strings.HasPrefix(trimmed, "defer ") {
		return held, "", -1
	}
	if lang == "rust" && strings.Contains(trimmed, "drop(") {
		if m := rustFlowDropGuardRe.FindStringSubmatch(trimmed); len(m) > 1 {
			held = popFlowLockByGuard(held, m[1])
		}
	}
	if acq, acqIdx := extractLockAcquireNameAndIdx(lang, trimmed); acq != "" {
		if len(held) > 0 && held[len(held)-1].name != acq {
			info.lockOrderEdges = append(info.lockOrderEdges, lockOrderEdge{
				file:   info.file,
				dir:    polyast.DirOfSlashPath(info.file),
				fnName: info.name,
				line:   lineNo,
				from:   held[len(held)-1].name,
				to:     acq,
			})
		}
		if lang != "rust" {
			return append(held, flowHeldLock{name: acq}), "", -1
		}
		if guard, floor, ok := rustFlowGuardScope(trimmed, braceDepth, delta); ok {
			entry := flowHeldLock{
				name:   acq,
				guard:  guard,
				floor:  floor,
				scoped: true,
			}
			return append(held, entry), "", -1
		}
		return held, acq, acqIdx
	}
	if lang != "rust" {
		if rel := extractLockReleaseName(lang, trimmed); rel != "" {
			return popFlowLockName(held, rel), "", -1
		}
	}
	return held, "", -1
}

func extractLockAcquireNameAndIdx(lang, trimmed string) (string, int) {
	if lang == "go" {
		if !strings.Contains(trimmed, "Lock") {
			return "", -1
		}
		if loc := goLockAcquireRe.FindStringSubmatchIndex(trimmed); len(loc) == 4 {
			return normalizeLockName(trimmed[loc[2]:loc[3]]), loc[0]
		}
		return "", -1
	}
	if lang == "rust" && strings.Contains(trimmed, ".write") {
		if loc := rustRWLockWriteRe.FindStringSubmatchIndex(trimmed); len(loc) == 4 {
			return normalizeLockName(trimmed[loc[2]:loc[3]]), loc[0]
		}
	}
	if !containsAnySubstr(trimmed, []string{"lock", "sync", "acquire", "mutex"}) {
		return "", -1
	}
	loc := polyLockAcquireRe.FindStringSubmatchIndex(trimmed)
	for i := 2; i+1 < len(loc); i += 2 {
		if loc[i] >= 0 && loc[i+1] >= loc[i] {
			return normalizeLockName(trimmed[loc[i]:loc[i+1]]), loc[0]
		}
	}
	return "", -1
}

func extractLockReleaseName(lang, trimmed string) string {
	if lang == "go" {
		if !strings.Contains(trimmed, "Unlock") {
			return ""
		}
		if m := goLockUnlockRe.FindStringSubmatch(trimmed); len(m) == 2 {
			return normalizeLockName(m[1])
		}
		return ""
	}
	if strings.IndexByte(trimmed, '(') < 0 || (!strings.Contains(trimmed, "unlock") && !strings.Contains(trimmed, "release")) {
		return ""
	}
	return firstNonEmptyCapture(polyLockReleaseRe.FindStringSubmatch(trimmed))
}

func firstNonEmptyCapture(match []string) string {
	for i := 1; i < len(match); i++ {
		if match[i] != "" {
			return normalizeLockName(match[i])
		}
	}
	return ""
}

func normalizeLockName(raw string) string {
	parts := strings.Split(strings.TrimSpace(raw), ".")
	return strings.ToLower(parts[len(parts)-1])
}

func popFlowLockName(held []flowHeldLock, name string) []flowHeldLock {
	for i := len(held) - 1; i >= 0; i-- {
		if held[i].name == name {
			return append(held[:i], held[i+1:]...)
		}
	}
	return held
}

func popFlowLockByGuard(held []flowHeldLock, guard string) []flowHeldLock {
	out := held[:0]
	for _, h := range held {
		if h.guard == "" || h.guard != guard {
			out = append(out, h)
		}
	}
	return out
}

func popExpiredRustFlowLocks(held []flowHeldLock, braceDepth int) []flowHeldLock {
	out := held[:0]
	for _, h := range held {
		if !h.scoped || braceDepth >= h.floor {
			out = append(out, h)
		}
	}
	return out
}

func resolveTransitiveBlockingUnderLock(origin *flowFuncInfo, lc lockedCallSite, byName map[string][]*flowFuncInfo) (FlowCausalityFinding, bool) {
	type hop struct {
		fn    *flowFuncInfo
		chain []string
	}
	visited := map[*flowFuncInfo]bool{origin: true}
	var queue []hop
	for _, t := range matchFlowCallees(origin, lc.callee, byName) {
		if !visited[t] {
			visited[t] = true
			queue = append(queue, hop{fn: t, chain: []string{origin.name, t.name}})
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.fn.directBlocking != "" {
			return FlowCausalityFinding{
				File: origin.file, Line: lc.line, Function: origin.name, Kind: kindBlockingUnderLock,
				Detail: fmt.Sprintf("mutex %s held across transitive blocking call %s", lc.lock, strings.Join(cur.chain, " -> ")),
			}, true
		}
		if len(cur.chain)-1 >= maxFlowCallHops {
			continue
		}
		for _, nxtName := range cur.fn.callees {
			for _, nxt := range matchFlowCallees(cur.fn, nxtName, byName) {
				if !visited[nxt] {
					visited[nxt] = true
					queue = append(queue, hop{fn: nxt, chain: append(append([]string{}, cur.chain...), nxt.name)})
				}
			}
		}
	}
	return FlowCausalityFinding{}, false
}

func detectLockOrderCycles(edgesByDir map[string][]lockOrderEdge) []FlowCausalityFinding {
	var out []FlowCausalityFinding
	for _, edges := range edgesByDir {
		edgeMap := make(map[string]lockOrderEdge, len(edges))
		for _, e := range edges {
			edgeMap[e.from+"->"+e.to] = e
		}
		for _, e := range edges {
			if rev, ok := edgeMap[e.to+"->"+e.from]; ok && e.from < e.to {
				out = append(out, FlowCausalityFinding{
					File: e.file, Line: e.line, Function: e.fnName, Kind: kindLockOrderCycle,
					Detail: fmt.Sprintf("AB/BA mutex cycle (%s -> %s vs %s -> %s in %s)", e.from, e.to, rev.from, rev.to, rev.fnName),
				})
			}
		}
	}
	return out
}

func matchFlowCallees(caller *flowFuncInfo, callee string, byName map[string][]*flowFuncInfo) []*flowFuncInfo {
	qual, bare := "", callee
	if idx := strings.LastIndexByte(callee, '.'); idx >= 0 {
		qual, bare = callee[:idx], callee[idx+1:]
	}
	cands := byName[strings.ToLower(bare)]
	callerDir := polyast.DirOfSlashPath(caller.file)
	var sameFile, sameDir, pkgMatch []*flowFuncInfo
	for _, c := range cands {
		if c.lang != caller.lang {
			continue
		}
		if c.file == caller.file {
			sameFile = append(sameFile, c)
		} else if polyast.DirOfSlashPath(c.file) == callerDir {
			sameDir = append(sameDir, c)
		} else if qual != "" && strings.EqualFold(polyast.BaseDirName(c.file), qual) {
			pkgMatch = append(pkgMatch, c)
		}
	}
	if len(sameFile) > 0 {
		return sameFile
	}
	if len(sameDir) > 0 && qual == "" {
		return sameDir
	}
	return pkgMatch
}

func mapCodeSourcesParallel[T any](sources map[string][]byte, visit func(rel, lang string, data []byte) T) []T {
	var paths, langs []string
	for _, rel := range polyast.SortedSourceKeys(sources) {
		if lang := polyast.DetectLanguage(rel); !polyast.IsPhysicsTestFile(rel) && polyast.IsCodeFamilyLanguage(lang) {
			paths, langs = append(paths, rel), append(langs, lang)
		}
	}
	out := make([]T, len(paths))
	workers := min(max(runtime.GOMAXPROCS(0), 1), 12, len(paths))
	if workers <= 1 {
		for i, rel := range paths {
			out[i] = visit(rel, langs[i], sources[rel])
		}
		return out
	}
	jobs := make(chan int, len(paths))
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = visit(paths[i], langs[i], sources[paths[i]])
			}
		}()
	}
	wg.Wait()
	return out
}
