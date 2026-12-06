package models

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// Setting types decide how a setting's stored text reads back: as itself, true or false, a number, or JSON.
const (
	SettingText    = "text"
	SettingBoolean = "boolean"
	SettingNumber  = "number"
	SettingJSON    = "json"
)

var SettingTypes = []string{SettingText, SettingBoolean, SettingNumber, SettingJSON}

type Setting struct {
	ID    int64   `json:"id"`
	Key   string  `json:"key"`
	Value *string `json:"value"`
	Type  string  `json:"type" db:",default"`
	// Public settings are shared with every page, signed in or not, so never mark a secret public.
	Public    bool       `json:"public" db:",default"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

// Decoded is the setting's value as its type: a string, a bool, a float64, or whatever its JSON holds.
// An empty value is nil.
func (s Setting) Decoded() (any, error) {
	if s.Value == nil || *s.Value == "" {
		return nil, nil
	}

	return DecodeSetting(s.Type, *s.Value)
}

func DecodeSetting(settingType, value string) (any, error) {
	switch settingType {
	case SettingBoolean:
		return strconv.ParseBool(value)
	case SettingNumber:
		return strconv.ParseFloat(value, 64)
	case SettingJSON:
		var decoded any
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			return nil, errors.New("the value isn't valid JSON")
		}

		return decoded, nil
	default:
		return value, nil
	}
}
