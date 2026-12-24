extends RefCounted
## Every word the player reads, by the key the simulation uses.

const SEASONS := ["ฤดูใบไม้ผลิ", "ฤดูร้อน", "ฤดูใบไม้ร่วง", "ฤดูหนาว"]
const TIERS := {
	"abandoned": "ร้าง", "outpost": "จุดตั้งถิ่นฐาน", "village": "หมู่บ้าน", "town": "เมือง",
}
const TIER_BY_NUMBER := ["abandoned", "outpost", "village", "town"]
const RACES := {"human": "มนุษย์", "elf": "เอลฟ์", "dwarf": "คนแคระ"}
const POLICIES := {"balanced": "สมดุล", "food": "อาหารมาก่อน", "industry": "เน้นอุตสาหกรรม"}
const POLICY_BY_NUMBER := ["balanced", "food", "industry"]
const JOBS := {
	"farmer": "ชาวนา", "forager": "หาของป่า", "woodcutter": "คนตัดไม้", "builder": "ช่างก่อสร้าง",
	"miner": "คนงานเหมือง", "sawyer": "ช่างเลื่อย", "smith": "ช่างโลหะ", "merchant": "พ่อค้า",
	"priest": "นักบวช", "none": "เด็กและผู้สูงอายุ",
}
const JOB_BY_NUMBER := [
	"none", "farmer", "forager", "woodcutter", "builder", "miner", "sawyer", "smith", "merchant", "priest",
]
const GOODS := ["อาหาร", "ไม้", "หิน", "ไม้แปรรูป", "แร่เหล็ก", "ถ่าน", "เหล็ก", "เครื่องมือ"]
const BUILDINGS := {
	"sawmill": "โรงเลื่อย", "quarry": "บ่อหิน", "granary": "ยุ้งฉาง", "market": "ตลาด", "mine": "เหมืองเหล็ก",
	"kiln": "เตาเผาถ่าน", "smelter": "โรงหลอม", "smithy": "โรงตีเหล็ก", "town_hall": "ศาลากลาง", "temple": "วิหาร",
}
const BUILDING_BY_NUMBER := [
	"none", "sawmill", "quarry", "granary", "market", "mine", "kiln", "smelter", "smithy", "town_hall", "temple",
]

const POWERS := {
	"fertility": ["ดินอุดม", "คืนความอุดมสมบูรณ์ให้ดินรอบจุดที่เลือก ไม่เกินที่ดินผืนนั้นเคยมี"],
	"growth": ["ป่างอกงาม", "ป่ารอบจุดที่เลือกโตขึ้นทันทีหนึ่งในสี่ของป่าเต็ม"],
	"hearth": ["ไฟอุ่น", "ทุกบ้านอบอุ่นและใช้ฟืนน้อยลง 45 วัน"],
	"rain": ["เรียกฝน", "ฝนตก 40 วัน จากนั้นฟ้าจะแล้งกว่าปกติเล็กน้อยอีก 60 วัน"],
	"shield": ["เกราะคุ้มเมือง", "คนตายจากความอดและความหนาวลดลงครึ่งหนึ่ง และอาคารไม่ทรุดโทรม 90 วัน"],
	"restore": ["ฟื้นฟูเมือง", "ซ่อมทุกอาคาร สร้างหลังที่ค้างอยู่ให้เสร็จ และสร้างบ้านให้คนไร้บ้าน ไม่เกิน 10 หลัง"],
	"wrath": ["พิโรธ", "ทำลายบ้าน อาคาร และป่ารอบจุดที่เลือก มีคนตาย ชื่อเสียงของคุณจะเสียไปนาน"],
}
const POWER_BY_NUMBER := ["fertility", "growth", "hearth", "rain", "shield", "restore", "wrath"]
const RANKS := {"minor": "พลังเล็ก", "major": "พลังใหญ่", "divine": "พลังสูงสุด"}
const PLEAS := {"rain": "ขอฝน", "food": "ขอให้พ้นความอด", "warmth": "ขอความอบอุ่น", "woods": "ขอให้ป่าฟื้น"}
const PLEA_BY_NUMBER := ["rain", "food", "warmth", "woods"]
const TENETS := ["ความเชื่อบรรพชน", "นิกายพิทักษ์ป่า", "นิกายผืนดิน", "นิกายเพลิงช่าง", "นิกายเมตตา", "นิกายยำเกรง"]
const TENET_COLORS: Array[Color] = [
	Color("8b93a1"), Color("6fbf73"), Color("d9b44a"), Color("e0794a"), Color("62a8e0"), Color("a76bd0"),
]
const PATHS := {
	"imperial": "จักรวรรดิ", "merchant": "สาธารณรัฐพ่อค้า", "arcane": "อาณาจักรเวท",
	"high": "ไฮเอลฟ์", "guardian": "ผู้พิทักษ์ป่า", "ancient": "เอลฟ์โบราณ",
	"deep": "คนแคระใต้พิภพ", "forge": "เจ้าแห่งเตาหลอม", "mechanist": "นักจักรกล",
}

