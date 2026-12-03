package netguard

import (
	"bytes"
	"testing"

	"github.com/google/nftables/expr"
)

// DHCP during isolation is held to the client's port and the server's: a
// rule on the destination port alone would let any program send anything
// to port 67 of any host.
func TestUDPPortsMatchBothPorts(t *testing.T) {
	e := udpPorts(68, 67)
	pl, ok := e[2].(*expr.Payload)
	if !ok || pl.Offset != 0 || pl.Len != 4 {
		t.Fatalf("loads %+v, want the first 4 bytes of the UDP header", e[2])
	}
	if c, ok := e[3].(*expr.Cmp); !ok || !bytes.Equal(c.Data, []byte{0, 68, 0, 67}) {
		t.Fatalf("compares %+v, want source port 68, destination port 67", e[3])
	}
	if u := dhcpClients(); len(u) == 0 || u[0] != 0 {
		t.Fatalf("dhcpClients = %v, want root first", u)
	}
}
