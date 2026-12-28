package haiku

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/ikawaha/kagome-dict/dict"
	"github.com/ikawaha/kagome/v2/tokenizer"
)

var (
	reWord       = regexp.MustCompile(`^[ァ-ヾ]+$`)
	reIgnoreText = regexp.MustCompile(`[\[\]「」『』、。？！]`)
	reIgnoreChar = regexp.MustCompile(`[ァィゥェォャュョ]`)
	reKana       = regexp.MustCompile(`^[ァ-タダ-ヶ]+$`)
	// Emoji, brackets and other symbols which most dictionaries have no reading for
	reSymbols    = regexp.MustCompile(`^[\p{So}\x{FE0F}\x{200D}\x{1F3FB}-\x{1F3FF}〜～（）()]+$`)
	reDigitComma = regexp.MustCompile(`([0-9０-９])[,，]([0-9０-９]{3})`)
	reDigits     = regexp.MustCompile(`^[0-9０-９]+$`)
	reAcronym    = regexp.MustCompile(`^(?:[A-Z]{1,4}|[Ａ-Ｚ]{1,4})$`)
	reHiragana   = regexp.MustCompile(`^[ぁ-ゖー]+$`)

	globalDict *dict.Dict
)

type Opt struct {
	Dict        *dict.Dict
	UserDict    *dict.UserDict
	Debug       bool
	DebugWriter io.Writer
}

func UseDict(d *dict.Dict) {
	globalDict = d
}

func dictIdx(d *dict.Dict, typ string) int {
	if ii, ok := d.ContentsMeta[typ]; ok {
		return int(ii)
	}
	return -1
}

func contains(c []string, s string) bool {
	for _, cc := range c {
		if cc == s {
			return true
		}
	}
	return false
}

func isEnd(d *dict.Dict, c []string) bool {
	if len(c) < 2 {
		return true
	}
	idx := dictIdx(d, dict.PronunciationIndex)
	if c[0] == "接頭辞" {
		if idx >= 0 && contains(c, "御") {
			return false
		}
		return true
	}
	if c[0] == "接頭詞" {
		return false
	}
	if c[1] == "非自立" {
		if c[0] == "名詞" {
			return true
		}
		if c[0] == "動詞" {
			return true
		}
		if idx >= 0 && c[idx] == "ノ" {
			return true
		}
		return false
	}
	idx = dictIdx(d, dict.InflectionalForm)
	if idx >= 0 && idx < len(c) {
		if c[idx] == "未然形" {
			return false
		}
		//if strings.HasPrefix(c[idx], "連用") {
		//	return false
		//}
	}
	return true
}

func isIgnore(d *dict.Dict, c []string) bool {
	return len(c) > 1 && (c[0] == "空白" || c[0] == "補助記号" || (c[0] == "記号" && c[1] == "空白"))
}

// isWord return true when the kind of the word is possible to be leading of
// sentence.
func isWord(d *dict.Dict, c []string) bool {
	if len(c) < 2 {
		return false
	}
	if c[0] != "名詞" && c[1] == "非自立" {
		return false
	}
	for _, f := range []string{"名詞", "形容詞", "形容動詞", "副詞", "連体詞", "接続詞", "感動詞", "接頭詞", "フィラー"} {
		if f == c[0] && c[1] != "接尾" {
			return true
		}
	}
	if c[0] == "接頭辞" || (c[0] == "接続詞" && c[1] == "名詞接続") {
		return false
	}
	if c[0] == "形状詞" && c[1] != "助動詞語幹" {
		return true
	}
	if c[0] == "代名詞" {
		return true
	}
	if c[0] == "記号" && c[1] == "一般" {
		return true
	}
	if c[0] == "助詞" && c[1] != "副助詞" && c[1] != "準体助詞" && c[1] != "終助詞" && c[1] != "係助詞" && c[1] != "格助詞" && c[1] != "接続助詞" && c[1] != "並立助詞" && c[1] != "連体化" && c[1] != "副助詞／並立助詞／終助詞" {
		return true
	}
	if c[0] == "動詞" && c[1] != "接尾" && c[1] != "非自立" {
		return true
	}
	if c[0] == "カスタム人名" || c[0] == "カスタム名詞" {
		return true
	}
	return false
}

// countChars return count of characters with ignoring japanese small letters.
func countChars(s string) int {
	return len([]rune(reIgnoreChar.ReplaceAllString(s, "")))
}