const REFUSALS := {
	"locked": "ยังไม่ได้เรียนรู้พลังนี้",
	"already_unlocked": "เรียนรู้พลังนี้แล้ว",
	"exhausted": "คุณเหนื่อยล้าเกินไป รอให้ฟื้นก่อน",
	"not_enough_power": "พลังเทพไม่พอ แปลงศรัทธาเป็นพลังก่อน",
	"not_enough_faith": "ศรัทธาไม่พอ",
	"not_enough_knowledge": "ความรู้ไม่พอ ความรู้มาจากนักบวชและปาฏิหาริย์",
	"not_enough_authority": "อำนาจไม่พอ ต้องมีผู้ศรัทธาและนักบวชมากกว่านี้",
	"power_is_full": "พลังเทพเต็มแล้ว",
	"out_of_reach": "ไกลเกินเขตของหมู่บ้าน",
	"nothing_to_change": "ตอนนี้ใช้แล้วไม่เกิดผลอะไร",
	"nobody_left": "ไม่มีใครเหลืออยู่ในหมู่บ้านแล้ว",
	"no_world": "ยังไม่มีโลก",
	"version": "หน้าจอกับเซิร์ฟเวอร์เป็นคนละเวอร์ชัน เปิดใหม่ทั้งคู่จากโค้ดชุดเดียวกัน",
}

## Each part of an avatar: its name, then its choices as [key, name].
const AVATAR := {
	"kin": ["เผ่าพันธุ์เทพ", [["human", "มนุษย์"], ["elf", "เอลฟ์"], ["dwarf", "คนแคระ"], ["beast", "ครึ่งสัตว์"]]],
	"sex": ["เพศ", [["female", "หญิง"], ["male", "ชาย"], ["neither", "ไม่ระบุ"]]],
	"build": ["รูปร่าง", [["slender", "เพรียว"], ["sturdy", "กำยำ"], ["tall", "สูงสง่า"]]],
	"look": ["รูปลักษณ์", [["dawn", "รุ่งอรุณ"], ["dusk", "สนธยา"], ["moonlit", "แสงจันทร์"], ["bronze", "สำริด"]]],
	"attire": ["เครื่องแต่งกาย", [["robe", "เสื้อคลุม"], ["armour", "เกราะ"], ["leaves", "ใบไม้"]]],
	"symbol": ["สัญลักษณ์", [["sun", "ดวงอาทิตย์"], ["moon", "ดวงจันทร์"], ["tree", "ต้นไม้"], ["wave", "คลื่น"], ["flame", "เปลวไฟ"], ["peak", "ยอดเขา"]]],
	"element": ["ธาตุ", [["nature", "ธรรมชาติ"], ["water", "น้ำ"], ["fire", "ไฟ"], ["earth", "ดิน"]]],
	"temper": ["บุคลิก", [["kind", "เมตตา"], ["stern", "เข้มงวด"], ["wise", "รอบรู้"]]],
}
const ELEMENT_HINTS := {
	"nature": "ป่างอกงามและฟื้นฟูเมืองถูกลงหนึ่งในสี่ เริ่มด้วยคำสอนพิทักษ์ป่า",
	"water": "เรียกฝนถูกลงหนึ่งในสี่ เริ่มด้วยคำสอนเมตตา",
	"fire": "ไฟอุ่นและพิโรธถูกลงหนึ่งในสี่ เริ่มด้วยคำสอนเพลิงช่าง",
	"earth": "ดินอุดมและเกราะคุ้มเมืองถูกลงหนึ่งในสี่ เริ่มด้วยคำสอนผืนดิน",
}
const TEMPER_HINTS := {
	"kind": "ตอบคำอธิษฐานแล้วศรัทธาเพิ่มมากกว่าปกติ แต่พิโรธแล้วเสียชื่อหนัก",
	"stern": "พิโรธแล้วเสียชื่อเพียงครึ่งเดียว",
	"wise": "ได้ความรู้เร็วขึ้นหนึ่งในสี่",
}


