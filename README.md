BAHTTEXT

bahttext is a precise and efficient Go package designed to convert high-precision decimal values (leveraging github.com/shopspring/decimal) into their correct Thai currency text representation (Baht Text)

Getting Started

✨ Key Features
Decimal Precision: Utilizes the github.com/shopspring/decimal package for accurate handling of currency and fractional parts (satang).

Large Number Support: Employs math/big to correctly process integers exceeding standard 10 
18
  limits (trillions of trillions).

Thai Chunking Logic: Correctly implements the Thai system of reading numbers in 6-digit blocks and linking them with the appropriate repetition of the "larn" (ล้าน) unit (e.g., ล้าน, ล้านล้าน, ล้านล้านล้าน).

Special Cases: Handles Thai phonetic rules, including "yee-sip" (ยี่สิบ) for the number 20 and "et" (เอ็ด) for the final unit digit of the Baht amount.

Currency Formatting: Appends the correct "baht" (บาท) and "satang" (สตางค์), and "thuan" (ถ้วน - exactly) suffixes.

Installing
This package depends on the decimal library:

go get github.com/shopspring/decimal
# Then run: go mod tidy


Usage
