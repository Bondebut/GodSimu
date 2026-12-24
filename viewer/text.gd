extends RefCounted
## Every word the player reads, by the key the simulation uses.

const GUIDE := """คุณเป็นเทพ ไม่ใช่เจ้าเมือง ชาวบ้านทำนา สร้างบ้าน และตัดสินใจกันเอง คุณเปลี่ยนเงื่อนไขของโลกให้พวกเขา

1. ดูเมืองที่มุมซ้ายบน อาหารที่เหลือน้อยกว่า 100 วันคือสัญญาณเตือน
2. เปิด "เทพ" ถ้ามีคำอธิษฐาน ให้ใช้พลังที่ตอบได้ก่อนหมดเวลา แล้วผู้คนจะศรัทธามากขึ้น
3. ศรัทธาเพิ่มเองทุกวัน แปลงเป็นพลังเพื่อใช้ปาฏิหาริย์ หรือใช้เรียนพลังใหม่ ใช้พลังติดกันมากไปจะเหนื่อยล้าและแพงขึ้น
4. เปิด "ศาสนา" เพื่อชี้นำสภาว่าควรเน้นอาหารหรืออุตสาหกรรม
5. เปิด "แผนที่โลก" กับ "การทูต" เพื่อดูเทพองค์อื่น ค้าขาย หรือเป็นพันธมิตร

เลื่อนแผนที่ด้วยการลาก ซูมด้วยล้อเมาส์หรือสองนิ้ว อ่านหน้านี้อีกครั้งและส่งความเห็นได้ที่ปุ่ม "เมนู" ด้านล่าง"""

# News worth telling someone who has been away.
const HEADLINES := [
	"DROUGHT_STARTED", "FOOD_SHORTAGE", "FLOOD", "BLIGHT", "TIER_CHANGED", "SCHISM", "STRIFE", "CIVILIZATION_EVOLVED",
	"VEIN_FOUND", "RUINS_FOUND", "UPRISING", "LAND_CHANGED_HANDS", "COLONY", "GOD_ARRIVED", "OFFER", "TRADE_PACT", "ALLIANCE",
	"PEACE", "PACT_ENDED", "ENEMIES", "WAR", "VASSAL", "REBELLION", "CONTRACT_BROKEN", "CALL_FOR_HELP", "MIRACLE",
]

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

## The keys of the paths of each people, by number.
const RACE_PATHS := [["imperial", "merchant", "arcane"], ["high", "guardian", "ancient"], ["deep", "forge", "mechanist"]]

const REFUSALS := {
	"too_fast": "ส่งคำสั่งเร็วเกินไป รอสักครู่",
	"not_kept": "เซิร์ฟเวอร์เก็บความเห็นลงไฟล์ไม่ได้",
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
	"no_god": "คุณยังไม่มีเทพในโลกนี้",
	"already_a_god": "คุณมีเมืองอยู่แล้ว",
	"host_only": "เฉพาะผู้เล่นบนเครื่องที่เปิดเซิร์ฟเวอร์เท่านั้น",
	"world_full": "ทวีปนี้ไม่มีที่ว่างให้ตั้งเมืองใหม่แล้ว",
	"bad_code": "รหัสเข้าร่วมไม่ถูกต้อง",
	"bad_key": "ไฟล์กุญแจของผู้เล่นใช้ไม่ได้",
	"seat_taken": "เทพของคุณถูกเปิดเล่นจากอีกหน้าจอหนึ่ง",
	"not_your_land": "คุณไม่มีสิทธิ์สั่งในแดนนี้",
	"too_far": "ไกลเกินไป ต้องอยู่ห่างจากเมืองของคุณไม่เกิน 2 แดน",
	"not_at_war": "ใช้พิโรธกับแดนของเทพอื่นได้เฉพาะตอนทำสงครามกัน",
	"newcomer_protected": "เทพองค์นี้ยังได้รับความคุ้มครองของผู้มาใหม่",
	"away_protected": "ผู้เล่นไม่อยู่ เมืองจึงได้รับความคุ้มครอง",
	"struck_recently": "แดนนี้เพิ่งถูกโจมตี ต้องเว้น 90 วัน",
	"no_such_god": "ไม่มีเทพองค์นี้",
	"offer_gone": "ข้อเสนอนี้ไม่มีแล้ว",
	"already_so": "เป็นแบบนั้นอยู่แล้ว หรือเสนอไปแล้ว",
	"at_war": "ต้องตกลงสงบศึกกันก่อน",
	"enemy_too_short": "ต้องเป็นศัตรูกันอย่างน้อย 30 วันก่อนประกาศสงคราม",
	"bound_by_contract": "ติดสัญญาบริวารอยู่ (บริวารมีบริวารของตัวเองไม่ได้)",
	"too_many": "เต็มจำนวนแล้ว (บริวารไม่เกิน 3 ข้อเสนอค้างไม่เกิน 10)",
	"bad_terms": "เงื่อนไขสัญญาไม่ถูกต้อง",
	"no_contract": "ไม่มีสัญญาต่อกัน",
	"too_early_to_renew": "ต่อสัญญาได้ในช่วง 180 วันสุดท้าย",
	"version": "หน้าจอกับเซิร์ฟเวอร์เป็นคนละเวอร์ชัน เปิดใหม่ทั้งคู่จากโค้ดชุดเดียวกัน",
}

