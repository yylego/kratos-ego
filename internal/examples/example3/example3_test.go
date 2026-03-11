package example3_test

import (
	"context"
	"math/rand/v2"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/kratos-ego/egokratos"
	"github.com/yylego/kratos-ego/egokratos/erkgroup"
	"github.com/yylego/kratos-ego/internal/errorspb"
	"github.com/yylego/kratos-ego/internal/examples/example3"
	errkratos "github.com/yylego/kratos-errors/errorskratos"
	"github.com/yylego/kratos-errors/errorskratos/must/erkmust"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// Type aliases using TaskOutput to streamline multi-stage pipeline processing
// 使用 TaskOutput 的类型别名，简化多阶段流水线处理
type Step1Output = egokratos.TaskOutput[*example3.Step1Param, *example3.Step1Result]
type Step2Output = egokratos.TaskOutput[*example3.Step2Param, *example3.Step2Result]
type Step3Output = egokratos.TaskOutput[*example3.Step3Param, *example3.Step3Result]

// TestTaskOutput demonstrates multi-stage pipeline processing with TaskOutput
// Shows step1 -> step2 -> step3 processing with nested TaskOutputList at each stage
//
// TestTaskOutput 演示使用 TaskOutput 的多阶段流水线处理
// 展示 step1 -> step2 -> step3 处理，每个阶段都有嵌套的 TaskOutputList
func TestTaskOutput(t *testing.T) {
	params := example3.NewStep1Params(5)

	outputs := processStep1s(t, params, zaplog.LOGGER)
	t.Log(neatjsons.S(outputs))

	require.Len(t, outputs.OkList(), 3)
	require.Len(t, outputs.WaList(), 2)

	require.Equal(t, 3, outputs.OkCount())
	require.Equal(t, 2, outputs.WaCount())

	t.Log(neatjsons.S(outputs.OkResults()))
	t.Log(neatjsons.S(outputs.WaReasons()))
}

func processStep1s(t *testing.T, params []*example3.Step1Param, zapLog *zaplog.Zap) egokratos.TaskOutputList[*example3.Step1Param, *example3.Step1Result] {
	taskBatch := egokratos.NewTaskBatch[*example3.Step1Param, *Step1Output](params)
	taskBatch.SetGlide(true)
	taskBatch.SetWaCtx(func(err error) *errkratos.Erk {
		return errorspb.ErrorWrongContext("wrong-ctx. error=%v", err)
	})
	ego := erkgroup.NewGroup(context.Background())
	ego.SetLimit(3)
	taskBatch.EgoRun(ego, func(ctx context.Context, arg *example3.Step1Param) (*Step1Output, *errkratos.Erk) {
		return processStep1Func(t, ctx, arg, zapLog.SubZap(zap.Int("num_a", arg.NumA)))
	})
	erkmust.Done(ego.Wait())
	outputs := taskBatch.Tasks.Flatten(egokratos.NewWaTaskOutput[*example3.Step1Param, *example3.Step1Result])
	require.Equal(t, len(params), len(outputs))
	return outputs
}

func processStep1Func(t *testing.T, ctx context.Context, arg *example3.Step1Param, zapLog *zaplog.Zap) (*Step1Output, *errkratos.Erk) {
	if arg.NumA%2 == 1 {
		zapLog.SUG.Debugln("wrong-a")
		return nil, errorspb.ErrorServerDbError("step-1-wrong-db")
	}
	zapLog.SUG.Debugln("process")
	res := &example3.Step1Result{
		ResA:         strconv.Itoa(arg.NumA),
		Step2Outputs: processStep2s(t, example3.NewStep2Params(1+rand.IntN(3)), zapLog),
	}
	return egokratos.NewOkTaskOutput(arg, res), nil
}

func processStep2s(t *testing.T, params []*example3.Step2Param, zapLog *zaplog.Zap) egokratos.TaskOutputList[*example3.Step2Param, *example3.Step2Result] {
	taskBatch := egokratos.NewTaskBatch[*example3.Step2Param, *Step2Output](params)
	taskBatch.SetGlide(true)
	taskBatch.SetWaCtx(func(err error) *errkratos.Erk {
		return errorspb.ErrorWrongContext("wrong-ctx. error=%v", err)
	})
	ego := erkgroup.NewGroup(context.Background())
	ego.SetLimit(3)
	taskBatch.EgoRun(ego, func(ctx context.Context, arg *example3.Step2Param) (*Step2Output, *errkratos.Erk) {
		return processStep2Func(t, ctx, arg, zapLog.SubZap(zap.Int("num_b", arg.NumB)))
	})
	erkmust.Done(ego.Wait())
	outputs := taskBatch.Tasks.Flatten(egokratos.NewWaTaskOutput[*example3.Step2Param, *example3.Step2Result])
	require.Equal(t, len(params), len(outputs))
	return outputs
}

func processStep2Func(t *testing.T, ctx context.Context, arg *example3.Step2Param, zapLog *zaplog.Zap) (*Step2Output, *errkratos.Erk) {
	if rand.IntN(100) < 30 {
		zapLog.SUG.Debugln("wrong-b")
		return nil, errorspb.ErrorServerDbError("step-2-wrong-db")
	}
	zapLog.SUG.Debugln("process")
	res := &example3.Step2Result{
		ResB:         strconv.Itoa(arg.NumB),
		Step3Outputs: processStep3s(t, example3.NewStep3Params(1+rand.IntN(3)), zapLog),
	}
	return egokratos.NewOkTaskOutput(arg, res), nil
}

func processStep3s(t *testing.T, params []*example3.Step3Param, zapLog *zaplog.Zap) egokratos.TaskOutputList[*example3.Step3Param, *example3.Step3Result] {
	taskBatch := egokratos.NewTaskBatch[*example3.Step3Param, *Step3Output](params)
	taskBatch.SetGlide(true)
	taskBatch.SetWaCtx(func(err error) *errkratos.Erk {
		return errorspb.ErrorWrongContext("wrong-ctx. error=%v", err)
	})
	ego := erkgroup.NewGroup(context.Background())
	ego.SetLimit(3)
	taskBatch.EgoRun(ego, func(ctx context.Context, arg *example3.Step3Param) (*Step3Output, *errkratos.Erk) {
		return processStep3Func(t, ctx, arg, zapLog.SubZap(zap.Int("num_c", arg.NumC)))
	})
	erkmust.Done(ego.Wait())
	outputs := taskBatch.Tasks.Flatten(egokratos.NewWaTaskOutput[*example3.Step3Param, *example3.Step3Result])
	require.Equal(t, len(params), len(outputs))
	return outputs
}

func processStep3Func(t *testing.T, ctx context.Context, arg *example3.Step3Param, zapLog *zaplog.Zap) (*Step3Output, *errkratos.Erk) {
	if rand.IntN(100) < 50 {
		zapLog.SUG.Debugln("wrong-c")
		return nil, errorspb.ErrorServerDbError("step-3-wrong-db")
	}
	zapLog.SUG.Debugln("process")
	res := &example3.Step3Result{
		ResC: strconv.Itoa(arg.NumC),
	}
	return egokratos.NewOkTaskOutput(arg, res), nil
}
