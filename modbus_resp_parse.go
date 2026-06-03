package modbus

import (
	"encoding/binary"
	"fmt"
)

// ParseRTUResponse parses a raw Modbus RTU response frame (with CRC) into a
// typed Response.
func ParseRTUResponse(frame []byte) (Response, error) {
	payload, err := normalizeRTUResponsePayload(frame)
	if err != nil {
		return nil, err
	}
	if err = validateModbusPayload(payload); err != nil {
		return nil, err
	}
	meta := ADUMeta{
		Variant: RTU,
		SlaveID: payload[0],
	}
	return parseResponse(meta, payload)
}

// ParseRTUResponsePayload parses a CRC-stripped RTU response payload (as
// returned by the RTU transport decoder) into a typed Response.
func ParseRTUResponsePayload(payload []byte) (Response, error) {
	if err := validateModbusPayload(payload); err != nil {
		return nil, err
	}
	meta := ADUMeta{
		Variant: RTU,
		SlaveID: payload[0],
	}
	return parseResponse(meta, payload)
}

// ParseTCPResponse parses a framed Modbus TCP response ADU into a typed
// Response.
func ParseTCPResponse(frame []byte) (Response, error) {
	if len(frame) < tcpHeaderLength+tcpMinLength {
		return nil, fmt.Errorf("modbus tcp response frame too short: %d", len(frame))
	}
	if protocolID := binary.BigEndian.Uint16(frame[2:4]); protocolID != tcpProtocolID {
		return nil, fmt.Errorf("invalid modbus tcp protocol id %d", protocolID)
	}
	length := int(binary.BigEndian.Uint16(frame[4:6]))
	if length < tcpMinLength || length > tcpMaxLength {
		return nil, fmt.Errorf("invalid modbus tcp length %d", length)
	}
	if len(frame) != 6+length {
		return nil, fmt.Errorf("invalid modbus tcp frame length %d", len(frame))
	}
	payload := frame[6:]
	if err := validateModbusPayload(payload); err != nil {
		return nil, err
	}
	meta := ADUMeta{
		Variant:       TCP,
		TransactionID: binary.BigEndian.Uint16(frame[0:2]),
		SlaveID:       payload[0],
	}
	return parseResponse(meta, payload)
}

// normalizeRTUResponsePayload verifies the trailing CRC and returns the payload
// bytes for response parsing.
func normalizeRTUResponsePayload(frame []byte) ([]byte, error) {
	switch {
	case len(frame) < 5:
		return nil, fmt.Errorf("modbus rtu response frame too short: %d", len(frame))
	case hasValidRTUCRC(frame):
		return frame[:len(frame)-rtuCRCLength], nil
	default:
		return nil, fmt.Errorf("invalid modbus rtu response crc")
	}
}

// parseResponse dispatches the validated response payload to the correct typed
// parser based on its function code, including exception detection.
func parseResponse(meta ADUMeta, payload []byte) (Response, error) {
	function := payload[1]
	if function&0x80 != 0 {
		return parseExceptionResponse(meta, payload)
	}
	switch function {
	case 0x01, 0x02:
		return parseReadBitsResponse(meta, payload)
	case 0x03, 0x04:
		return parseReadRegistersResponse(meta, payload)
	case 0x05:
		return parseWriteSingleCoilResponse(meta, payload)
	case 0x06:
		return parseWriteSingleRegisterResponse(meta, payload)
	case 0x0F:
		return parseWriteMultipleCoilsResponse(meta, payload)
	case 0x10:
		return parseWriteMultipleRegistersResponse(meta, payload)
	default:
		return nil, fmt.Errorf("unsupported modbus response function code 0x%02x", function)
	}
}

// parseExceptionResponse decodes a Modbus exception response payload.
func parseExceptionResponse(meta ADUMeta, payload []byte) (ExceptionResponse, error) {
	baseFunction := payload[1] & 0x7F
	if !isSupportedFunction(baseFunction) {
		return ExceptionResponse{}, fmt.Errorf("unsupported modbus exception function code 0x%02x", payload[1])
	}
	return ExceptionResponse{
		meta:          meta,
		function:      FunctionCode(baseFunction),
		ExceptionCode: payload[2],
	}, nil
}

