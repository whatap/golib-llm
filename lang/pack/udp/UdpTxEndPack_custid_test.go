package udp

import (
	"testing"

	"github.com/whatap/golib-llm/io"
)

func roundTripTxEnd(t *testing.T, ver int32, custid string) *UdpTxEndPack {
	t.Helper()
	p := NewUdpTxEndPackVer(ver)
	p.Host = "localhost"
	p.Uri = "/order"
	p.LoginId = "user-1"
	p.SessionId = "sess-1"
	p.TurnId = "turn-1"
	p.Custid = custid

	out := io.NewDataOutputX()
	p.Write(out)

	got := NewUdpTxEndPackVer(ver)
	got.Read(io.NewDataInputX(out.ToByteArray()))
	return got
}

// ver20108 부터 python TX_END 끝에 Custid 가 실린다.
func TestUdpTxEndPackPythonCustid(t *testing.T) {
	got := roundTripTxEnd(t, 20108, "glb-0001")
	if got.Custid != "glb-0001" {
		t.Fatalf("Custid = %q, want %q", got.Custid, "glb-0001")
	}
	if got.TurnId != "turn-1" || got.LoginId != "user-1" {
		t.Fatalf("preceding fields broken: login=%q turn=%q", got.LoginId, got.TurnId)
	}
}

// 구버전 python 에이전트(ver20107)는 Custid 를 보내지 않는다 - 읽지도 쓰지도 않아야 한다.
func TestUdpTxEndPackPythonCustidOldVersion(t *testing.T) {
	got := roundTripTxEnd(t, 20107, "glb-0001")
	if got.Custid != "" {
		t.Fatalf("Custid = %q, want empty for ver20107", got.Custid)
	}
	if got.TurnId != "turn-1" {
		t.Fatalf("TurnId = %q", got.TurnId)
	}
}
