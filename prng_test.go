// Copyright (c) 2024-2026 Six After, Inc
//
// This source code is licensed under the Apache 2.0 License found in the
// LICENSE file in the root directory of this source tree.

package prng

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/chacha20"
)

// Test_PRNG_Read validates that a single call to Read fills the buffer with random (non-zero) data.
// It ensures the Reader returns the expected number of bytes and that output is not all zeros.
func Test_PRNG_Read(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err, "NewReader should not error")

	buffer := make([]byte, 64)
	n, err := rdr.Read(buffer)
	is.NoError(err, "Read should not error")
	is.Equal(len(buffer), n, "Read should return full buffer length")

	allZeros := true
	for _, b := range buffer {
		if b != 0 {
			allZeros = false
			break
		}
	}
	is.False(allZeros, "Buffer should not be all zeros")
}

// Test_PRNG_ReadZeroBytes ensures that reading into a zero-length slice is a no-op:
// it should return immediately with no error and report zero bytes read.
func Test_PRNG_ReadZeroBytes(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)

	buffer := make([]byte, 0)
	n, err := rdr.Read(buffer)
	is.NoError(err, "Reading zero-length buffer should not error")
	is.Equal(0, n, "Reading zero-length buffer should return 0")
}

// Test_PRNG_ReadMultipleTimes confirms that consecutive Read calls
// produce different outputs, ensuring the PRNG does not repeat data.
func Test_PRNG_ReadMultipleTimes(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)

	buf1 := make([]byte, 32)
	n, err := rdr.Read(buf1)
	is.NoError(err)
	is.Equal(len(buf1), n)

	buf2 := make([]byte, 32)
	n, err = rdr.Read(buf2)
	is.NoError(err)
	is.Equal(len(buf2), n)

	is.False(bytes.Equal(buf1, buf2), "Consecutive reads should differ")
}

// Test_PRNG_ReadWithDifferentBufferSizes tests Read with a variety of buffer sizes,
// ensuring the Reader works correctly across a range of input slice lengths.
func Test_PRNG_ReadWithDifferentBufferSizes(t *testing.T) {
	t.Parallel()

	sizes := []int{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048}
	for _, size := range sizes {
		size := size
		t.Run(fmt.Sprintf("Size_%d", size), func(t *testing.T) {
			t.Parallel()
			is := assert.New(t)

			rdr, err := NewReader()
			is.NoError(err)

			buf := make([]byte, size)
			n, err := rdr.Read(buf)
			is.NoError(err)
			is.Equal(size, n)

			allZeros := true
			for _, b := range buf {
				if b != 0 {
					allZeros = false
					break
				}
			}
			is.False(allZeros, "Buffer of size %d should not be all zeros", size)
		})
	}
}

// Test_PRNG_Concurrency verifies the thread safety of the Reader by launching
// many concurrent goroutines that perform Read operations in parallel.
// It asserts that all goroutines succeed and that output buffers are not all identical.
func Test_PRNG_Concurrency(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	const (
		numGoroutines = 100
		bufferSize    = 64
	)
	rdr, err := NewReader()
	is.NoError(err)

	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	errCh := make(chan error, numGoroutines)
	buffers := make([][]byte, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(i int) {
			defer wg.Done()
			buf := make([]byte, bufferSize)
			if _, err := rdr.Read(buf); err != nil {
				errCh <- err
				return
			}
			buffers[i] = buf
		}(i)
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		is.NoError(err, "Concurrent Read should not error")
	}

	// Optional uniqueness check (best-effort for randomness)
	for i := 0; i < numGoroutines; i++ {
		for j := i + 1; j < numGoroutines; j++ {
			is.False(bytes.Equal(buffers[i], buffers[j]), "Buffers %d and %d should differ", i, j)
		}
	}
}

// Test_PRNG_Stream checks that the Reader can handle large requests (e.g., 1 MiB)
// via io.ReadFull, and that the returned buffer contains non-zero (random) data.
func Test_PRNG_Stream(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)

	const total = 1 << 20 // 1 MiB
	buf := make([]byte, total)
	n, err := io.ReadFull(rdr, buf)
	is.NoError(err)
	is.Equal(total, n)

	allZeros := true
	for _, b := range buf {
		if b != 0 {
			allZeros = false
			break
		}
	}
	is.False(allZeros, "Stream buffer should not be all zeros")
}