// parseReadBitsResponse decodes FC 0x01/0x02 read-bit response payload.
//
// The returned Values slice contains ceil(quantity/8)*8 bits — the Modbus
// response frame does not carry the original request quantity, so the parser
// cannot determine how many of the trailing bits are padding. Callers must
// trim Values to the expected quantity from the original request.
func parseReadBitsResponse(meta ADUMeta, payload []byte) (ReadBitsResponse, error) {
	function := payload[1]
	byteCount := int(payload[2])
	if len(payload) != 3+byteCount {
		return ReadBitsResponse{}, fmt.Errorf("invalid modbus read bits response length %d, expected %d", len(payload), 3+byteCount)
	}
	values := make([]bool, byteCount*8)
	data := payload[3:]
	for i := range values {
		values[i] = data[i/8]&(1<<uint(i%8)) != 0
	}
	return ReadBitsResponse{
		meta:     meta,
		function: FunctionCode(function),
		Values:   values,
	}, nil
}

// parseReadRegistersResponse decodes FC 0x03/0x04 read-register response
// payload.
func parseReadRegistersResponse(meta ADUMeta, payload []byte) (ReadRegistersResponse, error) {
	function := payload[1]
	byteCount := int(payload[2])
	if byteCount%2 != 0 || len(payload) != 3+byteCount {
		return ReadRegistersResponse{}, fmt.Errorf("invalid modbus read registers response length %d", len(payload))
	}
	quantity := byteCount / 2
	values := make([]uint16, quantity)
	data := payload[3:]
	for i := range quantity {
		values[i] = binary.BigEndian.Uint16(data[i*2 : i*2+2])
	}
	return ReadRegistersResponse{
		meta:     meta,
		function: FunctionCode(function),
		Values:   values,
	}, nil
}

// parseWriteSingleCoilResponse decodes FC 0x05 write-single-coil response
// payload.
func parseWriteSingleCoilResponse(meta ADUMeta, payload []byte) (WriteSingleCoilResponse, error) {
	if len(payload) != 6 {
		return WriteSingleCoilResponse{}, fmt.Errorf("invalid modbus write single coil response length %d", len(payload))
	}
	return WriteSingleCoilResponse{
		meta:    meta,
		Address: binary.BigEndian.Uint16(payload[2:4]),
		Value:   binary.BigEndian.Uint16(payload[4:6]) == 0xFF00,
	}, nil
}

// parseWriteSingleRegisterResponse decodes FC 0x06 write-single-register
// response payload.
func parseWriteSingleRegisterResponse(meta ADUMeta, payload []byte) (WriteSingleRegisterResponse, error) {
	if len(payload) != 6 {
		return WriteSingleRegisterResponse{}, fmt.Errorf("invalid modbus write single register response length %d", len(payload))
	}
	return WriteSingleRegisterResponse{
		meta:    meta,
		Address: binary.BigEndian.Uint16(payload[2:4]),
		Value:   binary.BigEndian.Uint16(payload[4:6]),
	}, nil
}

// parseWriteMultipleCoilsResponse decodes FC 0x0F write-multiple-coils
// response payload.
func parseWriteMultipleCoilsResponse(meta ADUMeta, payload []byte) (WriteMultipleCoilsResponse, error) {
	if len(payload) != 6 {
		return WriteMultipleCoilsResponse{}, fmt.Errorf("invalid modbus write multiple coils response length %d", len(payload))
	}
	return WriteMultipleCoilsResponse{
		meta:         meta,
		StartAddress: binary.BigEndian.Uint16(payload[2:4]),
		Quantity:     binary.BigEndian.Uint16(payload[4:6]),
	}, nil
}

// parseWriteMultipleRegistersResponse decodes FC 0x10 write-multiple-registers
// response payload.
func parseWriteMultipleRegistersResponse(meta ADUMeta, payload []byte) (WriteMultipleRegistersResponse, error) {
	if len(payload) != 6 {
		return WriteMultipleRegistersResponse{}, fmt.Errorf("invalid modbus write multiple registers response length %d", len(payload))
	}
	return WriteMultipleRegistersResponse{
		meta:         meta,
		StartAddress: binary.BigEndian.Uint16(payload[2:4]),
		Quantity:     binary.BigEndian.Uint16(payload[4:6]),
	}, nil
}