static func number(n: float) -> String:
	var digits := str(absi(int(n)))
	var out := ""
	while digits.length() > 3:
		out = "," + digits.right(3) + out
		digits = digits.left(-3)
	return ("-" if n < 0 else "") + digits + out


## Tells one event. The scene names the paths this people can take.
static func describe(event: Dictionary, scene: Dictionary) -> String:
	var p: Dictionary = event.get("payload", {})
	var who: String = event.get("name", "")
	match event.event_type:
		"SETTLEMENT_FOUNDED": return "ก่อตั้งถิ่นฐาน %d คน" % p.population
		"HARVEST": return "เก็บเกี่ยวอาหาร %s หน่วย จาก %d แปลง" % [number(p.food), p.fields]
		"DROUGHT_STARTED": return "เกิดภัยแล้ง ฝนหาย %d%%" % p.rain_lost_percent
		"DROUGHT_ENDED": return "ภัยแล้งสิ้นสุด"
		"FOOD_SHORTAGE": return "อาหารขาดแคลน"
		"FOOD_SHORTAGE_ENDED": return "พ้นภาวะอาหารขาดแคลน"
		"FAMILIES_ARRIVED": return "ครอบครัวใหม่ย้ายเข้า %d คน" % p.people
		"PEOPLE_LEFT": return "ย้ายหนีความอดอยาก %d คน" % p.people
		"BUILDING_DONE": return "สร้าง%sเสร็จ" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"BUILDING_LOST": return "%sพังลง" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"POLICY_CHANGED": return "สภาเปลี่ยนนโยบายเป็น%s" % POLICIES[POLICY_BY_NUMBER[int(p.to)]]
		"WOODS_PROTECTED": return "สภาสั่งอนุรักษ์ป่า เหลือ %d%%" % p.forest_percent
		"WOODS_OPENED": return "สภาเลิกอนุรักษ์ป่า"
		"TIER_CHANGED": return "กลายเป็น%s" % TIERS[TIER_BY_NUMBER[int(p.to)]]
		"PRAYER": return "ชาวบ้านอธิษฐาน%s" % PLEAS[PLEA_BY_NUMBER[int(p.plea)]]
		"PRAYER_ANSWERED": return "คำอธิษฐาน%sได้รับคำตอบ มีผู้ศรัทธาใหม่ %d คน" % [PLEAS[PLEA_BY_NUMBER[int(p.plea)]], p.converts]
		"PRAYER_UNANSWERED": return "คำอธิษฐาน%sไร้คำตอบ ศรัทธาเสื่อมลง" % PLEAS[PLEA_BY_NUMBER[int(p.plea)]]
		"MIRACLE":
			var text := "ปาฏิหาริย์: %s" % POWERS[POWER_BY_NUMBER[int(p.power)]][0]
			if p.has("dead"):
				text += " บ้านพัง %d หลัง ตาย %d คน" % [p.houses, p.dead]
			return text
		"DIVINE_EXHAUSTION": return "คุณฝืนพลังจนหมดแรง ธรรมชาติปั่นป่วน พัก %d วัน" % p.days
		"POWER_LEARNED": return "เรียนรู้พลัง%s" % POWERS[POWER_BY_NUMBER[int(p.power)]][0]
		"HOLY_GROUND": return "เกิดสถานที่ศักดิ์สิทธิ์จากปาฏิหาริย์"
		"COUNSEL": return "คุณชี้นำสภาให้%s" % POLICIES[POLICY_BY_NUMBER[int(p.policy)]]
		"ONE_FAITH": return "คุณประกาศให้มีศาสนาเดียว"
		"FAITH_FREED": return "คุณให้ทุกคนเชื่อได้ตามใจ"
		"FAITH_LEADER": return "%s เป็นผู้นำศาสนา" % who
		"SCHISM": return "%s ตั้ง%s มีผู้ตาม %d คน" % [who, TENETS[int(p.to)], p.followers]
		"DOCTRINE_CHANGED": return "%sกลายเป็นคำสอนหลัก" % TENETS[int(p.to)]
		"SCHOOL_FADED": return "%sไม่เหลือผู้ตาม" % TENETS[int(p.tenet)]
		"STRIFE": return "ความขัดแย้งทางศาสนา ย้ายออก %d คน" % p.people
		"CIVILIZATION_EVOLVED": return "อารยธรรมกลายเป็น%s" % PATHS[scene.paths[int(p.to) - 1]]
	return event.event_type
