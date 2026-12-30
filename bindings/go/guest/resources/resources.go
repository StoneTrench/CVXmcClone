// Package resources was auto generated.
package resources


import "unsafe"
import "math"
import . "github.com/StoneTrench/CovarexEngine/cli/gen/library"
import "context"

import . "github.com/StoneTrench/CovarexEngine/cli/gen/library/guestalloc"

func wasmBufferConsume(buffer *[]byte, size int) {
	WasmBufferConsume(buffer, size)
}


var _ unsafe.Pointer
var _ = math.Sqrt2
var _ Result[struct{}, struct{}]
var _ context.Context

func BufferWriteU8(buffer *[]byte, value uint8) {
	*buffer = append(*buffer, value)
}

func BufferWriteU16(buffer *[]byte, value uint16) {
	*buffer = append(*buffer, byte(value), byte(value>>8))
}

func BufferWriteU32(buffer *[]byte, value uint32) {
	*buffer = append(*buffer, byte(value), byte(value>>8), byte(value>>16), byte(value>>24))
}

func BufferWriteU64(buffer *[]byte, value uint64) {
	*buffer = append(*buffer, byte(value), byte(value>>8), byte(value>>16), byte(value>>24), byte(value>>32), byte(value>>40), byte(value>>48), byte(value>>56))
}

func BufferWriteI8(buffer *[]byte, value int8) { BufferWriteU8(buffer, uint8(value)) }
func BufferWriteI16(buffer *[]byte, value int16) { BufferWriteU16(buffer, uint16(value)) }
func BufferWriteI32(buffer *[]byte, value int32) { BufferWriteU32(buffer, uint32(value)) }
func BufferWriteI64(buffer *[]byte, value int64) { BufferWriteU64(buffer, uint64(value)) }
func BufferWriteF32(buffer *[]byte, value float32) { BufferWriteU32(buffer, math.Float32bits(value)) }
func BufferWriteF64(buffer *[]byte, value float64) { BufferWriteU64(buffer, math.Float64bits(value)) }

func BufferWriteBool(buffer *[]byte, value bool) {
	if value { BufferWriteU8(buffer, 1) } else { BufferWriteU8(buffer, 0) }
}

func BufferWriteString(buffer *[]byte, value string) {
	BufferWriteU32(buffer, uint32(len(value)))
	*buffer = append(*buffer, value...)
}

func BufferWriteUsize(buffer *[]byte, value uint32) { BufferWriteU32(buffer, value) }


func BufferReadU8(buffer *[]byte) uint8 {
	if len(*buffer) == 0 {
		panic("cannot read from an empty buffer, buffer was consumed incorrectly before this point, or is malformed")
	}
	value := (*buffer)[0]
	wasmBufferConsume(buffer, 1)
	return value
}

func BufferReadU16(buffer *[]byte) uint16 {
	value := uint16(BufferReadU8(buffer))
	value |= uint16(BufferReadU8(buffer)) << 8
	return value
}

func BufferReadU32(buffer *[]byte) uint32 {
	value := uint32(BufferReadU8(buffer))
	value |= uint32(BufferReadU8(buffer)) << 8
	value |= uint32(BufferReadU8(buffer)) << 16
	value |= uint32(BufferReadU8(buffer)) << 24
	return value
}

func BufferReadU64(buffer *[]byte) uint64 {
	value := uint64(BufferReadU32(buffer))
	value |= uint64(BufferReadU32(buffer)) << 32
	return value
}

func BufferReadI8(buffer *[]byte) int8 { return int8(BufferReadU8(buffer)) }
func BufferReadI16(buffer *[]byte) int16 { return int16(BufferReadU16(buffer)) }
func BufferReadI32(buffer *[]byte) int32 { return int32(BufferReadU32(buffer)) }
func BufferReadI64(buffer *[]byte) int64 { return int64(BufferReadU64(buffer)) }
func BufferReadF32(buffer *[]byte) float32 { return math.Float32frombits(BufferReadU32(buffer)) }
func BufferReadF64(buffer *[]byte) float64 { return math.Float64frombits(BufferReadU64(buffer)) }

func BufferReadBool(buffer *[]byte) bool { return BufferReadU8(buffer) != 0 }

