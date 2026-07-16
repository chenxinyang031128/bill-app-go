package service

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// readPdfRows extracts tabular text data from a text-based PDF file.
// Returns rows as [][]string grouped by vertical position.
// Does NOT support scanned PDFs (images) — only PDFs with embedded text.
func readPdfRows(filePath string) ([][]string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// Verify it's a PDF
	if len(data) < 5 || string(data[:5]) != "%PDF-" {
		return nil, fmt.Errorf("not a valid PDF file")
	}

	// Extract all text with positions from all pages
	texts, err := extractPdfText(data)
	if err != nil {
		return nil, err
	}

	if len(texts) == 0 {
		return nil, fmt.Errorf("no extractable text found in PDF (may be scanned/image-based)")
	}

	return groupTextsIntoRows(texts), nil
}

type textItem struct {
	x, y   float64
	text   string
}

// extractPdfText scans all content streams in the PDF and extracts text with positions.
func extractPdfText(data []byte) ([]textItem, error) {
	// Find and decompress all stream objects
	streams := extractAllStreams(data)
	if len(streams) == 0 {
		return nil, fmt.Errorf("no content streams found in PDF")
	}

	// Parse ToUnicode CMaps from all streams (for Chinese text decoding)
	toUnicodeMaps := map[string]string{}
	for _, stream := range streams {
		cmap := parseToUnicodeCMap(stream)
		for k, v := range cmap {
			toUnicodeMaps[k] = v
		}
	}

	var items []textItem

	for _, stream := range streams {
		items = append(items, parseContentStream(stream, toUnicodeMaps)...)
	}

	return items, nil
}

// extractAllStreams finds all stream...endstream blocks and decompresses FlateDecode ones.
func extractAllStreams(data []byte) [][]byte {
	var streams [][]byte
	search := data

	for {
		idx := bytes.Index(search, []byte("stream"))
		if idx < 0 {
			break
		}

		// Skip past "stream" keyword
		start := idx + 6
		// Skip CRLF or LF after "stream"
		if start < len(search) && search[start] == '\r' {
			start++
		}
		if start < len(search) && search[start] == '\n' {
			start++
		}

		endIdx := bytes.Index(search[start:], []byte("endstream"))
		if endIdx < 0 {
			break
		}

		rawStream := search[start : start+endIdx]
		search = search[start+endIdx+len("endstream"):]

		// Try zlib decompression first (FlateDecode)
		decompressed, err := zlibDecompress(rawStream)
		if err == nil {
			streams = append(streams, decompressed)
			continue
		}

		// Maybe it's uncompressed (rare) or ASCII85
		// Check if it looks like text operators
		if looksLikeContentStream(rawStream) {
			streams = append(streams, rawStream)
		}
	}

	return streams
}

