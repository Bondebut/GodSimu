extends RefCounted
## Every word the player reads, by the key the simulation uses.

const GUIDE := """คุณเป็นเทพ ไม่ใช่เจ้าเมือง ชาวบ้านทำนา สร้างบ้าน และตัดสินใจกันเอง คุณเปลี่ยนเงื่อนไขของโลกให้พวกเขา

1. ดูเมืองที่มุมซ้ายบน อาหารที่เหลือน้อยกว่า 100 วันคือสัญญาณเตือน
2. เปิด "เทพ" ถ้ามีคำอธิษฐาน ให้ใช้พลังที่ตอบได้ก่อนหมดเวลา แล้วผู้คนจะศรัทธามากขึ้น
3. ศรัทธาเพิ่มเองทุกวัน แปลงเป็นพลังเพื่อใช้ปาฏิหาริย์ หรือใช้เรียนพลังใหม่ ใช้พลังติดกันมากไปจะเหนื่อยล้าและแพงขึ้น
4. เปิด "ศาสนา" เพื่อชี้นำสภาว่าควรเน้นเรื่องใด
5. เปิด "บ้านเมือง" เพื่อดูว่ากลุ่มไหนครองเมือง ใครไม่พอใจ และผู้คนค้นพบอะไรแล้ว
6. เปิด "แผนที่โลก" กับ "การทูต" เพื่อดูทวีปอื่น เทพองค์อื่น ค้าขาย หรือเป็นพันธมิตร
7. เปิด "เป้าหมาย" เพื่อดูว่าควรทำอะไรต่อ และดลใจเมืองให้สร้างสิ่งมหัศจรรย์
8. เปิด "ประวัติ" เพื่ออ่านเรื่องราวของเมืองและของโลก บุคคลสำคัญ และซากเมืองที่ล่มไปแล้ว
9. เมื่อมีคู่แข่งหรือศัตรูอยู่ใกล้ จะมีปุ่ม "กองทัพ" เปิดเพื่อดูว่าเมืองพร้อมรบแค่ไหน เรียกคนออกรบ ส่งไปช่วยมิตร หรือเรียกกลับบ้าน

เลื่อนแผนที่ด้วยการลาก ซูมด้วยล้อเมาส์หรือสองนิ้ว หมุนมุมมองด้วยการกดเมาส์ขวาค้างแล้วลาก ปุ่ม Q กับ E หรือบิดสองนิ้ว อ่านหน้านี้อีกครั้งและส่งความเห็นได้ที่ปุ่ม "เมนู" ด้านล่าง"""

# News worth telling someone who has been away.
const HEADLINES := [
	"DROUGHT_STARTED", "FOOD_SHORTAGE", "FLOOD", "BLIGHT", "TIER_CHANGED", "SCHISM", "STRIFE", "CIVILIZATION_EVOLVED",
	"VEIN_FOUND", "RUINS_FOUND", "UPRISING", "LAND_CHANGED_HANDS", "COLONY", "GOD_ARRIVED", "OFFER", "TRADE_PACT", "ALLIANCE",
	"ERA_BEGAN", "GOVERNMENT_CHANGED", "RIOT", "PLOT", "STORM", "QUAKE", "WILDFIRE", "PLAGUE", "PLAGUE_ENDED", "WELLSPRING", "COMET",
	"SIEGE_BEGAN", "SIEGE_LIFTED", "BATTLE", "TOWN_TAKEN", "TOWN_FREED", "ARMY_LOST", "ARMY_HOME",
	"PEACE", "PACT_ENDED", "ENEMIES", "WAR", "VASSAL", "REBELLION", "CONTRACT_BROKEN", "CALL_FOR_HELP", "MIRACLE",
	"DEED", "FEAT", "VISION", "WONDER_DONE", "WONDER_BEATEN", "WONDER_FELL",
	"TOWN_FELL", "WOLVES", "HERDS_GONE", "FIGURE_ROSE", "FIGURE_DIED", "FIGURE_CAME",
]

