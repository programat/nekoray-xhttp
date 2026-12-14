package boxbox

import "testing"

func TestTrafficDrainsOnce(t *testing.T) {
	b := Box{counters: trafficCounters{"proxy": new(counter)}}
	b.counters["proxy"].up.Add(10)
	b.counters["proxy"].down.Add(50)
	if u, d := b.TotalOutbound("proxy"); u != 10 || d != 50 {
		t.Fatal(u, d)
	}
	if u, d := b.TotalOutbound("proxy"); u != 0 || d != 0 {
		t.Fatal("double counted", u, d)
	}
}
