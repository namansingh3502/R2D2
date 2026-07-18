package vehiclemovementcontrol

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Direction string

const (
	DirectionForward   Direction = "forward"
	DirectionBackward  Direction = "backward"
	DirectionLeft      Direction = "left"
	DirectionRight     Direction = "right"
	DirectionRotateCW  Direction = "rotate_cw"
	DirectionRotateCCW Direction = "rotate_ccw"
	DirectionStop      Direction = "stop"
)

type Client struct {
	socketURL string
	mu        sync.Mutex
	conn      net.Conn
	reader    *bufio.Reader
}

type CommandResponse struct {
	Type           string       `json:"type,omitempty"`
	Direction      Direction    `json:"direction,omitempty"`
	Status         string       `json:"status,omitempty"`
	Message        string       `json:"message,omitempty"`
	Timestamp      string       `json:"timestamp,omitempty"`
	MotorAvailable bool         `json:"motor_available,omitempty"`
	MotorError     *string      `json:"motor_error,omitempty"`
	Motor          *MotorStatus `json:"motor,omitempty"`
}

type MotorStatus struct {
	Available bool    `json:"available"`
	Mode      string  `json:"mode"`
	Error     *string `json:"error"`
	Pins      Pins    `json:"pins"`
}

type Pins struct {
	IN1 int `json:"IN1"`
	IN2 int `json:"IN2"`
	IN3 int `json:"IN3"`
	IN4 int `json:"IN4"`
}

func NewClient(baseURL string) (*Client, error) {
	slog.Info("creating vehicle movement control client", "base_url", baseURL)
	socketURL, err := movementSocketURL(baseURL)
	if err != nil {
		slog.Error("failed to build vehicle movement websocket URL", "base_url", baseURL, "error", err)
		return nil, err
	}
	slog.Info("vehicle movement websocket URL built", "socket_url", socketURL)

	return &Client{
		socketURL: socketURL,
	}, nil
}

func (c *Client) SocketURL() string {
	return c.socketURL
}

func IsValidDirection(direction Direction) bool {
	switch direction {
	case DirectionForward, DirectionBackward, DirectionLeft, DirectionRight, DirectionRotateCW, DirectionRotateCCW, DirectionStop:
		return true
	default:
		return false
	}
}

