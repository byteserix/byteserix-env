package ports

import (
	"testing"
)

func TestParseProcNetTableIPv4(t *testing.T) {
	fixture := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 42111 1 00000000 100 0 0 10 0
   1: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12345 1 00000000 100 0 0 10 0
   2: 0100007F:D123 0200007F:01BB 01 00000000:00000000 00:00000000 00000000  1000        0 99999 1 00000000 20 0 0 10 0
`
	entries := ParseProcNetTable(fixture, "tcp")
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2: %+v", len(entries), entries)
	}
	if entries[0].LocalIP != "127.0.0.1" || entries[0].Port != 8080 || entries[0].Inode != "42111" || entries[0].Protocol != "tcp" {
		t.Fatalf("unexpected entry[0]: %+v", entries[0])
	}
	if entries[1].LocalIP != "0.0.0.0" || entries[1].Port != 22 || entries[1].Inode != "12345" {
		t.Fatalf("unexpected entry[1]: %+v", entries[1])
	}
}

func TestParseProcNetTableIPv6(t *testing.T) {
	fixture := `  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000000000000000000001000000:0BB8 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 55555 1 00000000 100 0 0 10 0
   1: 00000000000000000000000000000000:1538 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 66666 1 00000000 100 0 0 10 0
   2: 0000000000000000FFFF00000100007F:0FA0 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 77777 1 00000000 100 0 0 10 0
`
	entries := ParseProcNetTable(fixture, "tcp6")
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3: %+v", len(entries), entries)
	}
	if entries[0].LocalIP != "::1" || entries[0].Port != 3000 {
		t.Fatalf("unexpected loopback v6 entry: %+v", entries[0])
	}
	if entries[1].LocalIP != "::" || entries[1].Port != 5432 {
		t.Fatalf("unexpected wildcard v6 entry: %+v", entries[1])
	}
	if entries[2].LocalIP != "127.0.0.1" || entries[2].Port != 4000 {
		t.Fatalf("unexpected v4-mapped v6 entry: %+v", entries[2])
	}
}

func TestParseProcNetTableUDP(t *testing.T) {
	fixture := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode ref pointer drops
   0: 0100007F:0035 00000000:0000 07 00000000:00000000 00:00000000 00000000  1000        0 88888 2 00000000 0
   1: 0100007F:0044 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 88889 2 00000000 0
`
	entries := ParseProcNetTable(fixture, "udp")
	if len(entries) != 1 {
		t.Fatalf("got %d udp entries, want 1: %+v", len(entries), entries)
	}
	if entries[0].LocalIP != "127.0.0.1" || entries[0].Port != 53 || entries[0].Protocol != "udp" {
		t.Fatalf("unexpected udp entry: %+v", entries[0])
	}
}

func TestMatchesFilter(t *testing.T) {
	e := PortEntry{Protocol: "tcp", LocalIP: "127.0.0.1", Port: 3000, Process: "Next-Server"}
	if !matchesFilter(e, "3000") {
		t.Fatal("expected port filter match")
	}
	if !matchesFilter(e, "next") {
		t.Fatal("expected case-insensitive process match")
	}
	if !matchesFilter(e, "tcp") {
		t.Fatal("expected protocol match")
	}
	if matchesFilter(e, "postgres") {
		t.Fatal("did not expect postgres match")
	}
}

func TestScanListeningPorts(t *testing.T) {
	entries, err := ScanListeningPorts("")
	if err != nil {
		t.Fatalf("ScanListeningPorts failed: %v", err)
	}
	if entries == nil {
		t.Fatal("expected non-nil slice")
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].Port < entries[i-1].Port {
			t.Fatalf("entries not sorted by port: %+v then %+v", entries[i-1], entries[i])
		}
	}
}