func zlibDecompress(data []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func looksLikeContentStream(data []byte) bool {
	return bytes.Contains(data, []byte("BT")) || bytes.Contains(data, []byte("Tj")) || bytes.Contains(data, []byte("TJ"))
}

// parseContentStream extracts text items with positions from a PDF content stream.
func parseContentStream(stream []byte, toUnicodeMaps map[string]string) []textItem {
	var items []textItem
	var curX, curY float64
	var textX, textY float64
	var textMatrix [6]float64 // a, b, c, d, e, f
	var lineMatrix [6]float64
	inText := false

	// Tokenize the content stream
	tokens := tokenizeContentStream(stream)
	i := 0
	for i < len(tokens) {
		tok := tokens[i]

		switch tok {
		case "BT":
			inText = true
			textMatrix = [6]float64{1, 0, 0, 1, 0, 0}
			lineMatrix = textMatrix
			textX, textY = 0, 0
			curX, curY = 0, 0

		case "ET":
			inText = false

		case "Tm":
			if i+6 < len(tokens) {
				for j := 0; j < 6; j++ {
					textMatrix[j], _ = strconv.ParseFloat(tokens[i+1+j], 64)
					lineMatrix[j] = textMatrix[j]
				}
				textX = textMatrix[4]
				textY = textMatrix[5]
				curX = textX
				curY = textY
				i += 6
			}

		case "Td":
			if i+2 < len(tokens) {
				tx, _ := strconv.ParseFloat(tokens[i+1], 64)
				ty, _ := strconv.ParseFloat(tokens[i+2], 64)
				lineMatrix[4] += tx * lineMatrix[0] + ty * lineMatrix[2]
				lineMatrix[5] += tx * lineMatrix[1] + ty * lineMatrix[3]
				textX = lineMatrix[4]
				textY = lineMatrix[5]
				curX = textX
				curY = textY
				i += 2
			}

		case "TD":
			if i+2 < len(tokens) {
				tx, _ := strconv.ParseFloat(tokens[i+1], 64)
				ty, _ := strconv.ParseFloat(tokens[i+2], 64)
				lineMatrix[5] += ty * lineMatrix[3]
				lineMatrix[4] += tx * lineMatrix[0] + ty * lineMatrix[2]
				lineMatrix[5] += tx * lineMatrix[1] + ty * lineMatrix[3]
				textX = lineMatrix[4]
				textY = lineMatrix[5]
				curX = textX
				curY = textY
				i += 2
			}

		case "T*":
			lineMatrix[5] -= 1.0 * lineMatrix[3] // approximate
			textY = lineMatrix[5]
			curY = textY

		case "Tj":
			if i+1 < len(tokens) && inText {
				s := parsePdfString(tokens[i+1], toUnicodeMaps)
				if s != "" {
					items = append(items, textItem{x: curX, y: curY, text: s})
				}
				curX += estimateTextWidth(s, textMatrix[0])
				i += 1
			}

		case "TJ":
			if i+1 < len(tokens) && inText {
				s := parseTJArray(tokens[i+1], toUnicodeMaps)
				if s != "" {
					items = append(items, textItem{x: curX, y: curY, text: s})
				}
				curX += estimateTextWidth(s, textMatrix[0])
				i += 1
			}

		case "'":
			if i+1 < len(tokens) && inText {
				lineMatrix[5] -= 1.0 * lineMatrix[3]
				curX = lineMatrix[4]
				curY = lineMatrix[5]
				s := parsePdfString(tokens[i+1], toUnicodeMaps)
				if s != "" {
					items = append(items, textItem{x: curX, y: curY, text: s})
				}
				curX += estimateTextWidth(s, textMatrix[0])
				i += 1
			}

		case "\"":
			if i+3 < len(tokens) && inText {
				i += 3
				s := parsePdfString(tokens[i], toUnicodeMaps)
				if s != "" {
					items = append(items, textItem{x: curX, y: curY, text: s})
				}
				curX += estimateTextWidth(s, textMatrix[0])
			}
		}

		i++
	}

	return items
}

// estimateTextWidth approximates text width for x-position tracking
func estimateTextWidth(s string, scale float64) float64 {
	return float64(len([]rune(s))) * 5.0 * math.Abs(scale)
}

// tokenizeContentStream splits a PDF content stream into tokens (operators and operands)
func tokenizeContentStream(stream []byte) []string {
	var tokens []string
	i := 0
	n := len(stream)

	for i < n {
		c := stream[i]

		// Skip whitespace
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' {
			i++
			continue
		}

		// String literal: ( ... )
		if c == '(' {
			s, end := readLiteralString(stream, i)
			tokens = append(tokens, s)
			i = end
			continue
		}

		// Hex string: < ... >
		if c == '<' {
			s, end := readHexString(stream, i)
			tokens = append(tokens, s)
			i = end
			continue
		}

		// Array: [ ... ]
		if c == '[' {
			s, end := readArray(stream, i)
			tokens = append(tokens, s)
			i = end
			continue
		}

		// Name: /name
		if c == '/' {
			end := i + 1
			for end < n && !isDelimiter(stream[end]) {
				end++
			}
			tokens = append(tokens, string(stream[i:end]))
			i = end
			continue
		}

		// Comment: % ...
		if c == '%' {
			for i < n && stream[i] != '\n' && stream[i] != '\r' {
				i++
			}
			continue
		}

		// Number or operator
		end := i
		for end < n && !isDelimiter(stream[end]) {
			end++
		}
		if end > i {
			tokens = append(tokens, string(stream[i:end]))
		}
		i = end
	}

	return tokens
}

func isDelimiter(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' ||
		c == '(' || c == ')' || c == '<' || c == '>' || c == '[' || c == ']' ||
		c == '{' || c == '}' || c == '/' || c == '%'
}

// readLiteralString reads a (string) handling nested parens and escapes
func readLiteralString(data []byte, start int) (string, int) {
	i := start + 1
	var buf bytes.Buffer
	depth := 1

	for i < len(data) {
		c := data[i]
		if c == '\\' {
			i++
			if i >= len(data) {
				break
			}
			esc := data[i]
			switch esc {
			case 'n':
				buf.WriteByte('\n')
			case 'r':
				buf.WriteByte('\r')
			case 't':
				buf.WriteByte('\t')
			case '\\':
				buf.WriteByte('\\')
			case '(':
				buf.WriteByte('(')
			case ')':
				buf.WriteByte(')')
			case '\n':
				// line continuation
			case '\r':
				if i+1 < len(data) && data[i+1] == '\n' {
					i++
				}
			default:
				if esc >= '0' && esc <= '7' {
					// octal escape
					octal := string(esc)
					for j := 0; j < 2 && i+1 < len(data) && data[i+1] >= '0' && data[i+1] <= '7'; j++ {
						i++
						octal += string(data[i])
					}
					val, _ := strconv.ParseInt(octal, 8, 32)
					buf.WriteByte(byte(val))
				} else {
					buf.WriteByte(esc)
				}
			}
		} else if c == '(' {
			depth++
			buf.WriteByte('(')
		} else if c == ')' {
			depth--
			if depth == 0 {
				return "(" + buf.String() + ")", i + 1
			}
			buf.WriteByte(')')
		} else {
			buf.WriteByte(c)
		}
		i++
	}

	return "(" + buf.String() + ")", i
}