// Test_PRNG_ReadUnique verifies that two consecutive Read calls to the Reader
// fill buffers with different random data, reinforcing correct PRNG behavior.
func Test_PRNG_ReadUnique(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)

	b1 := make([]byte, 64)
	_, err = rdr.Read(b1)
	is.NoError(err)

	b2 := make([]byte, 64)
	_, err = rdr.Read(b2)
	is.NoError(err)

	is.False(bytes.Equal(b1, b2), "Consecutive reads should produce unique data")
}

// Test_PRNG_NewReader ensures NewReader returns a non-nil Reader instance
// and that the Reader can fill a buffer with random, non-zero bytes.
func Test_PRNG_NewReader(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)
	is.NotNil(rdr, "NewReader should return non-nil Reader")

	buf := make([]byte, 32)
	n, err := rdr.Read(buf)
	is.NoError(err)
	is.Equal(len(buf), n)

	allZeros := true
	for _, b := range buf {
		if b != 0 {
			allZeros = false
			break
		}
	}
	is.False(allZeros, "NewReader buffer should not be all zeros")
}

// Test_PRNG_ReadAll reads a large buffer in a single call to ensure the Reader
// can fill arbitrary-length slices and returns random, non-zero data.
func Test_PRNG_ReadAll(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	rdr, err := NewReader()
	is.NoError(err)

	buf := make([]byte, 10*1024) // 10 KiB
	n, err := rdr.Read(buf)
	is.NoError(err)
	is.Equal(len(buf), n)

	allZeros := true
	for _, b := range buf {
		if b != 0 {
			allZeros = false
			break
		}
	}
	is.False(allZeros, "ReadAll buffer should not be all zeros")
}

// Test_PRNG_ReadConsistency performs multiple reads of the same size
// and checks that all buffers are filled and differ from each other,
// verifying both completeness and randomness of output.
func Test_PRNG_ReadConsistency(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	const (
		numReads   = 50
		bufferSize = 128
	)
	rdr, err := NewReader()
	is.NoError(err)

	buffers := make([][]byte, numReads)
	for i := 0; i < numReads; i++ {
		buf := make([]byte, bufferSize)
		n, err := rdr.Read(buf)
		is.NoError(err, "Read %d should not error", i)
		is.Equal(bufferSize, n, "Read %d should fill the buffer", i)

		allZeros := true
		for _, b := range buf {
			if b != 0 {
				allZeros = false
				break
			}
		}
		is.False(allZeros, "Buffer %d should not be all zeros", i)
		buffers[i] = buf
	}

	for i := 0; i < numReads; i++ {
		for j := i + 1; j < numReads; j++ {
			is.False(bytes.Equal(buffers[i], buffers[j]), "Buffers %d and %d should differ", i, j)
		}
	}
}

// Test_PRNG_RekeyMechanism validates that exceeding the threshold
// sets the rekey flag. The actual async rekey completion is tested
// by Test_PRNG_KeyRotationTracking which measures rotations over time.
func Test_PRNG_RekeyMechanism(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	cfg := DefaultConfig()
	cfg.MaxBytesPerKey = 64
	cfg.EnableKeyRotation = true
	cfg.MaxRekeyAttempts = 3

	p, err := newPRNG(&cfg, &atomic.Uint64{})
	is.NoError(err)

	// Exceed threshold to trigger rekey flag
	buf := make([]byte, 128)
	_, err = p.Read(buf)
	is.NoError(err)

	// Verify flag was set (this is synchronous and deterministic)
	is.Equal(uint32(1), p.rekeying.Load())
	is.Equal(uint64(128), atomic.LoadUint64(&p.usage))
}

// Test_PRNG_RekeyDoesNotLeakZeroKeystream is a regression test for a race in which the
// background rekey wiped a cipher that a concurrent Read was still using. That Read then
// returned the keystream of an all-zero key and nonce, which anyone can reproduce.
func Test_PRNG_RekeyDoesNotLeakZeroKeystream(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	const (
		numReads = 20000
		readSize = 4096
		tailSize = 32
	)

	// The output of a wiped cipher. A cipher wiped partway through a read restarts at
	// block zero, so the end of that read always falls within the first readSize bytes.
	zeroKeystream := make([]byte, 2*readSize)
	(&chacha20.Cipher{}).XORKeyStream(zeroKeystream, zeroKeystream)

	// Rekey as often as possible on a single shard. The zero buffer makes the output pure keystream.
	r, err := NewReader(
		WithEnableKeyRotation(true),
		WithMaxBytesPerKey(1),
		WithShards(1),
		WithZeroBuffer(true),
		WithStats(true),
	)
	is.NoError(err)

	predictable := 0
	buf := make([]byte, readSize)
	for i := 0; i < numReads; i++ {
		if _, err := r.Read(buf); err != nil {
			t.Fatalf("Read %d failed: %v", i, err)
		}
		if bytes.Contains(zeroKeystream, buf[readSize-tailSize:]) {
			predictable++
		}
	}

	is.Zero(predictable, "%d of %d reads returned all-zero-key output", predictable, numReads)
	is.Positive(r.Stats().KeyRotations, "the test must trigger key rotations")
}

