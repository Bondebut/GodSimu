# EON: Gods of the Living World

ต้นแบบเกมเทพ (Milestone 3): คุณเป็นเทพของหมู่บ้านมนุษย์ เอลฟ์ หรือคนแคระที่บริหารตัวเองได้ รับศรัทธา ตอบคำอธิษฐาน ใช้ปาฏิหาริย์ แล้วดูว่าศาสนาและอารยธรรมจะกลายเป็นอะไร

- [กติกาจำลองโลก](docs/world-simulation.md)
- `internal/`, `cmd/` แกนจำลองและเซิร์ฟเวอร์ (Go 1.27)
- `viewer/` หน้าจอเกม (Godot 4.8)

## เล่น

ทุกอย่างรันบนเครื่องของคุณ

1. เปิดเซิร์ฟเวอร์ในโฟลเดอร์นี้

   ```sh
   go run ./cmd/server
   ```

2. เปิดโฟลเดอร์ `viewer` ใน Godot แล้วกด F5

โลกบันทึกไว้ที่ `eon-world.json` ปิดแล้วเปิดใหม่เล่นต่อได้ กด Ctrl+C เพื่อปิดเซิร์ฟเวอร์ ใช้ `-world` เลือกไฟล์อื่น และ `-port` เลือกพอร์ตอื่น (หน้าจอใช้ `godot --path viewer -- --port=...`)

ลากเพื่อเลื่อน หมุนล้อเมาส์เพื่อซูม เว้นวรรคเพื่อหยุดหรือเล่นต่อ พลังที่ต้องเลือกพื้นที่ ให้แตะบนแผนที่ กด Esc หรือคลิกขวาเพื่อยกเลิก ถ้าไม่ได้เปิดเซิร์ฟเวอร์ ยังดูโลกตัวอย่าง 60 ปีได้

## ทดลองโดยไม่เปิดเกม

```sh
go run ./cmd/simulation -seed 9 -years 60          # ตารางรายปี เทพไม่ทำอะไร
go run ./cmd/simulation -seed 9 -care              # เทพตอบคำอธิษฐานเอง
go run ./cmd/simulation -element water             # ธาตุของเทพ: nature, water, fire, earth
go run ./cmd/simulation -seed 9 -replay out.json   # บันทึกไว้เปิดในหน้าจอเกม
go run ./cmd/simulation -race dwarf                # เผ่า: human, elf, dwarf
go run ./cmd/simulation -policy industry           # ตรึงนโยบาย: balanced, food, industry (auto = ให้สภาเลือก)
go run ./cmd/simulation -save world.json           # แล้วเล่นต่อด้วย -load world.json
go test ./...
```

เปิดบันทึกของตัวเอง:

```sh
godot --path viewer -- --replay=/path/to/out.json
```

ฟอนต์ Noto Sans Thai ใช้สัญญาอนุญาต [SIL OFL 1.1](viewer/fonts/OFL.txt)
