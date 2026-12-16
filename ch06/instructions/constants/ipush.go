package constants

import (
	"jvmgo/ch06/instructions/base"
	"jvmgo/ch06/rtda"
)

type BIPUSH struct {
	val int8
} // Push byte

type SIPUSH struct {
	val int16
} // Push short

func (self *BIPUSH) FetchOperands(reader *base.BytecodeReader) {
	self.val = reader.ReadInt8()
}

func (self *BIPUSH) Execute(frame *rtda.Frame) {
	val := int32(self.val)
	frame.OperandStack().PushInt(val)
}

func (self *SIPUSH) FetchOperands(reader *base.BytecodeReader) {
	self.val = reader.ReadInt16()
}

func (self *SIPUSH) Execute(frame *rtda.Frame) {
	val := int32(self.val)
	frame.OperandStack().PushInt(val)
}
