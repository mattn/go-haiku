package haiku

import (
	"bufio"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ikawaha/kagome-dict/uni"
)

func testMatch(t *testing.T, filename string, rules []int, judge bool) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	opts := &Opt{
		Dict:  uni.Dict(),
		Debug: testing.Verbose(),
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		text := scanner.Text()
		if strings.HasPrefix(text, "#") {
			continue
		}
		t.Logf("%s (%v:%v)", text, filename, judge)
		if MatchWithOpt(text, rules, opts) != judge {
			t.Fatalf("%q for %q must be %v", text, filename, rules)
		}
	}
}

func TestHaiku(t *testing.T) {
	testMatch(t, "testdata/haiku.good", []int{5, 7, 5}, true)
	testMatch(t, "testdata/haiku.bad", []int{5, 7, 5}, false)
	testMatch(t, "testdata/tanka.good", []int{5, 7, 5, 7, 7}, true)
	testMatch(t, "testdata/tanka.bad", []int{5, 7, 5, 7, 7}, false)
}

func TestFindKatakanaTerminates(t *testing.T) {
	opts := &Opt{Dict: uni.Dict()}
	for _, text := range []string{
		"テスト",
		"テストです",
		"カレーライスを食べる",
		"古池やテスト飛び込むテストの音",
	} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			if _, err := FindWithOpt(text, []int{5, 7, 5}, opts); err != nil {
				t.Error(err)
			}
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("FindWithOpt(%q) did not return", text)
		}
	}
}

// 並立助詞 connects the word before it: 章太郎|と英子の is not a phrase break.
// UniDic calls it 格助詞, so the rule is tested by itself.
func TestParticleLeading(t *testing.T) {
	for _, kind := range []string{"並立助詞", "格助詞", "係助詞", "接続助詞", "連体化"} {
		if isWord(nil, []string{"助詞", kind}) {
			t.Errorf("%s must not lead a phrase", kind)
		}
	}
}
