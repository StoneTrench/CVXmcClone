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

type BlockType struct{Name string;Color Color;IsSolid bool;Collision []Aabb;ModelIdentifier string};

type Color struct{R uint8;G uint8;B uint8;A uint8};

type Aabb struct{Offset struct{X float32;Y float32;Z float32};Scale struct{X float32;Y float32;Z float32}};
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
t8:=block.Collision;
t11:=(uint32)(len(t8));
BufferWriteUsize(t0, t11);
for t10 := range t11 {
t9:=t8[t10];
t12:=t9.Offset;
t13:=t12.X;
BufferWriteF32(t0, t13);
t14:=t12.Y;
BufferWriteF32(t0, t14);
t15:=t12.Z;
BufferWriteF32(t0, t15);
t16:=t9.Scale;
t17:=t16.X;
BufferWriteF32(t0, t17);
t18:=t16.Y;
BufferWriteF32(t0, t18);
t19:=t16.Z;
BufferWriteF32(t0, t19);
}
t20:=block.ModelIdentifier;
BufferWriteString(t0, t20);
t22:=(uint32)(len(*t0));
var t21 uint32;
if t22 != 0 {
t21=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t23 uint32;
var t24 uint32;
wasmRegAddBlock(t21,t22,(uint32)(uintptr(unsafe.Pointer(&t23))),(uint32)(uintptr(unsafe.Pointer(&t24))));
t25:=new([]byte);
WasmRegisterGuestBuffer(t25, t23, t24);
t27:=BufferReadBool(t25);
var t26 Result[string,string];
t26.Flag = t27;
if t27 {
t28:=BufferReadString(t25);
t26.Value = t28;
} else {
t29:=BufferReadString(t25);
t26.Value = t29;
}
return t26;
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
var t8 struct{Name string;Color Color;IsSolid bool;Collision []Aabb;ModelIdentifier string};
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
t19:=BufferReadUsize(t5);
t16:=make([]Aabb,t19);
for t18 := range t19 {
var t17 struct{Offset struct{X float32;Y float32;Z float32};Scale struct{X float32;Y float32;Z float32}};
var t20 struct{X float32;Y float32;Z float32};
t21:=BufferReadF32(t5);
t20.X=t21;
t22:=BufferReadF32(t5);
t20.Y=t22;
t23:=BufferReadF32(t5);
t20.Z=t23;
t17.Offset=t20;
var t24 struct{X float32;Y float32;Z float32};
t25:=BufferReadF32(t5);
t24.X=t25;
t26:=BufferReadF32(t5);
t24.Y=t26;
t27:=BufferReadF32(t5);
t24.Z=t27;
t17.Scale=t24;
t16[t18]=t17;
}
t8.Collision=t16;
t28:=BufferReadString(t5);
t8.ModelIdentifier=t28;
t6.Value = t8;
} else {
t29:=BufferReadString(t5);
t6.Value = t29;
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
