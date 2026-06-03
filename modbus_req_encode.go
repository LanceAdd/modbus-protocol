package modbus

import (
	"encoding/binary"
	"fmt"
)

// newMeta builds ADUMeta for a client-initiated request on the given variant.
func newMeta(variant Variant, slaveID byte) ADUMeta {
	return ADUMeta{
		Variant: variant,
		SlaveID: slaveID,
	}
}

// NewReadCoilsRequest returns an FC 0x01 ReadCoils request.
func NewReadCoilsRequest(variant Variant, slaveID byte, startAddress, quantity uint16) ReadCoilsRequest {
	return ReadCoilsRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Quantity:     quantity,
	}
}

// NewReadDiscreteInputsRequest returns an FC 0x02 ReadDiscreteInputs request.
func NewReadDiscreteInputsRequest(variant Variant, slaveID byte, startAddress, quantity uint16) ReadDiscreteInputsRequest {
	return ReadDiscreteInputsRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Quantity:     quantity,
	}
}

// NewReadHoldingRegistersRequest returns an FC 0x03 ReadHoldingRegisters request.
func NewReadHoldingRegistersRequest(variant Variant, slaveID byte, startAddress, quantity uint16) ReadHoldingRegistersRequest {
	return ReadHoldingRegistersRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Quantity:     quantity,
	}
}

// NewReadInputRegistersRequest returns an FC 0x04 ReadInputRegisters request.
func NewReadInputRegistersRequest(variant Variant, slaveID byte, startAddress, quantity uint16) ReadInputRegistersRequest {
	return ReadInputRegistersRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Quantity:     quantity,
	}
}

// NewWriteSingleCoilRequest returns an FC 0x05 WriteSingleCoil request.
func NewWriteSingleCoilRequest(variant Variant, slaveID byte, address uint16, value bool) WriteSingleCoilRequest {
	return WriteSingleCoilRequest{
		meta:    newMeta(variant, slaveID),
		Address: address,
		Value:   value,
	}
}

// NewWriteSingleRegisterRequest returns an FC 0x06 WriteSingleRegister request.
func NewWriteSingleRegisterRequest(variant Variant, slaveID byte, address uint16, value uint16) WriteSingleRegisterRequest {
	return WriteSingleRegisterRequest{
		meta:    newMeta(variant, slaveID),
		Address: address,
		Value:   value,
	}
}

// NewWriteMultipleCoilsRequest returns an FC 0x0F WriteMultipleCoils request.
func NewWriteMultipleCoilsRequest(variant Variant, slaveID byte, startAddress uint16, values []bool) WriteMultipleCoilsRequest {
	return WriteMultipleCoilsRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Values:       values,
	}
}

// NewWriteMultipleRegistersRequest returns an FC 0x10 WriteMultipleRegisters request.
func NewWriteMultipleRegistersRequest(variant Variant, slaveID byte, startAddress uint16, values []uint16) WriteMultipleRegistersRequest {
	return WriteMultipleRegistersRequest{
		meta:         newMeta(variant, slaveID),
		StartAddress: startAddress,
		Values:       values,
	}
}

