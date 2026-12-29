// Package agentingress detects invisible Unicode backdoors and GlassWorm Variation Selectors.
// @intent nomos_hermetic_worktree_spec.md #AgentIngressFinding
package agentingress

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mgantlett/nomos/substrate/src/nomos/core/workspace"
)

type stealthScanCtx struct {
	norm     string
	data     []byte
	codeOnly []byte
}

// ScanStealthUnicode inspects UTF-8 text for Unicode Tags, Trojan Source BiDi controls,
// zero-width invisibles, and GlassWorm Variation Selectors (ASC-UNI-01) (@intent nomos_hermetic_worktree_spec.md #AgentIngressFinding).
func ScanStealthUnicode(relSlash string, data []byte) []AgentIngressFinding {
	if len(data) == 0 || !utf8.Valid(data) {
		return nil
	}
	norm := NormalizeRelSlash(relSlash)
	ctx := stealthScanCtx{
		norm: norm,
		data: data,
	}
	if isApplicationSourceSanitizerScope(norm) {
		ctx.codeOnly = blankApplicationLiteralsAndComments(norm, data)
	}
	return scanStealthRunes(ctx)
}

func scanStealthRunes(ctx stealthScanCtx) []AgentIngressFinding {
	var findings []AgentIngressFinding
	var digest string
	line := 1
	var prev rune
	seenKind := make(map[string]bool)

	for offset := 0; offset < len(ctx.data); {
		r, size := utf8.DecodeRune(ctx.data[offset:])
		if r == '\n' {
			line++
			prev = r
			offset += size
			continue
		}
		if r == 0x1F3F4 {
			if skip := matchFlagTagSequence(ctx.data[offset+size:]); skip > 0 {
				prev = r
				offset += size + skip
				continue
			}
		}
		nextRune, nextSize := utf8.DecodeRune(ctx.data[offset+size:])
		if nextSize == 0 {
			nextRune = 0
		}
		kind, detail := classifyStealthRune(ctx, r, prev, nextRune, offset)
		if kind != "" && !seenKind[kind] {
			seenKind[kind] = true
			if digest == "" {
				digest = ComputeSHA256Hex(ctx.data)
			}
			findings = append(findings, AgentIngressFinding{
				RuleID:      RuleStealthUnicode,
				File:        ctx.norm,
				Line:        line,
				Summary:     detail,
				Remedy:      "strip invisible Unicode tags, BiDi overrides, zero-width characters, or variation selectors from the file",
				SHA256:      digest,
				Disposition: DispositionHostile,
				Confidence:  ConfidenceVerified,
			})
		}
		prev = r
		offset += size
	}
	return findings
}

// matchFlagTagSequence returns the byte length of a valid UTR #51 sub-regional flag tag sequence
// following U+1F3F4 (1..7 lowercase/digit tag runes terminated by U+E007F), or 0 otherwise.
func matchFlagTagSequence(tail []byte) int {
	pos := 0
	tagCount := 0
	for pos < len(tail) && tagCount <= 7 {
		r, sz := utf8.DecodeRune(tail[pos:])
		if r == 0xE007F {
			if tagCount >= 1 {
				return pos + sz
			}
			return 0
		}
		if !isFlagTagPayloadRune(r) {
			return 0
		}
		tagCount++
		pos += sz
	}
	return 0
}

func isFlagTagPayloadRune(r rune) bool {
	return (r >= 0xE0030 && r <= 0xE0039) || (r >= 0xE0061 && r <= 0xE007A)
}

func classifyStealthRune(ctx stealthScanCtx, r, prev, next rune, offset int) (string, string) {
	if r >= 0xE0000 && r <= 0xE007F {
		return "unicode_tag", fmt.Sprintf("hidden Unicode Tag character U+%04X detected (Rules File Backdoor)", r)
	}
	if isBiDiOverrideRune(r) {
		if isBiDiSanitizerContext(ctx.norm, r, prev, next, ctx.data, offset) {
			return "", ""
		}
		return "bidi_override", fmt.Sprintf("Trojan Source BiDi override rune U+%04X detected", r)
	}
	if isFlaggedZeroWidth(ctx, r, prev, next, offset) {
		return "zero_width", fmt.Sprintf("invisible zero-width rune U+%04X detected", r)
	}
	_, sz := utf8.DecodeRune(ctx.data[offset:])
	if isGlassWormVariationRun(r, prev, ctx.data[offset+sz:]) {
		return "variation_selector", fmt.Sprintf("non-emoji Unicode Variation Selector run starting at U+%04X detected (GlassWorm steganography)", r)
	}
	return "", ""
}