// readHexString reads a <hexstring>
func readHexString(data []byte, start int) (string, int) {
	i := start + 1
	end := bytes.IndexByte(data[i:], '>')
	if end < 0 {
		return string(data[start:]), len(data)
	}
	end += i
	hexStr := string(data[i:end])
	// Remove whitespace
	hexStr = strings.ReplaceAll(hexStr, " ", "")
	hexStr = strings.ReplaceAll(hexStr, "\n", "")
	hexStr = strings.ReplaceAll(hexStr, "\r", "")
	hexStr = strings.ReplaceAll(hexStr, "\t", "")
	return "<" + hexStr + ">", end + 1
}

// readArray reads a [array] and returns it as a raw string token
func readArray(data []byte, start int) (string, int) {
	i := start + 1
	depth := 1
	for i < len(data) {
		if data[i] == '[' {
			depth++
		} else if data[i] == ']' {
			depth--
			if depth == 0 {
				return string(data[start : i+1]), i + 1
			}
		} else if data[i] == '(' {
			_, end := readLiteralString(data, i)
			i = end
			continue
		} else if data[i] == '<' {
			_, end := readHexString(data, i)
			i = end
			continue
		}
		i++
	}
	return string(data[start:]), i
}

// parsePdfString decodes a PDF string token (either literal or hex) to UTF-8
func parsePdfString(token string, toUnicodeMaps map[string]string) string {
	if len(token) == 0 {
		return ""
	}

	if token[0] == '(' {
		// Literal string
		inner := token[1 : len(token)-1]
		// Try to decode as UTF-16BE if it starts with BOM
		if len(inner) >= 2 && inner[0] == 0xFE && inner[1] == 0xFF {
			return decodeUTF16Bytes([]byte(inner[2:]))
		}
		// Otherwise treat as Latin-1/ASCII
		return string([]byte(inner))
	}

	if token[0] == '<' {
		// Hex string
		inner := token[1 : len(token)-1]
		raw, err := hex.DecodeString(inner)
		if err != nil {
			return ""
		}
		// Try UTF-16BE with BOM
		if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
			return decodeUTF16Bytes(raw[2:])
		}
		// Try to match against ToUnicode CMap
		if mapped := lookupToUnicode(token, toUnicodeMaps); mapped != "" {
			return mapped
		}
		// Fallback: if it looks like 2-byte pairs, try UTF-16BE
		if len(raw) >= 2 && len(raw)%2 == 0 && raw[0] == 0 {
			return decodeUTF16Bytes(raw)
		}
		// Treat as Latin-1
		return string(raw)
	}

	return ""
}

// parseTJArray parses a TJ array token: [(str1) -5 (str2) 10 (str3)]
func parseTJArray(token string, toUnicodeMaps map[string]string) string {
	if len(token) < 2 || token[0] != '[' {
		return ""
	}
	inner := token[1 : len(token)-1]

	// Tokenize the array content
	var result strings.Builder
	tokens := tokenizeContentStream([]byte(inner))
	for _, t := range tokens {
		if len(t) > 0 && (t[0] == '(' || t[0] == '<') {
			result.WriteString(parsePdfString(t, toUnicodeMaps))
		}
	}
	return result.String()
}

// decodeUTF16Bytes converts UTF-16BE bytes to a Go string
func decodeUTF16Bytes(b []byte) string {
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}
	var sb strings.Builder
	for i := 0; i+1 < len(b); i += 2 {
		r := rune(uint16(b[i])<<8 | uint16(b[i+1]))
		sb.WriteRune(r)
	}
	return sb.String()
}

// lookupToUnicode tries to find a hex string in the ToUnicode CMap
func lookupToUnicode(token string, toUnicodeMaps map[string]string) string {
	if v, ok := toUnicodeMaps[token]; ok {
		return v
	}
	return ""
}

