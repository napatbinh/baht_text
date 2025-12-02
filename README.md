# **BAHTTEXT**

`bahttext` is a **precise and efficient Go package** designed to convert high-precision decimal values into their correct **Thai currency text representation (Baht Text)**. It leverages [`github.com/shopspring/decimal`](https://github.com/shopspring/decimal) for accurate handling of currency and fractional parts (satang).

---

## **✨ Key Features**

- **Decimal Precision:** Uses [`shopspring/decimal`](https://github.com/shopspring/decimal) to handle currency amounts accurately, including fractional satang.  
- **Large Number Support:** Uses `math/big` to correctly process integers beyond `10^18` (trillions of trillions).  
- **Thai Chunking Logic:** Implements the Thai system of reading numbers in **6-digit blocks**, linking them with the appropriate repetition of the **“ล้าน”** unit (e.g., ล้าน, ล้านล้าน, ล้านล้านล้าน).  
- **Special Cases Handling:** Correctly handles Thai phonetic rules such as:
  - **“ยี่สิบ” (yee-sip)** for 20  
  - **“เอ็ด” (et)** for the final unit digit of the Baht amount  
- **Currency Formatting:** Automatically appends **“บาท”**, **“สตางค์”**, and **“ถ้วน”** suffixes.  

---

## **Installing**

```bash
# ติดตั้ง dependency
go get github.com/shopspring/decimal

# tidy โมดูล
go mod tidy

# รันโปรแกรม Go
go run main.go
```
---

## **Usage**

```go
package main

import (
    "fmt"

    "github.com/shopspring/decimal"
    "your_module_path/bahttext"
)

func main() {
    // สร้างจำนวนเงิน decimal
    amount := decimal.NewFromFloat(123456.78)

    // แปลงเป็นคำอ่านไทย
    text := bahttext.BahtText(amount)

    fmt.Println(text)
    // Output: หนึ่งแสนสองหมื่นสามพันสี่ร้อยห้าสิบหกบาทเจ็ดสิบแปดสตางค์
}
```