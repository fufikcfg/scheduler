package logger

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap/zapcore"
)

type standardCore struct {
	zapcore.LevelEnabler
	out    zapcore.WriteSyncer
	fields []zapcore.Field
}

func newStandardCore(enab zapcore.LevelEnabler, out zapcore.WriteSyncer) zapcore.Core {
	return &standardCore{
		LevelEnabler: enab,
		out:          out,
	}
}

func (c *standardCore) With(fields []zapcore.Field) zapcore.Core {
	clone := *c
	clone.fields = append(append([]zapcore.Field{}, c.fields...), fields...)
	return &clone
}

func (c *standardCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *standardCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	line := formatEntry(ent, append(c.fields, fields...))
	_, err := c.out.Write([]byte(line))
	return err
}

func (c *standardCore) Sync() error {
	return c.out.Sync()
}

func formatEntry(ent zapcore.Entry, fields []zapcore.Field) string {
	var b strings.Builder
	b.Grow(128 + len(ent.Message))

	b.WriteByte('[')
	b.WriteString(ent.Time.Format("2006/01/02 15:04:05"))
	b.WriteString("][")
	b.WriteString(levelName(ent.Level))
	b.WriteString("]: message = ")
	b.WriteString(sanitize(ent.Message))

	for _, field := range fields {
		b.WriteString(" | ")
		b.WriteString(field.Key)
		b.WriteString(" = ")
		b.WriteString(fieldValue(field))
	}

	if ent.Stack != "" {
		b.WriteString(" | stack = ")
		b.WriteString(sanitize(ent.Stack))
	}

	// Перевод строки зависит от ОС: CRLF нужен только Windows-консоли
	// (там один LF сдвигает курсор вниз без возврата в колонку 0),
	// на Unix CR в файле мешает grep/tail.
	b.WriteString(lineEnding)
	return b.String()
}

// lineEnding — CRLF на Windows, LF на остальных ОС.
var lineEnding = "\n"

func init() {
	if runtime.GOOS == "windows" {
		lineEnding = "\r\n"
	}
}

const CriticalLevel = zapcore.Level(6)

func levelName(level zapcore.Level) string {
	switch level {
	case zapcore.DebugLevel:
		return "Debug"
	case zapcore.InfoLevel:
		return "Info"
	case zapcore.WarnLevel:
		return "Warning"
	case zapcore.ErrorLevel:
		return "Error"
	default:
		if level > zapcore.ErrorLevel {
			return "Critical"
		}
		return "Info"
	}
}

func fieldValue(field zapcore.Field) string {
	switch field.Type {
	case zapcore.StringType:
		return sanitize(field.String)
	case zapcore.BoolType:
		if field.Integer == 1 {
			return "true"
		}
		return "false"
	case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type:
		return strconv.FormatInt(field.Integer, 10)
	case zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type:
		return strconv.FormatUint(uint64(field.Integer), 10)
	case zapcore.Float64Type:
		return strconv.FormatFloat(math.Float64frombits(uint64(field.Integer)), 'f', -1, 64)
	case zapcore.Float32Type:
		return strconv.FormatFloat(float64(math.Float32frombits(uint32(field.Integer))), 'f', -1, 32)
	case zapcore.DurationType:
		return time.Duration(field.Integer).String()
	case zapcore.TimeType:
		t := time.Unix(0, field.Integer)
		if loc, ok := field.Interface.(*time.Location); ok && loc != nil {
			t = t.In(loc)
		}
		return t.Format("2006/01/02 15:04:05")
	case zapcore.ErrorType:
		if err, ok := field.Interface.(error); ok && err != nil {
			return sanitize(err.Error())
		}
		return ""
	case zapcore.StringerType:
		if s, ok := field.Interface.(fmt.Stringer); ok {
			return sanitize(s.String())
		}
		return sanitize(fmt.Sprint(field.Interface))
	case zapcore.ByteStringType:
		return sanitize(string(field.Interface.([]byte)))
	default:
		if field.Interface != nil {
			return sanitize(fmt.Sprint(field.Interface))
		}
		if field.String != "" {
			return sanitize(field.String)
		}
		return strconv.FormatInt(field.Integer, 10)
	}
}

func sanitize(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, r := range value {
		switch {
		case r == '\n' || r == '\r' || r == '\t':
			b.WriteByte(' ')
		case r < 0x20 || r == 0x7f:
			// drop other control chars (BEL, BS, ESC, …)
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
