// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package internal

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pb "github.com/apache/pulsar-client-go/pulsar/internal/pulsar_proto"
)

func TestParseRelativeTimeInSeconds(t *testing.T) {
	testSecondStr := "10s"
	timestamp, err := ParseRelativeTimeInSeconds(testSecondStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Second, timestamp)

	testMinuteStr := "10m"
	timestamp, err = ParseRelativeTimeInSeconds(testMinuteStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Minute, timestamp)

	testHourStr := "10h"
	timestamp, err = ParseRelativeTimeInSeconds(testHourStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Hour, timestamp)

	testDaysStr := "10d"
	timestamp, err = ParseRelativeTimeInSeconds(testDaysStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Hour*24, timestamp)

	testWeekStr := "10w"
	timestamp, err = ParseRelativeTimeInSeconds(testWeekStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Hour*24*7, timestamp)

	testYearStr := "10y"
	timestamp, err = ParseRelativeTimeInSeconds(testYearStr)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(10)*time.Hour*24*7*365, timestamp)
}

func TestTimestampMillis(t *testing.T) {
	assert.Equal(t, uint64(0), TimestampMillis(time.Time{}))
	assert.Equal(t, uint64(7), TimestampMillis(time.Unix(0, 7*int64(time.Millisecond))))
}

func TestMarshalToSizedBuffer(t *testing.T) {
	msg1 := &pb.SingleMessageMetadata{
		PartitionKey: proto.String("partition-key"),
		PayloadSize:  proto.Int32(12),
		SequenceId:   proto.Uint64(7),
	}
	want1, err := proto.Marshal(msg1)
	require.NoError(t, err)
	require.Equal(t, proto.Size(msg1), len(want1))

	msg2 := &pb.SingleMessageMetadata{
		PartitionKey: proto.String("second-longer-partition-key"),
		OrderingKey:  []byte("ordering-key"),
		PayloadSize:  proto.Int32(256),
		SequenceId:   proto.Uint64(999),
	}
	want2, err := proto.Marshal(msg2)
	require.NoError(t, err)
	require.Equal(t, proto.Size(msg2), len(want2))

	t.Run("exact size with spare capacity preserves trailing bytes", func(t *testing.T) {
		backing := bytes.Repeat([]byte{0xAA}, len(want1)+16)
		out := backing[:len(want1)]

		require.NoError(t, MarshalToSizedBuffer(msg1, out))
		assert.Equal(t, want1, out)
		assert.Equal(t, bytes.Repeat([]byte{0xAA}, 16), backing[len(want1):])
	})

	t.Run("buffer reuse and growth parity", func(t *testing.T) {
		// Reuse a dirty buffer across different messages and after buffer growth.
		wb := NewBuffer(1)
		for _, tc := range []struct {
			msg  proto.Message
			want []byte
		}{
			{msg1, want1},
			{msg2, want2},
			{msg1, want1},
		} {
			wb.Clear()
			size := uint32(proto.Size(tc.msg))
			wb.ResizeIfNeeded(size)
			dst := wb.WritableSlice()[:size]
			for i := range dst {
				dst[i] = 0xFF
			}
			require.NoError(t, MarshalToSizedBuffer(tc.msg, dst))
			wb.WrittenBytes(size)
			assert.Equal(t, tc.want, wb.ReadableSlice())
		}
	})

	t.Run("empty message into zero-length buffer", func(t *testing.T) {
		empty := &pb.CommandPing{}
		require.Equal(t, 0, proto.Size(empty))
		assert.NoError(t, MarshalToSizedBuffer(empty, nil))
		assert.NoError(t, MarshalToSizedBuffer(empty, []byte{}))
	})

	t.Run("undersized buffer with spare capacity errors without overwriting past len", func(t *testing.T) {
		shortLen := len(want1) - 1
		backing := bytes.Repeat([]byte{0xCC}, len(want1)+8)
		out := backing[:shortLen]

		err := MarshalToSizedBuffer(msg1, out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not match buffer size")
		assert.Equal(t, bytes.Repeat([]byte{0xCC}, len(backing)-shortLen), backing[shortLen:])
	})

	t.Run("oversized buffer returns error", func(t *testing.T) {
		out := bytes.Repeat([]byte{0xDD}, len(want1)+4)
		err := MarshalToSizedBuffer(msg1, out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not match buffer size")
	})

	t.Run("zero-length buffer for non-empty message returns error", func(t *testing.T) {
		err := MarshalToSizedBuffer(msg1, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not match buffer size")
	})
}
