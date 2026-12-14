package zenlogger

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func nestedRulesConfig() Config {
	return Config{
		Sensitive: SensitiveFieldConfig{
			Enabled:         true,
			CaseInsensitive: true,
			Rules: map[string]SensitiveFieldRule{
				"password":  {Type: REDACTED},
				"signature": {Type: REDACTED},
			},
		},
	}
}

func TestMasking_NestedMap(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, nestedRulesConfig())

	logStr := logger.Info("Request", ZenField{
		Key: "Body",
		Value: map[string]interface{}{
			"username": "myuser",
			"password": "mysecret",
			"data": map[string]interface{}{
				"Signature": "abc123",
			},
		},
	})

	var envelope logEnvelope
	err := json.Unmarshal([]byte(logStr), &envelope)
	require.NoError(t, err)
	body := envelope.Message.Values["Body"].(map[string]interface{})
	require.Equal(t, "myuser", body["username"])
	require.Equal(t, "[REDACTED]", body["password"])
	data := body["data"].(map[string]interface{})
	require.Equal(t, "[REDACTED]", data["Signature"])
}

func TestMasking_NestedJsonStringBody(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, nestedRulesConfig())

	// a request body logged as a raw JSON string is parsed, then masked
	logStr := logger.Info("Request", ZenField{
		Key:   "Body",
		Value: `{"traxId":"123","signature":"d34db33f","bit61":"ok"}`,
	})

	var envelope logEnvelope
	err := json.Unmarshal([]byte(logStr), &envelope)
	require.NoError(t, err)
	body := envelope.Message.Values["Body"].(map[string]interface{})
	require.Equal(t, "123", body["traxId"])
	require.Equal(t, "[REDACTED]", body["signature"])
	require.Equal(t, "ok", body["bit61"])
}

func TestMasking_NestedHeader(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, nestedRulesConfig())

	header := http.Header{}
	header.Set("Content-Type", "application/json")
	header.Set("Signature", "d34db33f")

	logStr := logger.Info("Request", ZenField{Key: "Header", Value: header})

	var envelope logEnvelope
	err := json.Unmarshal([]byte(logStr), &envelope)
	require.NoError(t, err)
	parsedHeader := envelope.Message.Values["Header"].(map[string]interface{})
	require.Equal(t, "[REDACTED]", parsedHeader["Signature"])
	require.Contains(t, parsedHeader["Content-Type"], "application/json")
}

func TestMasking_NestedInsideSlice(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, nestedRulesConfig())

	logStr := logger.Info("Request", ZenField{
		Key: "accounts",
		Value: []interface{}{
			map[string]interface{}{"user": "a", "password": "secret-a"},
			map[string]interface{}{"user": "b", "password": "secret-b"},
		},
	})

	var envelope logEnvelope
	err := json.Unmarshal([]byte(logStr), &envelope)
	require.NoError(t, err)
	accounts := envelope.Message.Values["accounts"].([]interface{})
	first := accounts[0].(map[string]interface{})
	require.Equal(t, "a", first["user"])
	require.Equal(t, "[REDACTED]", first["password"])
}

func TestMasking_NestedDisabledLeavesValues(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, Config{
		Sensitive: SensitiveFieldConfig{
			Enabled: false,
			Rules: map[string]SensitiveFieldRule{
				"password": {Type: REDACTED},
			},
		},
	})

	logStr := logger.Info("Request", ZenField{
		Key:   "Body",
		Value: map[string]interface{}{"password": "mysecret"},
	})

	var envelope logEnvelope
	err := json.Unmarshal([]byte(logStr), &envelope)
	require.NoError(t, err)
	body := envelope.Message.Values["Body"].(map[string]interface{})
	require.Equal(t, "mysecret", body["password"])
}

func TestMasking_NestedDoesNotMutateInput(t *testing.T) {
	logger := newTestLogger(t)
	setTestConfig(t, logger, nestedRulesConfig())

	body := map[string]interface{}{"password": "mysecret"}
	logger.Info("Request", ZenField{Key: "Body", Value: body})

	require.Equal(t, "mysecret", body["password"])
}