const SEASONS := ["ฤดูใบไม้ผลิ", "ฤดูร้อน", "ฤดูใบไม้ร่วง", "ฤดูหนาว"]
const TIERS := {
	"abandoned": "ร้าง", "outpost": "จุดตั้งถิ่นฐาน", "village": "หมู่บ้าน", "town": "เมือง",
}
const TIER_BY_NUMBER := ["abandoned", "outpost", "village", "town"]
const RACES := {"human": "มนุษย์", "elf": "เอลฟ์", "dwarf": "คนแคระ", "orc": "ออร์ค", "lizardfolk": "มนุษย์กิ้งก่า", "insectoid": "มนุษย์แมลง"}
## What each people is good at, and where they would rather live.
const RACE_HINTS := {
	"human": "เก่งพอกันทุกงาน ชอบทวีปกลาง",
	"elf": "อายุยืน หาของป่าและเรียนรู้เก่ง มีลูกน้อย ชอบทวีปกลาง",
	"dwarf": "ขุดแร่ สร้าง และตีเหล็กเก่ง ชอบทวีปเหนือ",
	"orc": "แข็งแรง ขุดและหาของป่าเก่ง ทนโรค แต่เรียนรู้และค้าขายช้า ชอบทวีปใต้",
	"lizardfolk": "จับปลาและค้าขายเก่ง ทนโรคมาก แต่กลัวหนาว ชอบทวีปใต้",
	"insectoid": "โตเร็วแต่อายุสั้น สร้างและทำนาเก่ง แต่ป่วยง่าย ชอบทวีปใต้",
}
const POLICIES := {"balanced": "สมดุล", "food": "อาหารมาก่อน", "industry": "อุตสาหกรรม", "trade": "การค้า", "learning": "การเรียนรู้"}
const POLICY_BY_NUMBER := ["balanced", "food", "industry", "trade", "learning"]
const JOBS := {
	"farmer": "ชาวนา", "forager": "หาของป่า", "woodcutter": "คนตัดไม้", "builder": "ช่างก่อสร้าง",
	"miner": "คนงานเหมือง", "sawyer": "ช่างเลื่อย", "smith": "ช่างโลหะ", "merchant": "พ่อค้า",
	"priest": "นักบวช", "artisan": "ช่างของหรู", "scholar": "นักปราชญ์", "soldier": "ทหาร",
	"none": "เด็กและผู้สูงอายุ",
}
const JOB_BY_NUMBER := [
	"none", "farmer", "forager", "woodcutter", "builder", "miner", "sawyer", "smith", "merchant", "priest",
	"artisan", "scholar", "soldier",
]
const GOODS := ["อาหาร", "ไม้", "หิน", "ไม้แปรรูป", "แร่เหล็ก", "ถ่าน", "เหล็ก", "เครื่องมือ", "ไวน์", "เครื่องเทศ", "ขนสัตว์", "อาวุธ"]
const BUILDINGS := {
	"sawmill": "โรงเลื่อย", "quarry": "บ่อหิน", "granary": "ยุ้งฉาง", "market": "ตลาด", "mine": "เหมืองเหล็ก",
	"kiln": "เตาเผาถ่าน", "smelter": "โรงหลอม", "smithy": "โรงตีเหล็ก", "town_hall": "ศาลากลาง", "temple": "วิหาร",
	"school": "โรงเรียน", "harbour": "ท่าเรือ", "vineyard": "ไร่องุ่น", "spice_garden": "สวนเครื่องเทศ", "fur_lodge": "โรงขนสัตว์",
	"works": "โรงจักร", "tower": "หอเวท", "monument": "มหาอนุสรณ์",
	"world_tree": "พฤกษาโลก", "lighthouse": "ประภาคารใหญ่", "world_forge": "เตาหลอมโลก", "great_library": "หอสมุดใหญ่",
	"sky_garden": "สวนลอยฟ้า", "cathedral": "มหาวิหาร",
	"barracks": "ค่ายทหาร", "walls": "กำแพงเมือง",
}
const BUILDING_BY_NUMBER := [
	"none", "sawmill", "quarry", "granary", "market", "mine", "kiln", "smelter", "smithy", "town_hall", "temple",
	"school", "harbour", "vineyard", "spice_garden", "fur_lodge", "works", "tower", "monument",
	"world_tree", "lighthouse", "world_forge", "great_library", "sky_garden", "cathedral", "barracks", "walls",
]
## What each wonder does for the town where it stands.
const WONDER_GIFTS := {
	"world_tree": "ป่ารอบเมืองโตเร็วขึ้นครึ่งหนึ่ง คนหาของป่าและคนตัดไม้ทำงานได้มากขึ้น 20%",
	"lighthouse": "เรือที่ออกจากเมืองนี้ขนของได้มากขึ้นครึ่งหนึ่ง และไม่จมเพราะพายุ",
	"world_forge": "คนงานเหมือง ช่างเลื่อย ช่างโลหะ และช่างของหรูทำงานได้มากขึ้น 20%",
	"great_library": "คนในเมืองค้นพบวิชาเร็วขึ้น 60% และเทพผู้ปกครองได้ความรู้จากเมืองนี้มากขึ้นครึ่งหนึ่ง",
	"sky_garden": "ผลผลิตจากนาเพิ่มขึ้น 12%",
	"cathedral": "ผู้คนในเมืองให้ศรัทธามากขึ้นหนึ่งในสี่",
}
## In the order of world.Deed: what to do, and how to get there.
const DEEDS := {
	"miracle": ["ทำปาฏิหาริย์ครั้งแรก", "เปิด \"เทพ\" เลือกพลัง แล้วใช้บนแผนที่"],
	"answer": ["ตอบคำอธิษฐานครั้งแรก", "เมื่อมีคำอธิษฐาน ให้ใช้พลังที่ตรงกับเรื่องที่ขอก่อนหมดเวลา"],
	"village": ["ให้ถิ่นฐานเติบโตเป็นหมู่บ้าน", "มีคน 100 คน มีบ้านพอ และมีอาหารพอเกิน 90 วัน"],
	"power": ["เรียนรู้พลังใหม่", "สะสมศรัทธา แล้วเลือกพลังที่ยังไม่ได้เรียนใน \"เทพ\""],
	"market": ["มีตลาด", "ชาวเมืองจะสร้างเองเมื่อมีคนราว 120 คน"],
	"temple": ["มีวิหาร", "ชาวเมืองจะสร้างเองเมื่อมีคนราว 140 คน และเกินครึ่งเป็นผู้ศรัทธา"],
	"flock": ["มีผู้ศรัทธา 200 คน", "ตอบคำอธิษฐานและรักษาชื่อเสียงไว้"],
	"pact": ["ทำข้อตกลงกับเทพองค์อื่น", "เสนอเปิดการค้าหรือเป็นพันธมิตรใน \"การทูต\""],
	"arts": ["ให้เมืองเดียวรู้ 5 วิชา", "คนค้นพบวิชาจากงานที่ทำ และเรียนรู้จากเมืองที่ค้าขายด้วย"],
	"town": ["ให้หมู่บ้านเติบโตเป็นเมือง", "มีคน 400 คน มีบ้านและอาหารพอ มีตลาดกับศาลากลาง"],
	"colony": ["ปกครอง 2 เมือง", "ตั้งเมืองใหม่ หรือทำให้เมืองอื่นศรัทธาคุณมากกว่าเทพของเขา"],
	"path": ["ให้อารยธรรมพบตัวตน", "เส้นทางที่เกิน 60% และนำอยู่ 5 ปี ดูได้ใน \"ศาสนา\""],
	"age": ["พาเมืองเข้าสู่ยุคใหม่", "ยุคจักรกลหรือยุคเวทมนตร์ มาจากวิชาที่ผู้คนค้นพบ"],
	"realm": ["ดูแลคนรวม 1,500 คน", "นับทุกเมืองที่คุณปกครอง"],
	"wonder": ["สร้างสิ่งมหัศจรรย์", "ดูว่าเมืองยังขาดอะไรในหน้า \"สิ่งมหัศจรรย์\""],
	"divine": ["สร้างมหาอนุสรณ์", "เมืองต้องมีคน 420 คนและรู้วิชาวิศวกรรม"],
}
## In the order of world.Feat. Every god shares these.
const FEATS := {
	"peopled": ["โลกที่มีชีวิต", "ผู้คนทั้งโลกรวมกัน"],
	"connected": ["โลกที่เชื่อมถึงกัน", "เมืองที่ค้าขายกับเมืองอื่น"],
	"learned": ["โลกที่รู้แจ้ง", "วิชาที่มีใครสักคนในโลกรู้"],
	"peaceful": ["โลกที่สงบสุข", "จำนวนปีที่ไม่มีสงคราม"],
	"adorned": ["โลกที่งดงาม", "สิ่งมหัศจรรย์ที่สร้างเสร็จแล้ว"],
}

