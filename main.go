package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
)

type HttpRequest struct {
	RequestLine string
	Headers     string
	Body        struct{}
}

func main() {
	addr := fmt.Sprintf("%s:%s", "0.0.0.0", "4221")

	network := "tcp"

	succesResp := []byte("HTTP/1.1 200 OK\r\n\r\n")
	notFoundResp := []byte("HTTP/1.1 404 Not Found\r\n\r\n")

	tcpConn, err := initTcpConnection(network, addr)
	if err != nil {
		fmt.Printf("error while initiating TCP connection: %v\n", err)
	}

	httpReq := &HttpRequest{}

	data := make([]byte, 0)

	_, err = tcpConn.Read(data)
	if err != nil {
		fmt.Printf("error %v\n", err)
	}

	json.Unmarshal(data, httpReq)

	if extractRequestPath(tcpConn) {
		tcpConn.Write(succesResp)
	} else {
		tcpConn.Write(notFoundResp)
	}

	if err := tcpConn.SetKeepAlive(true); err != nil {
		fmt.Printf("Error setting keep-alive: %v\n", err)
	}
}

func initTcpConnection(network, address string) (*net.TCPConn, error) {
	tcpAddr, err := net.ResolveTCPAddr(network, address)
	if err != nil {
		fmt.Printf("Error resolving address: %v\n", err)
	}

	listerner, err := net.ListenTCP(network, tcpAddr)
	if err != nil {
		fmt.Printf("Error listening on address: %v\n", err)
	}

	tcpConn, err := listerner.AcceptTCP()
	if err != nil {
		fmt.Printf("Error accepting connection: %v\n", err)
	}

	return tcpConn, nil
}

func extractRequestPath(tcpConn *net.TCPConn) bool {
	scanner := bufio.NewScanner(tcpConn)

	var lines []string

	if scanner.Scan() {
		requestLine := scanner.Text()

		lines = strings.Split(requestLine, " ")
	}

	if strings.EqualFold(lines[1], "/") {
		return true
	} else {
		return false
	}
}
