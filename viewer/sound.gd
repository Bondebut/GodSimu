extends Node
## Plays the music, the weather and the news. Nothing here changes the game.

const Settings := preload("res://settings.gd")
const MUSIC := {
	"morning": preload("res://sound/morning.ogg"), "winter": preload("res://sound/winter.ogg"), "trouble": preload("res://sound/trouble.ogg"),
}
const AIR := {"birds": preload("res://sound/birds.ogg"), "wind": preload("res://sound/wind.ogg"), "rain": preload("res://sound/rain.ogg")}
const SHORT := {
	"tap": preload("res://sound/tap.ogg"), "open": preload("res://sound/open.ogg"), "refused": preload("res://sound/refused.ogg"),
	"prayer": preload("res://sound/prayer.ogg"), "goal": preload("res://sound/goal.ogg"), "wonder": preload("res://sound/wonder.ogg"),
	"sorrow": preload("res://sound/sorrow.ogg"), "howl": preload("res://sound/howl.ogg"), "built": preload("res://sound/built.ogg"),
	"bloom": preload("res://sound/bloom.ogg"), "hearth": preload("res://sound/hearth.ogg"), "thunder": preload("res://sound/thunder.ogg"),
	"shield": preload("res://sound/shield.ogg"), "restore": preload("res://sound/restore.ogg"), "wrath": preload("res://sound/wrath.ogg"),
	"horn": preload("res://sound/horn.ogg"), "battle": preload("res://sound/battle.ogg"),
}
const MIRACLES := {
	"fertility": "bloom", "growth": "bloom", "hearth": "hearth", "rain": "thunder", "shield": "shield", "restore": "restore", "wrath": "wrath",
}
const SORROWS := [
	"FOOD_SHORTAGE", "FLOOD", "BLIGHT", "STORM", "QUAKE", "WILDFIRE", "PLAGUE", "RIOT", "PLOT", "UPRISING", "BUILDING_LOST",
	"FIGURE_DIED",
]
## How loud each choice in the menu is.
const LEVELS := [["ปิด", 0.0], ["เบา", 0.35], ["ดัง", 0.8]]
const PARTS := {"music": "ดนตรี", "effects": "เสียงประกอบ"}
const FADE := 4.0 # seconds from one piece to another
const HOLD := 24.0 # the least time a piece plays, however fast the seasons pass
const AIR_HOLD := 6.0
const ROUNDS := 2 # how often a piece is heard before a rest
const REST := 45.0
## The least time between two of the same sound. News can come many a second.
const GAPS := {"tap": 0.04, "built": 12.0, "prayer": 8.0, "sorrow": 10.0, "horn": 6.0, "battle": 6.0}
const GAP := 1.0

var music := Track.new(MUSIC, HOLD, 0.55)
var air := Track.new(AIR, AIR_HOLD, 0.5)
var voices: Array[AudioStreamPlayer] = []
var last := {} # when each sound was last heard
var clock := 0.0
var rest := 0.0


## Plays one of a set of loops at a time, and fades from one to the next.
class Track extends Node:
	var players := {}
	var hold := 0.0
	var share := 1.0 # of the volume
	var volume := 0.0
	var now := ""
	var age := 1000.0

	func _init(streams: Dictionary, least: float, part: float) -> void:
		hold = least
		share = part
		for key: String in streams:
			var player := AudioStreamPlayer.new()
			player.stream = streams[key]
			player.stream.loop = true
			player.volume_linear = 0
			players[key] = player
			add_child(player)

	func want(key: String) -> void:
		if key == now or (age < hold and now != ""):
			return
		now = key
		age = 0
		if key != "" and not players[key].playing:
			players[key].play()

	func _process(delta: float) -> void:
		age += delta
		for key: String in players:
			var player: AudioStreamPlayer = players[key]
			if not player.playing:
				continue
			var goal := volume * share if key == now else 0.0
			player.volume_linear = move_toward(player.volume_linear, goal, delta / FADE)
			if player.volume_linear == 0 and key != now:
				player.stop()


func _ready() -> void:
	add_child(music)
	add_child(air)
	for i in 6:
		voices.append(AudioStreamPlayer.new())
		add_child(voices[i])
	_tune()
	# Every button there is or will be makes the same small sound.
	get_tree().node_added.connect(func(node: Node):
		if node is BaseButton and not node.pressed.is_connected(_tap):
			node.pressed.connect(_tap))


func _process(delta: float) -> void:
	clock += delta
	if music.now == "":
		rest -= delta
	elif music.age > music.players[music.now].stream.get_length() * ROUNDS:
		rest = REST
		music.want("")


func _tap() -> void:
	play("tap")


static func level(part: String) -> int:
	return clampi(int(Settings.read(part, 2)), 0, LEVELS.size() - 1)


## What the menu calls a part of the sound, with how loud it is.
static func caption(part: String) -> String:
	return "%s: %s" % [PARTS[part], LEVELS[level(part)][0]]


func next_level(part: String) -> void:
	Settings.write(part, (level(part) + LEVELS.size() - 1) % LEVELS.size())
	_tune()


func _tune() -> void:
	music.volume = LEVELS[level("music")][1]
	air.volume = LEVELS[level("effects")][1]
	if music.now != "":
		music.players[music.now].volume_linear = music.volume * music.share


func play(key: String) -> void:
	var volume: float = LEVELS[level("effects")][1]
	if volume == 0 or clock - last.get(key, -100.0) < GAPS.get(key, GAP):
		return
	last[key] = clock
	for voice in voices:
		if not voice.playing:
			voice.stream = SHORT[key]
			voice.volume_linear = volume
			voice.play()
			return


## Follows the season and the fortunes of the town on screen.
func show_frame(frame: Dictionary, month: int) -> void:
	var cold := month >= 9
	var raining: bool = frame.god.get("lasting", {}).has("rain")
	air.want("rain" if raining else "wind" if cold or frame.drought else "birds")
	if rest <= 0:
		var bad: bool = frame.settled and (frame.society.sick > 0 or frame.food_days < 45 or frame.society.unrest >= 500)
		music.want("trouble" if bad else "winter" if cold else "morning")


func hush() -> void:
	music.age = HOLD
	air.age = AIR_HOLD
	music.want("")
	air.want("")


## Only what happens on screen is heard, besides war and what concerns the whole world.
func hear(event: Dictionary, region: int) -> void:
	match event.event_type:
		"DEED", "FEAT", "VISION":
			play("goal")
		"WONDER_DONE":
			play("wonder")
		"WONDER_BEATEN", "WONDER_FELL", "WAR", "TOWN_FELL", "ARMY_LOST":
			play("sorrow")
		"ARMY_LEFT", "SIEGE_BEGAN":
			play("horn")
		"BATTLE":
			play("battle")
		_:
			if event.region != region:
				return
			if event.event_type == "PRAYER":
				play("prayer")
			elif event.event_type == "BUILDING_DONE":
				play("built")
			elif event.event_type == "WOLVES":
				play("howl")
			elif event.event_type in ["RUINS_FOUND", "FIGURE_ROSE"]:
				play("goal")
			elif event.event_type in SORROWS:
				play("sorrow")
