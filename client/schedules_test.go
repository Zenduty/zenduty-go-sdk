package client

import (
	"encoding/json"
	"strings"
	"testing"
)

// A layer updated in place keeps its stored end time and restriction type
// unless the keys are present, so both must be sent even when empty.
func TestCreateLayersMarshalsClearableFields(t *testing.T) {
	decode := func(layer CreateLayers) map[string]interface{} {
		t.Helper()
		body, err := json.Marshal(CreateSchedule{Layers: []CreateLayers{layer}})
		if err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Layers []map[string]interface{} `json:"layers"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		return payload.Layers[0]
	}

	got := decode(CreateLayers{Name: "day", ShiftLength: 86400})
	if v, ok := got["rotation_end_time"]; !ok || v != nil {
		t.Errorf("rotation_end_time = %v (present %v), want null", v, ok)
	}
	if got["restriction_type"] != float64(0) {
		t.Errorf("restriction_type = %v, want 0", got["restriction_type"])
	}
	// a new layer has no id to send
	if _, ok := got["unique_id"]; ok {
		t.Errorf("unique_id = %v, want it omitted", got["unique_id"])
	}
	if got["name"] != "day" || got["shift_length"] != float64(86400) {
		t.Errorf("layer = %v", got)
	}

	got = decode(CreateLayers{UniqueID: "abc", RotationEndTime: "2030-01-01T00:00:00Z", RestrictionType: 2})
	if got["unique_id"] != "abc" || got["rotation_end_time"] != "2030-01-01T00:00:00Z" || got["restriction_type"] != float64(2) {
		t.Errorf("layer = %v", got)
	}
}

// An override stored without an end is sent back without the key.
func TestOverridesOmitEmptyEndTime(t *testing.T) {
	body, err := json.Marshal(Overrides{UniqueID: "abc", User: "u", StartTime: "2020-01-01T10:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["end_time"]; ok {
		t.Errorf("end_time = %v, want it omitted", got["end_time"])
	}
	if got["unique_id"] != "abc" {
		t.Errorf("override = %v", got)
	}
	// a nil layer keeps the stored one, so the key must be absent
	if _, ok := got["schedule_layer"]; ok {
		t.Errorf("schedule_layer = %v, want it omitted", got["schedule_layer"])
	}

	// an empty layer clears the stored one, so it must be sent
	none := ""
	body, _ = json.Marshal(Overrides{User: "u", ScheduleLayer: &none})
	if !strings.Contains(string(body), `"schedule_layer":""`) {
		t.Errorf("an empty schedule_layer must be sent, got %s", body)
	}
}

// A nil ShiftTimeInDST must not switch the setting off.
func TestCreateScheduleOmitsUnsetDST(t *testing.T) {
	body, _ := json.Marshal(CreateSchedule{Name: "s"})
	if strings.Contains(string(body), "shift_time_in_dst") {
		t.Errorf("nil shift_time_in_dst must be omitted, got %s", body)
	}
	off := false
	body, _ = json.Marshal(CreateSchedule{Name: "s", ShiftTimeInDST: &off})
	if !strings.Contains(string(body), `"shift_time_in_dst":false`) {
		t.Errorf("shift_time_in_dst=false must be sent, got %s", body)
	}
}