// Test_PRNG_RekeyInstallsCipherOnRead verifies that a background rekey leaves the active
// cipher intact, and that the next Read installs the replacement and wipes the old key.
func Test_PRNG_RekeyInstallsCipherOnRead(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	cfg := DefaultConfig()
	cfg.MaxBytesPerKey = 64
	cfg.EnableKeyRotation = true

	p, err := newPRNG(&cfg, &atomic.Uint64{})
	is.NoError(err)

	// Exceed the threshold, then wait for the replacement cipher.
	old := p.cipher
	_, err = p.Read(make([]byte, 128))
	is.NoError(err)
	if !is.Eventually(func() bool { return p.next.Load() != nil }, 5*time.Second, time.Millisecond) {
		return
	}

	replacement := p.next.Load()
	is.Same(old, p.cipher, "rekey must not replace the active cipher")
	is.False(*old == chacha20.Cipher{}, "rekey must not wipe the active cipher")

	// Stay under the threshold so that this Read does not trigger another rekey.
	_, err = p.Read(make([]byte, 32))
	is.NoError(err)

	is.Same(replacement, p.cipher, "Read should install the replacement cipher")
	is.True(*old == chacha20.Cipher{}, "Read should wipe the old cipher")
	is.Nil(p.next.Load(), "the replacement should be consumed")
	is.Equal(uint64(32), p.usage, "usage should restart with the new key")
	is.Equal(uint32(0), p.rekeying.Load(), "further rekeys should be allowed")
}

// Test_PRNG_Read_Shards verifies that a single call to Read only accesses
// one shard pool out of many, regardless of the pool count. It does not
// assert *which* shard is selected, as shardIndex is intentionally random.
//
// This test is table-driven: it runs the check with a variety of pool counts
// to ensure correct behavior at boundaries and typical values.
func Test_PRNG_Read_Shards(t *testing.T) {
	t.Parallel()

	// Define table of test cases with different pool (shard) counts.
	testCases := []struct {
		name       string
		shardCount int
	}{
		{"SinglePool", 1},
		{"TwoPools", 2},
		{"EightPools", 8},
		{"SixteenPools", 16},
	}

	for _, tc := range testCases {
		tc := tc // capture range variable
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			is := assert.New(t)

			// hit[i] will be set true if pool[i] is accessed
			hit := make([]bool, tc.shardCount)

			// Create sync.Pool array, each tracking access via hit[i]
			pools := make([]*sync.Pool, tc.shardCount)
			for i := 0; i < tc.shardCount; i++ {
				id := i
				pools[i] = &sync.Pool{
					New: func() any {
						// Record that this shard was used.
						hit[id] = true
						cfg := DefaultConfig()
						d, _ := newPRNG(&cfg, &atomic.Uint64{})
						return d
					},
				}
			}

			r := &reader{
				pools: pools,
			}

			buf := make([]byte, 32)
			_, err := r.Read(buf)
			is.NoError(err)

			// Ensure exactly one shard was accessed.
			used := -1
			for i, v := range hit {
				if v {
					if used != -1 {
						t.Fatalf("multiple pools were accessed: %d and %d", used, i)
					}
					used = i
				}
			}
			is.NotEqual(-1, used, "no pool was used")
			t.Logf("Selected shard: %d (shardCount=%d)", used, tc.shardCount)
		})
	}
}

