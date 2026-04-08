package main

import (
	"fmt"
	"strings"

	"github.com/tetratelabs/proxy-wasm-go-sdk/proxywasm"
	"github.com/tetratelabs/proxy-wasm-go-sdk/proxywasm/types"
)

func main() {}

func init() {
	proxywasm.SetVMContext(&vmContext{})
}

func extractIP(addr string) string {
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}

type vmContext struct{}

func (*vmContext) OnVMStart(vmConfigurationSize int) types.OnVMStartStatus {
	return types.OnVMStartStatusOK
}

func (*vmContext) NewPluginContext(contextID uint32) types.PluginContext {
	return &pluginContext{}
}

type pluginContext struct {
	types.DefaultPluginContext
}

func (*pluginContext) NewHttpContext(contextID uint32) types.HttpContext {
	return &httpContext{contextID: contextID}
}

type httpContext struct {
	types.DefaultHttpContext
	contextID uint32
}

func (ctx *httpContext) OnHttpRequestHeaders(numHeaders int, endOfStream bool) types.Action {
	srcAddr, _ := proxywasm.GetProperty([]string{"source", "address"})
	ip := extractIP(string(srcAddr))
	path, _ := proxywasm.GetHttpRequestHeader(":path")
	method, _ := proxywasm.GetHttpRequestHeader(":method")
	ua, _ := proxywasm.GetHttpRequestHeader("user-agent")

	// 피처: [경로길이, 메서드코드, UA길이, 헤더수]
	var methodCode float32
	switch method {
	case "GET":
		methodCode = 0.0
	case "POST":
		methodCode = 1.0
	default:
		methodCode = 2.0
	}

	features := [4]float32{
		float32(len(path)),    // 경로 길이
		methodCode,            // 메서드 코드
		float32(len(ua)),      // User-Agent 길이
		float32(numHeaders),   // 헤더 수
	}

	anomaly := isAnomaly(features)
	score := isolationScore(features)

	proxywasm.LogInfof("[mesh-ids] %s %s from %s (features:[%.0f %.0f %.0f %.0f] score:%.4f anomaly:%v)",
		method, path, ip,
		features[0], features[1], features[2], features[3],
		score, anomaly)

	if anomaly {
		proxywasm.LogWarnf("[mesh-ids] BLOCK(ML) %s — score:%.4f threshold:%.4f",
			ip, score, float32(ifScoreThreshold))
		_ = proxywasm.SendHttpResponse(429, [][2]string{
			{"content-type", "application/json"},
			{"x-mesh-ids-blocked", "true"},
			{"x-mesh-ids-reason", "ml-anomaly"},
		}, []byte(fmt.Sprintf(
			`{"error":"anomaly detected","ip":"%s","score":%.4f}`,
			ip, score,
		)), -1)
		return types.ActionPause
	}

	return types.ActionContinue
}
