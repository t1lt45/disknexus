package report

import (
	"strings"
	"testing"
	"time"
)

func TestSize(t *testing.T) {
	gb := float64(1 << 30)
	cases := map[int64]string{
		0:                "0 B",
		1023:             "1.023 B",
		1536:             "1,5 KB",
		1<<30 - 1:        "1,0 GB", // não pode virar "1024,0 MB"
		int64(85.2 * gb): "85,2 GB",
		3 << 40:          "3,0 TB",
	}
	for in, want := range cases {
		if got := Size(in); got != want {
			t.Errorf("Size(%d) = %q, esperava %q", in, got, want)
		}
	}
}

func TestCountPercentDuration(t *testing.T) {
	if got := Count(1234567); got != "1.234.567" {
		t.Errorf("Count = %q", got)
	}
	if got := Count(-1234); got != "-1.234" {
		t.Errorf("Count negativo = %q", got)
	}
	for p, want := range map[float64]string{0: "0%", 0.4: "<1%", 29.4: "29%", 100: "100%"} {
		if got := Percent(p); got != want {
			t.Errorf("Percent(%v) = %q, esperava %q", p, got, want)
		}
	}
	for d, want := range map[time.Duration]string{800 * time.Millisecond: "0,8s", 47 * time.Second: "47s", 125 * time.Second: "2min 05s"} {
		if got := Duration(d); got != want {
			t.Errorf("Duration(%v) = %q, esperava %q", d, got, want)
		}
	}
}

func TestWrapKeepsWordsAndWidth(t *testing.T) {
	text := "Configurações → Sistema → Armazenamento → Arquivos temporários: marque a opção"
	lines := wrap(text, 30)
	if strings.Join(lines, " ") != text {
		t.Errorf("wrap perdeu ou mudou palavras: %q", lines)
	}
	for _, l := range lines {
		if width(l) > 30 {
			t.Errorf("linha com %d caracteres: %q", width(l), l)
		}
	}
}

// Nomes de arquivos são escolhidos por qualquer pessoa: um nome com sequência
// ANSI ou com inversão de texto não pode chegar cru ao terminal.
func TestSafeNeutralizesTerminalTricks(t *testing.T) {
	if got := safe("ok\x1b[2Jtxt.exe\u202Efdp.exe\x00"); got != "ok?[2Jtxt.exe?fdp.exe?" {
		t.Errorf("safe = %q", got)
	}
	if got := safe("Configurações · Vídeos"); got != "Configurações · Vídeos" {
		t.Errorf("safe alterou texto comum: %q", got)
	}
}

func TestMarkdownCellEscaping(t *testing.T) {
	if got := cell("a|b\n<c>"); got != `a\|b &lt;c>` {
		t.Errorf("cell = %q", got)
	}
	if got := code("C:\\x|y"); got != "`C:\\x\\|y`" {
		t.Errorf("code = %q", got)
	}
}
