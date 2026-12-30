package compress

import "testing"

func BenchmarkEncode(b *testing.B) {
	payload := []byte(`[
		{"id":"Alloc","type":"gauge","value":123.45},
		{"id":"HeapAlloc","type":"gauge","value":678.9},
		{"id":"PollCount","type":"counter","delta":7}
	]`)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Encode(payload); err != nil {
			b.Fatal(err)
		}
	}
}
