package jsonc

import "testing"

func TestRoundTrip(t *testing.T) {
	in := `{
  // comment with "quotes" and /* */
  "b": 1.50, "a": [true, null, "x // not a comment", "y /* nor this */",],
  /* block
     comment */ "url": "https://a/b?c=1&d=<e>", "esc": "q\"uote\\",
  "empty": {}, "none": [],
}`
	v, err := Parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
    "b": 1.50,
    "a":
    [
        true,
        null,
        "x // not a comment",
        "y /* nor this */"
    ],
    "url": "https://a/b?c=1&d=<e>",
    "esc": "q\"uote\\",
    "empty": {},
    "none": []
}
`
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
