// Package capbac implements Capability-Based Access Control (CapBAC), compositional
// capability-flow taint tracking, and zero-trust boundary contracts.
package capbac

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxGitObjectBytes = 4 << 20
	maxNoteTreeDepth  = 4
	releaseNotesRef   = "refs/notes/nomos/releases"
)

func isHexSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func confineRegularPath(baseDir, relPath string) (string, bool) {
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", false
	}
	absTarget, err := filepath.Abs(filepath.Join(absBase, relPath))
	if err != nil {
		return "", false
	}
	relOut, err := filepath.Rel(absBase, absTarget)
	if err != nil || relOut == ".." || strings.HasPrefix(relOut, ".."+string(os.PathSeparator)) {
		return "", false
	}
	fi, statErr := os.Lstat(absTarget)
	if statErr != nil || !fi.Mode().IsRegular() {
		return "", false
	}
	return absTarget, true
}

func readConfinedRegularTrimmed(baseDir, relPath string) (string, bool) {
	safePath, ok := confineRegularPath(baseDir, relPath)
	if !ok {
		return "", false
	}
	raw, err := os.ReadFile(safePath)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(raw)), true
}

func resolveGitDirs(workspaceDir string) (string, string, bool) {
	cur := filepath.Clean(strings.TrimSpace(workspaceDir))
	for {
		dotGit := filepath.Join(cur, ".git")
		if fi, err := os.Lstat(dotGit); err == nil && fi.Mode()&os.ModeSymlink == 0 {
			if fi.IsDir() {
				return dotGit, dotGit, true
			}
			if fi.Mode().IsRegular() {
				return resolveGitdirPointerFile(cur)
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", false
		}
		cur = parent
	}
}

func resolveGitdirPointerFile(baseDir string) (string, string, bool) {
	text, ok := readConfinedRegularTrimmed(baseDir, ".git")
	if !ok || !strings.HasPrefix(text, "gitdir:") {
		return "", "", false
	}
	gd := strings.TrimSpace(strings.TrimPrefix(text, "gitdir:"))
	if gd == "" {
		return "", "", false
	}
	if !filepath.IsAbs(gd) {
		gd = filepath.Join(baseDir, gd)
	}
	gd = filepath.Clean(gd)
	cd := gd
	if common, cOK := readConfinedRegularTrimmed(gd, "commondir"); cOK && common != "" {
		if !filepath.IsAbs(common) {
			common = filepath.Join(gd, common)
		}
		cd = filepath.Clean(common)
	}
	return gd, cd, true
}

func resolveGitRefSHA(gitDir, commonDir, refName string) string {
	rel := filepath.FromSlash(refName)
	for _, root := range []string{gitDir, commonDir} {
		if val, ok := readConfinedRegularTrimmed(root, rel); ok && isHexSHA(val) {
			return strings.ToLower(val)
		}
	}
	return lookupPackedRefSHA(commonDir, refName)
}

func lookupPackedRefSHA(commonDir, refName string) string {
	packed, ok := readConfinedRegularTrimmed(commonDir, "packed-refs")
	if !ok {
		return ""
	}
	for _, line := range strings.Split(packed, "\n") {
		if line == "" || line[0] == '#' || line[0] == '^' {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == refName && isHexSHA(fields[0]) {
			return strings.ToLower(fields[0])
		}
	}
	return ""
}

func resolveGitHeadSHA(workspaceDir string) string {
	gitDir, commonDir, ok := resolveGitDirs(workspaceDir)
	if !ok {
		return ""
	}
	headText, hOK := readConfinedRegularTrimmed(gitDir, "HEAD")
	if !hOK {
		return ""
	}
	if ref, isRef := strings.CutPrefix(headText, "ref:"); isRef {
		return resolveGitRefSHA(gitDir, commonDir, strings.TrimSpace(ref))
	}
	if isHexSHA(headText) {
		return strings.ToLower(headText)
	}
	return ""
}

func readLooseGitObject(commonDir, sha string) (string, []byte, bool) {
	if len(sha) != 40 || !isHexSHA(sha) {
		return "", nil, false
	}
	objRel := filepath.Join("objects", sha[:2], sha[2:])
	safePath, ok := confineRegularPath(commonDir, objRel)
	if !ok {
		return "", nil, false
	}
	raw, ok := inflateGitObjectFile(safePath)
	if !ok {
		return "", nil, false
	}
	return splitGitObjectEnvelope(raw)
}

func inflateGitObjectFile(safePath string) ([]byte, bool) {
	f, err := os.Open(safePath)
	if err != nil {
		return nil, false
	}
	defer func() {
		if cErr := f.Close(); cErr != nil {
			return
		}
	}()
	zr, err := zlib.NewReader(f)
	if err != nil {
		return nil, false
	}
	defer func() {
		if cErr := zr.Close(); cErr != nil {
			return
		}
	}()
	raw, err := io.ReadAll(io.LimitReader(zr, maxGitObjectBytes))
	if err != nil {
		return nil, false
	}
	return raw, true
}

func splitGitObjectEnvelope(raw []byte) (string, []byte, bool) {
	nul := bytes.IndexByte(raw, 0)
	if nul <= 0 {
		return "", nil, false
	}
	kind, _, found := strings.Cut(string(raw[:nul]), " ")
	if !found {
		return "", nil, false
	}
	return kind, raw[nul+1:], true
}

func parseNextTreeEntry(rest []byte) (name, subSHA string, next []byte, ok bool) {
	sp := bytes.IndexByte(rest, ' ')
	nul := bytes.IndexByte(rest, 0)
	if sp <= 0 || nul <= sp+1 || nul+21 > len(rest) {
		return "", "", nil, false
	}
	name = string(rest[sp+1 : nul])
	subSHA = hex.EncodeToString(rest[nul+1 : nul+21])
	return name, subSHA, rest[nul+21:], true
}

func treeHasNoteForTarget(commonDir, treeSHA, remHex string, depth int) bool {
	if depth > maxNoteTreeDepth || remHex == "" {
		return false
	}
	kind, rest, ok := readLooseGitObject(commonDir, treeSHA)
	if !ok || kind != "tree" {
		return false
	}
	for len(rest) > 0 {
		name, subSHA, next, parsed := parseNextTreeEntry(rest)
		if !parsed {
			return false
		}
		rest = next
		if name == remHex {
			return true
		}
		if len(name) == 2 && len(remHex) > 2 && strings.HasPrefix(remHex, name) {
			return treeHasNoteForTarget(commonDir, subSHA, remHex[2:], depth+1)
		}
	}
	return false
}

func hasAttestedReleaseReceipt(workspaceDir, commitSHA string) bool {
	sha := strings.ToLower(strings.TrimSpace(commitSHA))
	if !isHexSHA(sha) {
		return false
	}
	gitDir, commonDir, ok := resolveGitDirs(workspaceDir)
	if !ok {
		return false
	}
	notesSHA := resolveGitRefSHA(gitDir, commonDir, releaseNotesRef)
	kind, body, cOK := readLooseGitObject(commonDir, notesSHA)
	if !cOK || kind != "commit" {
		return false
	}
	firstLine, _, _ := strings.Cut(string(body), "\n")
	treeSHA, hasTree := strings.CutPrefix(firstLine, "tree ")
	if !hasTree {
		return false
	}
	return treeHasNoteForTarget(commonDir, strings.TrimSpace(treeSHA), sha, 0)
}
