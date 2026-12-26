// Package resources was auto generated.
package resources


import "unsafe"
import "math"
import . "github.com/StoneTrench/CovarexEngine/cli/gen/library"
import "context"

import "github.com/tetratelabs/wazero/api"
import "fmt"
var _ api.Module

func wasmBufferConsume(buffer *[]byte, size int) {
	*buffer = (*buffer)[size:]
}

func copyBufferToGuest(ctx context.Context, mod api.Module, buffer *[]byte, opp, ocp uint32) {
	if mod == nil {
		panic("copyBufferToGuest: nil module")
	}
	if buffer == nil {
		panic("copyBufferToGuest: nil buffer pointer")
	}
	mem:=mod.Memory()
	if mem == nil {
		panic("copyBufferToGuest: nil module memory")
	}

	l := uint32(len(*buffer))
	var p uint32
	
	if l != 0 {
		alloc := mod.ExportedFunction("__wasm_alloc")
		if alloc == nil {
			panic("copyBufferToGuest: __wasm_alloc not exported")
		}

		res, err := alloc.Call(ctx, uint64(l));
		if err != nil {panic(fmt.Errorf("copyBufferToGuest: wasm allocation failed: %w", err))}

		if len(res) == 0 {
			panic("copyBufferToGuest: allocator returned no result")
		}
		p = uint32(res[0])

		if !mem.Write(p, *buffer) {
			panic("copyBufferToGuest: failed to write buffer")
		}
	}

	if !mem.WriteUint32Le(opp, p) {
		panic("copyBufferToGuest: failed to write pointer")
	}

	if !mem.WriteUint32Le(ocp, l) {
		panic("copyBufferToGuest: failed to write length")
	}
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
func RegAddBlock(t0 func(t1 context.Context, t2 api.Module, block BlockType)(namespaceid Result[string,string])) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "resources",
Name: "reg-add-block",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
var block struct{Name string;Color Color;IsSolid bool;Collision []Aabb;ModelIdentifier string};
t8:=BufferReadString(t7);
block.Name=t8;
var t9 struct{R uint8;G uint8;B uint8;A uint8};
t10:=BufferReadU8(t7);
t9.R=t10;
t11:=BufferReadU8(t7);
t9.G=t11;
t12:=BufferReadU8(t7);
t9.B=t12;
t13:=BufferReadU8(t7);
t9.A=t13;
block.Color=t9;
t14:=BufferReadBool(t7);
block.IsSolid=t14;
t18:=BufferReadUsize(t7);
t15:=make([]Aabb,t18);
for t17 := range t18 {
var t16 struct{Offset struct{X float32;Y float32;Z float32};Scale struct{X float32;Y float32;Z float32}};
var t19 struct{X float32;Y float32;Z float32};
t20:=BufferReadF32(t7);
t19.X=t20;
t21:=BufferReadF32(t7);
t19.Y=t21;
t22:=BufferReadF32(t7);
t19.Z=t22;
t16.Offset=t19;
var t23 struct{X float32;Y float32;Z float32};
t24:=BufferReadF32(t7);
t23.X=t24;
t25:=BufferReadF32(t7);
t23.Y=t25;
t26:=BufferReadF32(t7);
t23.Z=t26;
t16.Scale=t23;
t15[t17]=t16;
}
block.Collision=t15;
t27:=BufferReadString(t7);
block.ModelIdentifier=t27;
namespaceid:=t0(t1,t2,block);
t28:=new([]byte);
t29:=namespaceid.Flag;
BufferWriteBool(t28, t29);
if t29 {
t30:=namespaceid.Value.(string);
BufferWriteString(t28, t30);
} else {
t31:=namespaceid.Value.(string);
BufferWriteString(t28, t31);
}
copyBufferToGuest(t1,t2,t28,t5,t6);
},
};
}
func RegGetBlock(t0 func(t1 context.Context, t2 api.Module, namespaceid string)(block Result[BlockType,string])) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "resources",
Name: "reg-get-block",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
namespaceid:=BufferReadString(t7);
block:=t0(t1,t2,namespaceid);
t8:=new([]byte);
t9:=block.Flag;
BufferWriteBool(t8, t9);
if t9 {
t10:=block.Value.(BlockType);
t11:=t10.Name;
BufferWriteString(t8, t11);
t12:=t10.Color;
t13:=t12.R;
BufferWriteU8(t8, t13);
t14:=t12.G;
BufferWriteU8(t8, t14);
t15:=t12.B;
BufferWriteU8(t8, t15);
t16:=t12.A;
BufferWriteU8(t8, t16);
t17:=t10.IsSolid;
BufferWriteBool(t8, t17);
t18:=t10.Collision;
t21:=(uint32)(len(t18));
BufferWriteUsize(t8, t21);
for t20 := range t21 {
t19:=t18[t20];
t22:=t19.Offset;
t23:=t22.X;
BufferWriteF32(t8, t23);
t24:=t22.Y;
BufferWriteF32(t8, t24);
t25:=t22.Z;
BufferWriteF32(t8, t25);
t26:=t19.Scale;
t27:=t26.X;
BufferWriteF32(t8, t27);
t28:=t26.Y;
BufferWriteF32(t8, t28);
t29:=t26.Z;
BufferWriteF32(t8, t29);
}
t30:=t10.ModelIdentifier;
BufferWriteString(t8, t30);
} else {
t31:=block.Value.(string);
BufferWriteString(t8, t31);
}
copyBufferToGuest(t1,t2,t8,t5,t6);
},
};
}
func AppendLang(t0 func(t1 context.Context, t2 api.Module, name string)(err Option[string])) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "resources",
Name: "append-lang",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
err:=t0(t1,t2,name);
t8:=new([]byte);
t9:=err.Flag;
BufferWriteBool(t8, t9);
if t9 {
t10:=err.Value;
BufferWriteString(t8, t10);
}
copyBufferToGuest(t1,t2,t8,t5,t6);
},
};
}