// Match return true when text matches with rule(s).
func Match(text string, rule []int) bool {
	return MatchWithOpt(text, rule, &Opt{})
}

// MatchWithOpt return true when text matches with rule(s).
func MatchWithOpt(text string, rule []int, opt *Opt) bool {
	if len(rule) == 0 {
		return false
	}
	d := opt.Dict
	if d == nil {
		d = globalDict
	}
	if d == nil {
		panic("dict is nil")
	}
	opts := []tokenizer.Option{tokenizer.OmitBosEos()}
	if opt.UserDict != nil {
		opts = append(opts, tokenizer.UserDict(opt.UserDict))
	}
	t, err := tokenizer.New(d, opts...)
	if err != nil {
		return false
	}
	tokens := tokenize(t, d, text)
	pos := 0
	r := make([]int, len(rule))
	copy(r, rule)

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		c := tok.Features
		y := reading(d, tok)
		if opt.Debug {
			if opt.DebugWriter != nil {
				fmt.Fprintln(opt.DebugWriter, c, y)
			} else {
				fmt.Fprintln(os.Stderr, c, y)
			}
		}
		if !reWord.MatchString(y) {
			if y == "、" {
				continue
			}
			return false
		}
		if pos >= len(rule) || (r[pos] == rule[pos] && !isWord(d, c)) {
			return false
		}
		n := countChars(y)
		r[pos] -= n
		if r[pos] == 0 {
			if !isEnd(d, c) {
				return false
			}
			pos++
			if pos == len(r) && i == len(tokens)-1 {
				return true
			}
		}
	}
	return false
}

func FindWithOpt(text string, rule []int, opt *Opt) ([]string, error) {
	if len(rule) == 0 {
		return nil, nil
	}
	d := opt.Dict
	if d == nil {
		d = globalDict
	}
	if d == nil {
		panic("dict is nil")
	}
	opts := []tokenizer.Option{tokenizer.OmitBosEos()}
	if opt.UserDict != nil {
		opts = append(opts, tokenizer.UserDict(opt.UserDict))
	}
	t, err := tokenizer.New(d, opts...)
	if err != nil {
		return nil, err
	}
	tokens := tokenize(t, d, text)
	pos := 0
	r := make([]int, len(rule))
	copy(r, rule)
	sentence := ""
	start := 0
	ambigous := 0

	for i := 0; i < len(tokens); i++ {
		if reKana.MatchString(tokens[i].Surface) {
			surface := tokens[i].Surface
			var j int
			for j = i + 1; j < len(tokens); j++ {
				if reKana.MatchString(tokens[j].Surface) {
					surface += tokens[j].Surface
				} else {
					break
				}
			}
			tokens[i].Surface = surface
			// The inner loop has consumed every consecutive katakana token,
			// so drop tokens[i+1:j] and move on to the next index.
			tokens = append(tokens[:i+1], tokens[j:]...)
		}
	}

	ret := []string{}
	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		c := tok.Features
		if len(c) < 7 && !tok.number {
			continue
		}
		y := reading(d, tok)
		if !reWord.MatchString(y) {
			if y == "、" {
				continue
			}
			pos = 0
			ambigous = 0
			sentence = ""
			copy(r, rule)
			continue
		}
		if pos >= len(rule) || (r[pos] == rule[pos] && !isWord(d, c)) {
			pos = 0
			ambigous = 0
			sentence = ""
			copy(r, rule)
			continue
		}
		ambigous += strings.Count(y, "ッ") + strings.Count(y, "ー")
		n := countChars(y)
		r[pos] -= n
		sentence += tok.Surface
		if r[pos] >= 0 && (r[pos] == 0 || r[pos]+ambigous == 0) {
			pos++
			if pos == len(r) {
				if isEnd(d, c) {
					ret = append(ret, sentence)
					start = i + 1
				}
				pos = 0
				ambigous = 0
				sentence = ""
				copy(r, rule)
				continue
			}
			sentence += " "
		} else if r[pos] < 0 {
			i = start + 1
			start++
			pos = 0
			ambigous = 0
			sentence = ""
			copy(r, rule)
		}
	}
	return ret, nil
}

// Find returns sentences that text matches with rule(s).
func Find(text string, rule []int) []string {
	res, _ := FindWithOpt(text, rule, &Opt{})
	return res
}
