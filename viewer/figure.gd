extends Node3D
## A god as a figure, put together from the choices made when it was created.

const Models := preload("res://models.gd")
const SKIN := {"dawn": Color("f3cdb0"), "dusk": Color("8d5f49"), "moonlit": Color("cfd6e6"), "bronze": Color("c08552")}
const HAIR := {"dawn": Color("d98e3f"), "dusk": Color("2c2233"), "moonlit": Color("eef1fa"), "bronze": Color("5a3320")}
const AURA := {"nature": Color("7fd08a"), "water": Color("6cb8f0"), "fire": Color("f58a4b"), "earth": Color("d6b15c")}
## The peoples whose skin is not like a human's: the colour that shows through each look.
const HIDE := {"orc": Color("6f9a4e"), "lizardfolk": Color("3f9c8a"), "insectoid": Color("b07a3a")}
const HIGH := 1.8 # units from the ground to the top of the head
const WIDE := {"slender": 0.9, "sturdy": 1.18, "tall": 0.94}
const HEADS := {"elf": "god_head_elf", "orc": "god_head_orc", "lizardfolk": "god_head_lizard", "insectoid": "god_head_insect"}
const NECK := 1.5
const GOLD := Color("e8bd58")
const CREAM := Color("fbf4ea")
const LARGE := 1.42 # heads are larger than life, as they are drawn

var skins: Array[ShaderMaterial] = []
var top := Node3D.new() # the head and what belongs to it


func show_avatar(who: Dictionary) -> void:
	for old in get_children():
		remove_child(old)
		old.queue_free()
	skins.clear()
	top = Node3D.new()
	add_child(top)
	var aura: Color = AURA[who.element]
	var skin: Color = SKIN[who.look]
	var hair: Color = HAIR[who.look]
	if HIDE.has(who.kin):
		skin = skin.lerp(HIDE[who.kin], 0.75)
	var short: bool = who.kin == "dwarf"
	var wide: float = WIDE[who.build] / 0.94 * (1.22 if short else 1.0)
	var tall := 0.74 if short else 1.06 if who.build == "tall" else 1.0
	var outfit := "god_%s_%s" % [who.attire, "f" if who.sex == "female" else "m"]
	var worn: Array = {
		"robe": [aura.darkened(0.28), CREAM, GOLD],
		"armour": [Color("dfe5f0"), aura.darkened(0.28), GOLD],
		"leaves": [Color("6fae5a"), CREAM, aura.lightened(0.25)]}[who.attire]
	for part in [[outfit, worn[0]], [outfit + "_second", worn[1]], [outfit + "_trim", worn[2]], [outfit + "_skin", skin]]:
		_add(self, part[0], part[1]).scale = Vector3(wide, tall, wide)
	top.scale = Vector3.ONE * LARGE
	top.position.y = NECK * tall - NECK * LARGE - 0.085
	var front := _add(top, HEADS.get(who.kin, "god_head"), skin)
	var look: ShaderMaterial = front.material_override
	look.set_shader_parameter("painted", 1 if who.sex == "female" else 2)
	look.set_shader_parameter("eyes", aura)
	match who.kin:
		"lizardfolk":
			_add(top, "god_crest", hair)
			_add(top, "god_horns", Color("f0e4c8"))
		"insectoid": _add(top, "god_feelers", hair)
		_:
			_add(top, "god_hair" if who.sex == "female" else "god_hair_m", hair)
			if who.sex == "female" or who.kin == "elf":
				_add(top, "god_hair_long", hair)
			if short and who.sex != "female":
				_add(top, "god_beard", hair)
			if who.kin == "orc":
				_add(top, "god_tusks", Color("efe6cc"))
			if who.kin == "beast":
				_add(top, "god_ears_beast", hair)
	_add(top, "god_symbol_" + who.symbol, aura.lightened(0.3), 1.0)


func _add(to: Node3D, key: String, color: Color, glow := 0.0) -> MeshInstance3D:
	var part := Models.instance(key)
	var look := ShaderMaterial.new()
	look.shader = preload("res://figure.gdshader")
	look.set_shader_parameter("covers", preload("res://surfaces/covers.png"))
	look.set_shader_parameter("tint", color)
	look.set_shader_parameter("glow", glow)
	look.set_shader_parameter("face", preload("res://surfaces/face.png"))
	look.set_shader_parameter("hair", key.begins_with("god_hair") or key in ["god_beard", "god_ears_beast", "god_crest", "god_feelers"])
	look.set_shader_parameter("neck", key.ends_with("_skin"))
	if glow == 0:
		var ink := ShaderMaterial.new()
		ink.shader = preload("res://ink.gdshader")
		ink.set_shader_parameter("tint", color)
		look.next_pass = ink
	part.material_override = look
	skins.append(look)
	to.add_child(part)
	return part


## From 0, when nothing is to be seen, to 1.
func fade(much: float) -> void:
	for look in skins:
		look.set_shader_parameter("there", much)
		if look.next_pass != null:
			(look.next_pass as ShaderMaterial).set_shader_parameter("there", much)
