// Package env was auto generated.
package env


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
//go:wasmimport env log-info
func wasmLogInfo(ip, ic uint32);
//go:wasmimport env log-warn
func wasmLogWarn(ip, ic uint32);
//go:wasmimport env log-error
func wasmLogError(ip, ic uint32);
//go:wasmimport env config-set-int
func wasmConfigSetInt(ip, ic uint32);
//go:wasmimport env config-set-float
func wasmConfigSetFloat(ip, ic uint32);
//go:wasmimport env config-set-string
func wasmConfigSetString(ip, ic uint32);
//go:wasmimport env config-get-int
func wasmConfigGetInt(ip, ic, opp, ocp uint32);
//go:wasmimport env config-get-float
func wasmConfigGetFloat(ip, ic, opp, ocp uint32);
//go:wasmimport env config-get-string
func wasmConfigGetString(ip, ic, opp, ocp uint32);

func LogInfo(msg string)() {
t0:=new([]byte);
BufferWriteString(t0, msg);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmLogInfo(t1,t2);
}

func LogWarn(msg string)() {
t0:=new([]byte);
BufferWriteString(t0, msg);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmLogWarn(t1,t2);
}

func LogError(msg string)() {
t0:=new([]byte);
BufferWriteString(t0, msg);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmLogError(t1,t2);
}

func ConfigSetInt(name string, value int64)() {
t0:=new([]byte);
BufferWriteString(t0, name);
BufferWriteI64(t0, value);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmConfigSetInt(t1,t2);
}

func ConfigSetFloat(name string, value float64)() {
t0:=new([]byte);
BufferWriteString(t0, name);
BufferWriteF64(t0, value);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmConfigSetFloat(t1,t2);
}

func ConfigSetString(name string, value string)() {
t0:=new([]byte);
BufferWriteString(t0, name);
BufferWriteString(t0, value);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
wasmConfigSetString(t1,t2);
}

func ConfigGetInt(name string)(value int64) {
t0:=new([]byte);
BufferWriteString(t0, name);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t3 uint32;
var t4 uint32;
wasmConfigGetInt(t1,t2,(uint32)(uintptr(unsafe.Pointer(&t3))),(uint32)(uintptr(unsafe.Pointer(&t4))));
t5:=new([]byte);
WasmRegisterGuestBuffer(t5, t3, t4);
t6:=BufferReadI64(t5);
return t6;
}

func ConfigGetFloat(name string)(value float64) {
t0:=new([]byte);
BufferWriteString(t0, name);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t3 uint32;
var t4 uint32;
wasmConfigGetFloat(t1,t2,(uint32)(uintptr(unsafe.Pointer(&t3))),(uint32)(uintptr(unsafe.Pointer(&t4))));
t5:=new([]byte);
WasmRegisterGuestBuffer(t5, t3, t4);
t6:=BufferReadF64(t5);
return t6;
}

func ConfigGetString(name string)(value string) {
t0:=new([]byte);
BufferWriteString(t0, name);
t2:=(uint32)(len(*t0));
var t1 uint32;
if t2 != 0 {
t1=(uint32)(uintptr(unsafe.Pointer(&((*t0)[0]))));
}
var t3 uint32;
var t4 uint32;
wasmConfigGetString(t1,t2,(uint32)(uintptr(unsafe.Pointer(&t3))),(uint32)(uintptr(unsafe.Pointer(&t4))));
t5:=new([]byte);
WasmRegisterGuestBuffer(t5, t3, t4);
t6:=BufferReadString(t5);
return t6;
}