func Test_PRNG_Reader_Config(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	// Custom, non-default config to verify values round-trip
	want := Config{
		MaxBytesPerKey:    42,
		MaxInitRetries:    7,
		MaxRekeyAttempts:  8,
		MaxRekeyBackoff:   5 * time.Second,
		RekeyBackoff:      1 * time.Second,
		EnableKeyRotation: true,
		UseZeroBuffer:     true,
		DefaultBufferSize: 128,
		Shards:            4,
		EnableStats:       true,
	}

	// Construct via functional options
	r, err := NewReader(
		WithMaxBytesPerKey(want.MaxBytesPerKey),
		WithMaxInitRetries(want.MaxInitRetries),
		WithMaxRekeyAttempts(want.MaxRekeyAttempts),
		WithMaxRekeyBackoff(want.MaxRekeyBackoff),
		WithRekeyBackoff(want.RekeyBackoff),
		WithEnableKeyRotation(want.EnableKeyRotation),
		WithZeroBuffer(want.UseZeroBuffer),
		WithDefaultBufferSize(want.DefaultBufferSize),
		WithShards(want.Shards),
		WithStats(want.EnableStats),
	)
	is.NoError(err)

	got := r.Config()

	// All fields must match (deep comparison)
	is.Equal(want, got, "Config() should return the config passed to NewReader")
}

// Test_PRNG_NewReader_InitFailure ensures NewReader returns a clean error
// (and does not panic) when PRNG initialization cannot succeed because MaxInitRetries
// is configured to 0. This exercises the non-panic path without test-only hooks.
func Test_PRNG_NewReader_InitFailure(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	// Set MaxInitRetries to 0 so the initialization loop performs zero attempts
	// and the pool.New returns nil. Use a single shard to keep the test simple.
	rdr, err := NewReader(
		WithShards(1),
		WithMaxInitRetries(0),
	)

	is.Error(err, "NewReader should return an error when initialization can't succeed")
	is.Nil(rdr, "Reader should be nil when initialization fails")
}

// Test_PRNG_NewReader_ValidationErrors verifies that NewReader returns
// appropriate errors for invalid configuration values.
func Test_PRNG_NewReader_ValidationErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		opts    []Option
		wantErr error
	}{
		{
			name:    "ZeroMaxBytesPerKey",
			opts:    []Option{WithMaxBytesPerKey(0)},
			wantErr: ErrMaxBytesPerKeyZero,
		},
		{
			name:    "NegativeMaxInitRetries",
			opts:    []Option{WithMaxInitRetries(-1)},
			wantErr: ErrMaxInitRetriesNegative,
		},
		{
			name:    "NegativeMaxRekeyAttempts",
			opts:    []Option{WithMaxRekeyAttempts(-5)},
			wantErr: ErrMaxRekeyAttemptsNegative,
		},
		{
			name:    "NegativeDefaultBufferSize",
			opts:    []Option{WithDefaultBufferSize(-100)},
			wantErr: ErrDefaultBufferSizeNegative,
		},
		{
			name:    "NegativeRekeyBackoff",
			opts:    []Option{WithRekeyBackoff(-1 * time.Second)},
			wantErr: ErrRekeyBackoffNegative,
		},
		{
			name:    "NegativeMaxRekeyBackoff",
			opts:    []Option{WithMaxRekeyBackoff(-2 * time.Second)},
			wantErr: ErrMaxRekeyBackoffNegative,
		},
		{
			name: "MaxRekeyBackoffLessThanRekeyBackoff",
			opts: []Option{
				WithRekeyBackoff(5 * time.Second),
				WithMaxRekeyBackoff(2 * time.Second),
			},
			wantErr: ErrMaxRekeyBackoffTooSmall,
		}}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			is := assert.New(t)

			rdr, err := NewReader(tc.opts...)
			is.ErrorIs(err, tc.wantErr, "Expected specific error for invalid config")
			is.Nil(rdr, "Reader should be nil when validation fails")
		})
	}
}

