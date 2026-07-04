package bencode

import "testing"

func TestDictRoundtrip(t *testing.T) {
	input := "d8:announce40:http://tracker.example.com:6969/announce4:infod6:lengthi92063e4:name10:sample.txt12:piece lengthi32768eee"

	parsed, _, err := Unmarshall(input, 0)
	if err != nil {
		t.Fatalf("Unmarshall: %v", err)
	}

	out, err := Marshall(parsed)
	if err != nil {
		t.Fatalf("Marshall: %v", err)
	}

	if out != input {
		t.Errorf("roundtrip mismatch:\n got: %s\nwant: %s", out, input)
	}
}

func TestMarshallSortsKeys(t *testing.T) {
	out, err := Marshall(map[string]interface{}{
		"zebra": 1,
		"apple": 2,
		"mango": 3,
	})
	if err != nil {
		t.Fatalf("Marshall: %v", err)
	}

	want := "d5:applei2e5:mangoi3e5:zebrai1ee"
	if out != want {
		t.Errorf("got %s, want %s", out, want)
	}
}
