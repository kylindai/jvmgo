package classfile

type ConstantUtf8Info struct {
	val string
}

func (self *ConstantUtf8Info) readInfo(reader *ClassReader) {
	length := reader.readUint16()
	bytes := reader.readBytes(uint32(length))
	self.val = decodeMUTF8(bytes)
}

func decodeMUTF8(bytes []byte) string {
	return string(bytes)
}
