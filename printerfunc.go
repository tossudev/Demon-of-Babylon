package main


var (
	padding []byte = []byte{0x1b, 0x64}
	cut []byte = []byte{0x1D, 0x56, 0x01}
)


func AddLines(count int) (fn []byte) {
	fn = padding
	fn = append(fn, byte(count))
	return
}


func Cut() []byte {
	return cut
}
