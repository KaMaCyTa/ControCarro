//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package script

import (
	"fmt"
	"strconv"
	"strings"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokIdent
	tokNumber
	tokString

	tokAnd
	tokBreak
	tokDo
	tokElse
	tokElseif
	tokEnd
	tokFalse
	tokFor
	tokFunction
	tokIf
	tokIn
	tokLocal
	tokNil
	tokNot
	tokOr
	tokRepeat
	tokReturn
	tokThen
	tokTrue
	tokUntil
	tokWhile

	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokIntDiv
	tokPercent
	tokCaret
	tokHash
	tokEq
	tokNeq
	tokLe
	tokGe
	tokLt
	tokGt
	tokAssign
	tokLParen
	tokRParen
	tokLBrace
	tokRBrace
	tokLBracket
	tokRBracket
	tokSemi
	tokColon
	tokComma
	tokDot
	tokConcat
	tokDots
)

var keywords = map[string]tokenKind{
	"and":      tokAnd,
	"break":    tokBreak,
	"do":       tokDo,
	"else":     tokElse,
	"elseif":   tokElseif,
	"end":      tokEnd,
	"false":    tokFalse,
	"for":      tokFor,
	"function": tokFunction,
	"if":       tokIf,
	"in":       tokIn,
	"local":    tokLocal,
	"nil":      tokNil,
	"not":      tokNot,
	"or":       tokOr,
	"repeat":   tokRepeat,
	"return":   tokReturn,
	"then":     tokThen,
	"true":     tokTrue,
	"until":    tokUntil,
	"while":    tokWhile,
}

type token struct {
	kind tokenKind
	lit  string
	num  float64
	line int
}

type lexer struct {
	src    string
	name   string
	pos    int
	line   int
	tokens []token
}

func tokenize(name, src string) ([]token, error) {

	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	l := &lexer{src: src, name: name, line: 1}
	if err := l.run(); err != nil {
		return nil, err
	}
	return l.tokens, nil
}

func (l *lexer) peek() byte {
	if l.pos >= len(l.src) {
		return 0
	}
	return l.src[l.pos]
}

func (l *lexer) peekAt(off int) byte {
	i := l.pos + off
	if i < 0 || i >= len(l.src) {
		return 0
	}
	return l.src[i]
}

func (l *lexer) advance() byte {
	if l.pos >= len(l.src) {
		return 0
	}
	c := l.src[l.pos]
	l.pos++
	if c == '\n' {
		l.line++
	}
	return c
}

func (l *lexer) longBracketLevel() int {
	if l.peek() != '[' {
		return -1
	}
	i := l.pos + 1
	eq := 0
	for i < len(l.src) && l.src[i] == '=' {
		eq++
		i++
	}
	if i < len(l.src) && l.src[i] == '[' {
		return eq
	}
	return -1
}

func (l *lexer) readLongString(eq int) (string, error) {
	startLine := l.line

	l.pos += eq + 2

	if l.peek() == '\r' {
		l.advance()
		if l.peek() == '\n' {
			l.advance()
		}
	} else if l.peek() == '\n' {
		l.advance()
	}

	closing := "]" + strings.Repeat("=", eq) + "]"
	var b strings.Builder
	for l.pos < len(l.src) {
		if strings.HasPrefix(l.src[l.pos:], closing) {
			l.pos += len(closing)
			return b.String(), nil
		}
		c := l.advance()
		if c == '\r' {
			if l.peek() == '\n' {
				l.advance()
			}
			b.WriteByte('\n')
		} else {
			b.WriteByte(c)
		}
	}
	return "", fmt.Errorf("%s:%d: unfinished long string/comment", l.name, startLine)
}

