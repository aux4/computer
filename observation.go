package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type observation = map[string]any

// Keep every recognized line, including repeated labels and low-confidence
// matches. Pixels alone do not establish a control ref or permission to act.
func interactiveOCR(data []byte) (string, error) {
	var result observation
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	matches, ok := result["matches"].([]any)
	if !ok || result["error"] != nil {
		return "", fmt.Errorf("missing OCR matches")
	}
	var parsed ocrResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", err
	}
	for i := range parsed.Matches {
		parsed.Matches[i].Index = i
	}
	ordered := make([]observation, 0, len(matches))
	for _, row := range groupOcrRows(parsed.Matches) {
		for _, pos := range row {
			m, ok := matches[pos.Index].(observation)
			if !ok {
				return "", fmt.Errorf("invalid OCR match")
			}
			// A filtered match has its own precise center. Never substitute the
			// containing line's center for that location.
			if part, ok := m["match"].(observation); ok {
				delete(m, "center")
				delete(m, "windowCenter")
				for _, k := range []string{"center", "windowCenter"} {
					if part[k] != nil {
						m[k] = part[k]
					}
				}
				delete(m, "match")
			}
			if m["windowCenter"] != nil {
				delete(m, "center")
			}
			delete(m, "frame")
			ordered = append(ordered, m)
		}
	}
	result["matches"] = ordered
	if win, ok := result["window"].(observation); ok {
		delete(win, "frame")
	}
	if result["source"] != "image" && result["app"] != nil {
		result["commands"] = observation{"inspect": "computer state --app <name>"}
	}
	return encodeView(result)
}

var templates = map[string]string{
	"click":  "computer element click --app <name> --element <ref>",
	"fill":   "computer element set --app <name> --element <ref> --value <text>",
	"number": "computer element set --app <name> --element <ref> --value <number>",
	"check":  "computer element set --app <name> --element <ref> --checked <true|false>",
	"choose": "computer element set --app <name> --element <ref> --option <title>",
}

// Translate AX and UI Automation roles to the same vocabulary as AT-SPI.
func controlKind(role string) (string, string) {
	switch strings.ToLower(role) {
	case "axbutton", "button", "splitbutton", "push button":
		return "push button", "click"
	case "axtextfield", "axtextarea", "axsearchfield", "edit", "entry":
		return "text", "fill"
	case "axsecuretextfield", "password text":
		return "password text", ""
	case "axcheckbox", "checkbox", "check box":
		return "check box", "check"
	case "axradiobutton", "radiobutton", "radio button":
		return "radio button", "click"
	case "axslider", "slider":
		return "slider", "number"
	case "axincrementor", "spinner", "spin button":
		return "spin button", "number"
	case "axpopupbutton", "axcombobox", "combobox", "combo box":
		return "combo box", "choose"
	case "axlink", "hyperlink", "link":
		return "link", "click"
	case "axmenuitem", "menuitem", "menu item":
		return "menu item", "click"
	case "axtab", "tabitem", "page tab":
		return "page tab", "click"
	case "axstatictext", "text", "label":
		return "label", ""
	}
	return role, ""
}

func compactControl(e observation) string {
	for _, k := range []string{"frame", "center", "windowCenter", "action", "actions"} {
		delete(e, k)
	}
	raw, _ := e["role"].(string)
	role, action := controlKind(raw)
	e["role"] = role
	if role == "password text" || e["protected"] == true || e["password"] == true || e["isPassword"] == true {
		e["protected"] = true
		delete(e, "value")
		return ""
	}
	ref, _ := e["ref"].(string)
	if ref == "" || e["enabled"] == false || e["disabled"] == true || e["readOnly"] == true || e["editable"] == false {
		return ""
	}
	return action
}

func interactiveState(data []byte) (string, error) {
	var result observation
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	elements, ok := result["elements"].([]any)
	if !ok || result["error"] != nil {
		return "", fmt.Errorf("missing state elements")
	}
	commands := observation{}
	result["commands"] = commands
	delete(result, "frontmost")
	delete(result, "depth")
	for _, v := range elements {
		e, ok := v.(observation)
		if !ok {
			return "", fmt.Errorf("invalid state element")
		}
		if action := compactControl(e); action != "" {
			e["action"] = action
			commands[action] = templates[action]
		}
	}
	if f, ok := result["focused"].(observation); ok {
		compactControl(f)
	}
	if wins, ok := result["windows"].([]any); ok {
		for _, v := range wins {
			if w, ok := v.(observation); ok {
				delete(w, "frame")
			}
		}
	}
	if dlg, ok := result["dialog"].(observation); ok {
		delete(dlg, "frame")
		for _, key := range []string{"buttons", "fields"} {
			if entries, ok := dlg[key].([]any); ok {
				for _, v := range entries {
					if e, ok := v.(observation); ok {
						compactControl(e)
					}
				}
			}
		}
	}
	return encodeView(result)
}

func encodeView(result observation) (string, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	err := enc.Encode(result)
	return strings.TrimSuffix(out.String(), "\n"), err
}