// parseToUnicodeCMap extracts glyph-to-Unicode mappings from a ToUnicode CMap stream
func parseToUnicodeCMap(stream []byte) map[string]string {
	result := map[string]string{}

	// Look for bfchar sections: beginbfchar ... endbfchar
	bfRe := regexp.MustCompile(`(?s)beginbfchar\s*(.*?)\s*endbfchar`)
	matches := bfRe.FindAllSubmatch(stream, -1)
	for _, m := range matches {
		lines := strings.FieldsSeq(string(m[1]))
		_ = lines
		// Parse pairs like: <0041> <0042>
		pairRe := regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>`)
		pairs := pairRe.FindAllStringSubmatch(string(m[1]), -1)
		for _, p := range pairs {
			key := "<" + strings.ToUpper(p[1]) + ">"
			val, err := hex.DecodeString(p[2])
			if err != nil {
				continue
			}
			var s string
			if len(val) >= 2 && val[0] == 0xFE && val[1] == 0xFF {
				s = decodeUTF16Bytes(val[2:])
			} else if len(val)%2 == 0 {
				s = decodeUTF16Bytes(val)
			} else {
				s = string(val)
			}
			result[key] = s
		}
	}

	// Look for bfrange sections: beginbfrange ... endbfrange
	rangeRe := regexp.MustCompile(`(?s)beginbfrange\s*(.*?)\s*endbfrange`)
	ranges := rangeRe.FindAllSubmatch(stream, -1)
	for _, m := range ranges {
		rangePairRe := regexp.MustCompile(`<([0-9A-Fa-f]+)>\s*<([0-9A-Fa-f]+)>\s*(?:<([0-9A-Fa-f]+)>|\[([^\]]*)\])`)
		pairs := rangePairRe.FindAllStringSubmatch(string(m[1]), -1)
		for _, p := range pairs {
			start, err1 := strconv.ParseUint(p[1], 16, 32)
			end, err2 := strconv.ParseUint(p[2], 16, 32)
			if err1 != nil || err2 != nil {
				continue
			}
			if p[3] != "" {
				// Single destination range
				destStart, err := strconv.ParseUint(p[3], 16, 32)
				if err != nil {
					continue
				}
				for ch := start; ch <= end; ch++ {
					key := fmt.Sprintf("<%04X>", ch)
					uc := destStart + (ch - start)
					result[key] = string(rune(uc))
				}
			} else if p[4] != "" {
				// Array of destinations
				destRe := regexp.MustCompile(`<([0-9A-Fa-f]+)>`)
				dests := destRe.FindAllStringSubmatch(p[4], -1)
				idx := 0
				for ch := start; ch <= end && idx < len(dests); ch++ {
					key := fmt.Sprintf("<%04X>", ch)
					val, err := hex.DecodeString(dests[idx][1])
					if err == nil {
						var s string
						if len(val) >= 2 && val[0] == 0xFE && val[1] == 0xFF {
							s = decodeUTF16Bytes(val[2:])
						} else if len(val)%2 == 0 {
							s = decodeUTF16Bytes(val)
						} else {
							s = string(val)
						}
						result[key] = s
					}
					idx++
				}
			}
		}
	}

	return result
}

// groupTextsIntoRows groups text items by similar y-coordinates and sorts by x within each row.
func groupTextsIntoRows(items []textItem) [][]string {
	if len(items) == 0 {
		return nil
	}

	// Sort by y descending (top to bottom in PDF coords is high to low)
	sort.Slice(items, func(i, j int) bool {
		if math.Abs(items[i].y-items[j].y) > 3.0 {
			return items[i].y > items[j].y
		}
		return items[i].x < items[j].x
	})

	// Group by y proximity (within 5 units = same row)
	var rows [][]textItem
	var currentRow []textItem
	currentY := items[0].y

	for _, item := range items {
		if math.Abs(item.y-currentY) > 5.0 {
			if len(currentRow) > 0 {
				// Sort by x within row
				sort.Slice(currentRow, func(i, j int) bool {
					return currentRow[i].x < currentRow[j].x
				})
				rows = append(rows, currentRow)
			}
			currentRow = []textItem{item}
			currentY = item.y
		} else {
			currentRow = append(currentRow, item)
		}
	}
	if len(currentRow) > 0 {
		sort.Slice(currentRow, func(i, j int) bool {
			return currentRow[i].x < currentRow[j].x
		})
		rows = append(rows, currentRow)
	}

	// Convert to [][]string, merging items that are very close in x
	var result [][]string
	for _, row := range rows {
		var cells []string
		var cellBuf strings.Builder
		lastX := -999.0

		for _, item := range row {
			if item.x-lastX > 3.0 && cellBuf.Len() > 0 {
				cells = append(cells, strings.TrimSpace(cellBuf.String()))
				cellBuf.Reset()
			}
			if cellBuf.Len() > 0 {
				cellBuf.WriteByte(' ')
			}
			cellBuf.WriteString(item.text)
			lastX = item.x + estimateTextWidth(item.text, 1)
		}
		if cellBuf.Len() > 0 {
			cells = append(cells, strings.TrimSpace(cellBuf.String()))
		}
		if len(cells) > 0 {
			result = append(result, cells)
		}
	}

	return result
}
