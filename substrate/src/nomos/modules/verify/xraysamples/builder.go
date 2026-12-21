// Package xraysamples ranks, diversifies, and extracts line-level evidence samples
// for Nomos X-Ray scorecard tile drill-downs across 12 languages.
// @intent polyglot_ast_gate_spec.md #XraySignalSample
package xraysamples

import (
	"fmt"
	"sort"
	"strings"
)

// MaxSamplesPerCategory caps the number of evidence rows emitted for any single scorecard tile.
const MaxSamplesPerCategory = 20

// MaxSamplesPerFile caps how many individual line hits a single file can consume inside a category cap.
const MaxSamplesPerFile = 3

// MaxDeepExtractFiles bounds on-demand per-file line extraction to the worst hotspot files per category.
const MaxDeepExtractFiles = 8

// CandidateHit describes one raw line-level or file-level finding before diversification and capping.
type CandidateHit struct {
	File    string
	Line    int
	SubKind string
	Detail  string
	Weight  int
}

// SampleRow matches the wire shape of XraySignalSample without creating a circular import.
type SampleRow struct {
	File   string
	Line   int
	Detail string
}

type fileHitBucket struct {
	file      string
	hits      []CandidateHit
	total     int
	maxWeight int
}

// BuildDiversifiedSamples groups hits by file, sorts files worst-first by total count,
// emits up to MaxSamplesPerFile hits per file until MaxSamplesPerCategory is reached,
// and annotates each file's first row with "(N in file)" when total exceeds 1.
func BuildDiversifiedSamples(hits []CandidateHit, fileTotals map[string]int) []SampleRow {
	if len(hits) == 0 {
		return nil
	}
	buckets := groupAndSortFileBuckets(hits, fileTotals)
	out := make([]SampleRow, 0, min(len(hits), MaxSamplesPerCategory))
	for _, b := range buckets {
		if len(out) >= MaxSamplesPerCategory {
			break
		}
		limit := min(len(b.hits), MaxSamplesPerFile)
		for i := 0; i < limit && len(out) < MaxSamplesPerCategory; i++ {
			out = append(out, formatSampleRow(b.hits[i], b.total, i == 0))
		}
	}
	return out
}

func groupAndSortFileBuckets(hits []CandidateHit, fileTotals map[string]int) []*fileHitBucket {
	byFile := make(map[string]*fileHitBucket)
	for _, h := range hits {
		file := strings.TrimSpace(h.File)
		if file == "" {
			continue
		}
		h.File = file
		b, ok := byFile[file]
		if !ok {
			b = &fileHitBucket{file: file, maxWeight: h.Weight}
			byFile[file] = b
		}
		b.hits = append(b.hits, h)
		if h.Weight > b.maxWeight {
			b.maxWeight = h.Weight
		}
	}
	buckets := make([]*fileHitBucket, 0, len(byFile))
	for file, b := range byFile {
		sort.SliceStable(b.hits, func(i, j int) bool {
			if b.hits[i].Weight != b.hits[j].Weight {
				return b.hits[i].Weight > b.hits[j].Weight
			}
			return b.hits[i].Line < b.hits[j].Line
		})
		total := max(fileTotals[file], len(b.hits))
		if total < 1 {
			total = 1
		}
		b.total = total
		buckets = append(buckets, b)
	}
	sort.Slice(buckets, func(i, j int) bool {
		if buckets[i].total != buckets[j].total {
			return buckets[i].total > buckets[j].total
		}
		if buckets[i].maxWeight != buckets[j].maxWeight {
			return buckets[i].maxWeight > buckets[j].maxWeight
		}
		return buckets[i].file < buckets[j].file
	})
	return buckets
}

func formatSampleRow(hit CandidateHit, fileTotal int, isFirstInFile bool) SampleRow {
	detail := strings.TrimSpace(hit.Detail)
	if hit.SubKind != "" && !strings.HasPrefix(detail, "[") {
		if detail == "" {
			detail = fmt.Sprintf("[%s]", hit.SubKind)
		} else {
			detail = fmt.Sprintf("[%s] %s", hit.SubKind, detail)
		}
	}
	if isFirstInFile && fileTotal > 1 && !strings.Contains(detail, " in file)") {
		detail = fmt.Sprintf("%s (%d in file)", detail, fileTotal)
	}
	return SampleRow{
		File:   hit.File,
		Line:   max(0, hit.Line),
		Detail: detail,
	}
}

// TopFilesByCount returns up to limit distinct files sorted by descending positive count then path.
func TopFilesByCount(counts map[string]int, limit int) []string {
	if limit <= 0 || len(counts) == 0 {
		return nil
	}
	type pair struct {
		file  string
		count int
	}
	pairs := make([]pair, 0, len(counts))
	for file, n := range counts {
		if n > 0 && strings.TrimSpace(file) != "" {
			pairs = append(pairs, pair{file: file, count: n})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].file < pairs[j].file
	})
	if len(pairs) > limit {
		pairs = pairs[:limit]
	}
	out := make([]string, len(pairs))
	for i, p := range pairs {
		out[i] = p.file
	}
	return out
}