const POWERS := {
	"fertility": ["ดินอุดม", "คืนความอุดมสมบูรณ์ให้ดินรอบจุดที่เลือก ไม่เกินที่ดินผืนนั้นเคยมี"],
	"growth": ["ป่างอกงาม", "ป่ารอบจุดที่เลือกโตขึ้นทันทีหนึ่งในสี่ของป่าเต็ม"],
	"hearth": ["ไฟอุ่น", "ทุกบ้านอบอุ่นและใช้ฟืนน้อยลง 45 วัน"],
	"rain": ["เรียกฝน", "ฝนตก 40 วัน จากนั้นฟ้าจะแล้งกว่าปกติเล็กน้อยอีก 60 วัน"],
	"shield": ["เกราะคุ้มเมือง", "คนตายจากความอด ความหนาว และโรคลดลงครึ่งหนึ่ง ภัยธรรมชาติเบาลง เมืองที่ถูกล้อมแตกช้าลง และอาคารไม่ทรุดโทรม 90 วัน"],
	"restore": ["ฟื้นฟูเมือง", "ซ่อมทุกอาคาร รักษาโรคระบาด สร้างหลังที่ค้างอยู่ให้เสร็จ และสร้างบ้านให้คนไร้บ้าน ไม่เกิน 10 หลัง"],
	"wrath": ["พิโรธ", "ทำลายบ้าน อาคาร ป่า และค่ายของข้าศึกรอบจุดที่เลือก มีคนตาย ถ้าโดนบ้านเมือง ชื่อเสียงของคุณจะเสียไปนาน"],
}
const POWER_BY_NUMBER := ["fertility", "growth", "hearth", "rain", "shield", "restore", "wrath"]
const RANKS := {"minor": "พลังเล็ก", "major": "พลังใหญ่", "divine": "พลังสูงสุด"}
const PLEAS := {"rain": "ขอฝน", "food": "ขอให้พ้นความอด", "warmth": "ขอความอบอุ่น", "woods": "ขอให้ป่าฟื้น", "health": "ขอให้หายป่วย", "safety": "ขอให้พ้นศัตรูที่ล้อมเมือง"}
const PLEA_BY_NUMBER := ["rain", "food", "warmth", "woods", "health", "safety"]
const TENETS := ["ความเชื่อบรรพชน", "นิกายพิทักษ์ป่า", "นิกายผืนดิน", "นิกายเพลิงช่าง", "นิกายเมตตา", "นิกายยำเกรง"]
const TENET_COLORS: Array[Color] = [
	Color("8b93a1"), Color("6fbf73"), Color("d9b44a"), Color("e0794a"), Color("62a8e0"), Color("a76bd0"),
]
const PATHS := {
	"imperial": "จักรวรรดิ", "merchant": "สาธารณรัฐพ่อค้า", "arcane": "อาณาจักรเวท",
	"high": "ไฮเอลฟ์", "guardian": "ผู้พิทักษ์ป่า", "ancient": "เอลฟ์โบราณ",
	"deep": "คนแคระใต้พิภพ", "forge": "เจ้าแห่งเตาหลอม", "mechanist": "นักจักรกล",
	"horde": "มหาฝูงศึก", "shaman": "เผ่าหมอผี", "warlord": "ขุนศึกเหล็ก",
	"tide": "ชาวคลื่น", "marsh": "เจ้าหนองน้ำ", "oracle": "ผู้หยั่งรู้",
	"hive": "รังใหญ่", "swarm": "ฝูงช่าง", "chrysalis": "ดักแด้ศักดิ์สิทธิ์",
}