func (l *lexer) readQuotedString(quote byte) (string, error) {
	startLine := l.line
	l.advance()
	var b strings.Builder
	for l.pos < len(l.src) {
		c := l.advance()
		if c == quote {
			return b.String(), nil
		}
		if c == '\n' || c == '\r' {
			return "", fmt.Errorf("%s:%d: unfinished string near newline", l.name, startLine)
		}
		if c == '\\' {
			if l.pos >= len(l.src) {
				return "", fmt.Errorf("%s:%d: unfinished escape sequence", l.name, startLine)
			}
			esc := l.advance()
			switch esc {
			case 'a':
				b.WriteByte('\a')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'v':
				b.WriteByte('\v')
			case '\\', '"', '\'':
				b.WriteByte(esc)
			case '\n':
				b.WriteByte('\n')
			case '\r':
				if l.peek() == '\n' {
					l.advance()
				}
				b.WriteByte('\n')
			case 'x':
				if l.pos+2 > len(l.src) {
					return "", fmt.Errorf("%s:%d: invalid \\x escape", l.name, l.line)
				}
				v, err := strconv.ParseUint(l.src[l.pos:l.pos+2], 16, 8)
				if err != nil {
					return "", fmt.Errorf("%s:%d: invalid \\x escape", l.name, l.line)
				}
				l.pos += 2
				b.WriteByte(byte(v))
			default:
				if esc >= '0' && esc <= '9' {
					val := int(esc - '0')
					for k := 0; k < 2 && l.peek() >= '0' && l.peek() <= '9'; k++ {
						val = val*10 + int(l.advance()-'0')
					}
					if val > 255 {
						return "", fmt.Errorf("%s:%d: decimal escape too large", l.name, l.line)
					}
					b.WriteByte(byte(val))
				} else {
					b.WriteByte(esc)
				}
			}
			continue
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("%s:%d: unfinished string", l.name, startLine)
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c >= 0x80
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isHexDigit(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func (l *lexer) readNumber() (token, error) {
	line := l.line
	start := l.pos
	if l.peek() == '0' && (l.peekAt(1) == 'x' || l.peekAt(1) == 'X') {
		l.pos += 2
		for isHexDigit(l.peek()) {
			l.pos++
		}
		raw := l.src[start:l.pos]
		iv, err := strconv.ParseInt(raw[2:], 16, 64)
		if err != nil {
			return token{}, fmt.Errorf("%s:%d: malformed hex number %q", l.name, line, raw)
		}
		return token{kind: tokNumber, lit: raw, num: float64(iv), line: line}, nil
	}

	for isDigit(l.peek()) {
		l.pos++
	}
	if l.peek() == '.' && l.peekAt(1) != '.' {
		l.pos++
		for isDigit(l.peek()) {
			l.pos++
		}
	}
	if l.peek() == 'e' || l.peek() == 'E' {
		l.pos++
		if l.peek() == '+' || l.peek() == '-' {
			l.pos++
		}
		for isDigit(l.peek()) {
			l.pos++
		}
	}
	raw := l.src[start:l.pos]
	fv, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return token{}, fmt.Errorf("%s:%d: malformed number %q", l.name, line, raw)
	}
	return token{kind: tokNumber, lit: raw, num: fv, line: line}, nil
}

func (l *lexer) run() error {
	for l.pos < len(l.src) {
		c := l.peek()
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == '\v' {
			l.advance()
			continue
		}

		if c == '-' && l.peekAt(1) == '-' {
			l.pos += 2
			if eq := l.longBracketLevel(); eq >= 0 {
				if _, err := l.readLongString(eq); err != nil {
					return err
				}
			} else {
				for l.pos < len(l.src) && l.peek() != '\n' {
					l.pos++
				}
			}
			continue
		}

		line := l.line

		if c == '[' {
			if eq := l.longBracketLevel(); eq >= 0 {
				s, err := l.readLongString(eq)
				if err != nil {
					return err
				}
				l.tokens = append(l.tokens, token{kind: tokString, lit: s, line: line})
				continue
			}
		}

		if c == '"' || c == '\'' {
			s, err := l.readQuotedString(c)
			if err != nil {
				return err
			}
			l.tokens = append(l.tokens, token{kind: tokString, lit: s, line: line})
			continue
		}

		if isDigit(c) || (c == '.' && isDigit(l.peekAt(1))) {
			tok, err := l.readNumber()
			if err != nil {
				return err
			}
			l.tokens = append(l.tokens, tok)
			continue
		}

		if isIdentStart(c) {
			start := l.pos
			for isIdentPart(l.peek()) {
				l.pos++
			}
			word := l.src[start:l.pos]
			if kw, ok := keywords[word]; ok {
				l.tokens = append(l.tokens, token{kind: kw, lit: word, line: line})
			} else {
				l.tokens = append(l.tokens, token{kind: tokIdent, lit: word, line: line})
			}
			continue
		}

		switch c {
		case '+':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokPlus, lit: "+", line: line})
		case '-':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokMinus, lit: "-", line: line})
		case '*':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokStar, lit: "*", line: line})
		case '/':
			l.advance()
			if l.peek() == '/' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokIntDiv, lit: "//", line: line})
			} else {
				l.tokens = append(l.tokens, token{kind: tokSlash, lit: "/", line: line})
			}
		case '%':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokPercent, lit: "%", line: line})
		case '^':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokCaret, lit: "^", line: line})
		case '#':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokHash, lit: "#", line: line})
		case '=':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokEq, lit: "==", line: line})
			} else {
				l.tokens = append(l.tokens, token{kind: tokAssign, lit: "=", line: line})
			}
		case '~':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokNeq, lit: "~=", line: line})
			} else {
				return fmt.Errorf("%s:%d: unexpected '~' (did you mean '~='?)", l.name, line)
			}
		case '!':

			l.advance()
			if l.peek() == '=' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokNeq, lit: "~=", line: line})
			} else {
				return fmt.Errorf("%s:%d: unexpected '!' (use 'not' or '~=')", l.name, line)
			}
		case '<':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokLe, lit: "<=", line: line})
			} else {
				l.tokens = append(l.tokens, token{kind: tokLt, lit: "<", line: line})
			}
		case '>':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				l.tokens = append(l.tokens, token{kind: tokGe, lit: ">=", line: line})
			} else {
				l.tokens = append(l.tokens, token{kind: tokGt, lit: ">", line: line})
			}
		case '(':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokLParen, lit: "(", line: line})
		case ')':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokRParen, lit: ")", line: line})
		case '{':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokLBrace, lit: "{", line: line})
		case '}':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokRBrace, lit: "}", line: line})
		case '[':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokLBracket, lit: "[", line: line})
		case ']':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokRBracket, lit: "]", line: line})
		case ';':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokSemi, lit: ";", line: line})
		case ':':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokColon, lit: ":", line: line})
		case ',':
			l.advance()
			l.tokens = append(l.tokens, token{kind: tokComma, lit: ",", line: line})
		case '.':
			l.advance()
			if l.peek() == '.' {
				l.advance()
				if l.peek() == '.' {
					l.advance()
					l.tokens = append(l.tokens, token{kind: tokDots, lit: "...", line: line})
				} else {
					l.tokens = append(l.tokens, token{kind: tokConcat, lit: "..", line: line})
				}
			} else {
				l.tokens = append(l.tokens, token{kind: tokDot, lit: ".", line: line})
			}
		default:
			return fmt.Errorf("%s:%d: unexpected character %q", l.name, line, c)
		}
	}
	l.tokens = append(l.tokens, token{kind: tokEOF, line: l.line})
	return nil
}
