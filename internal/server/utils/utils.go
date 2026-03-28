package utils

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// LeakyBuf 漏桶缓冲区
type LeakyBuf struct {
	bufSize  int         // size of each buffer
	freeList chan []byte // free buffer pool
}

const leakyBufSize = 4108 // data.len(2) + hmacsha1(10) + data(4096)
const maxNBuf = 2048

var leakyBuf = NewLeakyBuf(maxNBuf, leakyBufSize)

// NewLeakyBuf creates a leaky buffer which can hold at most n buffer, each
// with bufSize bytes.
func NewLeakyBuf(n, bufSize int) *LeakyBuf {
	return &LeakyBuf{
		bufSize:  bufSize,
		freeList: make(chan []byte, n),
	}
}

// Get returns a buffer from the leaky buffer or create a new buffer.
func (lb *LeakyBuf) Get() (b []byte) {
	select {
	case b = <-lb.freeList:
	default:
		b = make([]byte, lb.bufSize)
	}
	return
}

// Put add the buffer into the free buffer pool for reuse. Panic if the buffer
// size is not the same with the leaky buffer's. This is intended to expose
// error usage of leaky buffer.
func (lb *LeakyBuf) Put(b []byte) {
	if len(b) != lb.bufSize {
		panic("invalid buffer size that's put into leaky buffer")
	}
	select {
	case lb.freeList <- b:
	default:
	}
	return
}

// ReadN reads exactly lenN bytes from reader.
// It handles potential fragmentation by reading in a loop until the buffer is full.
func ReadN(ctx context.Context, reader *bufio.Reader, lenN int) ([]byte, error) {
	combineBuf := make([]byte, 0)
	buf := leakyBuf.Get()
	defer leakyBuf.Put(buf)

	cnt := 0
	startAt := time.Now()
	for {
		cnt++

		lenCombineBuf := len(combineBuf)
		if lenCombineBuf >= lenN {
			break
		}

		// the last read
		// 注意：这里如果重新分配 buf，defer 中的 Put 依然会归还原始的 buf (Go defer 参数求值机制)
		if lenN-lenCombineBuf < leakyBufSize {
			buf = make([]byte, lenN-lenCombineBuf)
		}

		// connInfo.SetReadDeadline(readTO) // 目前没有传入超时控制，暂时忽略
		n, err := reader.Read(buf)

		// read may return EOF with n > 0
		// should always process n > 0 bytes before handling error
		if n > 0 {
			combineBuf = append(combineBuf, buf[:n]...)
		}

		if err != nil {
			switch err.(type) {
			case *net.OpError:
				// logger.Debugf(ctx, log.DLTagRequest, "ReadN net.OpError: [%s]", err.Error())
				fmt.Printf("ReadN net.OpError: [%s]\n", err.Error())
			default:
				// logger.Warnf(ctx, log.DLTagRequest, "ReadN error: [%s]", err.Error())
				if err != io.EOF {
					fmt.Printf("ReadN error: [%s]\n", err.Error())
				}
			}
			break
		}
	}

	if len(combineBuf) != lenN {
		return nil, errors.New(fmt.Sprintf("read unexpected length: [%d|%d] duration: %dms", lenN, len(combineBuf), time.Since(startAt).Milliseconds()))
	}

	// logger.Debugf(ctx, log.DLTagRequest, "[%d] buf: [%s]", cnt, combineBuf)

	return combineBuf, nil
}

// ReadAll reads all available data from reader until EOF or error.
// CAUTION: This might block indefinitely if the connection doesn't close or send EOF.
// It's mostly useful for short-lived connections or when the protocol implies end-of-stream.
func ReadAll(ctx context.Context, reader *bufio.Reader) ([]byte, error) {
	combineBuf := make([]byte, 0)
	buf := leakyBuf.Get()
	defer leakyBuf.Put(buf)

	for {
		// connInfo.SetReadDeadline(timeout)
		n, err := reader.Read(buf)

		// read may return EOF with n > 0
		if n > 0 {
			combineBuf = append(combineBuf, buf[:n]...)
		}

		if err != nil {
			if err != io.EOF {
				fmt.Printf("ReadAll error: [%s]\n", err.Error())
			}
			break
		}
	}
	return combineBuf, nil
}

// Peek reads n bytes without advancing the reader.
func Peek(ctx context.Context, reader *bufio.Reader, n int) ([]byte, error) {
	return reader.Peek(n)
}
