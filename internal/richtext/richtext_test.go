package richtext

import "testing"

func TestClean(t *testing.T) {
	cases := []struct {
		name, in, want string
		chars          int
	}{
		{"empty", "  ", "", 0},
		{"empty editor", "<p></p>", "", 0},
		{"trailing empty paragraphs dropped", "<p>a</p><p></p><p><br></p>", "<p>a</p>", 1},
		{"editor html kept",
			`<h2>วิธีเล่น</h2><p><strong>กด</strong> <em>A</em> <u>ขีด</u></p><ul><li><p>หนึ่ง</p></li></ul><ol><li>สอง</li></ol>`,
			`<h2>วิธีเล่น</h2><p><strong>กด</strong> <em>A</em> <u>ขีด</u></p><ul><li><p>หนึ่ง</p></li></ul><ol><li>สอง</li></ol>`, 24},
		{"scripts, attributes and links removed",
			`<p onclick="x()">hi <a href="javascript:alert(1)">link</a><img src=x onerror=alert(1)><script>alert(2)</script></p><iframe src="//evil"></iframe>`,
			`<p>hi link</p>`, 7},
		{"plain text becomes paragraphs", "หนึ่ง\nบรรทัดสอง\n\n\nสอง", "<p>หนึ่ง<br>บรรทัดสอง</p><p>สอง</p>", 17},
		{"plain text with tag-like words is escaped", "<3 ราคา a<b และ c>d & <script>x</script>",
			"<p>&lt;3 ราคา a&lt;b และ c&gt;d &amp; &lt;script&gt;x&lt;/script&gt;</p>", 40},
		{"old block format", `{"v":1,"blocks":[{"children":[{"text":"บล็อก"},{"text":"แรก"}]},{"children":[{"text":"สอง"}]}]}`,
			"<p>บล็อกแรก</p><p>สอง</p>", 11},
		{"block-like but not blocks stays text", `{"hello": 1}`, `<p>{&#34;hello&#34;: 1}</p>`, 12},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, n := Clean(c.in)
			if got != c.want {
				t.Fatalf("Clean(%q)\n got %q\nwant %q", c.in, got, c.want)
			}
			if n != c.chars {
				t.Fatalf("chars = %d, want %d", n, c.chars)
			}
		})
	}
}

func TestCleanIsIdempotent(t *testing.T) {
	for _, in := range []string{"plain\n\ntext <3", `<h2>A</h2><p><em>b</em></p>`, `{"v":1,"blocks":[{"children":[{"text":"x"}]}]}`} {
		once, _ := Clean(in)
		twice, _ := Clean(once)
		if once != twice {
			t.Fatalf("not idempotent for %q: %q then %q", in, once, twice)
		}
	}
}
