extends RefCounted
## The models that art/models.py wrote, each as one mesh, and what they are covered with.

const MEADOWS := ["meadow_1", "meadow_2", "meadow_4"] # with blades of grass
const FOLDER := "res://models/"
static var solid: ShaderMaterial
static var leafy: ShaderMaterial
static var crown: ShaderMaterial # of trees, which turn with the seasons
static var corn: ShaderMaterial
static var grass: ShaderMaterial
static var known := {}


static func _materials() -> void:
	solid = ShaderMaterial.new()
	solid.shader = preload("res://thing.gdshader")
	solid.set_shader_parameter("covers", preload("res://surfaces/covers.png"))
	solid.set_shader_parameter("clouds", preload("res://surfaces/noise.png"))
	leafy = ShaderMaterial.new()
	leafy.shader = preload("res://leaf.gdshader")
	leafy.set_shader_parameter("leaves", preload("res://surfaces/leaves.png"))
	leafy.set_shader_parameter("clouds", preload("res://surfaces/noise.png"))
	grass = ShaderMaterial.new()
	grass.shader = preload("res://blade.gdshader")
	grass.set_shader_parameter("blades", preload("res://surfaces/blades.png"))
	grass.set_shader_parameter("clouds", preload("res://surfaces/noise.png"))
	corn = grass.duplicate()
	corn.set_shader_parameter("corn", true)
	crown = leafy.duplicate()
	crown.set_shader_parameter("tree", true)


static func has(key: String) -> bool:
	return ResourceLoader.exists(FOLDER + key + ".glb")


static func mesh(key: String) -> Mesh:
	if not known.has(key):
		if solid == null:
			_materials()
		var scene: Node = load(FOLDER + key + ".glb").instantiate()
		var holder: MeshInstance3D = scene if scene is MeshInstance3D else scene.find_children("*", "MeshInstance3D", true, false)[0]
		var own: Mesh = holder.mesh
		scene.free()
		var foliage := crown if key.begins_with("oak") or key.begins_with("pine") else grass if key in MEADOWS else corn if key == "corn" else leafy
		for i in own.get_surface_count():
			own.surface_set_material(i, foliage if own.surface_get_material(i).resource_name == "leafy" else solid)
		known[key] = own
	return known[key]


## The solid material with another colour for cloth, for the soldiers of a god.
static func dyed(color: Color, waving := false, walking := false) -> ShaderMaterial:
	if solid == null:
		_materials()
	var own: ShaderMaterial = solid.duplicate()
	own.set_shader_parameter("tint", color)
	own.set_shader_parameter("flag", 1.0 if waving else 0.0)
	own.set_shader_parameter("still", 0.0 if walking else 1.0)
	return own


## The solid material for people, whose cloth has the colour of their custom data.
static func folk() -> ShaderMaterial:
	var own := dyed(Color.WHITE)
	own.set_shader_parameter("folk", true)
	return own


## Corn and grass change with the month, as the ground does.
static func show_season(tint: Color, crop: Color) -> void:
	if solid == null:
		_materials()
	corn.set_shader_parameter("crop", crop)
	grass.set_shader_parameter("land", Vector3(tint.r, tint.g, tint.b))


static func instance(key: String) -> MeshInstance3D:
	var out := MeshInstance3D.new()
	out.mesh = mesh(key)
	return out


## Many of the same model at once.
static func many(key: String, places: Array[Transform3D]) -> MultiMeshInstance3D:
	var all := MultiMesh.new()
	all.transform_format = MultiMesh.TRANSFORM_3D
	all.mesh = mesh(key)
	all.instance_count = places.size()
	for i in places.size():
		all.set_instance_transform(i, places[i])
	var out := MultiMeshInstance3D.new()
	out.multimesh = all
	return out
