//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package logger

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

const (
	ansiReset      = "\x1b[0m"
	ansiBold       = "\x1b[1m"
	ansiGray       = "\x1b[90m"
	ansiCyan       = "\x1b[36m"
	ansiBrightCyan = "\x1b[1;96m"
	ansiGreen      = "\x1b[1;92m"
	ansiMagenta    = "\x1b[95m"
	ansiYellow     = "\x1b[1;93m"
	ansiRedBold    = "\x1b[1;91m"
	ansiWhite      = "\x1b[97m"
)

var (
	mu      sync.Mutex
	current = LevelInfo
	out     = os.Stdout
)

func init() {
	enableConsoleANSI()
}

func ParseLevel(v string) (Level, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "debug":
		return LevelDebug, true
	case "info":
		return LevelInfo, true
	case "warn", "warning":
		return LevelWarn, true
	case "error":
		return LevelError, true
	}

	return LevelInfo, false
}

func SetLevel(l Level) {
	mu.Lock()
	current = l
	mu.Unlock()
}

func GetLevel() Level {
	mu.Lock()
	defer mu.Unlock()

	return current
}

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "INFO"
	}
}

func (l Level) colors() (tagColor, msgColor string) {
	switch l {
	case LevelDebug:
		return ansiMagenta, ansiGray
	case LevelWarn:
		return ansiYellow, ansiYellow
	case LevelError:
		return ansiRedBold, ansiRedBold
	default:
		return ansiBrightCyan, ansiWhite
	}
}

func Banner() {
	logo := []string{
		ansiBrightCyan + `   _____            _             _____                      ` + ansiReset,
		ansiBrightCyan + `  / ____|          | |           / ____|                     ` + ansiReset,
		ansiCyan + ` | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___   ` + ansiReset,
		ansiCyan + ` | |    / _ \| '_ \| __| '__/ _ \ |    / _' | '__| '__/ _ \  ` + ansiReset,
		ansiBrightCyan + ` | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |` + ansiReset,
		ansiBrightCyan + `  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/ ` + ansiReset,
		ansiGray + `  ============================================================` + ansiReset,
		ansiGreen + `   ControCarro` + ansiWhite + `  |  ` + ansiYellow + `MCPE 1.1.0 - 1.1.7 (Protocol 113)` + ansiReset,
		ansiGray + `  ============================================================` + ansiReset,
	}
	mu.Lock()
	_, _ = out.WriteString("\n" + strings.Join(logo, "\n") + "\n\n")
	mu.Unlock()
}

func MinecraftToANSI(v string) string {
	if !strings.ContainsRune(v, '§') {
		return v
	}
	var b strings.Builder
	runes := []rune(v)
	for i := 0; i < len(runes); i++ {
		if runes[i] == '§' && i+1 < len(runes) {
			i++
			switch runes[i] {
			case '0':
				b.WriteString("\x1b[30m")
			case '1':
				b.WriteString("\x1b[34m")
			case '2':
				b.WriteString("\x1b[32m")
			case '3':
				b.WriteString("\x1b[36m")
			case '4':
				b.WriteString("\x1b[31m")
			case '5':
				b.WriteString("\x1b[35m")
			case '6':
				b.WriteString("\x1b[33m")
			case '7':
				b.WriteString("\x1b[37m")
			case '8':
				b.WriteString("\x1b[90m")
			case '9':
				b.WriteString("\x1b[94m")
			case 'a', 'A':
				b.WriteString("\x1b[92m")
			case 'b', 'B':
				b.WriteString("\x1b[96m")
			case 'c', 'C':
				b.WriteString("\x1b[91m")
			case 'd', 'D':
				b.WriteString("\x1b[95m")
			case 'e', 'E':
				b.WriteString("\x1b[93m")
			case 'f', 'F':
				b.WriteString("\x1b[97m")
			case 'l', 'L':
				b.WriteString(ansiBold)
			case 'r', 'R':
				b.WriteString(ansiReset)
			}
			continue
		}
		b.WriteRune(runes[i])
	}
	b.WriteString(ansiReset)
	return b.String()
}

func write(l Level, format string, args ...interface{}) {
	mu.Lock()
	enabled := l >= current
	mu.Unlock()

	if !enabled {
		return
	}

	message := format
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	}
	if strings.ContainsRune(message, '§') {
		message = MinecraftToANSI(message)
	}

	tagColor, msgColor := l.colors()
	line := fmt.Sprintf("%s[%s]%s %s[Server/%s]:%s %s%s%s\n",
		ansiCyan, time.Now().Format("15:04:05"), ansiReset,
		tagColor, l, ansiReset,
		msgColor, message, ansiReset,
	)

	mu.Lock()
	_, _ = out.WriteString(line)
	mu.Unlock()
}

func Debug(format string, args ...interface{}) { write(LevelDebug, format, args...) }

func Info(format string, args ...interface{}) { write(LevelInfo, format, args...) }

func Warn(format string, args ...interface{}) { write(LevelWarn, format, args...) }

func Error(format string, args ...interface{}) { write(LevelError, format, args...) }

func Plain(format string, args ...interface{}) {
	message := format
	if len(args) > 0 {
		message = fmt.Sprintf(format, args...)
	}
	if strings.ContainsRune(message, '§') {
		message = MinecraftToANSI(message)
	}

	mu.Lock()
	_, _ = out.WriteString(message + "\n")
	mu.Unlock()
}
