package modbus

import (
	"fmt"
	"strings"
)

// FormatHex returns a space-separated lowercase hex representation of data,
// suitable for logging and debugging.
//
//	modbus.FormatHex([]byte{0x01, 0x04, 0x00, 0x50})
//	// → "01 04 00 50"
func FormatHex(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	// Pre-allocate: 2 hex chars + 1 space per byte, minus trailing space.
	parts := make([]string, len(data))
	for i, b := range data {
		parts[i] = fmt.Sprintf("%02x", b)
	}
	return strings.Join(parts, " ")
}

// FormatRequest returns a human-readable description of a Modbus request.
//
//	req := modbus.NewReadInputRegistersRequest(modbus.RTU, 1, 0, 80)
//	modbus.FormatRequest(req)
//	// → "FC=0x04 ReadInputRegisters slave=1 addr=0 qty=80"
func FormatRequest(req Request) string {
	if req == nil {
		return "<nil>"
	}
	meta := req.Meta()
	fc := fmt.Sprintf("FC=0x%02x", byte(req.FunctionCode()))

	var detail string
	switch r := req.(type) {
	case ReadCoilsRequest:
		detail = fmt.Sprintf("ReadCoils slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	case ReadDiscreteInputsRequest:
		detail = fmt.Sprintf("ReadDiscreteInputs slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	case ReadHoldingRegistersRequest:
		detail = fmt.Sprintf("ReadHoldingRegisters slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	case ReadInputRegistersRequest:
		detail = fmt.Sprintf("ReadInputRegisters slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	case WriteSingleCoilRequest:
		detail = fmt.Sprintf("WriteSingleCoil slave=%d addr=%d val=%v", meta.SlaveID, r.Address, r.Value)
	case WriteSingleRegisterRequest:
		detail = fmt.Sprintf("WriteSingleRegister slave=%d addr=%d val=%d", meta.SlaveID, r.Address, r.Value)
	case WriteMultipleCoilsRequest:
		detail = fmt.Sprintf("WriteMultipleCoils slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, len(r.Values))
	case WriteMultipleRegistersRequest:
		detail = fmt.Sprintf("WriteMultipleRegisters slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, len(r.Values))
	default:
		detail = fmt.Sprintf("%T slave=%d", req, meta.SlaveID)
	}
	return fc + " " + detail
}

// FormatResponse returns a human-readable description of a Modbus response.
//
//	resp, _ := modbus.ParseRTUResponsePayload(frame)
//	modbus.FormatResponse(resp)
//	// → "FC=0x04 ReadRegisters slave=1 count=80"
func FormatResponse(resp Response) string {
	if resp == nil {
		return "<nil>"
	}
	if resp.IsException() {
		if ex, ok := resp.(ExceptionResponse); ok {
			return fmt.Sprintf("FC=0x%02x Exception slave=%d code=%d",
				byte(resp.FunctionCode()), ex.Meta().SlaveID, ex.ExceptionCode)
		}
		return fmt.Sprintf("FC=0x%02x Exception", byte(resp.FunctionCode()))
	}

	meta := resp.Meta()
	fc := fmt.Sprintf("FC=0x%02x", byte(resp.FunctionCode()))

	var detail string
	switch r := resp.(type) {
	case ReadBitsResponse:
		detail = fmt.Sprintf("ReadBits slave=%d count=%d", meta.SlaveID, len(r.Values))
	case ReadRegistersResponse:
		detail = fmt.Sprintf("ReadRegisters slave=%d count=%d", meta.SlaveID, len(r.Values))
	case WriteSingleCoilResponse:
		detail = fmt.Sprintf("WriteSingleCoil slave=%d addr=%d val=%v", meta.SlaveID, r.Address, r.Value)
	case WriteSingleRegisterResponse:
		detail = fmt.Sprintf("WriteSingleRegister slave=%d addr=%d val=%d", meta.SlaveID, r.Address, r.Value)
	case WriteMultipleCoilsResponse:
		detail = fmt.Sprintf("WriteMultipleCoils slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	case WriteMultipleRegistersResponse:
		detail = fmt.Sprintf("WriteMultipleRegisters slave=%d addr=%d qty=%d", meta.SlaveID, r.StartAddress, r.Quantity)
	default:
		detail = fmt.Sprintf("%T slave=%d", resp, meta.SlaveID)
	}
	return fc + " " + detail
}
