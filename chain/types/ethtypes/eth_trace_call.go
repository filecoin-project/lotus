package ethtypes

import (
	"bytes"
	"encoding/json"
)

// EthDebugTraceCallOptions selects the callTracer and its execution limits.
type EthDebugTraceCallOptions struct {
	Tracer       string               `json:"tracer"`
	Timeout      string               `json:"timeout,omitempty"`
	TracerConfig *EthCallTracerConfig `json:"tracerConfig,omitempty"`
}

type EthCallTracerConfig struct {
	OnlyTopCall bool `json:"onlyTopCall,omitempty"`
	WithLog     bool `json:"withLog,omitempty"`
}

func (opts *EthDebugTraceCallOptions) UnmarshalJSON(data []byte) error {
	type options EthDebugTraceCallOptions
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*options)(opts))
}

// EthCallFrame is the callTracer representation of a call and its children.
type EthCallFrame struct {
	Type         string          `json:"type"`
	From         EthAddress      `json:"from"`
	To           *EthAddress     `json:"to,omitempty"`
	Value        *EthBigInt      `json:"value,omitempty"`
	Gas          EthUint64       `json:"gas"`
	GasUsed      EthUint64       `json:"gasUsed"`
	Input        EthBytes        `json:"input"`
	Output       EthBytes        `json:"output,omitempty"`
	Error        string          `json:"error,omitempty"`
	RevertReason string          `json:"revertReason,omitempty"`
	Calls        []*EthCallFrame `json:"calls,omitempty"`
}