func (c *Client) SendCommand(direction Direction) (*CommandResponse, error) {
	if !IsValidDirection(direction) {
		slog.Warn("rejecting unsupported vehicle movement direction", "direction", direction)
		return nil, fmt.Errorf("unsupported movement direction: %s", direction)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	slog.Info("vehicle movement command requested", "direction", direction, "socket_url", c.socketURL)
	resp, err := c.sendCommand(direction)
	if err == nil {
		slog.Info(
			"vehicle movement command completed",
			"direction", direction,
			"status", resp.Status,
			"response_direction", resp.Direction,
			"motor_available", resp.MotorAvailable,
			"motor_error", stringValue(resp.MotorError),
			"message", resp.Message,
		)
		return resp, nil
	}

	slog.Warn("vehicle movement command failed; reconnecting and retrying once", "direction", direction, "error", err)
	c.closeLocked()
	resp, retryErr := c.sendCommand(direction)
	if retryErr != nil {
		slog.Error("vehicle movement command retry failed", "direction", direction, "initial_error", err, "retry_error", retryErr)
		return nil, fmt.Errorf("%w; retry failed: %v", err, retryErr)
	}

	slog.Info(
		"vehicle movement command completed after retry",
		"direction", direction,
		"status", resp.Status,
		"response_direction", resp.Direction,
		"motor_available", resp.MotorAvailable,
		"motor_error", stringValue(resp.MotorError),
		"message", resp.Message,
	)
	return resp, nil
}

func (c *Client) sendCommand(direction Direction) (*CommandResponse, error) {
	if err := c.ensureConnectedLocked(); err != nil {
		return nil, err
	}

	payload, err := json.Marshal(map[string]Direction{
		"direction": direction,
	})
	if err != nil {
		return nil, err
	}

	slog.Debug("writing vehicle movement websocket frame", "direction", direction)
	if err := c.writeTextFrame(payload); err != nil {
		return nil, err
	}

	responsePayload, err := c.readTextFrame()
	if err != nil {
		return nil, err
	}

	var response CommandResponse
	if err := json.Unmarshal(responsePayload, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	var err error
	if c.conn != nil {
		slog.Info("closing vehicle movement socket; sending stop first", "socket_url", c.socketURL)
		_ = c.writeTextFrame([]byte(`{"direction":"stop"}`))
		err = c.conn.Close()
	}
	c.conn = nil
	c.reader = nil
	return err
}

func (c *Client) ensureConnectedLocked() error {
	if c.conn != nil {
		slog.Debug("vehicle movement websocket already connected", "socket_url", c.socketURL)
		return nil
	}

	slog.Info("connecting vehicle movement websocket", "socket_url", c.socketURL)
	conn, reader, err := dialWebSocket(c.socketURL)
	if err != nil {
		slog.Error("vehicle movement websocket connection failed", "socket_url", c.socketURL, "error", err)
		return err
	}

	c.conn = conn
	c.reader = reader

	initialPayload, err := c.readTextFrame()
	if err != nil {
		slog.Error("failed reading vehicle movement initial websocket message", "socket_url", c.socketURL, "error", err)
		c.closeLocked()
		return err
	}

	var initial CommandResponse
	if err := json.Unmarshal(initialPayload, &initial); err != nil {
		slog.Error("failed parsing vehicle movement initial websocket message", "socket_url", c.socketURL, "payload", string(initialPayload), "error", err)
		c.closeLocked()
		return err
	}
	if initial.Type != "connected" {
		slog.Error("unexpected vehicle movement initial websocket message", "socket_url", c.socketURL, "payload", string(initialPayload))
		c.closeLocked()
		return fmt.Errorf("unexpected movement socket initial message: %s", string(initialPayload))
	}

	slog.Info(
		"vehicle movement websocket connected",
		"socket_url", c.socketURL,
		"motor_available", motorAvailable(initial.Motor),
		"motor_error", motorError(initial.Motor),
	)
	return nil
}

func (c *Client) closeLocked() {
	if c.conn != nil {
		slog.Info("closing vehicle movement websocket connection", "socket_url", c.socketURL)
		_ = c.conn.Close()
	}
	c.conn = nil
	c.reader = nil
}

func movementSocketURL(baseURL string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid movement API URL: %s", baseURL)
	}

	switch parsed.Scheme {
	case "http":
		parsed.Scheme = "ws"
	case "https":
		parsed.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported movement API URL scheme: %s", parsed.Scheme)
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/") + "/ws/movement"
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed.String(), nil
}

func dialWebSocket(socketURL string) (net.Conn, *bufio.Reader, error) {
	parsed, err := url.Parse(socketURL)
	if err != nil {
		return nil, nil, err
	}

	address := parsed.Host
	if !strings.Contains(address, ":") {
		if parsed.Scheme == "wss" {
			address += ":443"
		} else {
			address += ":80"
		}
	}

	slog.Info("dialing vehicle movement tcp socket", "address", address, "scheme", parsed.Scheme, "socket_url", socketURL)
	conn, err := net.DialTimeout("tcp", address, 10*time.Second)
	if err != nil {
		return nil, nil, err
	}
	slog.Info("vehicle movement tcp socket connected", "remote_addr", conn.RemoteAddr().String(), "local_addr", conn.LocalAddr().String())

	if parsed.Scheme == "wss" {
		slog.Info("starting vehicle movement websocket TLS handshake", "host", parsed.Hostname())
		tlsConn := tls.Client(conn, &tls.Config{ServerName: parsed.Hostname()})
		if err := tlsConn.Handshake(); err != nil {
			_ = conn.Close()
			return nil, nil, err
		}
		slog.Info("vehicle movement websocket TLS handshake completed", "host", parsed.Hostname())
		conn = tlsConn
	}

	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)

	path := parsed.RequestURI()
	if path == "" {
		path = "/"
	}

	request := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", path, parsed.Host, key)
	slog.Info("sending vehicle movement websocket upgrade request", "path", path, "host", parsed.Host)
	if _, err := io.WriteString(conn, request); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}

	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	slog.Info("received vehicle movement websocket upgrade response", "status", resp.StatusCode, "status_text", resp.Status)
	defer func() {
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("movement websocket upgrade failed: status=%d", resp.StatusCode)
	}

	expectedAccept := websocketAccept(key)
	if resp.Header.Get("Sec-WebSocket-Accept") != expectedAccept {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("movement websocket upgrade failed: invalid accept header")
	}

	slog.Info("vehicle movement websocket upgrade completed", "socket_url", socketURL)
	return conn, reader, nil
}

