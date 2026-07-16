package service

import (
	"encoding/binary"
	"math"
	"strconv"
	"testing"
)

func TestDecodeRK_Integer(t *testing.T) {
	tests := []struct {
		name string
		rk   uint32
		want string
	}{
		{"zero", 0, "0"},
		{"positive 50", 50 << 2, "50"},
		{"positive 100", 100 << 2, "100"},
		{"positive 1000", 1000 << 2, "1000"},
		{"positive with /100: 12.50", 1250<<2 | 0x02, "12.5"},
		{"negative -50", uint32(1073741774) << 2, "-50"},
		{"negative -100", uint32(1073741724) << 2, "-100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decodeRK(tt.rk)
			if got != tt.want {
				t.Errorf("decodeRK(0x%08X) = %q, want %q", tt.rk, got, tt.want)
			}
		})
	}
}

func TestDecodeRK_Double(t *testing.T) {
	values := []float64{1200.50, 100.0, 0.99, 3.14, 500.25, 9999.99}
	for _, v := range values {
		t.Run(strconv.FormatFloat(v, 'f', -1, 64), func(t *testing.T) {
			bits := math.Float64bits(v)
			high32 := uint32(bits >> 32)
			rk := (high32 & 0xFFFFFFFC) | 1 // bit 0 = 1 (double)
			got := decodeRK(rk)
			gotF, err := strconv.ParseFloat(got, 64)
			if err != nil {
				t.Fatalf("decodeRK returned %q which is not a number", got)
			}
			// RK double format zeros the lowest 2 bits of the mantissa's high word,
			// causing inherent precision loss (~2^-18 relative). Use a loose tolerance.
			if math.Abs(gotF-v) > 1e-3*math.Max(1, math.Abs(v)) {
				t.Errorf("decodeRK(0x%08X) = %v, want ~%v", rk, gotF, v)
			}
		})
	}
}

func TestDecodeRK_DoubleWithDivide100(t *testing.T) {
	value := 1200.50
	bits := math.Float64bits(value)
	high32 := uint32(bits >> 32)
	rk := (high32 & 0xFFFFFFFC) | 0x03 // bit 0 = 1 (double), bit 1 = 1 (/100)
	got := decodeRK(rk)
	gotF, err := strconv.ParseFloat(got, 64)
	if err != nil {
		t.Fatalf("decodeRK returned %q which is not a number", got)
	}
	want := value / 100
	if math.Abs(gotF-want) > 1e-6 {
		t.Errorf("decodeRK(0x%08X) = %v, want ~%v", rk, gotF, want)
	}
}

func TestDecodeRK_BugRepro_Price1200_50(t *testing.T) {
	// Reproduces the original bug: price 1200.50 stored as RK double
	// was being parsed as 0 due to missing << 32 shift in decodeRK.
	price := 1200.50
	bits := math.Float64bits(price)
	high32 := uint32(bits >> 32)
	rk := (high32 & 0xFFFFFFFC) | 1

	got := decodeRK(rk)
	gotF, err := strconv.ParseFloat(got, 64)
	if err != nil {
		t.Fatalf("decodeRK returned %q, not a number", got)
	}
	if gotF == 0 {
		t.Fatalf("BUG: decodeRK(0x%08X) returned 0, expected ~%v", rk, price)
	}
	if math.Abs(gotF-price) > 1e-6 {
		t.Errorf("decodeRK(0x%08X) = %v, want ~%v", rk, gotF, price)
	}
}

func TestParseBIFF8_MulRK(t *testing.T) {
	// Construct a minimal BIFF8 stream with one MULRK record containing two cells:
	// Row 0, Col 0 = 100.0 (RK double), Col 1 = 200.0 (RK double)
	rkDouble := func(v float64) uint32 {
		bits := math.Float64bits(v)
		high32 := uint32(bits >> 32)
		return (high32 & 0xFFFFFFFC) | 1
	}

	rk0 := rkDouble(100.0) // 0x40590001
	rk1 := rkDouble(200.0) // 0x40690001

	// MULRK record data: row(2) + colFirst(2) + [XF(2)+RK(4)]*N + colLast(2)
	data := make([]byte, 0)
	data = binary.LittleEndian.AppendUint16(data, 0) // row 0
	data = binary.LittleEndian.AppendUint16(data, 0) // colFirst 0
	// Entry 0: XF + RK
	data = binary.LittleEndian.AppendUint16(data, 0) // XF
	data = binary.LittleEndian.AppendUint32(data, rk0)
	// Entry 1: XF + RK
	data = binary.LittleEndian.AppendUint16(data, 0) // XF
	data = binary.LittleEndian.AppendUint32(data, rk1)
	// colLast
	data = binary.LittleEndian.AppendUint16(data, 1) // colLast 1

	// Wrap in BIFF8 record header
	rec := make([]byte, 0)
	rec = binary.LittleEndian.AppendUint16(rec, recMulRK)
	rec = binary.LittleEndian.AppendUint16(rec, uint16(len(data)))
	rec = append(rec, data...)

	rows, err := parseBIFF8(rec)
	if err != nil {
		t.Fatalf("parseBIFF8 failed: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("expected at least 1 row")
	}

	v0, _ := strconv.ParseFloat(rows[0][0], 64)
	v1, _ := strconv.ParseFloat(rows[0][1], 64)
	if math.Abs(v0-100.0) > 1e-6 {
		t.Errorf("cell[0][0] = %v, want 100", v0)
	}
	if math.Abs(v1-200.0) > 1e-6 {
		t.Errorf("cell[0][1] = %v, want 200", v1)
	}
}
