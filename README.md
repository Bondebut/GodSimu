# EON: Gods of the Living World

เกมเทพรุ่น 0.6.0-early-access (Milestone 6): คุณเป็นเทพของผู้คนที่บริหารตัวเองได้ ในโลก 1-3 ทวีปที่มีเทพองค์อื่นอยู่ด้วย ทั้งผู้เล่นคนอื่นและเทพที่โลกเล่นเอง รับศรัทธา ใช้ปาฏิหาริย์ หนุนหลังกลุ่มการเมือง ค้าขายข้ามทะเล ผูกมิตร รับบริวาร หรือทำสงคราม มีหกเผ่า ห้าการปกครอง และเทคโนโลยีที่ผู้คนค้นพบเองจากงานที่ทำ

- [กติกาจำลองโลก](docs/world-simulation.md)
- `internal/`, `cmd/` แกนจำลองและเซิร์ฟเวอร์ (Go 1.27)
- `viewer/` หน้าจอเกม (Godot 4.8)
- `alpha/` ชุดสำหรับผู้ทดสอบ

## เล่น

ทุกอย่างรันบนเครื่องของคุณ

1. เปิดเซิร์ฟเวอร์ในโฟลเดอร์นี้

   ```sh
   go run ./cmd/server
   ```

2. เปิดโฟลเดอร์ `viewer` ใน Godot แล้วกด F5

โลกบันทึกไว้ที่ `eon-world.json` ปิดแล้วเปิดใหม่เล่นต่อได้ กด Ctrl+C เพื่อปิดเซิร์ฟเวอร์ ใช้ `-world` เลือกไฟล์อื่น และ `-port` เลือกพอร์ตอื่น (หน้าจอใช้ `godot --path viewer -- --port=...`)

### เล่นหลายคน

ลองสองคนบนเครื่องเดียว เปิดหน้าจอที่สองด้วยชื่อผู้เล่นคนละชื่อ

```sh
godot --path viewer -- --player=second
```

ให้เพื่อนในวงเครือข่ายเดียวกันเข้าร่วม เปิดเซิร์ฟเวอร์ด้วย

```sh
go run ./cmd/server -lan
```

เซิร์ฟเวอร์จะแสดงที่อยู่และรหัสเข้าร่วม ซึ่งเปลี่ยนทุกครั้งที่เปิด เพื่อนกรอกทั้งสองอย่างในหน้าจอแรกของเกม ข้อมูลที่ส่งกันไม่ได้เข้ารหัส จึงใช้เฉพาะในวงที่ไว้ใจได้ และอย่าเปิดพอร์ตนี้ออกอินเทอร์เน็ต

ผู้เล่นบนเครื่องที่เปิดเซิร์ฟเวอร์เท่านั้นที่สร้างโลกใหม่และเปลี่ยนความเร็วเวลาได้ เกมจำว่าใครเป็นเทพองค์ไหนด้วยไฟล์กุญแจที่สร้างเองในโฟลเดอร์ข้อมูลผู้ใช้ของ Godot (`player.key`) ถ้าไฟล์หายจะกลับเข้าเทพเดิมไม่ได้

### ควบคุม

ลากเพื่อเลื่อน หมุนล้อเมาส์เพื่อซูม เว้นวรรคเพื่อหยุดหรือเล่นต่อ พลังที่ต้องเลือกพื้นที่ ให้แตะบนแผนที่ กด Esc หรือคลิกขวาเพื่อยกเลิก ถ้าไม่ได้เปิดเซิร์ฟเวอร์ ยังดูโลกตัวอย่าง 25 ปีได้ โลกจาก Milestone 4 และ 5 เล่นต่อได้ จาก Milestone 3 เปิดไม่ได้

บนจอสัมผัส ลากด้วยนิ้วเดียว ซูมด้วยสองนิ้ว พลังที่ต้องเลือกพื้นที่ให้แตะครั้งแรกเพื่อเล็ง แตะซ้ำที่เดิมเพื่อใช้ ปุ่มเมนูมีคู่มือ ขนาดตัวอักษร และที่ส่งความเห็น

## สร้างชุดทดสอบ

```sh
alpha/package.sh           # dist/EON-windows.zip
alpha/package.sh android   # และ dist/EON.apk
```

ต้องมี export templates ของ Godot 4.8 (Android ต้องมี Android SDK กับ keystore ใน Editor Settings ด้วย) บน Windows ให้รันใน Git Bash `EON.exe` เปิดเซิร์ฟเวอร์ที่อยู่ในโฟลเดอร์เดียวกันเอง ขั้นตอนสำหรับผู้ทดสอบอยู่ใน [alpha/README.txt](alpha/README.txt)

## ทดลองโดยไม่เปิดเกม

```sh
go run ./cmd/simulation -seed 9 -years 60          # ตารางรายปี เทพไม่ทำอะไร
go run ./cmd/simulation -seed 9 -care              # เทพตอบคำอธิษฐานเอง
go run ./cmd/simulation -others 4 -care            # โลกที่มีเทพอื่นอีก 4 องค์ (0-8)
go run ./cmd/simulation -continents 3 -others 8    # จำนวนทวีป (1-3)
go run ./cmd/simulation -element water             # ธาตุของเทพ: nature, water, fire, earth
go run ./cmd/simulation -seed 9 -replay out.json   # บันทึกไว้เปิดในหน้าจอเกม
go run ./cmd/simulation -race dwarf                # เผ่า: human, elf, dwarf, orc, lizardfolk, insectoid
go run ./cmd/simulation -policy industry           # ตรึงนโยบาย: balanced, food, industry, trade, learning (auto = ให้สภาเลือก)
go run ./cmd/simulation -save world.json           # แล้วเล่นต่อด้วย -load world.json
go run ./cmd/loadtest                              # ผู้เล่นจำลองหลายคนกับเซิร์ฟเวอร์จริง
go test ./...
```

เปิดบันทึกของตัวเอง:

```sh
godot --path viewer -- --replay=/path/to/out.json
```

ฟอนต์ Noto Sans Thai ใช้สัญญาอนุญาต [SIL OFL 1.1](viewer/fonts/OFL.txt)