const STANCES := {
	"you": "คุณ", "neutral": "เป็นกลาง", "trade": "คู่ค้า", "ally": "พันธมิตร", "rival": "คู่แข่ง", "enemy": "ศัตรู", "war": "สงคราม",
}
const OFFERS := {
	"trade": "เปิดการค้า", "ally": "เป็นพันธมิตร", "peace": "สงบศึก", "protect": "รับเป็นบริวาร", "serve": "ขอเป็นบริวาร",
}
const OFFER_BY_NUMBER := ["trade", "ally", "peace", "protect", "serve"]
const OMENS := ["น้ำท่วม", "โรคพืช", "พบสายแร่", "พบซากอารยธรรมเก่า"]
## One colour for each god, by ID.
const GOD_COLORS: Array[Color] = [
	Color("f2c14e"), Color("5aa9e6"), Color("e4572e"), Color("76c893"), Color("b388eb"), Color("f78fb3"),
	Color("4dd0c0"), Color("c9a27e"), Color("a3b18a"), Color("ff9f5a"), Color("8d99ae"), Color("d4e157"),
]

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


## A stretch of world days in years and months.
static func span(days: float) -> String:
	var months := int(days) / 30
	if months == 0:
		return "%d วัน" % days
	var parts: PackedStringArray = []
	if months >= 12:
		parts.append("%d ปี" % (months / 12))
	if months % 12 > 0:
		parts.append("%d เดือน" % (months % 12))
	return " ".join(parts)


static func number(n: float) -> String:
	var digits := str(absi(int(n)))
	var out := ""
	while digits.length() > 3:
		out = "," + digits.right(3) + out
		digits = digits.left(-3)
	return ("-" if n < 0 else "") + digits + out


static func god_color(id: float) -> Color:
	return GOD_COLORS[(int(id) - 1) % GOD_COLORS.size()] if id > 0 else Color("9aa4b2")


static func god(id: float, scene: Dictionary) -> String:
	if id == scene.you:
		return "คุณ"
	return scene.globe.gods[int(id) - 1].avatar.name if id > 0 else "เมืองอิสระ"


static func town(region: float, scene: Dictionary) -> String:
	var name: String = scene.globe.regions[int(region)].get("name", "")
	return name if name != "" else "แดน %d" % (region + 1)


## Tells one event. The scene knows who is who. What happens outside the region on
## screen begins with the name of its town.
static func describe(event: Dictionary, scene: Dictionary) -> String:
	var text := _tell(event, scene)
	if event.region >= 0 and event.region != scene.region:
		return "%s: %s" % [town(event.region, scene), text]
	return text


