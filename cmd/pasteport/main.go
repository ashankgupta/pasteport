// Pasteport latency prototype: one persistent TCP connection, ping/pong RTT.
// Usage:
//
//	pasteport serve [addr]          (default :7777)
//	pasteport start | stop | status run the server in the background
//	pasteport autostart on|off      start it at login
//	pasteport web [addr]            browser latency test for phones (default :8443, HTTPS)
//	pasteport send [--to <name|id|all>] <file>...   offer files to a phone (asks if several are paired)
//	pasteport dash                  open the laptop dashboard in your browser
//	pasteport pair                  show a new QR code to pair another phone
//	pasteport devices               list paired phones
//	pasteport revoke <id|name>      unpair a phone
//	pasteport ping <host:port> [n]  measure round-trip time over a persistent connection
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "serve":
		addr := ":7777"
		if len(os.Args) > 2 {
			addr = os.Args[2]
		}
		serve(addr)
	case "web":
		addr := envOr("PASTEPORT_ADDR", ":8443")
		if len(os.Args) > 2 {
			addr = os.Args[2]
		}
		serveWeb(addr)
	case "send":
		args, to := os.Args[2:], ""
		if len(args) >= 2 && args[0] == "--to" {
			to, args = args[1], args[2:]
		} else if len(args) >= 1 && strings.HasPrefix(args[0], "--to=") {
			to, args = strings.TrimPrefix(args[0], "--to="), args[1:]
		}
		if len(args) == 0 {
			usage()
		}
		if err := sendFiles(args, to); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "start", "stop", "status", "autostart":
		var err error
		switch os.Args[1] {
		case "start":
			err = cmdStart()
		case "stop":
			err = cmdStop()
		case "status":
			err = cmdStatus()
		default:
			if len(os.Args) < 3 {
				usage()
			}
			err = cmdAutostart(os.Args[2])
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "dash":
		if err := cmdDash(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "pair", "devices", "revoke":
		var err error
		switch os.Args[1] {
		case "pair":
			err = cmdPair()
		case "devices":
			err = cmdDevices()
		default:
			if len(os.Args) < 3 {
				usage()
			}
			err = cmdRevoke(os.Args[2])
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "ping":
		if len(os.Args) < 3 {
			usage()
		}
		n := 100
		if len(os.Args) > 3 {
			n, _ = strconv.Atoi(os.Args[3])
		}
		ping(os.Args[2], n)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: pasteport start | stop | status | autostart on|off | web [addr] | dash | send [--to X] <file>... | pair | devices | revoke <id|name> | serve [addr] | ping <host:port> [count]")
	os.Exit(2)
}

func serve(addr string) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("pasteport listening on", ln.Addr())
	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go func(c net.Conn) {
			defer c.Close()
			if tc, ok := c.(*net.TCPConn); ok {
				tc.SetNoDelay(true)
			}
			r := bufio.NewReader(c)
			for {
				line, err := r.ReadBytes('\n')
				if err != nil {
					return
				}
				c.Write(line) // echo
			}
		}(c)
	}
}

func ping(addr string, n int) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer c.Close()
	if tc, ok := c.(*net.TCPConn); ok {
		tc.SetNoDelay(true)
	}
	r := bufio.NewReader(c)
	rtts := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		t0 := time.Now()
		c.Write([]byte("ping\n"))
		if _, err := r.ReadBytes('\n'); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		rtts = append(rtts, time.Since(t0))
		time.Sleep(10 * time.Millisecond)
	}
	sort.Slice(rtts, func(i, j int) bool { return rtts[i] < rtts[j] })
	fmt.Printf("n=%d  min=%v  median=%v  p95=%v  max=%v\n", n, rtts[0], rtts[n/2], rtts[n*95/100], rtts[n-1])
}
