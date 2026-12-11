package font

import (
	"math"
	"testing"
)

func TestLatinTypefaceMetricsFallbackAndRestore(t *testing.T) {
	f, err := Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	originalWidth, _ := f.Measure("Wi武士")
	chinese, _ := f.Measure("武士")
	for _, name := range []string{"sourceserif4", "atkinsonhyperlegiblenext", "ibmplexmono"} {
		face, err := Load("../../internal/game/englishfont", name)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.SetLatinTypeface(face, 64, 76, 10); err != nil {
			t.Fatal(err)
		}
		w, _ := f.LatinAdvance('W', 32)
		i, _ := f.LatinAdvance('i', 32)
		if name == "ibmplexmono" && w != i || name != "ibmplexmono" && w <= i {
			t.Fatal(name, w, i)
		}
		if measured, _ := f.Measure("Wi"); measured != int(math.Ceil(w/2)+math.Ceil(i/2)) {
			t.Fatal("量測未沿用字距")
		}
		if measured, _ := f.Measure("武士"); measured != chinese {
			t.Fatal("中文量測改變")
		}
		if _, ok := f.LatinAdvance('\u2603', 32); ok || !f.HasRune('武') {
			t.Fatal("缺字未沿原字模")
		}
		if err := face.SetLatinTypeface(f, 16, 7, 0); err == nil {
			t.Fatal("循環引用未拒絕")
		}
	}
	if err := f.SetLatinTypeface(nil, 0, 0, 0); err != nil {
		t.Fatal(err)
	}
	if w, _ := f.Measure("Wi武士"); w != originalWidth {
		t.Fatal("未恢復預設字距")
	}
}

func TestAlternativesPreserveMetricsASCIIAndFallback(t *testing.T) {
	f, err := Load("../../assets/ui-font", "zh-hant-16")
	if err != nil {
		t.Fatal(err)
	}
	normal, err := Load("../../internal/game/roundedfont", "rounded-16")
	if err != nil {
		t.Fatal(err)
	}
	large, err := Load("../../internal/game/roundedfont", "rounded-32")
	if err != nil {
		t.Fatal(err)
	}
	text := "生命值 金幣 9000，攻擊上段。"
	w, h := f.Measure(text)
	original, _ := f.glyphForDraw('金')
	ascii, _ := f.glyphForDraw('9')
	fallback, _ := f.glyphForDraw('\u575f') // 粉圓2.1缺此字；原字表保留。
	if err := f.SetAlternatives(normal, large); err != nil {
		t.Fatal(err)
	}
	if actualW, actualH := f.Measure(text); actualW != w || actualH != h {
		t.Fatal("字距或行高改變")
	}
	if alt, ok := f.glyphForDraw('金'); !ok || alt == original {
		t.Fatal("中文字未替換")
	}
	if same, _ := f.glyphForDraw('9'); same != ascii {
		t.Fatal("英數字被替換")
	}
	if same, _ := f.glyphForDraw('\u575f'); same != fallback {
		t.Fatal("粉圓缺字未沿原字模")
	}
	bad := *large
	bad.mapped = make(map[rune]glyphEntry)
	for ch, glyph := range large.mapped {
		bad.mapped[ch] = glyph
	}
	glyph := bad.mapped['金']
	glyph.Advance++
	bad.mapped['金'] = glyph
	if err := f.SetAlternatives(normal, &bad); err == nil {
		t.Fatal("錯字距未拒絕")
	}
	if f.alternativeLarge != large {
		t.Fatal("失敗後破壞目前字型")
	}
	if err := f.SetAlternatives(nil, nil); err != nil {
		t.Fatal(err)
	}
	if restored, _ := f.glyphForDraw('金'); restored != original {
		t.Fatal("未恢復原字模")
	}
}
