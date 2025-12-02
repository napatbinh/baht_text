package bahttext

import (
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

var (
	thaiNums  = []string{"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}
	thaiUnits = []string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน"}
)

// chunkToThai แปลง integer ≤ 999999 เป็นข้อความไทย
func chunkToThai(n *big.Int) string {
	zero := big.NewInt(0)
	if n.Cmp(zero) == 0 {
		return ""
	}

	digits := []int{}
	temp := new(big.Int).Set(n)
	ten := big.NewInt(10)
	for temp.Cmp(zero) > 0 {
		mod := new(big.Int)
		temp.DivMod(temp, ten, mod)
		digits = append(digits, int(mod.Int64()))
	}

	result := ""
	length := len(digits)
	for i := length - 1; i >= 0; i-- {
		d := digits[i]
		pos := i
		if d == 0 {
			continue
		}

		// หลักสิบ
		if pos == 1 {
			if d == 1 {
				result += "สิบ"
				continue
			}
			if d == 2 {
				result += "ยี่สิบ"
				continue
			}
		}

		// หลักหน่วย (เอ็ด)
		if pos == 0 && d == 1 && length > 1 {
			result += "เอ็ด"
			continue
		}

		result += thaiNums[d] + thaiUnits[pos]
	}
	return result
}

// splitChunksBig แบ่ง *big.Int เป็น chunks 6 หลักจากขวา
func splitChunksBig(n *big.Int) []*big.Int {
	million := big.NewInt(1000000)
	zero := big.NewInt(0)
	var chunks []*big.Int

	temp := new(big.Int).Set(n)
	for temp.Cmp(zero) > 0 {
		mod := new(big.Int)
		temp.DivMod(temp, million, mod)
		chunks = append([]*big.Int{mod}, chunks...) // prepend
	}

	if len(chunks) == 0 {
		chunks = []*big.Int{big.NewInt(0)}
	}

	return chunks
}

// intToThaiBig แปลง *big.Int เป็นข้อความไทย รองรับล้านล้านล้าน
func intToThaiBig(n *big.Int) string {
	chunks := splitChunksBig(n)
	total := len(chunks)
	result := ""

	for i, chunk := range chunks {
		if chunk.Cmp(big.NewInt(0)) == 0 {
			continue
		}

		result += chunkToThai(chunk)

		// ต่อ "ล้าน" ตาม chunk ด้านหลัง
		millionCount := total - i - 1
		if millionCount > 0 {
			result += strings.Repeat("ล้าน", millionCount)
		}
	}

	return result
}

// BahtText แปลง decimal เป็นข้อความไทยพร้อมบาทและสตางค์
func BahtText(d decimal.Decimal) string {
	intPart := d.Truncate(0)
	intBig := intPart.BigInt()

	frac := d.Sub(intPart)
	satang := frac.Mul(decimal.NewFromInt(100)).Round(0).BigInt()

	// กรณีจำนวนเต็ม = 0
	if intBig.Cmp(big.NewInt(0)) == 0 {
		if satang.Cmp(big.NewInt(0)) == 0 {
			return thaiNums[0] + "บาทถ้วน"
		}

		return thaiNums[0] + "บาท" + chunkToThai(satang) + "สตางค์"
	}

	// อ่านจำนวนเต็ม
	intText := intToThaiBig(intBig)

	// แก้ไขกรณีตัวเลขลงท้ายด้วย 1 ต้องเป็น "เอ็ด"
	if endsWithOneButNotTen(intBig) {
		intText = replaceLastOneWithEd(intText)
	}

	result := intText + "บาท"

	if satang.Cmp(big.NewInt(0)) == 0 {
		return result + "ถ้วน"
	}

	return result + chunkToThai(satang) + "สตางค์"
}

// ตรวจว่าจำนวนลงท้ายด้วย 1 แต่ไม่ใช่ 11
func endsWithOneButNotTen(n *big.Int) bool {
	s := n.String()
	l := len(s)
	if l <= 1 { // ถ้ามี 1 หลัก ไม่ต้องเป็นเอ็ด
		return false
	}
	if s[l-1] != '1' {
		return false
	}
	// ตรวจ 2 หลักสุดท้าย = 11
	if s[l-2] == '1' {
		return false
	}
	return true
}

// แทน "หนึ่ง" ตัวสุดท้ายเป็น "เอ็ด"
func replaceLastOneWithEd(s string) string {
	if strings.HasSuffix(s, "หนึ่ง") {
		return s[:len(s)-len("หนึ่ง")] + "เอ็ด"
	}
	return s
}
