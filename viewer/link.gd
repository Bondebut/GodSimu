extends Node
## Talks to the world server on this computer, one JSON object per line.

signal received(message: Dictionary)
signal joined
signal lost

const VERSION := 3
const RETRY := 2.0 # seconds

var port := 7777
var peer := StreamPeerTCP.new()
var pending := PackedByteArray()
var greeted := false
var wait := 0.0


func _process(delta: float) -> void:
	peer.poll()
	match peer.get_status():
		StreamPeerTCP.STATUS_CONNECTED:
			if not greeted:
				greeted = true
				pending.clear()
				peer.set_no_delay(true)
				say({"do": "join", "version": VERSION})
				joined.emit()
			_read()
		StreamPeerTCP.STATUS_CONNECTING:
			pass
		_:
			if greeted:
				greeted = false
				lost.emit()
			wait -= delta
			if wait <= 0:
				wait = RETRY
				peer = StreamPeerTCP.new()
				peer.connect_to_host("127.0.0.1", port)


func say(wish: Dictionary) -> void:
	if greeted:
		peer.put_data((JSON.stringify(wish) + "\n").to_utf8_buffer())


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
