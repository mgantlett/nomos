// Package workspace provides newline-preserving lexical stripping for non-production Rust spans.
package workspace

import "bytes"

// StripRustNonProdSpans blanks Rust comments, inline #[cfg(test)] items, and quote! proc-macro templates
// while preserving every newline byte so line numbers remain 1:1 with the original source.
func StripRustNonProdSpans(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}
	out := make([]byte, len(data))
	copy(out, data)
	for i := 0; i < len(data); {
		if skip := matchRustComment(data, i); skip > 0 {
			blankPreserveNewlines(out, i, i+skip)
			i += skip
			continue
		}
		if skip := matchRustStringOrRaw(data, i); skip > 0 {
			i += skip
			continue
		}
		if skip := matchRustCfgTestItem(data, i); skip > 0 {
			blankPreserveNewlines(out, i, i+skip)
			i += skip
			continue
		}
		if skip := matchRustQuoteMacro(data, i); skip > 0 {
			blankPreserveNewlines(out, i, i+skip)
			i += skip
			continue
		}
		i++
	}
	return out
}

// CountRustCfgTestLines returns the number of lines spanned by inline #[cfg(test)] items in Rust source.
func CountRustCfgTestLines(data []byte) int {
	lines := 0
	for i := 0; i < len(data); {
		if skip := matchRustComment(data, i); skip > 0 {
			i += skip
			continue
		}
		if skip := matchRustStringOrRaw(data, i); skip > 0 {
			i += skip
			continue
		}
		if skip := matchRustCfgTestItem(data, i); skip > 0 {
			span := data[i : i+skip]
			n := bytes.Count(span, []byte{'\n'})
			if len(span) > 0 && span[len(span)-1] != '\n' {
				n++
			}
			lines += n
			i += skip
			continue
		}
		if skip := matchRustQuoteMacro(data, i); skip > 0 {
			i += skip
			continue
		}
		i++
	}
	return lines
}

func blankPreserveNewlines(out []byte, start, end int) {
	if end > len(out) {
		end = len(out)
	}
	for i := start; i < end; i++ {
		if out[i] != '\n' {
			out[i] = ' '
		}
	}
}

func matchRustComment(data []byte, i int) int {
	if i+1 >= len(data) || data[i] != '/' {
		return 0
	}
	if data[i+1] == '/' {
		j := i + 2
		for j < len(data) && data[j] != '\n' {
			j++
		}
		return j - i
	}
	if data[i+1] != '*' {
		return 0
	}
	return scanRustBlockComment(data, i)
}

func scanRustBlockComment(data []byte, i int) int {
	depth := 1
	j := i + 2
	for j+1 < len(data) && depth > 0 {
		if data[j] == '/' && data[j+1] == '*' {
			depth++
			j += 2
		} else if data[j] == '*' && data[j+1] == '/' {
			depth--
			j += 2
		} else {
			j++
		}
	}
	return j - i
}

func matchRustStringOrRaw(data []byte, i int) int {
	if data[i] == '"' {
		return scanQuotedBytes(data, i+1, '"')
	}
	if data[i] == 'r' || (data[i] == 'b' && i+1 < len(data) && data[i+1] == 'r') {
		return scanRustRawString(data, i)
	}
	if data[i] == '\'' {
		return scanRustCharLiteral(data, i)
	}
	return 0
}

func scanQuotedBytes(data []byte, start int, quote byte) int {
	for j := start; j < len(data); j++ {
		if data[j] == '\\' && j+1 < len(data) {
			j++
			continue
		}
		if data[j] == quote {
			return j - start + 2
		}
	}
	return len(data) - start + 1
}

func scanRustRawString(data []byte, i int) int {
	j := i + 1
	if data[i] == 'b' {
		j++
	}
	hashes := 0
	for j < len(data) && data[j] == '#' {
		hashes++
		j++
	}
	if j >= len(data) || data[j] != '"' {
		return 0
	}
	j++
	for j < len(data) {
		if data[j] == '"' && hasNHashes(data, j+1, hashes) {
			return (j + 1 + hashes) - i
		}
		j++
	}
	return len(data) - i
}

