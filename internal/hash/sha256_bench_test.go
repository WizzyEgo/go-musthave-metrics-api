package hash

import "testing"

func BenchmarkSum(b *testing.B) {
	body := []byte(`[{"id":"Alloc","type":"gauge","value":1.5},{"id":"PollCount","type":"counter","delta":3}]`)
	key := "secret"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if Sum(body, key) == "" {
			b.Fatal("empty sum")
		}
	}
}

func BenchmarkValid(b *testing.B) {
	body := []byte(`[{"id":"Alloc","type":"gauge","value":1.5},{"id":"PollCount","type":"counter","delta":3}]`)
	key := "secret"
	sum := Sum(body, key)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !Valid(body, key, sum) {
			b.Fatal("invalid signature")
		}
	}
}