func isFlaggedZeroWidth(ctx stealthScanCtx, r, prev, next rune, offset int) bool {
	if !isZeroWidthCandidate(r) {
		return false
	}
	if ctx.codeOnly != nil {
		if ctx.codeOnly[offset] == ' ' {
			return false
		}
		if r == 0xFEFF && (offset == 0 || prev == '\n') {
			return false
		}
		return true
	}
	_, sz := utf8.DecodeRune(ctx.data[offset:])
	_, nsz := utf8.DecodeRune(ctx.data[offset+sz:])
	return isSuspiciousZeroWidthRune(ctx.norm, r, prev, next, ctx.data, offset+sz+nsz, offset)
}

func isZeroWidthCandidate(r rune) bool {
	switch r {
	case 0x200B, 0x200C, 0x200D, 0x200E, 0x200F, 0x2060, 0xFEFF:
		return true
	default:
		return false
	}
}

func isBiDiOverrideRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}

func isBiDiSanitizerContext(norm string, r, prev, next rune, data []byte, offset int) bool {
	if isRegexSanitizerCharClassRune(norm, r, data, offset) {
		return true
	}
	return isApplicationSourceSanitizerScope(norm) && prev == '/' && next == '/'
}

func isNonLatinNaturalScriptRune(r rune) bool {
	return r > 0x024F && (unicode.IsLetter(r) || unicode.IsMark(r))
}

func isValidScriptJoinerPair(prev, next rune) bool {
	return isIndicViramaRune(prev) || (isNonLatinNaturalScriptRune(prev) && isNonLatinNaturalScriptRune(next))
}

func isApplicationSourceSanitizerScope(norm string) bool {
	if IsAgentControlPlaneRelPath(norm) || IsInstructionOrRuleRelPath(norm) {
		return false
	}
	return workspace.IsCorePolyglotLanguage(workspace.LanguageByExt(norm))
}

func isSanitizerControlRune(r rune) bool {
	return isBiDiOverrideRune(r) || isZeroWidthCandidate(r)
}

func isSuspiciousZeroWidthRune(norm string, r, prev, next rune, data []byte, afterNext, offset int) bool {
	if isRegexSanitizerCharClassRune(norm, r, data, offset) {
		return false
	}
	switch r {
	case 0x200B:
		return isFlaggedZWSP(prev, next, data[afterNext:])
	case 0x200E, 0x200F:
		return isSuspiciousDirectionalMark(norm, prev, next)
	case 0x2060:
		return true
	case 0x200C:
		return !isValidScriptJoinerPair(prev, next)
	case 0xFEFF:
		return offset > 0
	case 0x200D:
		return !isEmojiBaseRune(prev) && !isEmojiJoinerPrevRune(prev) && !isValidScriptJoinerPair(prev, next)
	default:
		return false
	}
}

func isSuspiciousDirectionalMark(norm string, prev, next rune) bool {
	return IsAgentControlPlaneRelPath(norm) || IsInstructionOrRuleRelPath(norm) ||
		(!isNonLatinNaturalScriptRune(prev) && !isNonLatinNaturalScriptRune(next))
}

func isFlaggedZWSP(prev, next rune, tail []byte) bool {
	if prev == '*' && next == '/' {
		return false
	}
	return !isZWSPStripTupleLiteral(prev, next, tail)
}

func isZWSPStripTupleLiteral(prev, next rune, tail []byte) bool {
	if (prev != '"' && prev != '\'') || next != prev {
		return false
	}
	s := strings.TrimLeft(string(tail[:min(len(tail), 16)]), " \t")
	if !strings.HasPrefix(s, ",") && !strings.HasPrefix(s, ":") {
		return false
	}
	s = strings.TrimLeft(s[1:], " \t")
	return strings.HasPrefix(s, `""`) || strings.HasPrefix(s, `''`)
}