func hasNHashes(data []byte, start, count int) bool {
	if start+count > len(data) {
		return false
	}
	for k := 0; k < count; k++ {
		if data[start+k] != '#' {
			return false
		}
	}
	return true
}

func scanRustCharLiteral(data []byte, i int) int {
	if i+2 >= len(data) {
		return 0
	}
	if data[i+1] == '\\' {
		if end := bytes.IndexByte(data[i+2:min(len(data), i+10)], '\''); end >= 0 {
			return end + 3
		}
		return 0
	}
	if data[i+2] == '\'' {
		return 3
	}
	return 0
}

func matchRustCfgTestItem(data []byte, i int) int {
	if !isCfgTestAttrPrefix(data[i:]) {
		return 0
	}
	j := skipBalancedRustSpan(data, i+1, '[', ']')
	if j < 0 {
		return 0
	}
	return advancePastRustItemBody(data, j) - i
}

func isCfgTestAttrPrefix(tail []byte) bool {
	if !bytes.HasPrefix(tail, []byte("#[cfg(")) {
		return false
	}
	end := bytes.IndexByte(tail[:min(len(tail), 96)], ']')
	if end < 0 {
		return false
	}
	compact := bytes.ReplaceAll(tail[:end+1], []byte(" "), nil)
	compact = bytes.ReplaceAll(compact, []byte("\t"), nil)
	compact = bytes.ReplaceAll(compact, []byte("\n"), nil)
	return bytes.HasPrefix(compact, []byte("#[cfg(test)]"))
}

func skipLeadingAttrsAndComments(data []byte, pos int) int {
	j := pos
	for j < len(data) {
		if isWS(data[j]) {
			j++
		} else if skip := matchRustComment(data, j); skip > 0 {
			j += skip
		} else if data[j] == '#' && j+1 < len(data) && data[j+1] == '[' {
			next := skipBalancedRustSpan(data, j+1, '[', ']')
			if next <= j {
				break
			}
			j = next
		} else {
			break
		}
	}
	return j
}

func advancePastRustItemBody(data []byte, pos int) int {
	j := skipLeadingAttrsAndComments(data, pos)
	for j < len(data) {
		if skip := matchRustComment(data, j); skip > 0 {
			j += skip
			continue
		}
		if skip := matchRustStringOrRaw(data, j); skip > 0 {
			j += skip
			continue
		}
		if data[j] == ';' {
			return j + 1
		}
		if data[j] == '{' {
			if end := skipBalancedRustSpan(data, j, '{', '}'); end > j {
				return end
			}
			return len(data)
		}
		j++
	}
	return len(data)
}

func quoteMacroPrefixLen(tail []byte) int {
	if bytes.HasPrefix(tail, []byte("quote!")) {
		return len("quote!")
	}
	if bytes.HasPrefix(tail, []byte("quote_spanned!")) {
		return len("quote_spanned!")
	}
	return 0
}

func matchingCloseDelim(open byte) byte {
	switch open {
	case '{':
		return '}'
	case '(':
		return ')'
	case '[':
		return ']'
	default:
		return 0
	}
}

func matchRustQuoteMacro(data []byte, i int) int {
	if i > 0 && isIdentByte(data[i-1]) {
		return 0
	}
	macroLen := quoteMacroPrefixLen(data[i:])
	if macroLen == 0 {
		return 0
	}
	j := i + macroLen
	for j < len(data) && isWS(data[j]) {
		j++
	}
	if j >= len(data) {
		return 0
	}
	closeCh := matchingCloseDelim(data[j])
	if closeCh == 0 {
		return 0
	}
	end := skipBalancedRustSpan(data, j, data[j], closeCh)
	if end < 0 {
		return 0
	}
	return end - i
}

func skipBalancedRustSpan(data []byte, openIdx int, openCh, closeCh byte) int {
	depth := 0
	for j := openIdx; j < len(data); {
		if skip := matchRustComment(data, j); skip > 0 {
			j += skip
			continue
		}
		if skip := matchRustStringOrRaw(data, j); skip > 0 {
			j += skip
			continue
		}
		if data[j] == openCh {
			depth++
		} else if data[j] == closeCh {
			depth--
			if depth == 0 {
				return j + 1
			}
		}
		j++
	}
	return -1
}

func isWS(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n'
}

func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}