func BufferReadString(buffer *[]byte) string {
	size := int(BufferReadU32(buffer))
	value := string((*buffer)[:size])
	wasmBufferConsume(buffer, size)
	return value
}

func BufferReadUsize(buffer *[]byte) uint32 { return BufferReadU32(buffer) }

type BlockType struct{Name string;Color Color;IsSolid bool;Textures [6]string};

type Color struct{R uint8;G uint8;B uint8;A uint8};
//go:wasmimport resources reg-add-block
func wasmRegAddBlock(ip, ic, opp, ocp uint32);
//go:wasmimport resources reg-get-block
func wasmRegGetBlock(ip, ic, opp, ocp uint32);
//go:wasmimport resources append-lang
func wasmAppendLang(ip, ic, opp, ocp uint32);
// RegAddBlock registers a new block type.
func RegAddBlock(block BlockType)(namespaceid Result[string,string]) {
t0:=new([]byte);
t1:=block.Name;
BufferWriteString(t0, t1);
t2:=block.Color;
t3:=t2.R;
BufferWriteU8(t0, t3);
t4:=t2.G;
BufferWriteU8(t0, t4);
t5:=t2.B;
BufferWriteU8(t0, t5);
t6:=t2.A;
BufferWriteU8(t0, t6);
t7:=block.IsSolid;
BufferWriteBool(t0, t7);
t8:=block.Textures;
for t10 := range 6 {
t9:=t8[t10];
BufferWriteString(t0, t9);
}
t12:=(uint32)(len(*t0));
var t11 uint32;
if t12 != 0 {
t11=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t13 uint32;
var t14 uint32;
wasmRegAddBlock(t11,t12,(uint32)(uintptr(unsafe.Pointer(&t13))),(uint32)(uintptr(unsafe.Pointer(&t14))));
t15:=new([]byte);
WasmRegisterGuestBuffer(t15, t13, t14);
t17:=BufferReadBool(t15);
var t16 Result[string,string];
t16.Flag = t17;
if t17 {
t18:=BufferReadString(t15);
t16.Value = t18;
} else {
t19:=BufferReadString(t15);
t16.Value = t19;
}
return t16;
}

func RegGetBlock(namespaceid string)(block Result[BlockType,string]) {
t0:=new([]byte);
BufferWriteString(t0, namespaceid);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t3 uint32;
var t4 uint32;
wasmRegGetBlock(t1,t2,(uint32)(uintptr(unsafe.Pointer(&t3))),(uint32)(uintptr(unsafe.Pointer(&t4))));
t5:=new([]byte);
WasmRegisterGuestBuffer(t5, t3, t4);
t7:=BufferReadBool(t5);
var t6 Result[BlockType,string];
t6.Flag = t7;
if t7 {
var t8 struct{Name string;Color Color;IsSolid bool;Textures [6]string};
t9:=BufferReadString(t5);
t8.Name=t9;
var t10 struct{R uint8;G uint8;B uint8;A uint8};
t11:=BufferReadU8(t5);
t10.R=t11;
t12:=BufferReadU8(t5);
t10.G=t12;
t13:=BufferReadU8(t5);
t10.B=t13;
t14:=BufferReadU8(t5);
t10.A=t14;
t8.Color=t10;
t15:=BufferReadBool(t5);
t8.IsSolid=t15;
t16:=[6]string{};
for t18 := range 6 {
t17:=BufferReadString(t5);
t16[t18]=t17;
}
t8.Textures=t16;
t6.Value = t8;
} else {
t19:=BufferReadString(t5);
t6.Value = t19;
}
return t6;
}

func AppendLang(name string)(err Option[string]) {
t0:=new([]byte);
BufferWriteString(t0, name);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t3 uint32;
var t4 uint32;
wasmAppendLang(t1,t2,(uint32)(uintptr(unsafe.Pointer(&t3))),(uint32)(uintptr(unsafe.Pointer(&t4))));
t5:=new([]byte);
WasmRegisterGuestBuffer(t5, t3, t4);
t7:=BufferReadBool(t5);
var t6 Option[string];
t6.Flag = t7;
if t7 {
t8:=BufferReadString(t5);
t6.Value = t8;
}
return t6;
}