// Test_PRNG_KeyRotationTracking verifies that the reader-level key rotation
// counter is incremented correctly across multiple rekeying events and that
// the counter is shared across all shards.
func Test_PRNG_KeyRotationTracking(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	// Configure aggressive rotation to force multiple rekeys quickly
	cfg := DefaultConfig()
	cfg.MaxBytesPerKey = 32 // Very low threshold to trigger frequent rekeys
	cfg.RekeyBackoff = 5 * time.Millisecond
	cfg.MaxRekeyBackoff = 10 * time.Millisecond
	cfg.MaxRekeyAttempts = 5
	cfg.EnableKeyRotation = true
	cfg.Shards = 2 // Multiple shards to verify counter is shared

	r, err := NewReader(
		WithMaxBytesPerKey(cfg.MaxBytesPerKey),
		WithRekeyBackoff(cfg.RekeyBackoff),
		WithMaxRekeyBackoff(cfg.MaxRekeyBackoff),
		WithMaxRekeyAttempts(cfg.MaxRekeyAttempts),
		WithEnableKeyRotation(cfg.EnableKeyRotation),
		WithShards(cfg.Shards),
		WithStats(true),
	)
	is.NoError(err)

	// Initial state: no rotations should have occurred yet
	stats := r.Stats()
	is.Equal(uint64(0), stats.KeyRotations, "Initial rotation count should be 0")

	// Generate enough data across multiple shards to trigger several rekeys
	const numReads = 20
	const readSize = 64 // Each read exceeds MaxBytesPerKey (32)
	buf := make([]byte, readSize)

	for i := 0; i < numReads; i++ {
		_, err := r.Read(buf)
		is.NoError(err, "Read %d should succeed", i)
	}

	// Wait for async rekeys to complete (generous timeout)
	time.Sleep(500 * time.Millisecond)

	// Verify that key rotations occurred
	stats = r.Stats()
	is.Greater(stats.KeyRotations, uint64(0), "KeyRotations should be > 0 after heavy usage")

	// Verify bytes generated counter is also tracking correctly
	expectedMinBytes := uint64(numReads * readSize)
	is.GreaterOrEqual(stats.BytesGenerated, expectedMinBytes, "BytesGenerated should track all reads")

	t.Logf("After %d reads of %d bytes each:", numReads, readSize)
	t.Logf("  Total bytes generated: %d", stats.BytesGenerated)
	t.Logf("  Total key rotations: %d", stats.KeyRotations)
}

// Test_PRNG_Stats_Concurrent verifies Stats() correctness under concurrent load
// without relying on sleeps—uses WaitGroup to ensure all reads complete.
func Test_PRNG_Stats_Concurrent(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	cfg := DefaultConfig()
	cfg.MaxBytesPerKey = 128
	cfg.EnableKeyRotation = false // Disable async rekey to avoid races
	cfg.Shards = 8

	r, err := NewReader(
		WithMaxBytesPerKey(cfg.MaxBytesPerKey),
		WithEnableKeyRotation(cfg.EnableKeyRotation),
		WithShards(cfg.Shards),
		WithStats(true),
	)
	is.NoError(err)

	const (
		numGoroutines   = 50
		readsPerRoutine = 20
		bufferSize      = 64
	)

	var wg sync.WaitGroup
	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			buf := make([]byte, bufferSize)
			for j := 0; j < readsPerRoutine; j++ {
				_, _ = r.Read(buf)
			}
		}()
	}

	wg.Wait() // All reads guaranteed complete—no sleep needed

	stats := r.Stats()
	expectedBytes := uint64(numGoroutines * readsPerRoutine * bufferSize)

	is.Equal(expectedBytes, stats.BytesGenerated, "BytesGenerated should match total reads")
	is.Equal(uint64(0), stats.KeyRotations, "KeyRotations should be 0 when disabled")
}

// Test_PRNG_Stats_Disabled verifies that statistics are off by default, and that
// neither reads nor key rotations are counted while they are off.
func Test_PRNG_Stats_Disabled(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	r, err := NewReader()
	is.NoError(err)
	is.False(r.Config().EnableStats, "statistics should be off by default")

	_, err = r.Read(make([]byte, 64))
	is.NoError(err)
	is.Equal(Stats{}, r.Stats(), "reads should not be counted")

	// Rotate the key of a single instance, which makes completion of the rekey observable.
	cfg := DefaultConfig()
	cfg.MaxBytesPerKey = 1
	cfg.EnableKeyRotation = true

	var rotations atomic.Uint64
	p, err := newPRNG(&cfg, &rotations)
	is.NoError(err)
	_, err = p.Read(make([]byte, 64))
	is.NoError(err)
	is.Eventually(func() bool { return p.next.Load() != nil }, 5*time.Second, time.Millisecond)
	is.Zero(rotations.Load(), "key rotations should not be counted")
}

// nearlyExhausted returns a PRNG whose cipher has only the given number of 64-byte blocks left,
// as if it had already produced almost 256 GiB.
func nearlyExhausted(t *testing.T, cfg *Config, blocks uint32) *prng {
	t.Helper()

	p, err := newPRNG(cfg, nil)
	if err != nil {
		t.Fatalf("newPRNG failed: %v", err)
	}
	p.cipher.SetCounter(-blocks) // 2^32 - blocks
	p.usage = 1<<38 - uint64(blocks)*64
	return p
}

