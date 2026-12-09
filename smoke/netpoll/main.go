// Exercise the runtime poller on a real guest, without any host network dependencies.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

func pair() (*net.TCPConn, *net.TCPConn, error) {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, nil, err
	}
	defer l.Close()
	if err = l.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, nil, err
	}
	c, err := net.DialTimeout("tcp4", l.Addr().String(), 5*time.Second)
	if err != nil {
		return nil, nil, err
	}
	s, err := l.AcceptTCP()
	if err != nil {
		c.Close()
		return nil, nil, err
	}
	return c.(*net.TCPConn), s, nil
}

func deadlines() error {
	c, s, err := pair()
	if err != nil {
		return err
	}
	defer c.Close()
	defer s.Close()
	var b [1]byte
	if err := c.SetReadDeadline(time.Now().Add(25 * time.Millisecond)); err != nil {
		return err
	}
	if _, err := c.Read(b[:]); !errors.Is(err, os.ErrDeadlineExceeded) {
		return fmt.Errorf("read deadline: got %v, want timeout", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	if err := c.SetDeadline(deadline); err != nil {
		return err
	}
	if err := s.SetDeadline(deadline); err != nil {
		return err
	}
	if _, err := s.Write([]byte{'x'}); err != nil {
		return err
	}
	if _, err := io.ReadFull(c, b[:]); err != nil || b[0] != 'x' {
		return fmt.Errorf("read after resetting deadline: %q, %v", b[:], err)
	}
	if err := s.CloseWrite(); err != nil {
		return err
	}
	if _, err := c.Read(b[:]); err != io.EOF {
		return fmt.Errorf("read after half-close: got %v, want EOF", err)
	}
	return nil
}

func duplex() error {
	c, s, err := pair()
	if err != nil {
		return err
	}
	defer c.Close()
	defer s.Close()
	for _, conn := range []*net.TCPConn{c, s} {
		if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			return err
		}
		if err := conn.SetWriteBuffer(8 << 10); err != nil {
			return err
		}
	}
	out := bytes.Repeat([]byte("QNX pulse I/O\n"), 16<<10)
	errs := make(chan error, 4)
	for _, conn := range []*net.TCPConn{c, s} {
		go func() { _, err := conn.Write(out); errs <- err }()
	}
	// Queue read and write waits on the same connection. Each direction's
	// pulse must still wake its waiter while the other direction is armed.
	time.Sleep(time.Millisecond)
	for _, conn := range []*net.TCPConn{c, s} {
		go func() {
			in := make([]byte, len(out))
			_, err := io.ReadFull(conn, in)
			if err == nil && !bytes.Equal(in, out) {
				err = errors.New("duplex payload mismatch")
			}
			errs <- err
		}()
	}
	for range 4 {
		if err := <-errs; err != nil {
			return err
		}
	}
	return nil
}

func run() error {
	if err := deadlines(); err != nil {
		return err
	}
	const workers = 8
	const cycles = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Go(func() {
			for range cycles {
				if err := duplex(); err != nil {
					errs <- err
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	return <-errs
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("PASS TCP deadlines, read/write readiness, EOF and repeated descriptor reuse")
}
