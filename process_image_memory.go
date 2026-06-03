package modbus

import (
	"slices"
	"sync"
)

// MemoryProcessImage stores Modbus data areas in contiguous in-memory slices.
//
// Read and Write* methods manage locking internally. Write*Unlocked methods do
// not lock and are intended for callers that already hold the write lock.
type MemoryProcessImage struct {
	mu               sync.RWMutex
	coils            []bool
	discreteInputs   []bool
	holdingRegisters []uint16
	inputRegisters   []uint16
}

// NewMemoryProcessImage returns a memory-backed process image with fixed capacities.
func NewMemoryProcessImage(
	coilCount int,
	discreteInputCount int,
	holdingRegisterCount int,
	inputRegisterCount int,
) *MemoryProcessImage {
	coilCount = max(coilCount, 0)
	discreteInputCount = max(discreteInputCount, 0)
	holdingRegisterCount = max(holdingRegisterCount, 0)
	inputRegisterCount = max(inputRegisterCount, 0)
	return &MemoryProcessImage{
		coils:            make([]bool, coilCount),
		discreteInputs:   make([]bool, discreteInputCount),
		holdingRegisters: make([]uint16, holdingRegisterCount),
		inputRegisters:   make([]uint16, inputRegisterCount),
	}
}

// ReadCoils returns coil values starting at start for quantity items.
func (m *MemoryProcessImage) ReadCoils(start uint16, quantity uint16) ([]bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return readBoolRange(m.coils, start, quantity)
}

// ReadDiscreteInputs returns discrete input values starting at start for quantity items.
func (m *MemoryProcessImage) ReadDiscreteInputs(start uint16, quantity uint16) ([]bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return readBoolRange(m.discreteInputs, start, quantity)
}

// ReadHoldingRegisters returns holding register values starting at start for quantity items.
func (m *MemoryProcessImage) ReadHoldingRegisters(start uint16, quantity uint16) ([]uint16, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return readUint16Range(m.holdingRegisters, start, quantity)
}

// ReadInputRegisters returns input register values starting at start for quantity items.
func (m *MemoryProcessImage) ReadInputRegisters(start uint16, quantity uint16) ([]uint16, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return readUint16Range(m.inputRegisters, start, quantity)
}

// WriteSingleCoil writes one coil value at address and locks internally.
func (m *MemoryProcessImage) WriteSingleCoil(address uint16, value bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteSingleCoilUnlocked(address, value)
}

// WriteSingleCoilUnlocked writes one coil value without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteSingleCoilUnlocked(address uint16, value bool) error {
	index := int(address)
	if index >= len(m.coils) {
		return ErrProcessImageAddressOutOfRange
	}
	m.coils[index] = value
	return nil
}

// WriteSingleRegister writes one holding register value at address and locks internally.
func (m *MemoryProcessImage) WriteSingleRegister(address uint16, value uint16) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteSingleRegisterUnlocked(address, value)
}

// WriteSingleRegisterUnlocked writes one holding register value without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteSingleRegisterUnlocked(address uint16, value uint16) error {
	index := int(address)
	if index >= len(m.holdingRegisters) {
		return ErrProcessImageAddressOutOfRange
	}
	m.holdingRegisters[index] = value
	return nil
}

// WriteInputRegister writes one input register value at address and locks internally.
func (m *MemoryProcessImage) WriteInputRegister(address uint16, value uint16) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteInputRegisterUnlocked(address, value)
}

// WriteInputRegisterUnlocked writes one input register value without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteInputRegisterUnlocked(address uint16, value uint16) error {
	index := int(address)
	if index >= len(m.inputRegisters) {
		return ErrProcessImageAddressOutOfRange
	}
	m.inputRegisters[index] = value
	return nil
}

// WriteDiscreteInput writes one discrete input value at address and locks internally.
func (m *MemoryProcessImage) WriteDiscreteInput(address uint16, value bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteDiscreteInputUnlocked(address, value)
}

// WriteDiscreteInputUnlocked writes one discrete input value without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteDiscreteInputUnlocked(address uint16, value bool) error {
	index := int(address)
	if index >= len(m.discreteInputs) {
		return ErrProcessImageAddressOutOfRange
	}
	m.discreteInputs[index] = value
	return nil
}

// WriteMultipleInputRegisters writes consecutive input register values and locks internally.
func (m *MemoryProcessImage) WriteMultipleInputRegisters(start uint16, values []uint16) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteMultipleInputRegistersUnlocked(start, values)
}

