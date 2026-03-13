package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

// Try connecting directly using net.Dial with explicit TLS
func main() {
	host := "musicbrainz.org"
	port := "443"

	// First resolve to get IPv6
	ips, err := net.LookupIP(host)
	if err != nil {
		fmt.Printf("DNS lookup error: %v\n", err)
		return
	}

	var ipv6 string
	for _, ip := range ips {
		if ip.To4() == nil {
			ipv6 = ip.String()
			break
		}
	}

	if ipv6 == "" {
		fmt.Println("No IPv6 found")
		return
	}

	fmt.Printf("Connecting to %s:%s via IPv6 [%s]\n", host, port, ipv6)

	// Connect using raw TCP
	tcpAddr, err := net.ResolveTCPAddr("tcp6", "["+ipv6+"]:"+port)
	if err != nil {
		fmt.Printf("ResolveTCPAddr error: %v\n", err)
		return
	}
	conn, err := net.DialTCP("tcp6", nil, tcpAddr)
	if err != nil {
		fmt.Printf("TCP dial error: %v\n", err)
		return
	}
	defer conn.Close()

	// Set a deadline for TLS handshake
	conn.SetDeadline(time.Now().Add(30 * time.Second))

	// Do TLS handshake manually
	tlsConn := tls.Client(conn, &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: false,
	})

	err = tlsConn.Handshake()
	if err != nil {
		fmt.Printf("TLS handshake error: %v\n", err)
		return
	}

	fmt.Println("TLS handshake successful!")

	// Send HTTP request
	httpReq := "GET /ws/2/recording?query=test&fmt=json&limit=1 HTTP/1.1\r\n" +
		"Host: musicbrainz.org\r\n" +
		"User-Agent: mediarr-server/1.0\r\n" +
		"Accept: */*\r\n" +
		"Connection: close\r\n" +
		"\r\n"

	_, err = tlsConn.Write([]byte(httpReq))
	if err != nil {
		fmt.Printf("Write error: %v\n", err)
		return
	}

	// Read response
	buf := make([]byte, 4096)
	n, err := tlsConn.Read(buf)
	if err != nil {
		fmt.Printf("Read error: %v\n", err)
		return
	}

	fmt.Printf("Response: %s\n", string(buf[:n]))
}
