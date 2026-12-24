# EON: Gods of the Living World

ต้นแบบอารยธรรม (Milestone 2): หมู่บ้านของมนุษย์ เอลฟ์ หรือคนแคระ ที่มีครอบครัว อาชีพ โรงงาน ตลาด และสภาที่เลือกนโยบายเองได้โดยไม่มีผู้เล่นสั่ง

- [กติกาจำลองโลก](docs/world-simulation.md)
- `internal/`, `cmd/` แกนจำลอง (Go 1.27)
- `viewer/` หน้าจอดูโลก (Godot 4.8)

## รัน

```sh
go run ./cmd/simulation -seed 9 -years 60          # ตารางรายปี
go run ./cmd/simulation -seed 9 -replay out.json   # บันทึกไว้เปิดในหน้าจอดูโลก
go run ./cmd/simulation -race dwarf                # เผ่า: human, elf, dwarf
go run ./cmd/simulation -policy industry           # ตรึงนโยบาย: balanced, food, industry (auto = ให้สภาเลือก)
go run ./cmd/simulation -save world.json           # แล้วเล่นต่อด้วย -load world.json
go test ./...
```

เปิดหน้าจอดูโลก: เปิดโฟลเดอร์ `viewer` ใน Godot แล้วกด F5 จะเล่นโลกตัวอย่าง 60 ปี ลากเพื่อเลื่อน หมุนล้อเมาส์เพื่อซูม

เปิดบันทึกของตัวเอง:

```sh
godot --path viewer -- --replay=/path/to/out.json
```

ฟอนต์ Noto Sans Thai ใช้สัญญาอนุญาต [SIL OFL 1.1](viewer/fonts/OFL.txt)
