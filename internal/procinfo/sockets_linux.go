package procinfo

// Closing what a program had open on the network before it was cut off.
//
// The firewall knows a connection's control group from its socket, and a
// socket keeps the group it was made in: moving a process into the cut-off
// group doesn't change the connections (and listening sockets) it already
// has. So once it's moved, those are closed, with the kernel's own way to
// close another program's socket (sock_diag's SOCK_DESTROY, `ss -K`). The
// program can open new ones; those are made in the cut-off group.

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// sockConn is one of a program's sockets, from /proc/<pid>/net.
type sockConn struct {
	proto         string // "tcp" or "udp"
	v6            bool   // an IPv6 socket (its table: tcp6, udp6)
	local, remote netip.AddrPort
	listening     bool
}

// socketInodes lists the inodes of pid's sockets.
func socketInodes(pid uint32) map[uint64]bool {
	dir := filepath.Join("/proc", strconv.FormatUint(uint64(pid), 10), "fd")
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := map[uint64]bool{}
	for _, e := range ents {
		l, err := os.Readlink(filepath.Join(dir, e.Name()))
		if err != nil || !strings.HasPrefix(l, "socket:[") || !strings.HasSuffix(l, "]") {
			continue
		}
		if n, err := strconv.ParseUint(l[len("socket:["):len(l)-1], 10, 64); err == nil {
			out[n] = true
		}
	}
	return out
}

// procAddr reads an address of /proc/net/tcp{,6}: "0100007F:0016", or 32
// hex digits for IPv6, each 32-bit word in the machine's order.
func procAddr(s string) (netip.AddrPort, bool) {
	ip, port, ok := strings.Cut(s, ":")
	if !ok {
		return netip.AddrPort{}, false
	}
	p, err := strconv.ParseUint(port, 16, 16)
	if err != nil {
		return netip.AddrPort{}, false
	}
	b, err := hex.DecodeString(ip)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return netip.AddrPort{}, false
	}
	for i := 0; i < len(b); i += 4 { // each word was printed as a little-endian number
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	a, _ := netip.AddrFromSlice(b)
	return netip.AddrPortFrom(a, uint16(p)), true
}

// parseProcNet picks the sockets in inodes out of a /proc/net/{tcp,udp}{,6}
// table.
func parseProcNet(proto string, v6 bool, table string, inodes map[uint64]bool) []sockConn {
	var out []sockConn
	sc := bufio.NewScanner(strings.NewReader(table))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 || f[0] == "sl" {
			continue
		}
		ino, err := strconv.ParseUint(f[9], 10, 64)
		if err != nil || !inodes[ino] {
			continue
		}
		l, ok1 := procAddr(f[1])
		r, ok2 := procAddr(f[2])
		if !ok1 || !ok2 {
			continue
		}
		out = append(out, sockConn{proto: proto, v6: v6, local: l, remote: r, listening: proto == "tcp" && f[3] == "0A"})
	}
	return out
}

// sockets lists pid's TCP and UDP sockets.
func sockets(pid uint32) []sockConn {
	inodes := socketInodes(pid)
	if len(inodes) == 0 {
		return nil
	}
	var out []sockConn
	base := filepath.Join("/proc", strconv.FormatUint(uint64(pid), 10), "net")
	for _, t := range []struct{ proto, file string }{{"tcp", "tcp"}, {"tcp", "tcp6"}, {"udp", "udp"}, {"udp", "udp6"}} {
		b, err := os.ReadFile(filepath.Join(base, t.file))
		if err == nil {
			out = append(out, parseProcNet(t.proto, strings.HasSuffix(t.file, "6"), string(b), inodes)...)
		}
	}
	return out
}

// ssFilter is the ss(8) filter that matches c exactly.
func ssFilter(c sockConn) string {
	addr := func(ap netip.AddrPort) string {
		if c.v6 {
			return "[" + ap.Addr().String() + "]:" + strconv.Itoa(int(ap.Port()))
		}
		return ap.String()
	}
	if c.listening || c.remote.Port() == 0 {
		return "sport = :" + strconv.Itoa(int(c.local.Port())) + " and src " + addr(c.local)
	}
	return "src " + addr(c.local) + " and dst " + addr(c.remote)
}

// sameNetNS: pid uses the network namespace this process does (ss sees
// only its own).
func sameNetNS(pid uint32) bool {
	a, err1 := os.Readlink("/proc/self/ns/net")
	b, err2 := os.Readlink(filepath.Join("/proc", strconv.FormatUint(uint64(pid), 10), "ns", "net"))
	return err1 == nil && err2 == nil && a == b
}

// CloseSockets closes pid's network connections and listening sockets, once
// it's in the cut-off group (see above). It returns how many it closed.
// Best effort: a kernel built without SOCK_DESTROY, or a process in another
// network namespace, keeps them.
func CloseSockets(pid uint32) (int, error) {
	if systemPID(pid) || pid == uint32(os.Getpid()) {
		return 0, fmt.Errorf("refusing to close pid %d's connections", pid)
	}
	if !sameNetNS(pid) {
		return 0, fmt.Errorf("pid %d is in another network namespace", pid)
	}
	ss, err := exec.LookPath("ss")
	if err != nil {
		return 0, fmt.Errorf("ss isn't installed")
	}
	n := 0
	var first error
	for i, c := range sockets(pid) {
		if i == 256 {
			break
		}
		args := []string{"-K", "-n", "-a"}
		if c.proto == "tcp" {
			args = append(args, "-t")
		} else {
			args = append(args, "-u")
		}
		if c.v6 {
			args = append(args, "-6")
		} else {
			args = append(args, "-4")
		}
		args = append(args, ssFilter(c))
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := exec.CommandContext(ctx, ss, args...).Run()
		cancel()
		if err != nil {
			if first == nil {
				first = fmt.Errorf("ss -K: %w", err)
			}
			continue
		}
		n++
	}
	return n, first
}
