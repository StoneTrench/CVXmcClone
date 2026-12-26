// Package env was auto generated.
package env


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
func LogInfo(t0 func(t1 context.Context, t2 api.Module, msg string)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "log-info",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
msg:=BufferReadString(t7);
t0(t1,t2,msg);
},
};
}
func LogWarn(t0 func(t1 context.Context, t2 api.Module, msg string)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "log-warn",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
msg:=BufferReadString(t7);
t0(t1,t2,msg);
},
};
}
func LogError(t0 func(t1 context.Context, t2 api.Module, msg string)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "log-error",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
msg:=BufferReadString(t7);
t0(t1,t2,msg);
},
};
}
func ConfigSetInt(t0 func(t1 context.Context, t2 api.Module, name string, value int64)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-set-int",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=BufferReadI64(t7);
t0(t1,t2,name,value);
},
};
}
func ConfigSetFloat(t0 func(t1 context.Context, t2 api.Module, name string, value float64)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-set-float",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=BufferReadF64(t7);
t0(t1,t2,name,value);
},
};
}
func ConfigSetString(t0 func(t1 context.Context, t2 api.Module, name string, value string)()) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-set-string",
Method: func(t1 context.Context,t2 api.Module,t3,t4 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=BufferReadString(t7);
t0(t1,t2,name,value);
},
};
}
func ConfigGetInt(t0 func(t1 context.Context, t2 api.Module, name string)(value int64)) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-get-int",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=t0(t1,t2,name);
t8:=new([]byte);
BufferWriteI64(t8, value);
copyBufferToGuest(t1,t2,t8,t5,t6);
},
};
}
func ConfigGetFloat(t0 func(t1 context.Context, t2 api.Module, name string)(value float64)) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-get-float",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=t0(t1,t2,name);
t8:=new([]byte);
BufferWriteF64(t8, value);
copyBufferToGuest(t1,t2,t8,t5,t6);
},
};
}
func ConfigGetString(t0 func(t1 context.Context, t2 api.Module, name string)(value string)) struct{ Module string; Name string; Method any } {
return struct{ Module string; Name string; Method any }{
Module: "env",
Name: "config-get-string",
Method: func(t1 context.Context,t2 api.Module,t3,t4,t5,t6 uint32){
t7 := new([]byte);
if t3 != 0 {
buf, ok := t2.Memory().Read(t3,t4);
if !ok {panic("failed to copy input buffer from guest")}
*t7 = buf;
}
name:=BufferReadString(t7);
value:=t0(t1,t2,name);
t8:=new([]byte);
BufferWriteString(t8, value);
copyBufferToGuest(t1,t2,t8,t5,t6);
},
};
}
