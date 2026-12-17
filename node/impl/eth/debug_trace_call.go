package eth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/builtin"

	"github.com/filecoin-project/lotus/api"
	builtinactors "github.com/filecoin-project/lotus/chain/actors/builtin"
	"github.com/filecoin-project/lotus/chain/types"
	"github.com/filecoin-project/lotus/chain/types/ethtypes"
)

const (
	debugTraceCallTimeout   = 5 * time.Second
	debugTraceCallMaxFrames = 4096
	debugTraceCallMaxBytes  = 4 << 20
)

func (e *ethGas) EthDebugTraceCall(ctx context.Context, tx ethtypes.EthCall, blkParam ethtypes.EthBlockNumberOrHash, opts ethtypes.EthDebugTraceCallOptions) (*ethtypes.EthCallFrame, error) {
	if opts.Tracer != "callTracer" {
		return nil, &api.ErrInvalidParams{Message: "debug_traceCall requires tracer callTracer"}
	}
	topOnly := false
	if opts.TracerConfig != nil {
		if opts.TracerConfig.WithLog {
			return nil, &api.ErrInvalidParams{Message: "callTracer withLog is unsupported"}
		}
		topOnly = opts.TracerConfig.OnlyTopCall
	}

	timeout := debugTraceCallTimeout
	if opts.Timeout != "" {
		requested, err := time.ParseDuration(opts.Timeout)
		if err != nil || requested <= 0 || requested > timeout {
			return nil, &api.ErrInvalidParams{Message: "debug_traceCall timeout must be greater than zero and at most " + timeout.String()}
		}
		timeout = requested
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	msg, err := tx.ToFilecoinMessage()
	if err != nil {
		return nil, &api.ErrInvalidParams{Message: err.Error()}
	}
	ts, err := e.tipsetResolver.GetTipsetByBlockNumberOrHash(ctx, blkParam, false)
	if err != nil {
		return nil, err
	}
	res, err := e.applyMessage(ctx, msg, ts.Key())
	if err != nil {
		return nil, err
	}
	trace := &res.ExecutionTrace
	if trace.Msg.From == address.Undef {
		if res.MsgRct.ExitCode.IsError() {
			return nil, api.NewErrExecutionRevertedFromResult(res)
		}
		return nil, fmt.Errorf("debug_traceCall execution trace unavailable")
	}

	var sender ethtypes.EthAddress
	if tx.From != nil {
		sender = *tx.From
	}
	limit := callTraceLimit{frames: debugTraceCallMaxFrames, bytes: debugTraceCallMaxBytes}
	frame, err := limit.build(ctx, &environment{caller: sender}, nil, trace, topOnly)
	if err != nil {
		return nil, err
	}
	if frame == nil {
		// A call can fail before the VM invokes a target, so its trace may have no actor.
		frame = &ethtypes.EthCallFrame{Type: "CALL", From: sender, To: tx.To, Value: &tx.Value, Input: tx.Data, Error: traceErrMsg(trace)}
		if tx.To == nil {
			frame.Type = "CREATE"
		}
		if frame.Error == "" && res.MsgRct.ExitCode.IsError() {
			frame.Error = res.MsgRct.ExitCode.Error()
		}
		if err := limit.consumeBytes(len(frame.Input)); err != nil {
			return nil, err
		}
	}
	frame.Gas = ethtypes.EthUint64(msg.GasLimit)
	frame.GasUsed = ethtypes.EthUint64(res.MsgRct.GasUsed)
	return frame, nil
}

type callTraceLimit struct {
	frames int
	bytes  int
}

func (l *callTraceLimit) consumeBytes(size int) error {
	l.bytes -= size
	if l.bytes < 0 {
		return fmt.Errorf("debug_traceCall exceeds %d bytes of frame data", debugTraceCallMaxBytes)
	}
	return nil
}

func (l *callTraceLimit) build(ctx context.Context, env *environment, path []int, et *types.ExecutionTrace, topOnly bool) (*ethtypes.EthCallFrame, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if l.frames == 0 {
		return nil, fmt.Errorf("debug_traceCall exceeds %d execution frames", debugTraceCallMaxFrames)
	}
	l.frames--
	trace, recurseInto, err := buildTrace(env, path, et)
	if err != nil || trace == nil {
		return nil, err
	}

	frame := &ethtypes.EthCallFrame{Error: trace.Error}
	switch action := trace.Action.(type) {
	case *ethtypes.EthCallTraceAction:
		result := trace.Result.(*ethtypes.EthCallTraceResult)
		frame.Type = strings.ToUpper(action.CallType)
		frame.From, frame.To, frame.Value = action.From, &action.To, &action.Value
		frame.Gas, frame.GasUsed = action.Gas, result.GasUsed
		frame.Input, frame.Output = action.Input, result.Output
	case *ethtypes.EthCreateTraceAction:
		result := trace.Result.(*ethtypes.EthCreateTraceResult)
		frame.Type = "CREATE"
		if et.Msg.To == builtin.EthereumAddressManagerActorAddr && et.Msg.Method == builtin.MethodsEAM.Create2 {
			frame.Type = "CREATE2"
		}
		frame.From, frame.To, frame.Value = action.From, result.Address, &action.Value
		frame.Gas, frame.GasUsed = action.Gas, result.GasUsed
		frame.Input = action.Init
		if trace.Error != "" {
			frame.Output = result.Code
		}
	default:
		return nil, fmt.Errorf("unsupported call trace action %T", action)
	}
	if err := l.consumeBytes(len(frame.Input) + len(frame.Output)); err != nil {
		return nil, err
	}
	if frame.Error == "Reverted" {
		frame.Error = "execution reverted"
		reason := ethtypes.ParseEthRevert(frame.Output)
		if value, ok := strings.CutPrefix(reason, "Error("); ok {
			frame.RevertReason = strings.TrimSuffix(value, ")")
		} else if !strings.HasPrefix(reason, "0x") {
			frame.RevertReason = reason
		}
		if err := l.consumeBytes(len(frame.RevertReason)); err != nil {
			return nil, err
		}
	}
	if topOnly || recurseInto == nil || recurseInto.InvokedActor == nil {
		return frame, nil
	}
	childEnv := &environment{
		caller: traceToAddress(recurseInto.InvokedActor),
		isEVM:  builtinactors.IsEvmActor(recurseInto.InvokedActor.State.Code),
	}
	for i := range recurseInto.Subcalls {
		child, err := l.build(ctx, childEnv, append(path, len(frame.Calls)), &recurseInto.Subcalls[i], false)
		if err != nil {
			return nil, err
		}
		if child != nil {
			frame.Calls = append(frame.Calls, child)
		}
	}
	return frame, nil
}
