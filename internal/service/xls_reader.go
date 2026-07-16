package service

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"github.com/richardlehane/mscfb"
)

// readXlsRows reads an .xls (BIFF8) file and returns rows as [][]string.
// Supports SST strings, LABELSST, NUMBER, RK, MULRK, LABEL, and BLANK records.
func readXlsRows(filePath string) ([][]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	doc, err := mscfb.New(f)
	if err != nil {
		return nil, fmt.Errorf("not a valid OLE2/Compound file: %w", err)
	}

	// Find the Workbook stream (or "Book" for older files)
	var workbook io.Reader
	for entry, err := doc.Next(); err == nil; entry, err = doc.Next() {
		if entry.Name == "Workbook" || entry.Name == "Book" {
			workbook = entry
			break
		}
	}
	if workbook == nil {
		return nil, fmt.Errorf("no Workbook stream found in OLE2 file")
	}

	data, err := io.ReadAll(workbook)
	if err != nil {
		return nil, fmt.Errorf("failed to read workbook stream: %w", err)
	}

	return parseBIFF8(data)
}

const (
	recBOF        = 0x0809
	recEOF        = 0x000A
	recSST        = 0x00FC
	recContinue    = 0x003C
	recLabelSST   = 0x00FD
	recNumber     = 0x0203
	recRK         = 0x027E
	recMulRK      = 0x00BD
	recBlank      = 0x0201
	recMulBlank   = 0x00BE
	recLabel      = 0x0204
	recDimensions = 0x0200
)

func parseBIFF8(data []byte) ([][]string, error) {
	offset := 0
	sst := []string{}
	rowMap := map[int]map[int]string{}
	maxRow := -1
	maxCol := -1

	for offset+4 <= len(data) {
		recType := binary.LittleEndian.Uint16(data[offset:])
		recLen := int(binary.LittleEndian.Uint16(data[offset+2:]))
		offset += 4

		if offset+recLen > len(data) {
			break
		}

		recData := data[offset : offset+recLen]
		offset += recLen

		switch recType {
		case recSST:
			sstData := recData
			// Consume Continue records that extend the SST
			for offset+4 <= len(data) {
				nextType := binary.LittleEndian.Uint16(data[offset:])
				nextLen := int(binary.LittleEndian.Uint16(data[offset+2:]))
				if nextType != recContinue {
					break
				}
				sstData = append(sstData, data[offset+4:offset+4+nextLen]...)
				offset += 4 + nextLen
			}
			sst = parseSST(sstData)

		case recDimensions:
			if len(recData) >= 8 {
				lastRow := int(binary.LittleEndian.Uint32(recData[4:8]))
				if lastRow > maxRow {
					maxRow = lastRow
				}
				lastCol := int(binary.LittleEndian.Uint16(recData[6:8]))
				if lastCol > maxCol {
					maxCol = lastCol
				}
			}

		case recLabelSST:
			if len(recData) >= 10 {
				row := int(binary.LittleEndian.Uint16(recData[0:2]))
				col := int(binary.LittleEndian.Uint16(recData[2:4]))
				sstIdx := int(binary.LittleEndian.Uint32(recData[6:10]))
				val := ""
				if sstIdx >= 0 && sstIdx < len(sst) {
					val = sst[sstIdx]
				}
				setCell(rowMap, &maxRow, &maxCol, row, col, val)
			}

		case recNumber:
			if len(recData) >= 14 {
				row := int(binary.LittleEndian.Uint16(recData[0:2]))
				col := int(binary.LittleEndian.Uint16(recData[2:4]))
				bits := binary.LittleEndian.Uint64(recData[6:14])
				val := formatFloat(math.Float64frombits(bits))
				setCell(rowMap, &maxRow, &maxCol, row, col, val)
			}

		case recRK:
			if len(recData) >= 10 {
				row := int(binary.LittleEndian.Uint16(recData[0:2]))
				col := int(binary.LittleEndian.Uint16(recData[2:4]))
				rkVal := binary.LittleEndian.Uint32(recData[6:10])
				val := decodeRK(rkVal)
				setCell(rowMap, &maxRow, &maxCol, row, col, val)
			}

		case recMulRK:
			if len(recData) >= 6 {
				row := int(binary.LittleEndian.Uint16(recData[0:2]))
				colFirst := int(binary.LittleEndian.Uint16(recData[2:4]))
				rkEntries := (len(recData) - 6) / 6
				for i := 0; i < rkEntries; i++ {
					base := 4 + i*6
					if base+6 > len(recData) {
						break
					}
					rkVal := binary.LittleEndian.Uint32(recData[base+2 : base+6])
					val := decodeRK(rkVal)
					setCell(rowMap, &maxRow, &maxCol, row, colFirst+i, val)
				}
			}

		case recLabel:
			if len(recData) >= 8 {
				row := int(binary.LittleEndian.Uint16(recData[0:2]))
				col := int(binary.LittleEndian.Uint16(recData[2:4]))
				strLen := int(binary.LittleEndian.Uint16(recData[6:8]))
				flags := byte(0)
				if len(recData) > 8 {
					flags = recData[8]
				}
				wide := flags&0x01 != 0
				var val string
				if wide {
					rawStart := 9
					avail := len(recData) - rawStart
					byteLen := strLen * 2
					if byteLen > avail {
						byteLen = avail
					}
					val = decodeUTF16(recData[rawStart : rawStart+byteLen])
				} else {
					rawStart := 9
					avail := len(recData) - rawStart
					if strLen > avail {
						strLen = avail
					}
					val = string(recData[rawStart : rawStart+strLen])
				}
				setCell(rowMap, &maxRow, &maxCol, row, col, val)
			}

		case recBlank, recMulBlank:
			// empty cells — skip
		}
	}

	if maxRow < 0 {
		return nil, fmt.Errorf("no cell data found in .xls file")
	}

	rows := make([][]string, maxRow+1)
	for r := 0; r <= maxRow; r++ {
		row := make([]string, maxCol+1)
		if cells, ok := rowMap[r]; ok {
			for c, v := range cells {
				if c < len(row) {
					row[c] = v
				}
			}
		}
		rows[r] = row
	}
	return rows, nil
}

