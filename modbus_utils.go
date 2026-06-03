package modbus

import "math"

// RegisterOrder controls the word order when packing a 32-bit float into two
// 16-bit Modbus registers.
type RegisterOrder int

const (
	// LowHigh stores the low word at the lower register address (typical for
	// many Modbus devices).
	LowHigh RegisterOrder = iota + 1
	// HighLow stores the high word at the lower register address.
	HighLow
)

// Float32ToRegisters packs a float32 into two uint16 registers in the specified
// word order.
func Float32ToRegisters(v float32, order RegisterOrder) (uint16, uint16) {
	bits := math.Float32bits(v)
	hi := uint16(bits >> 16)
	lo := uint16(bits & 0xFFFF)
	if order == LowHigh {
		return lo, hi
	}
	return hi, lo
}

// RegistersToFloat32 unpacks two uint16 registers into a float32 according to
// the specified word order.
func RegistersToFloat32(reg1, reg2 uint16, order RegisterOrder) float32 {
	var hi, lo uint16
	if order == LowHigh {
		lo, hi = reg1, reg2
	} else {
		hi, lo = reg1, reg2
	}
	bits := uint32(hi)<<16 | uint32(lo)
	return math.Float32frombits(bits)
}

// CRC16 computes the standard Modbus RTU CRC16 checksum.
func CRC16(data []byte) uint16 {
	crc := uint16(0xFFFF)
	for _, b := range data {
		crc ^= uint16(b)
		for range 8 {
			if crc&0x0001 != 0 {
				crc = (crc >> 1) ^ 0xA001
			} else {
				crc >>= 1
			}
		}
	}
	return crc
}
