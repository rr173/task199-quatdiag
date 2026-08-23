package quaternion

import "testing"

func TestBug06RateAtThresholdIsAccepted(t *testing.T) {
	result := CheckRate(5, 5)
	if !result.OK { t.Fatalf("rate boundary rejected: %+v", result) }
}