func websocketAccept(key string) string {
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func (c *Client) writeTextFrame(payload []byte) error {
	if c.conn == nil {
		return fmt.Errorf("movement websocket is not connected")
	}

	var frame bytes.Buffer
	frame.WriteByte(0x81)

	maskKey := make([]byte, 4)
	if _, err := rand.Read(maskKey); err != nil {
		return err
	}

	payloadLen := len(payload)
	switch {
	case payloadLen <= 125:
		frame.WriteByte(byte(payloadLen) | 0x80)
	case payloadLen <= 65535:
		frame.WriteByte(126 | 0x80)
		if err := binary.Write(&frame, binary.BigEndian, uint16(payloadLen)); err != nil {
			return err
		}
	default:
		frame.WriteByte(127 | 0x80)
		if err := binary.Write(&frame, binary.BigEndian, uint64(payloadLen)); err != nil {
			return err
		}
	}

	frame.Write(maskKey)
	for i, b := range payload {
		frame.WriteByte(b ^ maskKey[i%4])
	}

	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := c.conn.Write(frame.Bytes())
	if err != nil {
		slog.Error("failed writing vehicle movement websocket frame", "payload_len", len(payload), "error", err)
	} else {
		slog.Debug("wrote vehicle movement websocket frame", "payload_len", len(payload))
	}
	return err
}

func (c *Client) readTextFrame() ([]byte, error) {
	if c.conn == nil || c.reader == nil {
		return nil, fmt.Errorf("movement websocket is not connected")
	}

	_ = c.conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	for {
		header, err := c.reader.ReadByte()
		if err != nil {
			return nil, err
		}
		opcode := header & 0x0f

		lengthByte, err := c.reader.ReadByte()
		if err != nil {
			return nil, err
		}
		masked := lengthByte&0x80 != 0
		payloadLen := uint64(lengthByte & 0x7f)

		switch payloadLen {
		case 126:
			var extended uint16
			if err := binary.Read(c.reader, binary.BigEndian, &extended); err != nil {
				return nil, err
			}
			payloadLen = uint64(extended)
		case 127:
			if err := binary.Read(c.reader, binary.BigEndian, &payloadLen); err != nil {
				return nil, err
			}
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(c.reader, maskKey[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, payloadLen)
		if _, err := io.ReadFull(c.reader, payload); err != nil {
			return nil, err
		}

		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i%4]
			}
		}

		switch opcode {
		case 0x1:
			slog.Debug("read vehicle movement text frame", "payload_len", len(payload))
			return payload, nil
		case 0x8:
			slog.Warn("vehicle movement websocket received close frame")
			return nil, io.EOF
		case 0x9:
			slog.Debug("vehicle movement websocket received ping; sending pong")
			_ = c.writePong(payload)
		default:
			slog.Debug("vehicle movement websocket ignored non-text frame", "opcode", opcode, "payload_len", len(payload))
		}
	}
}

func (c *Client) writePong(payload []byte) error {
	if c.conn == nil {
		return fmt.Errorf("movement websocket is not connected")
	}
	if len(payload) > 125 {
		payload = payload[:125]
	}

	var frame bytes.Buffer
	frame.WriteByte(0x8a)

	maskKey := make([]byte, 4)
	if _, err := rand.Read(maskKey); err != nil {
		return err
	}
	frame.WriteByte(byte(len(payload)) | 0x80)
	frame.Write(maskKey)
	for i, b := range payload {
		frame.WriteByte(b ^ maskKey[i%4])
	}

	_, err := c.conn.Write(frame.Bytes())
	return err
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func motorAvailable(motor *MotorStatus) bool {
	if motor == nil {
		return false
	}
	return motor.Available
}

func motorError(motor *MotorStatus) string {
	if motor == nil || motor.Error == nil {
		return ""
	}
	return *motor.Error
}