## The keys of the paths of each people, by number.
const RACE_PATHS := [["imperial", "merchant", "arcane"], ["high", "guardian", "ancient"], ["deep", "forge", "mechanist"],
	["horde", "shaman", "warlord"], ["tide", "marsh", "oracle"], ["hive", "swarm", "chrysalis"]]

const ZONES := {"temperate": "ทวีปกลาง", "south": "ทวีปใต้", "north": "ทวีปเหนือ"}
const ZONE_HINTS := {"temperate": "อบอุ่น ฝนพอดี", "south": "ร้อน แล้งบ่อย มีหนองน้ำ", "north": "หนาว ภูเขามาก ปลูกพืชได้น้อย"}
const ERAS := {
	"dawn": "ยุคเริ่มต้น", "tribal": "ยุคชนเผ่า", "kingdom": "ยุคอาณาจักร", "industrial": "ยุคจักรกล", "arcane": "ยุคเวทมนตร์", "divine": "ยุคเทวะ",
}
const ERA_BY_NUMBER := ["dawn", "tribal", "kingdom", "industrial", "arcane", "divine"]
## The herds and the beasts of prey of each climate.
const ANIMALS := {"temperate": ["กวาง", "หมาป่า"], "south": ["แอนทีโลป", "สิงโต"], "north": ["กวางเรนเดียร์", "หมาป่าหิมะ"]}
## People of note: what they are called, and what it means for their town.
const CALLINGS := {
	"inventor": ["นักประดิษฐ์", "งานช่างได้มากขึ้น 12% และเมืองค้นพบวิชาจากงานช่างเร็วขึ้นครึ่งหนึ่ง"],
	"hero": ["ผู้กล้า", "สัตว์ร้ายที่บุกเมืองทำร้ายใครไม่ได้ ผู้คนเชื่อฟังผู้ปกครองมากขึ้น และทหารที่เขานำรบได้ดีขึ้นหนึ่งในสี่"],
	"explorer": ["นักสำรวจ", "หาของป่าได้มากขึ้น 10% และมีโอกาสพบซากเมืองเก่าเป็นสองเท่า"],
	"magnate": ["พ่อค้าผู้มั่งคั่ง", "พ่อค้าทั้งเมืองทำงานได้มากขึ้นหนึ่งในสี่"],
	"saint": ["นักบุญ", "ผู้คนศรัทธาเทพที่เขานับถือลึกซึ้งขึ้น"],
	"sage": ["มหาปราชญ์", "นักปราชญ์ทั้งเมืองทำงานได้มากขึ้นหนึ่งในสี่"],
	"rebel": ["ผู้นำกบฏ", "ปลุกความไม่พอใจ ถ้าเมืองเดือดนานพอจะยึดอำนาจ แต่ถ้าผู้คนพอใจจะเลิกไปเอง"],
}
const CALLING_BY_NUMBER := ["none", "inventor", "hero", "explorer", "magnate", "saint", "sage", "rebel"]
## How a town came to its end.
const ENDS := {
	"forgotten": "ไม่มีใครรู้ว่าล่มเพราะอะไร", "dwindled": "ล่มเพราะไม่เหลือผู้คน", "famine": "ล่มเพราะความอดอยาก", "sickness": "ล่มเพราะโรคระบาด",
	"beasts": "ล่มเพราะสัตว์ร้าย", "frost": "ล่มเพราะความหนาว",
}
const END_BY_NUMBER := ["forgotten", "dwindled", "famine", "sickness", "beasts", "frost"]
## In the order of world.Art: the name, and what it does.
const ARTS := [
	["ปลูกพืชหมุนเวียน", "ดินฟื้นเร็วขึ้น"], ["ชลประทาน", "ผลผลิตทนแล้งขึ้น"], ["การแพทย์", "คนตายน้อยลง โรคระบาดเบาลง"],
	["วนศาสตร์", "ป่าโตเร็วขึ้น"], ["งานหิน", "สร้างเร็วและทนแผ่นดินไหว"], ["ตัวหนังสือ", "สร้างโรงเรียนได้"],
	["เงินตรา", "ตลาดคล่องขึ้น และตีเหรียญเองได้"], ["การเดินเรือ", "สร้างท่าเรือและค้าขายข้ามทะเลได้"], ["โลหวิทยา", "เครื่องมือทนขึ้น อาวุธดีขึ้น"],
	["เครื่องจักร", "สร้างโรงจักรได้ อาวุธดีขึ้น"], ["เทววิทยา", "ได้ศรัทธามากขึ้น"], ["ศาสตร์เวท", "สร้างหอเวทได้"], ["วิศวกรรม", "สร้างมหาอนุสรณ์ได้ อาวุธดีขึ้น"],
]
## The groups in a town, in the order of world.Bloc: the name, what their rule is
## called, and what they care about.
const BLOCS := {
	"commons": ["ชาวบ้าน", "สภาผู้เฒ่า", "อยากอิ่ม มีบ้าน ภาษีเบา"],
	"guilds": ["ช่าง", "สมาพันธ์ช่าง", "อยากได้เครื่องมือและงาน"],
	"traders": ["พ่อค้า", "สาธารณรัฐ", "อยากได้ภาษีเบาและทางค้า"],
	"clergy": ["นักบวช", "รัฐศาสนา", "อยากได้วิหารและผู้ศรัทธา"],
	"nobles": ["ตระกูลใหญ่", "ราชาธิปไตย", "อยากได้เมืองสงบและภาษีเบา"],
}
const BLOC_BY_NUMBER := ["commons", "guilds", "traders", "clergy", "nobles"]
const BLOC_COLORS: Array[Color] = [Color("8fbf5a"), Color("e0794a"), Color("e3b040"), Color("a76bd0"), Color("5aa9e6")]
const LEADERS := ["ผู้เฒ่า", "หัวหน้าสมาพันธ์", "ผู้นำสาธารณรัฐ", "ผู้นำรัฐศาสนา", "ราชา"]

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
	"world_full": "โลกนี้ไม่มีที่ว่างให้ตั้งเมืองใหม่แล้ว",
	"bad_code": "รหัสเข้าร่วมไม่ถูกต้อง",
	"bad_key": "ไฟล์กุญแจของผู้เล่นใช้ไม่ได้",
	"seat_taken": "เทพของคุณถูกเปิดเล่นจากอีกหน้าจอหนึ่ง",
	"not_your_land": "คุณไม่มีสิทธิ์สั่งในแดนนี้",
	"too_far": "ไกลเกินไป ต้องอยู่ห่างจากเมืองของคุณไม่เกิน 2 แดน",
	"not_at_war": "ทำได้เฉพาะกับแดนของเทพที่กำลังทำสงครามกัน",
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
	"wonder_stands": "สิ่งมหัศจรรย์นี้มีอยู่แล้วในโลก และมีได้แห่งเดียว",
	"wonder_not_ready": "เมืองนี้ยังมีไม่ครบตามที่ต้องใช้",
	"wonder_begun": "เมืองนี้กำลังสร้างสิ่งมหัศจรรย์อยู่แล้ว",
	"no_way_there": "ไม่มีทางไปถึง ต้องผ่านแดนของเทพที่ไม่ใช่มิตร หรือต้องมีท่าเรือก่อน",
	"army_is_out": "กองทัพของเมืองนี้ออกไปแล้ว",
	"no_army": "เมืองนี้ไม่มีกองทัพให้เรียกกลับ",
	"left_in_peace": "เมืองนั้นเพิ่งผ่านศึก ไม่มีใครอยากกลับไปอีกตอนนี้",
	"besieged_by_another": "เทพองค์อื่นล้อมเมืองนั้นอยู่แล้ว",
	"version": "หน้าจอกับเซิร์ฟเวอร์เป็นคนละเวอร์ชัน เปิดใหม่ทั้งคู่จากโค้ดชุดเดียวกัน",
}

