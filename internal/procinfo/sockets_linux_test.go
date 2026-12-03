package procinfo

import (
	"net"
	"os"
	"testing"
)

func TestParseProcNet(t *testing.T) {
	tcp := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 111 1 0000000000000000 100 0 0 10 0
   1: 0F00020A:C350 5DB8D822:01BB 01 00000000:00000000 00:00000000 00000000  1000        0 222 1 0000000000000000 20 4 30 10 -1
   2: 0F00020A:C351 5DB8D822:01BB 01 00000000:00000000 00:00000000 00000000  1000        0 333 1 0000000000000000 20 4 30 10 -1
`
	got := parseProcNet("tcp", false, tcp, map[uint64]bool{111: true, 222: true})
	if len(got) != 2 {
		t.Fatalf("got %+v", got)
	}
	if !got[0].listening || got[0].local.String() != "127.0.0.1:8080" || ssFilter(got[0]) != "sport = :8080 and src 127.0.0.1:8080" {
		t.Errorf("listener %+v %q", got[0], ssFilter(got[0]))
	}
	if got[1].listening || got[1].local.String() != "10.2.0.15:50000" || got[1].remote.String() != "34.216.184.93:443" ||
		ssFilter(got[1]) != "src 10.2.0.15:50000 and dst 34.216.184.93:443" {
		t.Errorf("connection %+v %q", got[1], ssFilter(got[1]))
	}
	tcp6 := `  sl  local_address                         remote_address                        st
   0: 00000000000000000000000001000000:0016 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 444 1
`
	got = parseProcNet("tcp", true, tcp6, map[uint64]bool{444: true})
	if len(got) != 1 || got[0].local.String() != "[::1]:22" || ssFilter(got[0]) != "sport = :22 and src [::1]:22" {
		t.Errorf("tcp6 %+v", got)
	}
}

// This process's own listening socket is found by its inode.
func TestSocketsOfSelf(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	for _, c := range sockets(uint32(os.Getpid())) {
		if c.listening && int(c.local.Port()) == port {
			return
		}
	}
	t.Errorf("listener on %d not found", port)
}
