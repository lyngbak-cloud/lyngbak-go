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
	"unicode"
	"unicode/utf8"
)

const redacted = "[redacted]"

func (c *LogReceiverCredentialsRequest) redact(err error) error {
	var apiErr *APIError
	if c == nil || !errors.As(err, &apiErr) {
		return err
	}
	r := newSecretReplacer(c.Username, c.Password, c.APIKey, c.AccessKeyID, c.SecretAccessKey)
	apiErr.Message = r.Replace(apiErr.Message)
	for i, message := range apiErr.Errors {
		apiErr.Errors[i] = r.Replace(message)
	}
	for _, messages := range apiErr.Details {
		for i, message := range messages {
			messages[i] = r.Replace(message)
		}
	}
	for i, cell := range apiErr.RefusedCells {
		apiErr.RefusedCells[i].Error = r.Replace(cell.Error)
	}
	apiErr.Body = redactBody(apiErr.Body, r)
	return err
}

const redactAnywhereLength = 8

type secretForm struct {
	text     string
	anywhere bool
}

type secretReplacer []secretForm

func newSecretReplacer(secrets ...string) secretReplacer {
	var r secretReplacer
	for _, secret := range secrets {
		if strings.TrimSpace(secret) == "" {
			continue
		}
		anywhere := utf8.RuneCountInString(secret) >= redactAnywhereLength
		quoted, _ := json.Marshal(secret)
		for _, form := range []string{secret, string(quoted[1 : len(quoted)-1]), html.EscapeString(secret), url.QueryEscape(secret), url.PathEscape(secret)} {
			r = append(r, secretForm{form, anywhere})
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return len(r[i].text) > len(r[j].text) })
	return r
}

func (r secretReplacer) Replace(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if n := r.match(s, i); n > 0 {
			out.WriteString(redacted)
			i += n
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		out.WriteString(s[i : i+size])
		i += size
	}
	return out.String()
}

func (r secretReplacer) match(s string, i int) int {
	for _, form := range r {
		if !strings.HasPrefix(s[i:], form.text) {
			continue
		}
		before, _ := utf8.DecodeLastRuneInString(s[:i])
		after, _ := utf8.DecodeRuneInString(s[i+len(form.text):])
		if form.anywhere || !isWordRune(before) && !isWordRune(after) {
			return len(form.text)
		}
	}
	return 0
}

func isWordRune(c rune) bool {
	return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c)
}

func redactBody(body []byte, r secretReplacer) []byte {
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

func redactValue(value any, r secretReplacer) any {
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
			out[key] = redactValue(item, r)
		}
		return out
	}
	return value
}
