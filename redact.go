package lyngbak

import (
	"bytes"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"reflect"
	"sort"
	"strings"
)

const redacted = "[redacted]"

func (c *LogReceiverCredentialsRequest) redact(err error) error {
	var apiErr *APIError
	if c == nil || !errors.As(err, &apiErr) {
		return err
	}
	r := secretReplacer(c.Username, c.Password, c.APIKey, c.AccessKeyID, c.SecretAccessKey)
	apiErr.Message = r.Replace(apiErr.Message)
	for i, message := range apiErr.Errors {
		apiErr.Errors[i] = r.Replace(message)
	}
	if apiErr.Details != nil {
		details := make(map[string][]string, len(apiErr.Details))
		for field, messages := range apiErr.Details {
			for i, message := range messages {
				messages[i] = r.Replace(message)
			}
			details[r.Replace(field)] = messages
		}
		apiErr.Details = details
	}
	apiErr.Body = redactBody(apiErr.Body, r)
	return err
}

func secretReplacer(secrets ...string) *strings.Replacer {
	var forms []string
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		quoted, _ := json.Marshal(secret)
		forms = append(forms, secret, string(quoted[1:len(quoted)-1]), html.EscapeString(secret), url.QueryEscape(secret), url.PathEscape(secret))
	}
	sort.SliceStable(forms, func(i, j int) bool { return len(forms[i]) > len(forms[j]) })
	pairs := make([]string, 0, 2*len(forms))
	for _, form := range forms {
		pairs = append(pairs, form, redacted)
	}
	return strings.NewReplacer(pairs...)
}

func redactBody(body []byte, r *strings.Replacer) []byte {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if !json.Valid(body) || decoder.Decode(&value) != nil {
		return []byte(r.Replace(string(body)))
	}
	clean := redactValue(value, r)
	if reflect.DeepEqual(clean, value) {
		return body
	}
	out, err := json.Marshal(clean)
	if err != nil {
		return nil
	}
	return out
}

func redactValue(value any, r *strings.Replacer) any {
	switch v := value.(type) {
	case string:
		return r.Replace(v)
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = redactValue(item, r)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			out[r.Replace(key)] = redactValue(item, r)
		}
		return out
	}
	return value
}
