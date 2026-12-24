extends Node
## Talks to the world server, on this computer or another, one JSON object per
## line.

signal received(message: Dictionary)
signal joined
signal lost
signal missed # nobody answered

const VERSION := 8
const RETRY := 2.0 # seconds

var host := "127.0.0.1"
var port := 7777
var code := "" # the server asks for it from other computers
var player := "" # tells apart several players on this computer
var peer := StreamPeerTCP.new()
var pending := PackedByteArray()
var greeted := false
var tried := false
var wait := 0.0


func _process(delta: float) -> void:
	peer.poll()
	match peer.get_status():
		StreamPeerTCP.STATUS_CONNECTED:
			if not greeted:
				greeted = true
				pending.clear()
				peer.set_no_delay(true)
				say({"do": "join", "version": VERSION, "key": _key(), "code": code})
				joined.emit()
			_read()
		StreamPeerTCP.STATUS_CONNECTING:
			pass
		_:
			if greeted:
				greeted = false
				lost.emit()
				tried = false
			if tried:
				tried = false
				missed.emit()
			wait -= delta
			if wait <= 0:
				wait = RETRY
				tried = true
				peer = StreamPeerTCP.new()
				peer.connect_to_host(host, port)


func say(wish: Dictionary) -> void:
	if greeted:
		peer.put_data((JSON.stringify(_whole(wish)) + "\n").to_utf8_buffer())


## Numbers that came from the server are floats here, and it wants its whole
## numbers back without a decimal point.
static func _whole(value: Variant) -> Variant:
	if value is float and value == floorf(value):
		return int(value)
	if value is Dictionary:
		var out := {}
		for key in value:
			out[key] = _whole(value[key])
		return out
	return value


## Starts over with whatever server is set now.
func reconnect() -> void:
	close()
	wait = 0
	set_process(true)


## The secret that proves to the server which god is ours. Whoever has the file
## can play as us.
func _key() -> String:
	var path := "user://%s.key" % (player.validate_filename() if player != "" else "player")
	var key := FileAccess.get_file_as_string(path).strip_edges() if FileAccess.file_exists(path) else ""
	if key.length() < 32:
		key = Crypto.new().generate_random_bytes(24).hex_encode()
		var file := FileAccess.open(path, FileAccess.WRITE)
		if file == null:
			push_error("cannot keep the player key in %s" % path)
		else:
			file.store_string(key)
	return key


func close() -> void:
	set_process(false)
	greeted = false
	peer.disconnect_from_host()


func _read() -> void:
	var size := peer.get_available_bytes()
	if size <= 0:
		return
	pending.append_array(peer.get_data(size)[1])
	var start := 0
	var end := pending.find(10)
	while end >= 0:
		var message = JSON.parse_string(pending.slice(start, end).get_string_from_utf8())
		if message is Dictionary:
			received.emit(message)
		start = end + 1
		end = pending.find(10, start)
	pending = pending.slice(start)