// Test_PRNG_ReadPastCipherLimit is a regression test for a panic ("chacha20: counter overflow")
// that occurred once a single cipher had produced 256 GiB. Read must switch to a new cipher.
func Test_PRNG_ReadPastCipherLimit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(cfg *Config)
	}{
		{"Default", func(*Config) {}},
		{"ZeroBuffer", func(cfg *Config) { cfg.UseZeroBuffer = true }},
		{"RotationThresholdAboveLimit", func(cfg *Config) {
			cfg.EnableKeyRotation = true
			cfg.MaxBytesPerKey = 1 << 40
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			is := assert.New(t)

			cfg := DefaultConfig()
			tc.setup(&cfg)

			p := nearlyExhausted(t, &cfg, 2)
			old := p.cipher

			// Use the cipher up to its very last byte, in reads that are not block-aligned.
			for _, size := range []int{1, 100, 27} {
				n, err := p.Read(make([]byte, size))
				is.NoError(err)
				is.Equal(size, n)
			}
			is.Same(old, p.cipher, "the cipher should be used up to its limit")

			// The next byte needs a new cipher.
			buf := make([]byte, 1024)
			n, err := p.Read(buf)
			is.NoError(err)
			is.Equal(len(buf), n)
			is.NotEqual(make([]byte, len(buf)), buf, "output should not be all zeros")
			is.NotSame(old, p.cipher, "Read should install a new cipher")
			is.True(*old == chacha20.Cipher{}, "Read should wipe the old cipher")
			is.Equal(uint64(len(buf)), p.usage, "usage should restart with the new key")
		})
	}
}

// Test_PRNG_ReadAcrossCipherLimit verifies a single read that is larger than what the cipher has left.
func Test_PRNG_ReadAcrossCipherLimit(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	cfg := DefaultConfig()
	p := nearlyExhausted(t, &cfg, 1)
	old := p.cipher

	n, err := p.Read(make([]byte, 65))
	is.NoError(err)
	is.Equal(65, n)
	is.NotSame(old, p.cipher)
	is.Equal(uint64(65), p.usage)
}

// Test_PRNG_CipherLimitDuringRekey verifies that reaching the limit while a background rekey is in
// progress does not disturb that rekey.
func Test_PRNG_CipherLimitDuringRekey(t *testing.T) {
	t.Parallel()
	is := assert.New(t)

	cfg := DefaultConfig()
	cfg.EnableKeyRotation = true
	p := nearlyExhausted(t, &cfg, 1)
	p.rekeying.Store(1) // a background rekey is running

	_, err := p.Read(make([]byte, 128))
	is.NoError(err)
	is.Equal(uint32(1), p.rekeying.Load(), "the background rekey still owns the flag")

	// The background rekey finishes, and the next Read installs its cipher.
	stream, err := newCipher()
	is.NoError(err)
	p.next.Store(stream)
	_, err = p.Read(make([]byte, 32))
	is.NoError(err)
	is.Same(stream, p.cipher)
	is.Equal(uint32(0), p.rekeying.Load())
}

// failingReader is an entropy source that always fails.
type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

// Test_PRNG_CipherLimit_EntropyFailure verifies that Read returns an error, rather than panicking,
// if a new cipher cannot be created, and that it recovers afterwards.
//
// It replaces the global rand.Reader, which background rekeys started by other tests may be
// reading, so it runs itself again in a separate process.
func Test_PRNG_CipherLimit_EntropyFailure(t *testing.T) {
	is := assert.New(t)

	const childEnv = "PRNG_TEST_ENTROPY_FAILURE"
	if os.Getenv(childEnv) == "" {
		t.Parallel()
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		out, err := cmd.CombinedOutput()
		is.NoError(err, "child process failed:\n%s", out)
		is.Contains(string(out), "--- PASS: "+t.Name(), "child process should run the test")
		return
	}

	cfg := DefaultConfig()
	p := nearlyExhausted(t, &cfg, 1)

	errEntropy := errors.New("entropy unavailable")
	source := rand.Reader
	t.Cleanup(func() { rand.Reader = source })
	rand.Reader = failingReader{errEntropy}

	n, err := p.Read(make([]byte, 128))
	is.ErrorIs(err, errEntropy)
	is.Zero(n)

	rand.Reader = source
	n, err = p.Read(make([]byte, 128))
	is.NoError(err, "Read should recover once entropy is available")
	is.Equal(128, n)
}
