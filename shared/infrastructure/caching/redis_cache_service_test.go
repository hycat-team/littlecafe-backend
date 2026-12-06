package caching

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

// fakeRedis is a minimal RESP2 server that implements the commands exercised by
// the cache service. It avoids adding a new dependency just to test GETDEL.
type fakeRedis struct {
	listener net.Listener

	mu     sync.Mutex
	values map[string]string
	calls  []string
}

func startFakeRedis(t *testing.T) *fakeRedis {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	server := &fakeRedis{
		listener: listener,
		values:   make(map[string]string),
	}
	go server.accept()

	t.Cleanup(func() {
		_ = listener.Close()
	})
	return server
}

func (f *fakeRedis) addr() string {
	return f.listener.Addr().String()
}

func (f *fakeRedis) set(key, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.values[key] = value
}

func (f *fakeRedis) commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make([]string, len(f.calls))
	copy(result, f.calls)
	return result
}

func (f *fakeRedis) accept() {
	for {
		conn, err := f.listener.Accept()
		if err != nil {
			return
		}
		go f.serve(conn)
	}
}

func (f *fakeRedis) serve(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		args, err := readRESPCommand(reader)
		if err != nil {
			return
		}
		if _, err := conn.Write(f.execute(args)); err != nil {
			return
		}
	}
}

func (f *fakeRedis) execute(args []string) []byte {
	if len(args) == 0 {
		return respError("empty command")
	}

	command := strings.ToUpper(args[0])
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, strings.Join(args, " "))

	switch command {
	case "GETDEL":
		if len(args) != 2 {
			return respError("wrong number of arguments")
		}
		value, ok := f.values[args[1]]
		if !ok {
			return respNil()
		}
		delete(f.values, args[1])
		return respBulk(value)
	case "GET":
		if len(args) != 2 {
			return respError("wrong number of arguments")
		}
		value, ok := f.values[args[1]]
		if !ok {
			return respNil()
		}
		return respBulk(value)
	case "SET":
		if len(args) < 3 {
			return respError("wrong number of arguments")
		}
		f.values[args[1]] = args[2]
		return respSimple("OK")
	case "DEL":
		removed := 0
		for _, key := range args[1:] {
			if _, ok := f.values[key]; ok {
				delete(f.values, key)
				removed++
			}
		}
		return respInteger(removed)
	case "EXISTS":
		found := 0
		for _, key := range args[1:] {
			if _, ok := f.values[key]; ok {
				found++
			}
		}
		return respInteger(found)
	case "HELLO":
		// Force go-redis onto RESP2 instead of parsing a HELLO map.
		return respError("unknown command 'hello'")
	case "PING":
		return respSimple("PONG")
	default:
		return respSimple("OK")
	}
}

func readRESPCommand(reader *bufio.Reader) ([]string, error) {
	header, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	header = strings.TrimRight(header, "\r\n")
	if len(header) < 2 || header[0] != '*' {
		return nil, fmt.Errorf("unexpected RESP header %q", header)
	}

	count, err := strconv.Atoi(header[1:])
	if err != nil || count < 1 {
		return nil, fmt.Errorf("invalid RESP array length %q", header)
	}

	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		bulkHeader, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		bulkHeader = strings.TrimRight(bulkHeader, "\r\n")
		if len(bulkHeader) < 2 || bulkHeader[0] != '$' {
			return nil, fmt.Errorf("unexpected bulk header %q", bulkHeader)
		}
		length, err := strconv.Atoi(bulkHeader[1:])
		if err != nil || length < 0 {
			return nil, fmt.Errorf("invalid bulk length %q", bulkHeader)
		}
		data := make([]byte, length+2)
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, err
		}
		args = append(args, string(data[:length]))
	}
	return args, nil
}

func respBulk(value string) []byte {
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value), value))
}

func respNil() []byte {
	return []byte("$-1\r\n")
}

func respSimple(value string) []byte {
	return []byte("+" + value + "\r\n")
}

func respInteger(value int) []byte {
	return []byte(fmt.Sprintf(":%d\r\n", value))
}

func respError(message string) []byte {
	return []byte("-ERR " + message + "\r\n")
}

func newTestCache(t *testing.T) (*RedisCacheService, *fakeRedis) {
	t.Helper()

	server := startFakeRedis(t)
	client := redis.NewClient(&redis.Options{
		Addr:            server.addr(),
		Protocol:        2,
		DisableIdentity: true,
		MaxRetries:      -1,
	})
	t.Cleanup(func() {
		_ = client.Close()
	})
	return &RedisCacheService{client: client}, server
}

func TestTakeRawConsumesValueOnce(t *testing.T) {
	cache, server := newTestCache(t)
	server.set("otp:reg:1", "123456")

	got, err := cache.TakeRaw(context.Background(), "otp:reg:1")
	if err != nil {
		t.Fatalf("TakeRaw: %v", err)
	}
	if got != "123456" {
		t.Fatalf("value = %q", got)
	}

	if _, err := cache.TakeRaw(context.Background(), "otp:reg:1"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("second TakeRaw = %v, want ErrKeyNotFound", err)
	}

	var getDelCalls int
	for _, call := range server.commands() {
		if strings.EqualFold(call, "GETDEL otp:reg:1") {
			getDelCalls++
		}
	}
	if getDelCalls != 2 {
		t.Fatalf("GETDEL calls = %d, want 2 (commands=%v)", getDelCalls, server.commands())
	}
}

func TestTakeRawReportsMissingKey(t *testing.T) {
	cache, _ := newTestCache(t)

	if _, err := cache.TakeRaw(context.Background(), "missing"); !errors.Is(err, ErrKeyNotFound) {
		t.Fatalf("TakeRaw = %v, want ErrKeyNotFound", err)
	}
}

func TestTakeRawIsAtomicUnderConcurrency(t *testing.T) {
	cache, server := newTestCache(t)
	server.set("reset:token", "one-time-token")

	const callers = 2
	var wg sync.WaitGroup
	wg.Add(callers)
	start := make(chan struct{})
	results := make(chan error, callers)
	values := make(chan string, callers)

	for i := 0; i < callers; i++ {
		go func() {
			defer wg.Done()
			<-start
			value, err := cache.TakeRaw(context.Background(), "reset:token")
			values <- value
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	close(values)

	successes := 0
	missing := 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrKeyNotFound):
			missing++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if successes != 1 || missing != 1 {
		t.Fatalf("successes = %d, missing = %d, want 1/1", successes, missing)
	}

	for value := range values {
		if value != "" && value != "one-time-token" {
			t.Fatalf("value = %q", value)
		}
	}
}