const STANCES := {
	"you": "คุณ", "neutral": "เป็นกลาง", "trade": "คู่ค้า", "ally": "พันธมิตร", "rival": "คู่แข่ง", "enemy": "ศัตรู", "war": "สงคราม",
}
const OFFERS := {
	"trade": "เปิดการค้า", "ally": "เป็นพันธมิตร", "peace": "สงบศึก", "protect": "รับเป็นบริวาร", "serve": "ขอเป็นบริวาร",
}
const OFFER_BY_NUMBER := ["trade", "ally", "peace", "protect", "serve"]
## How near war is to a town.
const THREATS := {
	"quiet": "ไม่มีศัตรูอยู่ใกล้ จึงไม่มีใครต้องเป็นทหาร",
	"uneasy": "มีเมืองของคู่แข่งอยู่ใกล้ ชาวเมืองเริ่มฝึกทหารไว้บ้าง",
	"menaced": "มีเมืองของศัตรูอยู่ใกล้ ชาวเมืองเตรียมรับศึก",
	"embroiled": "อยู่ในสงคราม และมีเมืองของอีกฝ่ายอยู่ใกล้",
}
## What still keeps the soldiers of a town at home.
const LACKS := {
	"soldiers": "ทหารยังไม่พอ", "drill": "เพิ่งเรียกคน ยังรวมพลไม่เสร็จ", "rest": "ทหารเพิ่งกลับมาและยังเหนื่อย",
	"food": "เสบียงไม่พอ", "season": "ต้องรอให้พ้นฤดูหนาว", "besieged": "มีข้าศึกอยู่หน้าเมืองหรือกำลังมา", "way": "ไม่มีทางไป",
}
## In the order of the reasons why soldiers go home.
const RETREATS := [
	"เสร็จธุระแล้ว", "เทพเรียกกลับ", "ไม่มีเหตุให้รบต่อ", "ขาดเสบียง", "ทหารหมดกำลังใจ", "รบแพ้", "เหลือทหารน้อยเกินไป",
	"ต้องกลับไปป้องกันเมืองของตัวเอง",
]
## In the order of the reasons why a side wins a battle.
const EDGES := [
	"โชคช่วย เพราะสองฝ่ายสูสีกัน", "มีคนมากกว่า", "ฝึกมาดีกว่า", "มีอาวุธครบกว่า", "อาวุธดีกว่า", "กำลังใจดีกว่า", "มีผู้นำที่ดีกว่า", "ได้เปรียบที่ชัยภูมิ",
]
const OMENS := [
	"เกิดน้ำท่วม", "เกิดโรคพืช", "พบสายแร่", "พบซากอารยธรรมเก่า", "เกิดพายุ", "เกิดแผ่นดินไหว", "เกิดไฟป่า", "เกิดโรคระบาด",
	"หนาวจัด", "พบบ่อเวทมนตร์", "มีผู้ลี้ภัยมาถึง",
]
## One colour for each god, by ID.
const GOD_COLORS: Array[Color] = [
	Color("f2c14e"), Color("5aa9e6"), Color("e4572e"), Color("76c893"), Color("b388eb"), Color("f78fb3"),
	Color("4dd0c0"), Color("c9a27e"), Color("a3b18a"), Color("ff9f5a"), Color("8d99ae"), Color("d4e157"),
]

