package udp

import (
	"testing"

	"github.com/whatap/golib-llm/io"
)

// ver50102 부터 Go TX_END 끝에 IsLlm, LoginId, SessionId, TurnId, Custid 가 실린다.
func TestUdpTxEndPackGoLlm(t *testing.T) {
	p := NewUdpTxEndPackVer(50102)
	p.Host = "localhost"
	p.Uri = "/chat"
	p.Status = 200
	p.McallerStepId = 77
	p.XTraceId = "x-1"
	p.IsLlm = 1
	p.LoginId = "user-1"
	p.SessionId = "sess-1"
	p.TurnId = "turn-1"
	p.Custid = "glb-0001"

	out := io.NewDataOutputX()
	p.Write(out)
	got := NewUdpTxEndPackVer(50102)
	got.Read(io.NewDataInputX(out.ToByteArray()))

	if got.IsLlm != 1 || got.LoginId != "user-1" || got.SessionId != "sess-1" || got.TurnId != "turn-1" || got.Custid != "glb-0001" {
		t.Fatalf("llm fields = %d %q %q %q %q", got.IsLlm, got.LoginId, got.SessionId, got.TurnId, got.Custid)
	}
	if got.Status != 200 || got.McallerStepId != 77 || got.XTraceId != "x-1" || got.Uri != "/chat" {
		t.Fatalf("preceding fields broken: status=%d step=%d xtrace=%q uri=%q", got.Status, got.McallerStepId, got.XTraceId, got.Uri)
	}
}

// ver50101 Go 에이전트는 LLM 필드를 보내지 않는다 - 읽지도 쓰지도 않아야 한다.
func TestUdpTxEndPackGoLlmOldVersion(t *testing.T) {
	p := NewUdpTxEndPackVer(50101)
	p.IsLlm = 1
	p.SessionId = "sess-1"
	out := io.NewDataOutputX()
	p.Write(out)
	got := NewUdpTxEndPackVer(50101)
	in := io.NewDataInputX(out.ToByteArray())
	got.Read(in)
	if got.IsLlm != 0 || got.SessionId != "" {
		t.Fatalf("ver50101 read llm fields: %d %q", got.IsLlm, got.SessionId)
	}
	if in.Available() != 0 {
		t.Fatalf("%d bytes left after ver50101 read", in.Available())
	}
}

// ver50102 부터 Go TX_HTTPC 끝에 Driver 가 실린다("LLM API").
func TestUdpTxHttpcPackGoDriver(t *testing.T) {
	for _, tc := range []struct {
		ver  int32
		want string
	}{{50102, "LLM API"}, {50101, ""}} {
		p := NewUdpTxHttpcPackVer(tc.ver)
		p.Url = "https://api.openai.com/v1/chat/completions"
		p.StepId = 5
		p.ErrorType = "e"
		p.Driver = "LLM API"
		out := io.NewDataOutputX()
		p.Write(out)
		got := NewUdpTxHttpcPackVer(tc.ver)
		got.Read(io.NewDataInputX(out.ToByteArray()))
		if got.Driver != tc.want || got.StepId != 5 || got.ErrorType != "e" {
			t.Fatalf("ver%d: driver=%q step=%d errorType=%q", tc.ver, got.Driver, got.StepId, got.ErrorType)
		}
	}
}
