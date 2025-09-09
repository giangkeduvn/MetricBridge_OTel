package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("MetricBridge_OTel")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