static func _tell(event: Dictionary, scene: Dictionary) -> String:
	var p: Dictionary = event.get("payload", {})
	var who: String = event.get("name", "")
	var ruler := god(scene.globe.regions[int(event.region)].ruler, scene) if event.region >= 0 else ""
	var gods: Array = event.get("gods", []).map(func(id): return god(id, scene))
	match event.event_type:
		"SETTLEMENT_FOUNDED": return "ก่อตั้งถิ่นฐาน %d คน" % p.population
		"HARVEST": return "เก็บเกี่ยวอาหาร %s หน่วย จาก %d แปลง" % [number(p.food), p.fields]
		"DROUGHT_STARTED": return "เกิดภัยแล้ง ฝนหาย %d%%" % p.rain_lost_percent
		"DROUGHT_ENDED": return "ภัยแล้งสิ้นสุด"
		"FOOD_SHORTAGE": return "อาหารขาดแคลน"
		"FOOD_SHORTAGE_ENDED": return "พ้นภาวะอาหารขาดแคลน"
		"FAMILIES_ARRIVED": return "ครอบครัวใหม่ย้ายเข้า %d คน" % p.people
		"PEOPLE_LEFT": return "ย้ายหนีความอดอยาก %d คน" % p.people
		"LAND_SEEKERS": return "ที่นาไม่พอ มีคนออกไปหาที่ใหม่ %d คน" % p.people
		"BUILDING_DONE": return "สร้าง%sเสร็จ" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"BUILDING_LOST": return "%sพังลง" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"POLICY_CHANGED": return "สภาเปลี่ยนนโยบายเป็น%s" % POLICIES[POLICY_BY_NUMBER[int(p.to)]]
		"WOODS_PROTECTED": return "สภาสั่งอนุรักษ์ป่า เหลือ %d%%" % p.forest_percent
		"WOODS_OPENED": return "สภาเลิกอนุรักษ์ป่า"
		"TIER_CHANGED": return "กลายเป็น%s" % TIERS[TIER_BY_NUMBER[int(p.to)]]
		"PRAYER": return "ชาวบ้านอธิษฐาน%s" % PLEAS[PLEA_BY_NUMBER[int(p.plea)]]
		"PRAYER_ANSWERED": return "%sตอบคำอธิษฐาน%s มีผู้ศรัทธาใหม่ %d คน" % [god(p.god, scene), PLEAS[PLEA_BY_NUMBER[int(p.plea)]], p.converts]
		"PRAYER_UNANSWERED": return "คำอธิษฐาน%sไร้คำตอบ ศรัทธาเสื่อมลง" % PLEAS[PLEA_BY_NUMBER[int(p.plea)]]
		"MIRACLE":
			var text := "ปาฏิหาริย์ของ%s: %s" % [god(p.god, scene), POWERS[POWER_BY_NUMBER[int(p.power)]][0]]
			if p.has("shielded"):
				text += " แต่เกราะคุ้มเมืองรับไว้ได้"
			if p.has("dead"):
				text += " บ้านพัง %d หลัง ตาย %d คน" % [p.houses, p.dead]
			return text
		"DIVINE_EXHAUSTION": return "เทพฝืนพลังจนหมดแรง ธรรมชาติปั่นป่วน พัก %d วัน" % p.days
		"POWER_LEARNED": return "%sเรียนรู้พลัง%s" % [ruler, POWERS[POWER_BY_NUMBER[int(p.power)]][0]]
		"HOLY_GROUND": return "เกิดสถานที่ศักดิ์สิทธิ์จากปาฏิหาริย์"
		"COUNSEL": return "%sชี้นำสภาให้%s" % [god(p.god, scene), POLICIES[POLICY_BY_NUMBER[int(p.policy)]]]
		"ONE_FAITH": return "%sประกาศให้มีศาสนาเดียว" % ruler
		"FAITH_FREED": return "%sให้ทุกคนเชื่อได้ตามใจ" % ruler
		"FAITH_LEADER": return "%s เป็นผู้นำศาสนา" % who
		"SCHISM": return "%s ตั้ง%s มีผู้ตาม %d คน" % [who, TENETS[int(p.to)], p.followers]
		"DOCTRINE_CHANGED": return "%sกลายเป็นคำสอนหลัก" % TENETS[int(p.to)]
		"SCHOOL_FADED": return "%sไม่เหลือผู้ตาม" % TENETS[int(p.tenet)]
		"STRIFE": return "ความขัดแย้งทางศาสนา ย้ายออก %d คน" % p.people
		"CIVILIZATION_EVOLVED": return "อารยธรรมกลายเป็น%s" % PATHS[RACE_PATHS[int(p.race)][int(p.to) - 1]]
		"FOOD_CAME": return "กองคาราวานนำอาหารมาช่วย %s หน่วย" % number(p.food)
		"FAMILIES_MOVED": return "มีคนย้ายมาจาก %s %d คน" % [town(p.from, scene), p.people]
		"FLOOD":
			var text := "น้ำท่วม เสียอาหาร %s หน่วย บ้านพัง %d หลัง" % [number(p.food), p.houses]
			if p.woods_percent < 50 and p.upstream != event.region:
				text += " เพราะป่าต้นน้ำที่ %s เหลือ %d%%" % [town(p.upstream, scene), p.woods_percent]
			return text
		"BLIGHT": return "โรคพืชทำลายผลผลิต %d%%" % p.lost_percent
		"VEIN_FOUND": return "พบสายแร่เหล็กใหม่"
		"RUINS_FOUND": return "พบซากอารยธรรมเก่า ได้เครื่องมือ %d ชิ้น และความรู้ %d" % [p.tools, p.knowledge]
		"PROPHECY": return "%s ทำนายว่าอีก %d วันจะ%s" % [who, p.days, ("เกิด" if p.omen < 2 else "") + OMENS[int(p.omen)]]
		"ECLIPSE": return "สุริยุปราคาเหนือทั้งทวีป ผู้คนหันมองเทพของตน"
		"UPRISING": return "ชาวเมืองลุกฮือ เลิกเชื่อฟัง%s และเป็นเมืองอิสระ" % god(p.from, scene)
		"LAND_CHANGED_HANDS": return "เปลี่ยนไปอยู่ใต้การปกครองของ%s (เดิม %s)" % [god(p.to, scene), god(p.from, scene)]
		"COLONY": return "%s ส่งคน %d คนจาก %s ไปตั้งเมืองใหม่ที่ %s" % [gods[0], p.people, town(p.from, scene), town(p.region, scene)]
		"GOD_ARRIVED": return "%s มาถึงทวีปนี้ และตั้งเมืองที่ %s" % [gods[0], town(p.region, scene)]
		"OFFER": return "%s เสนอ%sต่อ %s" % [gods[0], OFFERS[OFFER_BY_NUMBER[int(p.kind)]], gods[1]]
		"OFFER_DECLINED": return "%s ปฏิเสธข้อเสนอ%sของ %s" % [gods[0], OFFERS[OFFER_BY_NUMBER[int(p.kind)]], gods[1]]
		"TRADE_PACT": return "%s กับ %s เปิดการค้าต่อกัน" % gods
		"ALLIANCE": return "%s กับ %s เป็นพันธมิตรกัน" % gods
		"PEACE": return "%s กับ %s สงบศึกกัน" % gods
		"PACT_ENDED": return "%s เลิกข้อตกลงกับ %s" % gods
		"RIVALS": return "%s ประกาศเป็นคู่แข่งกับ %s" % gods
		"ENEMIES": return "%s ประกาศเป็นศัตรูกับ %s" % gods
		"WAR": return "%s ประกาศสงครามกับ %s" % gods
		"VASSAL": return "%s รับ %s เป็นบริวาร ส่วย %d%%" % [gods[0], gods[1], p.tribute / 10]
		"VASSAL_RENEWED": return "%s กับ %s ต่อสัญญาบริวาร" % gods
		"VASSAL_TURNED": return "%s ทิ้ง %s ไปเป็นบริวารของ %s" % gods
		"VASSAL_RELEASED": return "%s ปล่อย %s เป็นอิสระ" % gods
		"VASSAL_LEFT": return "%s จ่ายศรัทธาเพื่อเลิกเป็นบริวารของ %s" % gods
		"REBELLION": return "%s ก่อกบฏต่อ %s" % gods
		"CONTRACT_ENDED": return "สัญญาบริวารระหว่าง %s กับ %s หมดอายุ" % gods
		"CONTRACT_BROKEN": return "%s ผิดสัญญากับ %s" % gods
		"CALL_FOR_HELP": return "%s ถูกโจมตี และขอให้ %s ช่วยภายใน %d วัน" % [gods[0], gods[1], p.days]
		"CALL_ANSWERED": return "%s ออกมาปกป้อง %s ตามสัญญา" % gods
	return event.event_type
