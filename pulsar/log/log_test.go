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

package log

import (
	"io"
	"log/slog"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

// customLoggerWithDebugEnabled implements Logger and coincidentally defines a
// DebugEnabled() bool method returning false. DebugEnabled must ignore it so
// custom loggers keep receiving Debug calls as before.
type customLoggerWithDebugEnabled struct{}

func (c customLoggerWithDebugEnabled) SubLogger(_ Fields) Logger               { return c }
func (c customLoggerWithDebugEnabled) WithFields(_ Fields) Entry               { return nopEntry{} }
func (c customLoggerWithDebugEnabled) WithField(_ string, _ interface{}) Entry { return nopEntry{} }
func (c customLoggerWithDebugEnabled) WithError(_ error) Entry                 { return nopEntry{} }
func (c customLoggerWithDebugEnabled) Debug(_ ...interface{})                  {}
func (c customLoggerWithDebugEnabled) Info(_ ...interface{})                   {}
func (c customLoggerWithDebugEnabled) Warn(_ ...interface{})                   {}
func (c customLoggerWithDebugEnabled) Error(_ ...interface{})                  {}
func (c customLoggerWithDebugEnabled) Debugf(_ string, _ ...interface{})       {}
func (c customLoggerWithDebugEnabled) Infof(_ string, _ ...interface{})        {}
func (c customLoggerWithDebugEnabled) Warnf(_ string, _ ...interface{})        {}
func (c customLoggerWithDebugEnabled) Errorf(_ string, _ ...interface{})       {}
func (c customLoggerWithDebugEnabled) DebugEnabled() bool                      { return false }

func TestDebugEnabled(t *testing.T) {
	t.Run("nop", func(t *testing.T) {
		l := DefaultNopLogger()
		assert.False(t, DebugEnabled(l))
		assert.False(t, DebugEnabled(l.SubLogger(Fields{"k": "v"})))
	})

	t.Run("logrus", func(t *testing.T) {
		lr := logrus.New()
		lr.SetOutput(io.Discard)
		lr.SetLevel(logrus.InfoLevel)
		l := NewLoggerWithLogrus(lr)
		sub := l.SubLogger(Fields{"k": "v"})

		assert.False(t, DebugEnabled(l))
		assert.False(t, DebugEnabled(sub))

		lr.SetLevel(logrus.DebugLevel)
		assert.True(t, DebugEnabled(l))
		assert.True(t, DebugEnabled(sub))
	})

	t.Run("slog", func(t *testing.T) {
		level := new(slog.LevelVar)
		level.Set(slog.LevelInfo)
		sl := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: level}))
		l := NewLoggerWithSlog(sl)
		sub := l.SubLogger(Fields{"k": "v"})

		assert.False(t, DebugEnabled(l))
		assert.False(t, DebugEnabled(sub))

		level.Set(slog.LevelDebug)
		assert.True(t, DebugEnabled(l))
		assert.True(t, DebugEnabled(sub))
	})

	t.Run("custom logger ignores DebugEnabled method", func(t *testing.T) {
		assert.True(t, DebugEnabled(customLoggerWithDebugEnabled{}))
	})

	t.Run("nil", func(t *testing.T) {
		assert.True(t, DebugEnabled(nil))
	})
}