func setCell(rowMap map[int]map[int]string, maxRow, maxCol *int, row, col int, val string) {
	if row > *maxRow {
		*maxRow = row
	}
	if col > *maxCol {
		*maxCol = col
	}
	if _, ok := rowMap[row]; !ok {
		rowMap[row] = map[int]string{}
	}
	rowMap[row][col] = val
}

// parseSST parses the Shared String Table (including Continue records already merged in)
func parseSST(data []byte) []string {
	if len(data) < 8 {
		return nil
	}
	cstUnique := int(binary.LittleEndian.Uint32(data[4:8]))
	result := make([]string, 0, cstUnique)
	offset := 8

	for i := 0; i < cstUnique && offset < len(data); i++ {
		if offset+3 > len(data) {
			break
		}
		charCount := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2
		flags := data[offset]
		offset++
		wide := flags&0x01 != 0
		hasExt := flags&0x02 != 0

		extCount := 0
		if hasExt {
			if offset+2 > len(data) {
				break
			}
			extCount = int(binary.LittleEndian.Uint16(data[offset : offset+2]))
			offset += 2
		}

		byteLen := charCount
		if wide {
			byteLen = charCount * 2
		}
		if offset+byteLen > len(data) {
			byteLen = len(data) - offset
		}

		var s string
		if wide {
			s = decodeUTF16(data[offset : offset+byteLen])
		} else {
			s = string(data[offset : offset+byteLen])
		}
		offset += byteLen

		// Skip extended format runs (4 bytes each)
		for j := 0; j < extCount && offset+4 <= len(data); j++ {
			offset += 4
		}

		result = append(result, s)
	}
	return result
}

func decodeUTF16(b []byte) string {
	if len(b)%2 != 0 {
		b = b[:len(b)-1]
	}
	var sb strings.Builder
	for i := 0; i+1 < len(b); i += 2 {
		r := rune(binary.LittleEndian.Uint16(b[i : i+2]))
		sb.WriteRune(r)
	}
	return sb.String()
}

// decodeRK decodes an RK packed number
// Bit 0: 0=integer, 1=double (lower 30 bits shifted left 2)
// Bit 1: divide by 100
func decodeRK(rk uint32) string {
	isDouble := rk&0x01 != 0
	isHundred := rk&0x02 != 0

	if !isDouble {
		// Integer: bits 2-31 contain a 30-bit signed integer (two's complement).
		// Clear flag bits, convert to int32 (sign bit at bit 31), then arithmetic
		// shift right by 2 to sign-extend into 32 bits.
		val := int32(rk&0xFFFFFFFC) >> 2
		if isHundred {
			return fmt.Sprintf("%g", float64(val)/100)
		}
		return fmt.Sprintf("%d", val)
	}

	// Double: bits 2-31 contain the most significant 30 bits of a 64-bit IEEE 754
	// double. Clear the 2 flag bits, shift left 32 to form the high 32 bits of the
	// double (low 32 bits are implicitly 0). The sign bit at bit 31 of RK becomes
	// bit 63 of the 64-bit double automatically — no manual sign extension needed.
	cleared := uint64(rk&0xFFFFFFFC) << 32
	val := math.Float64frombits(cleared)
	if isHundred {
		val /= 100
	}
	return formatFloat(val)
}

func formatFloat(val float64) string {
	if val == float64(int64(val)) && val < 1e15 && val > -1e15 {
		return fmt.Sprintf("%d", int64(val))
	}
	return fmt.Sprintf("%g", val)
}