// EncodeRTURequestPayload serializes a typed Modbus request into CRC-stripped
// RTU payload bytes. Callers typically pass the result to an RTU Encoder that
// appends the CRC trailer before writing.
func EncodeRTURequestPayload(req Request) ([]byte, error) {
	payload, err := encodeRequestPayload(req)
	if err != nil {
		return nil, err
	}
	if err = validateModbusPayload(payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// EncodeTCPRequest serializes a typed Modbus request as a full TCP ADU
// suitable for writing directly to a TCP transport.
//
// The caller provides transactionID because the Modbus TCP specification
// requires the client to assign a unique identifier to each request/response
// pair. The request's own Meta().TransactionID is ignored.
func EncodeTCPRequest(req Request, transactionID uint16) ([]byte, error) {
	payload, err := encodeRequestPayload(req)
	if err != nil {
		return nil, err
	}
	if err = validateModbusPayload(payload); err != nil {
		return nil, err
	}
	out := make([]byte, 6+len(payload))
	binary.BigEndian.PutUint16(out[0:2], transactionID)
	binary.BigEndian.PutUint16(out[2:4], tcpProtocolID)
	binary.BigEndian.PutUint16(out[4:6], uint16(len(payload)))
	copy(out[6:], payload)
	return out, nil
}

// encodeRequestPayload turns a typed request into the shared Modbus PDU body
// before transport-specific wrapping.
func encodeRequestPayload(req Request) ([]byte, error) {
	meta := req.Meta()
	function := byte(req.FunctionCode())

	switch typed := req.(type) {
	case ReadCoilsRequest:
		return encodeReadRequestPayload(meta.SlaveID, function, typed.StartAddress, typed.Quantity), nil
	case ReadDiscreteInputsRequest:
		return encodeReadRequestPayload(meta.SlaveID, function, typed.StartAddress, typed.Quantity), nil
	case ReadHoldingRegistersRequest:
		return encodeReadRequestPayload(meta.SlaveID, function, typed.StartAddress, typed.Quantity), nil
	case ReadInputRegistersRequest:
		return encodeReadRequestPayload(meta.SlaveID, function, typed.StartAddress, typed.Quantity), nil
	case WriteSingleCoilRequest:
		return encodeWriteSingleCoilRequestPayload(meta.SlaveID, typed.Address, typed.Value), nil
	case WriteSingleRegisterRequest:
		return encodeWriteSingleRegisterRequestPayload(meta.SlaveID, typed.Address, typed.Value), nil
	case WriteMultipleCoilsRequest:
		return encodeWriteMultipleCoilsRequestPayload(meta.SlaveID, typed.StartAddress, typed.Values)
	case WriteMultipleRegistersRequest:
		return encodeWriteMultipleRegistersRequestPayload(meta.SlaveID, typed.StartAddress, typed.Values)
	default:
		return nil, fmt.Errorf("unsupported modbus request type %T", req)
	}
}

// encodeReadRequestPayload encodes the shared 6-byte PDU for FC 0x01-0x04.
func encodeReadRequestPayload(slaveID, function byte, startAddress, quantity uint16) []byte {
	payload := make([]byte, 6)
	payload[0] = slaveID
	payload[1] = function
	binary.BigEndian.PutUint16(payload[2:4], startAddress)
	binary.BigEndian.PutUint16(payload[4:6], quantity)
	return payload
}

// encodeWriteSingleCoilRequestPayload encodes FC 0x05 PDU.
func encodeWriteSingleCoilRequestPayload(slaveID byte, address uint16, value bool) []byte {
	payload := make([]byte, 6)
	payload[0] = slaveID
	payload[1] = 0x05
	binary.BigEndian.PutUint16(payload[2:4], address)
	if value {
		binary.BigEndian.PutUint16(payload[4:6], 0xFF00)
	}
	return payload
}

// encodeWriteSingleRegisterRequestPayload encodes FC 0x06 PDU.
func encodeWriteSingleRegisterRequestPayload(slaveID byte, address, value uint16) []byte {
	payload := make([]byte, 6)
	payload[0] = slaveID
	payload[1] = 0x06
	binary.BigEndian.PutUint16(payload[2:4], address)
	binary.BigEndian.PutUint16(payload[4:6], value)
	return payload
}

// encodeWriteMultipleCoilsRequestPayload encodes FC 0x0F PDU.
func encodeWriteMultipleCoilsRequestPayload(slaveID byte, startAddress uint16, values []bool) ([]byte, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("write multiple coils: values must not be empty")
	}
	quantity := uint16(len(values))
	byteCount := (len(values) + 7) / 8
	payload := make([]byte, 7+byteCount)
	payload[0] = slaveID
	payload[1] = 0x0F
	binary.BigEndian.PutUint16(payload[2:4], startAddress)
	binary.BigEndian.PutUint16(payload[4:6], quantity)
	payload[6] = byte(byteCount)
	for i, v := range values {
		if v {
			payload[7+i/8] |= 1 << uint(i%8)
		}
	}
	return payload, nil
}

// encodeWriteMultipleRegistersRequestPayload encodes FC 0x10 PDU.
func encodeWriteMultipleRegistersRequestPayload(slaveID byte, startAddress uint16, values []uint16) ([]byte, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("write multiple registers: values must not be empty")
	}
	quantity := uint16(len(values))
	byteCount := quantity * 2
	payload := make([]byte, 7+byteCount)
	payload[0] = slaveID
	payload[1] = 0x10
	binary.BigEndian.PutUint16(payload[2:4], startAddress)
	binary.BigEndian.PutUint16(payload[4:6], quantity)
	payload[6] = byte(byteCount)
	offset := 7
	for _, v := range values {
		binary.BigEndian.PutUint16(payload[offset:offset+2], v)
		offset += 2
	}
	return payload, nil
}