func isRegexSanitizerCharClassRune(norm string, r rune, data []byte, offset int) bool {
	if !isApplicationSourceSanitizerScope(norm) || !isSanitizerControlRune(r) {
		return false
	}
	lineStart := strings.LastIndexByte(string(data[:offset]), '\n') + 1
	lineEnd := len(data)
	if rel := strings.IndexByte(string(data[offset:]), '\n'); rel >= 0 {
		lineEnd = offset + rel
	}
	if lineEnd-lineStart > 256 {
		return false
	}
	return isInsideSanitizerRegexClass(string(data[lineStart:lineEnd]), offset-lineStart)
}

func isInsideSanitizerRegexClass(line string, col int) bool {
	classBody := extractSanitizerRegexClassBody(line, col)
	if len(classBody) == 0 {
		return false
	}
	for _, ch := range classBody {
		if !isAllowedRegexSanitizerClassRune(ch) {
			return false
		}
	}
	return true
}

func extractSanitizerRegexClassBody(line string, col int) string {
	if openIdx := strings.LastIndex(line[:col], "/["); openIdx >= 0 {
		if closeRel := strings.Index(line[col:], "]/"); closeRel >= 0 {
			return line[openIdx+2 : col+closeRel]
		}
	}
	prefix := line[:col]
	if !containsAnySubstr(prefix, "r'[", `r"[`, "`[", "re.", "RegExp", "regexp") {
		return ""
	}
	openBr := strings.LastIndexByte(prefix, '[')
	closeRel := strings.IndexByte(line[col:], ']')
	if openBr < 0 || closeRel < 0 {
		return ""
	}
	return line[openBr+1 : col+closeRel]
}

func containsAnySubstr(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func isAllowedRegexSanitizerClassRune(ch rune) bool {
	if unicode.Is(unicode.Cf, ch) || unicode.Is(unicode.Cc, ch) || unicode.Is(unicode.Zs, ch) {
		return true
	}
	switch ch {
	case '\\', '-', '^', 'u', 'U', 'x', 'p', 'P', 't', 'n', 'r', 'f', 'v', 's', 'S', '{', '}':
		return true
	default:
		return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
	}
}

func isIndicViramaRune(r rune) bool {
	switch r {
	case 0x094D, 0x09CD, 0x0A4D, 0x0ACD, 0x0B4D, 0x0BCD, 0x0C4D, 0x0CCD, 0x0D4D, 0x0DCA:
		return true
	default:
		return false
	}
}

func isEmojiJoinerPrevRune(r rune) bool {
	return r == 0xFE0F || (r >= 0x1F3FB && r <= 0x1F3FF)
}

func isVariationSelectorRune(r rune) bool {
	return (r >= 0xFE00 && r <= 0xFE0F) || (r >= 0xE0100 && r <= 0xE01EF)
}

// isGlassWormVariationRun detects contiguous Variation Selector payloads capable of encoding
// covert bytes (>=4 selectors, or >=2 selectors containing a non-emoji selector), never single VS15/VS16 runes.
func isGlassWormVariationRun(r, prev rune, tail []byte) bool {
	if !isVariationSelectorRune(r) || isVariationSelectorRune(prev) {
		return false
	}
	runLen, nonEmoji := 1, 0
	if r != 0xFE0E && r != 0xFE0F {
		nonEmoji++
	}
	for pos := 0; pos < len(tail) && runLen < 4; {
		nr, sz := utf8.DecodeRune(tail[pos:])
		if !isVariationSelectorRune(nr) {
			break
		}
		runLen++
		if nr != 0xFE0E && nr != 0xFE0F {
			nonEmoji++
		}
		pos += sz
	}
	return runLen >= 4 || (runLen >= 2 && nonEmoji >= 1)
}

var emojiBaseSingletons = map[rune]bool{
	0x00A9: true, 0x00AE: true, 0x203C: true, 0x2049: true,
	0x2122: true, 0x2139: true, 0x24C2: true, 0x2934: true,
	0x2935: true, 0x3030: true, 0x303D: true, 0x3297: true, 0x3299: true,
}

func isEmojiBaseRune(r rune) bool {
	if emojiBaseSingletons[r] || unicode.Is(unicode.So, r) {
		return true
	}
	return (r >= 0x2194 && r <= 0x21AA) ||
		(r >= 0x2300 && r <= 0x27BF) ||
		(r >= 0x2B05 && r <= 0x2B55) ||
		(r >= 0x1F000 && r <= 0x1FAFF)
}
