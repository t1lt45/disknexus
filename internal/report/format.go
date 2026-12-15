// Package report escreve o relatório em texto (terminal), Markdown ou JSON.
package report

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// safe troca por "?" caracteres de controle e de direção de texto. Um nome de
// arquivo pode carregar sequências ANSI que mexeriam no terminal ou caracteres
// que invertem o texto exibido; no relatório eles nunca chegam crus.
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '?'
		}
		return r
	}, s)
}

// Size formata bytes em base 1024 com vírgula decimal: "85,2 GB". As unidades
// seguem o Explorador do Windows e o "df -h": 1 GB aqui = 1024³ bytes.
func Size(b int64) string {
	if b < 1024 {
		return Count(b) + " B"
	}
	units := []string{"KB", "MB", "GB", "TB", "PB", "EB"}
	v := float64(b) / 1024
	i := 0
	for v >= 1023.95 && i < len(units)-1 {
		v /= 1024
		i++
	}
	return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1) + " " + units[i]
}

// SizeU é Size para valores sem sinal (espaço do disco).
func SizeU(b uint64) string {
	if b > math.MaxInt64 {
		b = math.MaxInt64
	}
	return Size(int64(b))
}

// Count formata inteiros com ponto de milhar: 1.234.567.
func Count(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Percent formata porcentagens: "29%", e "<1%" para valores pequenos.
func Percent(p float64) string {
	if p > 0 && p < 1 {
		return "<1%"
	}
	return fmt.Sprintf("%d%%", int(math.Round(p)))
}

// Duration formata a duração da varredura: "0,8s", "47s", "2min 05s".
func Duration(d time.Duration) string {
	s := d.Seconds()
	switch {
	case s < 10:
		return strings.Replace(strconv.FormatFloat(s, 'f', 1, 64), ".", ",", 1) + "s"
	case s < 60:
		return fmt.Sprintf("%ds", int(math.Round(s)))
	default:
		t := int(math.Round(s))
		return fmt.Sprintf("%dmin %02ds", t/60, t%60)
	}
}

// width conta caracteres (não bytes), para alinhar textos com acentos.
func width(s string) int { return utf8.RuneCountInString(s) }

// pad completa s com espaços até n caracteres; corta com "…" se passar.
func pad(s string, n int) string {
	w := width(s)
	if w > n {
		r := []rune(s)
		return string(r[:n-1]) + "…"
	}
	return s + strings.Repeat(" ", n-w)
}

// wrap quebra o texto em linhas de até n caracteres, sem cortar palavras.
func wrap(text string, n int) []string {
	var lines []string
	var line strings.Builder
	for _, word := range strings.Fields(text) {
		if line.Len() > 0 && width(line.String())+1+width(word) > n {
			lines = append(lines, line.String())
			line.Reset()
		}
		if line.Len() > 0 {
			line.WriteByte(' ')
		}
		line.WriteString(word)
	}
	if line.Len() > 0 {
		lines = append(lines, line.String())
	}
	return lines
}

func bar(p float64, n int) string {
	return strings.Repeat("█", int(math.Round(p/100*float64(n))))
}
