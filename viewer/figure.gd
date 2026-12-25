extends Node3D
## A god as a figure, put together from the choices made when it was created.

const Models := preload("res://models.gd")
const SKIN := {"dawn": Color("fbdfca"), "dusk": Color("8d5f49"), "moonlit": Color("eae4f2"), "bronze": Color("c08552")}
const HAIR := {"dawn": Color("f2b24c"), "dusk": Color("2c2233"), "moonlit": Color("eef1fa"), "bronze": Color("5a3320")}
const AURA := {"nature": Color("7fd08a"), "water": Color("6cb8f0"), "fire": Color("f58a4b"), "earth": Color("d6b15c")}
## The peoples whose skin is not like a human's: the colour that shows through each look.
const HIDE := {"orc": Color("6f9a4e"), "lizardfolk": Color("3f9c8a"), "insectoid": Color("b07a3a")}
## The dye of what a god wears, deeper than its light.
const DYE := {"nature": Color("2b8a57"), "water": Color("2c5fc2"), "fire": Color("c0392f"), "earth": Color("a8642a")}
const HIGH := 1.8 # units from the ground to the top of the head
const WIDE := {"slender": 0.9, "sturdy": 1.18, "tall": 0.94}
const HEADS := {"elf": "god_head_elf", "orc": "god_head_orc", "lizardfolk": "god_head_lizard", "insectoid": "god_head_insect"}
const NECK := 1.5
const GOLD := Color("e8bd58")
const CREAM := Color("fbf4ea")
enum {CLOTH, LOCKS, SKINNED, METAL, GEM, LIGHT}
const NIGHT := Color("1b1c44")
const LARGE := 1.42 # heads are larger than life, as they are drawn

var skins: Array[ShaderMaterial] = []
var aura := Color.WHITE
var top := Node3D.new() # the head and what belongs to it


func show_avatar(who: Dictionary) -> void:
	for old in get_children():
		remove_child(old)
		old.queue_free()
	skins.clear()
	top = Node3D.new()
	add_child(top)
	aura = AURA[who.element]
	var skin: Color = SKIN[who.look]
	var hair: Color = HAIR[who.look]
	if HIDE.has(who.kin):
		skin = skin.lerp(HIDE[who.kin], 0.75)
	var short: bool = who.kin == "dwarf"
	var wide: float = WIDE[who.build] / 0.94 * (1.22 if short else 1.0)
	var tall := 0.74 if short else 1.06 if who.build == "tall" else 1.0
	var outfit := "god_%s_%s" % [who.attire, "f" if who.sex == "female" else "m"]
	var dye: Color = DYE[who.element]
	var worn: Array = {
		"robe": [dye, CREAM, GOLD],
		"armour": [Color("dfe5f0"), dye, GOLD],
		"leaves": [Color("6fae5a"), CREAM, aura.lightened(0.25)]}[who.attire]
	var size := Vector3(wide, tall, wide)
	for part in [[outfit, worn[0], CLOTH], [outfit + "_second", worn[1], CLOTH], [outfit + "_trim", worn[2], CLOTH if who.attire == "leaves" else METAL], [outfit + "_skin", skin, SKINNED], ["god_gems_" + outfit.trim_prefix("god_"), aura, GEM]]:
		var one := _add(self, part[0], part[1], part[2])
		one.scale = size
		one.material_override.set_shader_parameter("stands", true)
		one.material_override.set_shader_parameter("lining", dye.lerp(NIGHT, 0.55))
		if one.material_override.next_pass != null:
			(one.material_override.next_pass as ShaderMaterial).set_shader_parameter("stands", true)
	var held := (Vector3(0.225, 1.40, 0.262) if who.sex == "female" else Vector3(0.262, 1.32, 0.252)) * size
	_add(self, "god_light", aura.lightened(0.15), LIGHT).position = held
	_shine(self, held, 0.34, 0.75)
	top.scale = Vector3.ONE * LARGE
	top.position.y = NECK * tall - NECK * LARGE - 0.100
	var front := _add(top, HEADS.get(who.kin, "god_head"), skin, SKINNED)
	var look: ShaderMaterial = front.material_override
	look.set_shader_parameter("painted", 1 if who.sex == "female" else 2)
	match who.kin:
		"lizardfolk":
			_add(top, "god_crest", hair, LOCKS)
			_add(top, "god_horns", Color("f0e4c8"), SKINNED)
		"insectoid": _add(top, "god_feelers", hair, LOCKS)
		_:
			_add(top, "god_hair" if who.sex == "female" else "god_hair_m", hair, LOCKS)
			if who.sex == "female" or who.kin == "elf":
				_add(top, "god_hair_long", hair, LOCKS)
			if short and who.sex != "female":
				_add(top, "god_beard", hair, LOCKS)
			if who.kin == "orc":
				_add(top, "god_tusks", Color("efe6cc"), SKINNED)
			if who.kin == "beast":
				_add(top, "god_ears_beast", hair, LOCKS)
	_add(top, "god_symbol_" + who.symbol, aura.lightened(0.35).lerp(GOLD, 0.25), LIGHT)
	_shine(top, Vector3(0, 1.66, -0.16), 1.0, 0.55)


func _add(to: Node3D, key: String, color: Color, stuff: int) -> MeshInstance3D:
	var part := Models.instance(key)
	var look := ShaderMaterial.new()
	look.shader = preload("res://figure.gdshader")
	look.set_shader_parameter("covers", preload("res://surfaces/covers.png"))
	look.set_shader_parameter("tint", color)
	look.set_shader_parameter("stuff", stuff)
	look.set_shader_parameter("glow", 1.0 if stuff == LIGHT else 0.0)
	look.set_shader_parameter("eyes", aura)
	look.set_shader_parameter("face", preload("res://surfaces/face.png"))
	look.set_shader_parameter("neck", key.ends_with("_skin"))
	if stuff != LIGHT:
		var ink := ShaderMaterial.new()
		ink.shader = preload("res://ink.gdshader")
		ink.set_shader_parameter("tint", color)
		look.next_pass = ink
	part.material_override = look
	skins.append(look)
	to.add_child(part)
	return part


## Soft light at one place.
func _shine(to: Node3D, at: Vector3, size: float, strong: float) -> void:
	var part := MeshInstance3D.new()
	var plane := QuadMesh.new()
	var look := ShaderMaterial.new()
	look.shader = preload("res://aura.gdshader")
	look.set_shader_parameter("tint", aura.lightened(0.2))
	look.set_shader_parameter("strong", strong)
	plane.material = look
	part.mesh = plane
	part.position = at
	part.scale = Vector3.ONE * size
	part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	skins.append(look)
	to.add_child(part)


## Out on the land, and not in a portrait.
func go_out() -> void:
	for look in skins:
		look.set_shader_parameter("outdoors", true)


## From 0, when nothing is to be seen, to 1.
func fade(much: float) -> void:
	for look in skins:
		look.set_shader_parameter("there", much)
		if look.next_pass != null:
			(look.next_pass as ShaderMaterial).set_shader_parameter("there", much)
