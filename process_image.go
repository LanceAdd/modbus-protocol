package modbus

import "errors"

// ProcessImage is the interface for Modbus data storage back-ends. Implementations
// store coils, discrete inputs, holding registers, and input registers.
type ProcessImage interface {
	ReadCoils(start uint16, quantity uint16) ([]bool, error)
	ReadDiscreteInputs(start uint16, quantity uint16) ([]bool, error)
	ReadHoldingRegisters(start uint16, quantity uint16) ([]uint16, error)
	ReadInputRegisters(start uint16, quantity uint16) ([]uint16, error)
	WriteSingleCoil(address uint16, value bool) error
	WriteSingleRegister(address uint16, value uint16) error
	WriteMultipleCoils(start uint16, values []bool) error
	WriteMultipleRegisters(start uint16, values []uint16) error
}

var (
	// ErrProcessImageAddressOutOfRange indicates that the requested Modbus data
	// address range does not exist in the process image.
	ErrProcessImageAddressOutOfRange = errors.New("modbus process image address out of range")
	// ErrProcessImageQuantityOutOfRange indicates that the requested quantity is
	// zero or otherwise invalid for the target operation.
	ErrProcessImageQuantityOutOfRange = errors.New("modbus process image quantity out of range")
	// ErrProcessImageWriteValuesEmpty indicates that a multi-write call did not
	// provide any values to write.
	ErrProcessImageWriteValuesEmpty = errors.New("modbus process image write values empty")
)