// WriteMultipleInputRegistersUnlocked writes consecutive input register values without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteMultipleInputRegistersUnlocked(start uint16, values []uint16) error {
	if len(values) == 0 {
		return ErrProcessImageWriteValuesEmpty
	}
	startIndex, endIndex, err := validateWriteRange(len(m.inputRegisters), start, len(values))
	if err != nil {
		return err
	}
	copy(m.inputRegisters[startIndex:endIndex], values)
	return nil
}

// WriteMultipleDiscreteInputs writes consecutive discrete input values and locks internally.
func (m *MemoryProcessImage) WriteMultipleDiscreteInputs(start uint16, values []bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteMultipleDiscreteInputsUnlocked(start, values)
}

// WriteMultipleDiscreteInputsUnlocked writes consecutive discrete input values without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteMultipleDiscreteInputsUnlocked(start uint16, values []bool) error {
	if len(values) == 0 {
		return ErrProcessImageWriteValuesEmpty
	}
	startIndex, endIndex, err := validateWriteRange(len(m.discreteInputs), start, len(values))
	if err != nil {
		return err
	}
	copy(m.discreteInputs[startIndex:endIndex], values)
	return nil
}

// WriteMultipleCoils writes consecutive coil values and locks internally.
func (m *MemoryProcessImage) WriteMultipleCoils(start uint16, values []bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteMultipleCoilsUnlocked(start, values)
}

// WriteMultipleCoilsUnlocked writes consecutive coil values without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteMultipleCoilsUnlocked(start uint16, values []bool) error {
	if len(values) == 0 {
		return ErrProcessImageWriteValuesEmpty
	}
	startIndex, endIndex, err := validateWriteRange(len(m.coils), start, len(values))
	if err != nil {
		return err
	}
	copy(m.coils[startIndex:endIndex], values)
	return nil
}

// WriteMultipleRegisters writes consecutive holding register values and locks internally.
func (m *MemoryProcessImage) WriteMultipleRegisters(start uint16, values []uint16) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.WriteMultipleRegistersUnlocked(start, values)
}

// WriteMultipleRegistersUnlocked writes consecutive holding register values without locking.
// Caller must ensure the write is concurrency-safe.
func (m *MemoryProcessImage) WriteMultipleRegistersUnlocked(start uint16, values []uint16) error {
	if len(values) == 0 {
		return ErrProcessImageWriteValuesEmpty
	}
	startIndex, endIndex, err := validateWriteRange(len(m.holdingRegisters), start, len(values))
	if err != nil {
		return err
	}
	copy(m.holdingRegisters[startIndex:endIndex], values)
	return nil
}

// WriteLockFunc runs fn while holding the write lock for a batch of writes.
func (m *MemoryProcessImage) WriteLockFunc(fn func() error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return fn()
}

// readBoolRange copies a contiguous boolean range out of the backing slice.
func readBoolRange(values []bool, start uint16, quantity uint16) ([]bool, error) {
	startIndex, endIndex, err := validateReadRange(len(values), start, quantity)
	if err != nil {
		return nil, err
	}
	return slices.Clone(values[startIndex:endIndex]), nil
}

// readUint16Range copies a contiguous register range out of the backing slice.
func readUint16Range(values []uint16, start uint16, quantity uint16) ([]uint16, error) {
	startIndex, endIndex, err := validateReadRange(len(values), start, quantity)
	if err != nil {
		return nil, err
	}
	return slices.Clone(values[startIndex:endIndex]), nil
}

// validateReadRange validates a read request and returns normalized slice
// indexes.
func validateReadRange(limit int, start uint16, quantity uint16) (int, int, error) {
	if quantity == 0 {
		return 0, 0, ErrProcessImageQuantityOutOfRange
	}
	return validateWriteRange(limit, start, int(quantity))
}

// validateWriteRange validates a write range and returns normalized slice
// indexes.
func validateWriteRange(limit int, start uint16, quantity int) (int, int, error) {
	startIndex := int(start)
	endIndex := startIndex + quantity
	if quantity <= 0 {
		return 0, 0, ErrProcessImageQuantityOutOfRange
	}
	if endIndex > limit {
		return 0, 0, ErrProcessImageAddressOutOfRange
	}
	return startIndex, endIndex, nil
}
