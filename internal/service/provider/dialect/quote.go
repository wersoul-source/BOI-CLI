package dialect

import (
	"regexp"
	"strings"
)

var (
	// fenceOpen is a line that opens a Markdown code block. Any indentation,
	// block quote or list marker is accepted before it: missing a fence would
	// run an example, while seeing one too many only leaves a call as text.
	fenceOpen = regexp.MustCompile("^[ \\t>]*(?:(?:[-*+]|[0-9]+[.)])[ \\t]+)*(`{3,}|~{3,})(.*)$")
	fenceRun  = regexp.MustCompile("^[ \\t>]*(`{3,}|~{3,})(.*)$")
)

// scan reports which markup blocks are quoted as code, in a fenced block or an
// inline code span, and whether the reply holds anything besides blocks and
// the fences around them. blocks are ordered and do not overlap. The inside of
// a block is never read, so a fence in a call's argument is only data.
func scan(content string, blocks [][]int) (quoted []bool, prose bool) {
	quoted = make([]bool, len(blocks))
	var other strings.Builder
	fence := "" // the marker of the open code block
	lineStart := true
	for pos, next := 0, 0; pos < len(content); {
		if next < len(blocks) && pos == blocks[next][0] {
			end := blocks[next][1]
			quoted[next] = fence != "" || inlineCode(content, pos, end)
			next++
			pos, lineStart = end, false
			// Models often close the fence on the call's last line.
			line, _, _ := strings.Cut(content[pos:], "\n")
			if run := fenceRun.FindStringSubmatchIndex(line); fence != "" && run != nil && strings.HasPrefix(line[run[2]:run[3]], fence) {
				fence = ""
				pos += run[3]
			}
			continue
		}
		end, newline := len(content), false
		if i := strings.IndexByte(content[pos:], '\n'); i >= 0 {
			end, newline = pos+i, true
		}
		if next < len(blocks) && blocks[next][0] <= end {
			end, newline = blocks[next][0], false
		}
		segment := strings.TrimRight(content[pos:end], "\r")
		marker := false
		if lineStart && fence == "" {
			if m := fenceOpen.FindStringSubmatch(segment); m != nil && (m[1][0] == '~' || !strings.Contains(m[2], "`")) {
				fence, marker = m[1], true
			}
		} else if lineStart {
			if m := fenceRun.FindStringSubmatch(segment); m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "" {
				fence, marker = "", true
			}
		}
		if !marker {
			other.WriteString(segment)
		}
		pos, lineStart = end, newline
		if newline {
			pos++
		}
	}
	return quoted, strings.Trim(other.String(), " \t\r\n`>") != ""
}

func inlineCode(content string, start, end int) bool {
	return start > 0 && content[start-1] == '`' && (end == len(content) || content[end] == '`')
}

// requested returns the blocks that ask for a call. A quoted block next to
// prose is an example; whether that prose introduces a real call cannot be
// told apart, and running a call nobody asked for is the worse mistake. When
// the reply is nothing but quoted markup there is nothing it could illustrate,
// so it is the call itself, as some models write it; whole is then true.
func requested(content string, blocks [][]int) (live [][]int, whole bool) {
	quoted, prose := scan(content, blocks)
	if !prose {
		return blocks, true
	}
	for i, block := range blocks {
		if !quoted[i] {
			live = append(live, block)
		}
	}
	return live, false
}
