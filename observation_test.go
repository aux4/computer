package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestControlVocabulary(t *testing.T) {
	for _, roles := range [][]string{{"AXTextField", "AXButton", "AXCheckBox", "AXPopUpButton", "AXSlider", "AXStaticText"}, {"Edit", "Button", "CheckBox", "ComboBox", "Slider", "Text"}} {
		items := []observation{}
		for _, role := range roles {
			items = append(items, observation{"ref": "0.1", "role": role, "frame": observation{}})
		}
		data, _ := json.Marshal(observation{"elements": items, "truncated": true})
		got, err := interactiveState(data)
		if err != nil {
			t.Fatal(err)
		}
		var view struct {
			Elements  []observation
			Commands  map[string]string
			Truncated bool
		}
		if err := json.Unmarshal([]byte(got), &view); err != nil {
			t.Fatal(err)
		}
		if !view.Truncated || len(view.Elements) != 6 || len(view.Commands) != 5 {
			t.Fatal(got)
		}
		for i, action := range []string{"fill", "click", "check", "choose", "number"} {
			if view.Elements[i]["action"] != action || view.Elements[i]["frame"] != nil || !strings.Contains(view.Commands[action], "--element <ref>") {
				t.Fatal(got)
			}
		}
		if view.Elements[5]["action"] != nil || !strings.HasPrefix(view.Commands["click"], "computer element click ") {
			t.Fatal(got)
		}
	}
}

func TestObservationBoundaries(t *testing.T) {
	got, err := interactiveState([]byte(`{"elements":[{"ref":"0","role":"AXSecureTextField","value":"secret"},{"ref":"1","role":"Edit","readOnly":true},{"role":"Button","enabled":false,"ref":"2"},{"role":"Button"}],"focused":{"role":"Edit","password":true,"value":"secret"}}`))
	if err != nil || strings.Contains(got, "secret") || strings.Contains(got, `"action":`) {
		t.Fatal(got, err)
	}
	got, err = interactiveOCR([]byte(`{"app":"Mail","matches":[{"text":"Retry","confidence":0.5,"frame":{"x":1},"center":{"x":5,"y":9},"match":{"windowCenter":{"x":2,"y":4}}},{"text":"Retry","center":{"x":2,"y":1}}]}`))
	if err != nil || strings.Contains(got, "frame") || !strings.Contains(got, `"windowCenter":{"x":2,"y":4}`) || strings.Count(got, "Retry") != 2 || strings.Contains(got, `"ref"`) {
		t.Fatal(got, err)
	}
}

func TestActionRefresh(t *testing.T) {
	calls := 0
	observe := func(target target, _ time.Duration) (observation, error) {
		app := target.App
		if app != "Editor" {
			t.Fatal(app)
		}
		calls++
		return observation{"commands": observation{}, "elements": []any{}}, nil
	}
	for _, raw := range []string{`{"app":"Editor","dryRun":true}`, `{"app":"Editor","error":"denied"}`, `plain receipt`} {
		got, _ := renderFeedback("fake", nil, "state", 0, observe)([]byte(raw))
		if got != raw || calls != 0 {
			t.Fatal(got, calls)
		}
	}
	got, err := renderFeedback("fake", nil, "state", 0, observe)([]byte(`{"app":"Editor","clicked":"2","id":9007199254740993}`))
	if err != nil || calls != 1 || !strings.Contains(got, `"state":{"commands":{},"elements":[]}`) || !strings.Contains(got, "9007199254740993") {
		t.Fatal(got, calls)
	}
	got, err = renderFeedback("fake", options{"app": "Editor"}, "state", 0, func(target, time.Duration) (observation, error) { return nil, nil })([]byte(`{"clicked":"1"}`))
	if err != nil || !strings.Contains(got, `"clicked":"1"`) || !strings.Contains(got, `"state":null`) {
		t.Fatal(got, err)
	}
}