## Each part of an avatar: its name, then its choices as [key, name].
const AVATAR := {
	"kin": ["เผ่าพันธุ์เทพ", [["human", "มนุษย์"], ["elf", "เอลฟ์"], ["dwarf", "คนแคระ"], ["beast", "ครึ่งสัตว์"], ["orc", "ออร์ค"], ["lizardfolk", "มนุษย์กิ้งก่า"], ["insectoid", "มนุษย์แมลง"]]],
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


static func whose(id: float, scene: Dictionary) -> String:
	return "ของคุณ" if id == scene.you else "ของ %s" % god(id, scene)


## A god who does what the next word says. Only a name needs a space before it.
static func does(id: float, scene: Dictionary) -> String:
	return god(id, scene) + ("" if id == scene.you else " ")


## What soldiers took from a town.
static func spoils(p: Dictionary) -> String:
	var out: PackedStringArray = []
	if p.coins > 0:
		out.append("เหรียญ %s" % number(p.coins))
	if p.food > 0:
		out.append("อาหาร %s หน่วย" % number(p.food))
	return " กับ".join(out)


## The climate of the continent a region lies on.
static func zone(region: int, scene: Dictionary) -> String:
	return scene.zones[region % int(scene.cols) / int(scene.span) if scene.span > 0 else 0]


static func town(region: float, scene: Dictionary) -> String:
	var name: String = scene.globe.regions[int(region)].get("name", "")
	return name if name != "" else "แดน %d" % (region + 1)


static func calling(number_: float) -> String:
	return CALLINGS[CALLING_BY_NUMBER[int(number_)]][0]


## What the herds and the beasts of prey of a region are.
static func animals(region: float, scene: Dictionary) -> Array:
	return ANIMALS[zone(int(region), scene)]


## Tells a line of history. Of some things only the first is written down: the first
## in the town, or in the world's own history the first anywhere.
static func history(line: Dictionary, scene: Dictionary, of_world: bool) -> String:
	var p: Dictionary = line.get("p", {})
	var who: String = line.get("n", "")
	match line.k:
		"SETTLEMENT_FOUNDED":
			if p.has("from"):
				return "ผู้คน %d คนจาก %s มาก่อตั้ง %s" % [p.population, town(p.from, scene), who]
			return "ก่อตั้ง %s มีคน %d คน" % [who, p.population] if p.has("population") else "ก่อตั้ง %s" % who
		"HARVEST": return "เก็บเกี่ยวครั้งแรก ได้อาหาร %s หน่วย" % number(p.food)
		"BUILDING_DONE": return "สร้าง%sหลังแรก" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"MIRACLE": return "%sทำปาฏิหาริย์ \"%s\" ที่นี่เป็นครั้งแรก" % [does(p.god, scene), POWERS[POWER_BY_NUMBER[int(p.power)]][0]]
	var event := {"event_type": line.k, "payload": p, "name": who, "gods": line.get("g", []), "region": line.region}
	if of_world and line.k in ["TIER_CHANGED", "ERA_BEGAN"]:
		return "%sเป็นแห่งแรกของโลก" % _tell(event, scene)
	if of_world and line.k == "DISCOVERY":
		return ("ฟื้นวิชา%sจากซากเมืองเป็นแห่งแรกของโลก" if p.heard == 2 else "ค้นพบวิชา%sเป็นแห่งแรกของโลก") % ARTS[int(p.art)][0]
	return _tell(event, scene)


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
	var ruler := does(scene.globe.regions[int(event.region)].ruler, scene) if event.region >= 0 else ""
	var gods: Array = event.get("gods", []).map(func(id): return god(id, scene))
	match event.event_type:
		"SETTLEMENT_FOUNDED": return "ก่อตั้ง %s มีคน %d คน" % [who, p.population]
		"TOWN_FELL": return "%s ร้างลง%s %s" % [who, "หลังตั้งมา %d ปี" % p.years if p.years > 0 else "ในปีแรก", ENDS[END_BY_NUMBER[int(p.end)]]]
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
		"PRAYER_ANSWERED": return "%sตอบคำอธิษฐาน%s มีผู้ศรัทธาใหม่ %d คน" % [does(p.god, scene), PLEAS[PLEA_BY_NUMBER[int(p.plea)]], p.converts]
		"PRAYER_UNANSWERED": return "คำอธิษฐาน%sไร้คำตอบ ศรัทธาเสื่อมลง" % PLEAS[PLEA_BY_NUMBER[int(p.plea)]]
		"MIRACLE":
			var text := "ปาฏิหาริย์%s: %s" % [whose(p.god, scene), POWERS[POWER_BY_NUMBER[int(p.power)]][0]]
			if p.has("shielded"):
				text += " แต่เกราะคุ้มเมืองรับไว้ได้"
			if p.has("dead") and (p.houses + p.dead > 0 or not p.has("fallen")):
				text += " บ้านพัง %d หลัง ตาย %d คน" % [p.houses, p.dead]
			if p.has("fallen"):
				text += " โดนค่าย%s ทหารตาย %d คน" % [whose(p.by, scene), p.fallen]
			return text
		"DIVINE_EXHAUSTION": return "เทพฝืนพลังจนหมดแรง ธรรมชาติปั่นป่วน พัก %d วัน" % p.days
		"POWER_LEARNED": return "%sเรียนรู้พลัง%s" % [ruler, POWERS[POWER_BY_NUMBER[int(p.power)]][0]]
		"HOLY_GROUND": return "เกิดสถานที่ศักดิ์สิทธิ์จากปาฏิหาริย์"
		"COUNSEL": return "%sชี้นำสภาให้%s" % [does(p.god, scene), POLICIES[POLICY_BY_NUMBER[int(p.policy)]]]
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
		"RUINS_FOUND": return "พบซาก %s เมืองของ%sที่ร้างมา %s ปี ได้เครื่องมือ %d ชิ้น และความรู้ %d" % [who, RACES.values()[int(p.race)], number(p.years), p.tools, p.knowledge]
		"HERDS_TEEMING": return "ฝูง%sมีมากจนเต็มทุ่ง ราว %s ตัว ล่าได้ง่าย แต่หญ้าจะหมดเร็ว" % [animals(event.region, scene)[0], number(p.heads)]
		"PASTURE_BARE": return "ฝูง%sกินหญ้าจนทุ่งโล่ง อีกไม่นานจะอดตายไปมาก" % animals(event.region, scene)[0]
		"HERDS_GONE": return "%sเหลือน้อย ราว %s ตัว พรานกลับบ้านมือเปล่าบ่อยขึ้น" % [animals(event.region, scene)[0], number(p.heads)]
		"HERDS_BACK": return "ฝูง%sกลับมาแล้ว ราว %s ตัว" % [animals(event.region, scene)[0], number(p.heads)]
		"WOLVES":
			var text := "%sหิวโซบุกเข้าเมือง เสียอาหาร %s หน่วย " % [animals(event.region, scene)[1], number(p.food)]
			if who != "":
				return text + "แต่ %s ไล่ไปได้โดยไม่มีใครตาย" % who
			return text + ("มีคนตาย %d คน" % p.dead if p.dead > 0 else "ชาวเมืองช่วยกันไล่ไปได้")
		"FIGURE_ROSE":
			if CALLING_BY_NUMBER[int(p.calling)] == "rebel":
				return "%s วัย %d ปี ลุกขึ้นเป็นผู้นำของคนที่ไม่พอใจ" % [who, p.age]
			return "%s วัย %d ปี กลายเป็น%sที่ทั้งเมืองพูดถึง" % [who, p.age, calling(p.calling)]
		"FIGURE_DIED": return "%s %sของเมือง เสียชีวิตในวัย %d ปี" % [who, calling(p.calling), p.age]
		"FIGURE_LEFT": return "%s %sของเมือง ย้ายไปอยู่ที่อื่นกับครอบครัว" % [who, calling(p.calling)]
		"FIGURE_CAME": return "%s %sชื่อดังจากเมืองอื่น ย้ายมาอยู่ที่นี่" % [who, calling(p.calling)]
		"REBEL_RESTED": return "%s เลิกก่อกบฏ เพราะผู้คนพอใจและไม่มีใครตามแล้ว" % who
		"PROPHECY": return "%s ทำนายว่าอีก %d วันจะ%s" % [who, p.days, OMENS[int(p.omen)]]
		"ECLIPSE": return "สุริยุปราคาเหนือทั้งโลก ผู้คนหันมองเทพของตน"
		"COMET": return "ดาวหางพาดผ่านฟ้า เทพทุกองค์ได้พลังเพิ่ม %d" % p.power
		"STORM":
			var text := "พายุถล่มชายฝั่ง บ้านพัง %d หลัง" % p.houses
			return text + (" เรือสินค้าจม %d เที่ยว" % p.ships if p.ships > 0 else "")
		"QUAKE": return "แผ่นดินไหว บ้านพัง %d หลัง อาคารทุกหลังเสียหาย" % p.houses
		"WILDFIRE": return "ไฟป่า เสียไม้ %s หน่วย บ้านไหม้ %d หลัง" % [number(p.wood), p.houses]
		"PLAGUE": return "โรคระบาดเข้าเมือง"
		"PLAGUE_ENDED": return "โรคระบาดสงบลง มีคนตาย %d คน" % p.dead
		"BITTER_WINTER": return "หนาวจัดผิดปกติ จะอยู่ราว %d วัน" % p.days
		"WELLSPRING": return "พบบ่อเวทมนตร์ผุดขึ้นใกล้เมือง"
		"REFUGEES": return "ผู้ลี้ภัย %d คนมาขออาศัย และเมืองรับไว้" % p.people
		"DISCOVERY": return "%s%s (%s)" % [["ค้นพบ", "เรียนรู้จากเมืองอื่น: ", "เรียนรู้จากซากเมือง: "][int(p.heard)], ARTS[int(p.art)][0], ARTS[int(p.art)][1]]
		"ERA_BEGAN": return "เข้าสู่%s" % ERAS[ERA_BY_NUMBER[int(p.era)]]
		"GOVERNMENT_CHANGED":
			var text: String = "%s%s เปลี่ยนการปกครองเป็น%s" % [BLOCS[BLOC_BY_NUMBER[int(p.to)]][0], "ยึดอำนาจ" if p.forced > 0 else "ขึ้นครองเมือง", BLOCS[BLOC_BY_NUMBER[int(p.to)]][1]]
			return "%s นำ%s" % [who, text] if who != "" else text
		"NEW_LEADER": return "%s ขึ้นเป็น%s%s" % [who, LEADERS[int(p.rule)], " สืบต่อจากพ่อแม่" if p.heir > 0 else ""]
		"RIOT": return "ชาวบ้านก่อจลาจล แบ่งเงินจากคลังไป %s เหรียญ" % number(p.coins)
		"STRIKE": return "ช่างหยุดงานประท้วง %d วัน" % p.days
		"BOYCOTT": return "พ่อค้าปิดร้านประท้วง %d วัน" % p.days
		"DENOUNCED": return "นักบวชเทศน์ตำหนิผู้ปกครองและเทพของเมือง ศรัทธาลดลง"
		"PLOT": return "ตระกูลใหญ่ก่อการ ยึดเงินคลังไป %s เหรียญ" % number(p.coins)
		"BACKED": return "%sหนุนหลัง%s" % [does(p.god, scene), BLOCS[BLOC_BY_NUMBER[int(p.bloc)]][0]]
		"LEVY": return "%sขอให้%s" % [does(p.god, scene), "เก็บภาษีหนักขึ้น" if p.by > 0 else "ลดภาษี"]
		"UPRISING": return "ชาวเมืองลุกฮือ เลิกเชื่อฟัง%s และเป็นเมืองอิสระ" % god(p.from, scene)
		"LAND_CHANGED_HANDS": return "%s%s (เดิม %s)" % ["ถูกยึดไปอยู่ใต้การปกครอง" if p.has("force") else "เปลี่ยนไปอยู่ใต้การปกครอง", whose(p.to, scene), god(p.from, scene)]
		"COLONY": return "%s ส่งคน %d คนจาก %s ไปตั้งเมืองใหม่ที่ %s" % [gods[0], p.people, town(p.from, scene), town(p.region, scene)]
		"GOD_ARRIVED": return "%s มาถึงโลกนี้ และตั้งเมืองที่ %s" % [gods[0], town(p.region, scene)]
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
		"ROUSED": return "%sเรียกชาวเมืองให้ยกทัพไป%s %s" % [does(p.god, scene), "ช่วย" if p.help > 0 else "ตี", town(p.to, scene)]
		"CALL_FADED": return "ชาวเมืองเลิกคิดจะยกทัพไป %s เพราะเตรียมตัวไม่พร้อมสักที" % town(p.to, scene)
		"ARMY_LEFT": return "%s นำทหาร %d คนออกไป%s %s" % [who, p.men, "ช่วย" if p.help > 0 else "ตี", town(p.to, scene)]
		"ARMY_HOME":
			var text := "%sทหาร %d คนกลับจาก %s ถึงบ้านแล้ว" % [who + " นำ" if who != "" else "", p.men, town(p.from, scene)]
			if p.lost > 0:
				text += " เสียไป %d คน" % p.lost
			if p.coins + p.food > 0:
				text += " ได้%sมาด้วย" % spoils(p)
			return text
		"ARMY_LOST": return "ทหาร %d คนที่ไป %s ไม่มีใครได้กลับมา" % [p.men, town(p.from, scene)]
		"SIEGE_BEGAN": return "กองทัพ %d คน%s จาก %s มาล้อมเมือง" % [p.men, whose(p.by, scene), town(p.from, scene)]
		"SIEGE_LIFTED": return "กองทัพ%s เลิกล้อมเมืองหลัง %d วัน เพราะ%s" % [whose(p.by, scene), p.days, RETREATS[int(p.why)]]
		"TOWN_FREED": return "กองทัพ%s ถอนออกจากเมืองที่ยึดไว้ เพราะ%s" % [whose(p.by, scene), RETREATS[int(p.why)]]
		"BATTLE":
			var sides := [whose(p.by, scene), whose(p.god, scene)]
			if p.kept == 0:
				sides.reverse()
			return "รบกันนอกเมือง ทหาร%s ชนะทหาร%s เพราะ%s ฝ่ายล้อมตาย %d จาก %d คน ฝ่ายเมืองตาย %d จาก %d คน" % [sides[0], sides[1], EDGES[int(p.why)], p.lost, p.men, p.killed, p.foes]
		"TOWN_TAKEN":
			var text := "เมืองแตกหลังถูกล้อม %d วัน ทหาร%s %s มีคนตาย %d คน" % [p.days, whose(p.by, scene), "เข้ายึดเมืองไว้" if p.held > 0 else "ปล้นแล้วถอนกลับ", p.dead]
			return text + (" เสีย%s" % spoils(p) if p.coins + p.food > 0 else "")
		"DEED": return "%sบรรลุเป้าหมาย: %s ได้ศรัทธา %s" % [does(p.god, scene), DEEDS.values()[int(p.deed)][0], number(p.faith)]
		"FEAT":
			var text := "ทั้งโลกร่วมกันบรรลุ \"%s\" เทพทุกองค์ได้ศรัทธา %s" % [FEATS.values()[int(p.feat)][0], number(p.faith)]
			return text + (" ผู้ทำมากที่สุดคือ %s" % gods[0] if event.gods[0] > 0 else "")
		"VISION": return "ชาวเมืองฝันเห็น%s และตั้งใจจะสร้างให้เป็นจริง" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"VISION_FADED": return "ความฝันถึง%sจางหายไป" % BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]
		"WONDER_DONE": return "%s สร้าง%sสำเร็จ มีแห่งเดียวในโลก" % [town(p.region, scene), BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]]
		"WONDER_BEATEN": return "%s สร้าง%sเสร็จก่อน ชาวเมืองจึงเลิกสร้าง และเก็บวัสดุคืนได้บางส่วน" % [town(p.region, scene), BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]]]
		"WONDER_FELL": return "%sที่ %s พังลง ใครจะสร้างขึ้นใหม่ก็ได้" % [BUILDINGS[BUILDING_BY_NUMBER[int(p.building)]], town(p.region, scene)]
	return event.event_type
