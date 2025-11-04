package client

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"telnet-go/internal/config"
	"telnet-go/internal/transport"
)

// TelnetClient представляет клиент telnet
type TelnetClient struct {
	config *config.Config
	conn   transport.TCPConn
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.RWMutex
}

// NewTelnetClient создает новый TelnetClient
func NewTelnetClient(cfg *config.Config) *TelnetClient {
	return &TelnetClient{
		config: cfg,
	}
}

// Connect устанавливает соединение с сервером
func (c *TelnetClient) Connect(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	dialer := &transport.TCPDialer{}
	conn, err := dialer.DialContext(ctx, c.config.Host, c.config.Port, c.config.Timeout)
	if err != nil {
		return fmt.Errorf("failed to connect to %s:%s: %w", c.config.Host, c.config.Port, err)
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	return nil
}

// Run запускает клиент telnet
func (c *TelnetClient) Run(ctx context.Context, stdin io.Reader, stdout io.Writer) error {
	ctx, c.cancel = context.WithCancel(ctx)
	defer c.cleanup()

	c.wg.Add(2)

	go c.readFromSocket(ctx, stdout)
	go c.writeToSocket(ctx, stdin)

	c.wg.Wait()
	return nil
}

// readFromSocket читает данные из сокета и записывает их в dst
func (c *TelnetClient) readFromSocket(ctx context.Context, dst io.Writer) {
	defer c.wg.Done()

	buf := make([]byte, 4096)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			conn := c.getConn()
			if conn == nil {
				return
			}

			// Устанавливаем ОЧЕНЬ короткий таймаут для быстрого выхода
			if err := conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond)); err != nil {
				return
			}

			n, err := conn.Read(buf)
			if err != nil {
				if isTimeoutError(err) {
					continue
				}
				if err == io.EOF {
					log.Printf("Server closed connection")
					c.cancel()
					return
				}
				return
			}

			if n > 0 {
				if _, err := dst.Write(buf[:n]); err != nil {
					return
				}
			}
		}
	}
}

// writeToSocket читает данные из stdin и отправляет их на сокет
func (c *TelnetClient) writeToSocket(ctx context.Context, src io.Reader) {
	defer c.wg.Done()

	// Используем канал для неблокирующего чтения из stdin
	stdinCh := make(chan []byte, 1)
	errCh := make(chan error, 1)

	// Горутина для чтения из STDIN
	go func() {
		buf := make([]byte, 4096)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				n, err := src.Read(buf)
				if err != nil {
					errCh <- err
					return
				}
				if n > 0 {
					data := make([]byte, n)
					copy(data, buf[:n])
					select {
					case stdinCh <- data:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case data := <-stdinCh:
			conn := c.getConn()
			if conn == nil {
				return
			}

			if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				c.cancel()
				return
			}

			if _, err := conn.Write(data); err != nil {
				c.cancel()
				return
			}
		case err := <-errCh:
			if err == io.EOF {
				log.Printf("EOF from stdin, closing connection")
				c.cancel()
				return
			}
			c.cancel()
			return
		}
	}
}

// getConn возвращает текущее соединение с блокировкой
func (c *TelnetClient) getConn() transport.TCPConn {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn
}

// cleanup очищает ресурсы клиента
func (c *TelnetClient) cleanup() {
	c.mu.Lock()
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	c.mu.Unlock()

	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		log.Printf("Warning: some goroutines didn't finish in time")
	}
}

// Close завершает работу клиента
func (c *TelnetClient) Close() error {
	if c.cancel != nil {
		c.cancel()
	}
	return nil
}

// isTimeoutError проверяет, является ли ошибка таймаутом
func isTimeoutError(err error) bool {
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}
	return false
}
