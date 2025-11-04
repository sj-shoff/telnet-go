package transport

import (
	"context"
	"fmt"
	"net"
	"time"
)

// TCPConn определяет интерфейс TCP соединения
type TCPConn interface {
	Read(b []byte) (n int, err error)
	Write(b []byte) (n int, err error)
	Close() error
	SetDeadline(t time.Time) error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
}

// Dialer интерфейс для установки соединений
type Dialer interface {
	DialContext(ctx context.Context, host, port string, timeout time.Duration) (TCPConn, error)
}

// TCPDialer реализация Dialer для TCP
type TCPDialer struct{}

// DialContext устанавливает TCP соединение с таймаутом
func (d *TCPDialer) DialContext(ctx context.Context, host, port string, timeout time.Duration) (TCPConn, error) {
	address := net.JoinHostPort(host, port)

	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var dialer net.Dialer
	conn, err := dialer.DialContext(dialCtx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", address, err)
	}

	tcpConn := &TCPConnection{Conn: conn}

	// Устанавливаем начальные дедлайны на соединение
	deadline := time.Now().Add(timeout)
	tcpConn.SetReadDeadline(deadline)
	tcpConn.SetWriteDeadline(deadline)

	return tcpConn, nil
}

// TCPConnection обертка над net.Conn для реализации TCPConn интерфейса
type TCPConnection struct {
	net.Conn
}

// SetReadDeadline устанавливает дедлайн для чтения
func (c *TCPConnection) SetReadDeadline(t time.Time) error {
	return c.Conn.SetReadDeadline(t)
}

// SetWriteDeadline устанавливает дедлайн для записи
func (c *TCPConnection) SetWriteDeadline(t time.Time) error {
	return c.Conn.SetWriteDeadline(t)
}
